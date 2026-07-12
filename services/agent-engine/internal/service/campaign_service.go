package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
)

// CampaignService manages batch agent execution campaigns. A campaign runs an
// agent's deployed graph against a list of records pulled from a RAGFlow
// knowledge base (e.g. a calling list for outbound dialing, or a batch of
// text-processing tasks).
//
// Campaign lifecycle:
//
//	Start → preparing → running → completed
//	                            → stopped (via Stop)
//	                            → failed  (preparation error)
//	Reset clears the run and returns to idle.
//
// Two execution modes are supported:
//   - Text mode: runs the graph engine and streams TTS audio over the campaign
//     WebSocket. Used for preview/testing in the UI.
//   - SIP mode: when the graph contains an outbound_dial node, each task
//     generates TTS audio, then originates a SIP call via the voice-gateway
//     to play it to the recipient.
//
// Usage (from campaign_handler.go):
//
//	svc := service.NewCampaignService(agentSvc, graphEngine, credSvc, "http://voice-gateway:8098")
//	err := svc.Start(ctx, tenantID, agentID, 5) // 5 concurrent workers
//	status, _ := svc.GetStatus(ctx, agentID)     // poll progress
//	svc.Stop(ctx, agentID)                       // cancel early
//	svc.Reset(ctx, agentID)                      // clear for re-run
type CampaignService interface {
	Start(ctx context.Context, tenantID, agentID string, concurrency int) error
	Stop(ctx context.Context, tenantID, agentID string) error
	Reset(ctx context.Context, tenantID, agentID string) error
	GetStatus(ctx context.Context, tenantID, agentID string) (*domain.CampaignRun, error)
	GetRun(tenantID, agentID string) *domain.CampaignRun
	List(ctx context.Context, tenantID string) ([]*domain.CampaignRun, error)
}

// campaignService holds in-memory campaign state keyed by agent ID. Only one
// campaign per agent can run at a time. The running map is protected by mu;
// individual CampaignRun fields are protected by the run's own Mu.
type campaignService struct {
	agentSvc           AgentService
	graphEngine        GraphExecutionEngine
	credSvc            CredentialService
	lifecycleProducer  LifecycleProducer
	gatewayURL         string
	mu                 sync.Mutex
	running            map[string]*domain.CampaignRun
	logger             *zap.Logger
}

// NewCampaignService creates a campaign service. The gatewayURL is the
// voice-gateway's HTTP endpoint used for originating outbound SIP calls
// (e.g. "http://voice-gateway:8098").
//
// Example (from cmd/server/main.go):
//
//	campaignSvc := service.NewCampaignService(agentSvc, graphEngine, credSvc, cfg.GatewayURL)
func NewCampaignService(agentSvc AgentService, graphEngine GraphExecutionEngine, credSvc CredentialService, gatewayURL string, lifecycleProducer LifecycleProducer) CampaignService {
	return &campaignService{
		agentSvc:          agentSvc,
		graphEngine:       graphEngine,
		credSvc:           credSvc,
		lifecycleProducer: lifecycleProducer,
		gatewayURL:        gatewayURL,
		running:           make(map[string]*domain.CampaignRun),
		logger:            observability.Logger().Named("campaign"),
	}
}

// Start launches a campaign for the given agent. Concurrency is clamped to
// [1, 10] workers. Returns an error if a campaign is already running or
// preparing for this agent.
//
// The method returns immediately — preparation (loading the agent, compiling
// the graph, fetching KB records) and execution happen asynchronously in a
// background goroutine. Progress is available via GetStatus or the WebSocket
// stream.
//
// Preparation steps (in prepareAndRun):
//  1. Load the agent's deployed version and compile its graph
//  2. Find the knowledge base node with fetch_all mode
//  3. Fetch all KB chunks and map them to session variables via outputMapping
//  4. Queue the mapped records and spawn worker goroutines
//
// If any preparation step fails, the campaign transitions to "failed" status
// with an error message.
func (s *campaignService) Start(ctx context.Context, tenantID, agentID string, concurrency int) error {
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 10 {
		concurrency = 10
	}

	s.mu.Lock()
	if run, ok := s.running[agentID]; ok {
		run.Mu.Lock()
		st := run.Status
		run.Mu.Unlock()
		if st == domain.CampaignRunning || st == domain.CampaignPreparing {
			s.mu.Unlock()
			return fmt.Errorf("campaign already running for this agent")
		}
	}

	runCtx, cancel := context.WithCancel(context.Background())
	run := &domain.CampaignRun{
		AgentID:     agentID,
		TenantID:    tenantID,
		Status:      domain.CampaignPreparing,
		Concurrency: concurrency,
		StartedAt:   time.Now(),
		TaskLog:     make([]domain.CampaignTask, 0),
		Cancel:      cancel,
		AudioOut:    make(chan []byte, 200),
		EventOut:    make(chan domain.CampaignEvent, 50),
	}
	s.running[agentID] = run
	s.mu.Unlock()

	go s.prepareAndRun(runCtx, run, tenantID, agentID, concurrency)

	return nil
}

// prepareAndRun is the background goroutine that handles the full campaign
// lifecycle: preparation → queueing → worker execution → completion.
//
// Data flow:
//
//	RAGFlow KB → chunks → ParseChunkFields → outputMapping → session variables
//	                                                          ↓
//	                                          run.Queue (buffered channel)
//	                                                          ↓
//	                                          N worker goroutines (runWorker)
//	                                          ↓                    ↓
//	                                   text mode              SIP mode
//	                                   (TTS audio →           (TTS → WAV →
//	                                    AudioOut chan)          voice-gateway call)
//
// On completion, both AudioOut and EventOut channels are closed, which signals
// the campaign WebSocket stream handler to disconnect.
func (s *campaignService) prepareAndRun(ctx context.Context, run *domain.CampaignRun, tenantID, agentID string, concurrency int) {
	log := s.logger.With(zap.String("agent_id", agentID))

	closeChannels := func() {
		if run.EventOut != nil {
			close(run.EventOut)
		}
		if run.AudioOut != nil {
			close(run.AudioOut)
		}
	}

	fail := func(msg string) {
		run.Mu.Lock()
		run.Status = domain.CampaignFailed
		run.ErrorMsg = msg
		run.Mu.Unlock()
		run.SendEvent(domain.CampaignEvent{Type: "campaign_error", Error: msg})
		closeChannels()
		log.Error("campaign failed during preparation", zap.String("error", msg))
	}

	agent, err := s.agentSvc.Get(ctx, tenantID, agentID)
	if err != nil {
		fail(fmt.Sprintf("loading agent: %v", err))
		return
	}
	if agent.DeployedVersion == nil {
		fail("agent has no deployed version")
		return
	}

	version, err := s.agentSvc.GetVersion(ctx, agentID, *agent.DeployedVersion)
	if err != nil {
		fail(fmt.Sprintf("loading version: %v", err))
		return
	}

	credResolver, ok := s.credSvc.(CredentialResolver)
	if !ok {
		fail("credential service does not support resolution")
		return
	}

	compiled, err := s.graphEngine.LoadGraph(ctx, version.GraphData, credResolver, tenantID)
	if err != nil {
		fail(fmt.Sprintf("compiling graph: %v", err))
		return
	}

	var ragNode *PreRAGNode
	for i := range compiled.PreRAGNodes {
		if compiled.PreRAGNodes[i].FetchMode == "fetch_all" {
			ragNode = &compiled.PreRAGNodes[i]
			break
		}
	}
	if ragNode == nil {
		fail("no knowledge base node with fetch_all mode found in graph")
		return
	}

	if ragNode.CredentialID == "" {
		fail("knowledge base node has no credential configured")
		return
	}
	_, decrypted, err := s.credSvc.GetDecrypted(ctx, tenantID, ragNode.CredentialID)
	if err != nil {
		fail(fmt.Sprintf("resolving RAGFlow credential: %v", err))
		return
	}
	if decrypted == nil {
		fail("RAGFlow credential not found")
		return
	}

	ragClient := integration.NewRAGFlowClient(decrypted.BaseURL, decrypted.APIKey)
	defer ragClient.Close()

	log.Info("fetching KB records")
	chunks, err := ragClient.FetchAllChunks(ctx, ragNode.DatasetID)
	if err != nil {
		fail(fmt.Sprintf("fetching KB records: %v", err))
		return
	}
	if len(chunks) == 0 {
		fail("no records found in knowledge base")
		return
	}

	var records []map[string]string
	for _, chunk := range chunks {
		row := ParseChunkFields(chunk.Content)
		vars := make(map[string]string)
		for srcCol, varName := range ragNode.OutputMapping {
			col := strings.TrimPrefix(srcCol, "- ")
			if val, ok := row[col]; ok {
				vars[varName] = val
			} else if val, ok := row[srcCol]; ok {
				vars[varName] = val
			}
		}
		if len(vars) > 0 {
			records = append(records, vars)
		}
	}

	if len(records) == 0 {
		fail("no records matched output mapping")
		return
	}

	run.Mu.Lock()
	if run.Status != domain.CampaignPreparing {
		run.Mu.Unlock()
		closeChannels()
		return
	}
	run.Status = domain.CampaignRunning
	run.TotalTasks = len(records)
	run.Queue = make(chan map[string]string, len(records))
	run.Mu.Unlock()

	run.SendEvent(domain.CampaignEvent{Type: "campaign_started", Total: len(records)})

	for _, rec := range records {
		run.Queue <- rec
	}
	close(run.Queue)

	log.Info("campaign starting",
		zap.Int("records", len(records)),
		zap.Int("concurrency", concurrency),
	)

	isSIP := compiled.OutboundDialNode != nil

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go s.runWorker(ctx, run, compiled, tenantID, i, isSIP, &wg)
	}

	wg.Wait()
	run.Mu.Lock()
	if run.Status == domain.CampaignRunning {
		run.Status = domain.CampaignCompleted
	}
	totalDurationMs := time.Since(run.StartedAt).Milliseconds()
	completedTasks := run.CompletedTasks
	failedTasks := run.FailedTasks
	totalTasks := run.TotalTasks
	run.Mu.Unlock()

	run.SendEvent(domain.CampaignEvent{Type: "campaign_complete"})
	closeChannels()

	if s.lifecycleProducer != nil {
		if err := s.lifecycleProducer.PublishCampaignCompleted(context.Background(),
			agentID, tenantID, totalTasks, completedTasks, failedTasks, totalDurationMs); err != nil {
			log.Error("failed to publish campaign completed event", zap.Error(err))
		}
	}

	log.Info("campaign finished",
		zap.Int("completed", completedTasks),
		zap.Int("failed", failedTasks),
		zap.Int64("duration_ms", totalDurationMs),
	)
}

// runWorker is a campaign worker goroutine that pulls tasks from run.Queue and
// executes them. Each worker processes tasks sequentially; multiple workers run
// in parallel up to the campaign's concurrency limit.
//
// For each task the worker:
//  1. Pulls a variable map from run.Queue
//  2. Creates a CampaignTask entry in run.TaskLog (status: in_progress)
//  3. Executes the graph — either via ExecuteCampaignTask (text mode) or
//     executeSIPTask (SIP mode with outbound dialing)
//  4. Updates the task log entry with results, duration, and status
//  5. Sends a task_end event to run.EventOut
//
// The worker exits when the queue is drained (channel closed) or the campaign
// context is cancelled (via Stop).
func (s *campaignService) runWorker(ctx context.Context, run *domain.CampaignRun, graph *CompiledGraph, tenantID string, workerID int, isSIP bool, wg *sync.WaitGroup) {
	defer wg.Done()
	log := s.logger.With(zap.String("agent_id", run.AgentID), zap.Int("worker", workerID))

	taskIndex := 0
	for {
		select {
		case <-ctx.Done():
			log.Info("worker stopped")
			return
		case vars, ok := <-run.Queue:
			if !ok {
				log.Info("queue drained, worker exiting")
				return
			}

			run.Mu.Lock()
			if run.Status != domain.CampaignRunning {
				run.Mu.Unlock()
				return
			}
			run.Mu.Unlock()

			now := time.Now()
			task := domain.CampaignTask{
				Index:     taskIndex,
				Status:    "in_progress",
				Variables: vars,
				StartedAt: now,
				WorkerID:  workerID,
			}

			run.Mu.Lock()
			logIdx := run.AppendTask(task)
			run.Mu.Unlock()

			run.SendEvent(domain.CampaignEvent{Type: "task_start", Index: taskIndex})

			sessionVars := make(domain.SessionVariables, len(vars))
			for k, v := range vars {
				sessionVars[k] = v
			}

			var output, errMsg, callStatus, phoneNumber, callID string
			var status string

			if isSIP {
				output, callStatus, phoneNumber, callID, errMsg = s.executeSIPTask(ctx, graph, tenantID, sessionVars, log)
				if errMsg != "" {
					status = "failed"
				} else {
					status = "completed"
				}
			} else {
				var err error
				output, err = s.graphEngine.ExecuteCampaignTask(ctx, graph, tenantID, sessionVars, run.AudioOut)
				if err != nil {
					status = "failed"
					errMsg = err.Error()
				} else {
					status = "completed"
				}
			}

			endTime := time.Now()
			durationMs := endTime.Sub(now).Milliseconds()

			run.Mu.Lock()
			if logIdx < len(run.TaskLog) {
				entry := &run.TaskLog[logIdx]
				entry.OutputText = output
				entry.DurationMs = durationMs
				entry.EndedAt = &endTime
				entry.HasAudio = !isSIP && output != "" && errMsg == ""
				entry.CallStatus = callStatus
				entry.PhoneNumber = phoneNumber
				entry.CallID = callID
				if errMsg != "" {
					entry.Status = "failed"
					entry.Error = errMsg
					run.FailedTasks++
				} else {
					entry.Status = "completed"
					run.CompletedTasks++
				}
			}
			run.Mu.Unlock()

			run.SendEvent(domain.CampaignEvent{
				Type:        "task_end",
				Index:       taskIndex,
				OutputText:  output,
				Status:      status,
				Error:       errMsg,
				CallStatus:  callStatus,
				PhoneNumber: phoneNumber,
			})

			log.Info("task processed",
				zap.Int("index", taskIndex),
				zap.Int64("duration_ms", durationMs),
				zap.String("output", truncate(output, 100)),
				zap.String("call_status", callStatus),
			)

			taskIndex++
		}
	}
}

// gatewayCallRequest is the JSON payload sent to the voice-gateway's
// POST /call endpoint to originate an outbound SIP call.
//
// Example JSON:
//
//	{
//	  "to": "+15551234567",
//	  "from": "0000000000",
//	  "mode": "playback",
//	  "trunk_id": "trunk_01J4...",
//	  "audio_data": "<base64-encoded WAV>"
//	}
type gatewayCallRequest struct {
	To        string `json:"to"`
	From      string `json:"from"`
	Mode      string `json:"mode"`
	TrunkID   string `json:"trunk_id,omitempty"`
	AudioData string `json:"audio_data,omitempty"`
}

// gatewayCallResponse is the JSON response from the voice-gateway after
// placing a call. CallStatus values include "answered", "no_answer",
// "busy", "failed".
type gatewayCallResponse struct {
	Status     string `json:"status"`
	CallID     string `json:"call_id,omitempty"`
	CallStatus string `json:"call_status,omitempty"`
	Error      string `json:"error,omitempty"`
}

// executeSIPTask handles a single outbound SIP call task:
//  1. Resolves the phone number from the dial config (static, variable, or
//     {{template}} interpolation from session variables)
//  2. Runs the graph to generate TTS audio as a WAV buffer
//  3. POSTs the base64-encoded WAV to the voice-gateway's /call endpoint
//  4. Returns the call result (callStatus, callID) or error
//
// Phone number resolution order:
//   - PhoneNumberVariable: looks up the variable name in session vars
//   - {{variable}} templates: replaces placeholders in the static phone number
//   - Static PhoneNumber: used as-is if no variable/template is configured
//
// Returns "skipped" status if no phone number can be resolved.
func (s *campaignService) executeSIPTask(ctx context.Context, graph *CompiledGraph, tenantID string, vars domain.SessionVariables, log *zap.Logger) (output, callStatus, phoneNumber, callID, errMsg string) {
	dialCfg := graph.OutboundDialConfig
	if dialCfg == nil {
		return "", "failed", "", "", "no outbound dial config"
	}

	phoneNumber = dialCfg.PhoneNumber
	if dialCfg.PhoneNumberVariable != "" {
		if v, ok := vars[dialCfg.PhoneNumberVariable]; ok {
			if s, ok := v.(string); ok && s != "" {
				phoneNumber = s
			}
		}
	}
	if strings.Contains(phoneNumber, "{{") {
		for k, v := range vars {
			if s, ok := v.(string); ok {
				phoneNumber = strings.ReplaceAll(phoneNumber, "{{"+k+"}}", s)
			}
		}
		phoneNumber = strings.TrimSpace(phoneNumber)
	}
	if phoneNumber == "" {
		return "", "skipped", "", "", "no phone number"
	}

	outputText, wavData, err := s.graphEngine.ExecuteCampaignSIPTask(ctx, graph, tenantID, vars)
	if err != nil {
		return outputText, "failed", phoneNumber, "", err.Error()
	}
	if len(wavData) == 0 {
		return outputText, "failed", phoneNumber, "", "no audio generated"
	}

	callerID := dialCfg.CallerID
	if callerID == "" {
		callerID = "0000000000"
	}

	reqBody := gatewayCallRequest{
		To:        phoneNumber,
		From:      callerID,
		Mode:      "playback",
		TrunkID:   dialCfg.TrunkID,
		AudioData: base64.StdEncoding.EncodeToString(wavData),
	}

	body, _ := json.Marshal(reqBody)

	log.Info("originating SIP call", zap.String("to", phoneNumber), zap.String("trunk", dialCfg.TrunkID), zap.Int("audio_bytes", len(wavData)))

	httpReq, err := http.NewRequestWithContext(ctx, "POST", s.gatewayURL+"/call", bytes.NewReader(body))
	if err != nil {
		return outputText, "failed", phoneNumber, "", fmt.Sprintf("building request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return outputText, "failed", phoneNumber, "", fmt.Sprintf("gateway call: %v", err)
	}
	defer resp.Body.Close()

	var gwResp gatewayCallResponse
	json.NewDecoder(resp.Body).Decode(&gwResp)

	if gwResp.Status == "error" {
		cs := gwResp.CallStatus
		if cs == "" {
			cs = "failed"
		}
		return outputText, cs, phoneNumber, "", gwResp.Error
	}

	return outputText, gwResp.CallStatus, phoneNumber, gwResp.CallID, ""
}

// Stop cancels a running campaign. Sets the status to "stopped" and cancels
// the context, which causes worker goroutines to exit after finishing their
// current task. In-progress tasks complete but no new tasks are dequeued.
func (s *campaignService) Stop(_ context.Context, tenantID, agentID string) error {
	s.mu.Lock()
	run, ok := s.running[agentID]
	s.mu.Unlock()

	if !ok {
		return fmt.Errorf("no campaign running for this agent")
	}

	run.Mu.Lock()
	if run.TenantID != tenantID {
		run.Mu.Unlock()
		return fmt.Errorf("no campaign running for this agent")
	}
	run.Status = domain.CampaignStopped
	run.Mu.Unlock()
	run.Cancel()

	s.logger.Info("campaign stopped", zap.String("agent_id", agentID))
	return nil
}

// Reset removes a campaign from the in-memory running map, clearing its task
// log and returning it to idle state. Cannot be called while the campaign is
// running or preparing — it must be stopped or completed first.
func (s *campaignService) Reset(_ context.Context, tenantID, agentID string) error {
	s.mu.Lock()
	run, ok := s.running[agentID]
	if !ok {
		s.mu.Unlock()
		return nil
	}
	run.Mu.Lock()
	if run.TenantID != tenantID {
		run.Mu.Unlock()
		s.mu.Unlock()
		return nil
	}
	st := run.Status
	run.Mu.Unlock()
	if st == domain.CampaignRunning || st == domain.CampaignPreparing {
		s.mu.Unlock()
		return fmt.Errorf("cannot reset a running campaign")
	}
	delete(s.running, agentID)
	s.mu.Unlock()
	return nil
}

// GetStatus returns a snapshot of the campaign's current state. If no campaign
// has been started for this agent, returns an idle CampaignRun with an empty
// task log. The snapshot is a copy so the caller can safely read it without
// holding the run's mutex.
func (s *campaignService) GetStatus(_ context.Context, tenantID, agentID string) (*domain.CampaignRun, error) {
	s.mu.Lock()
	run, ok := s.running[agentID]
	s.mu.Unlock()

	if !ok {
		return &domain.CampaignRun{
			AgentID: agentID,
			Status:  domain.CampaignIdle,
			TaskLog: []domain.CampaignTask{},
		}, nil
	}

	run.Mu.Lock()
	defer run.Mu.Unlock()

	if run.TenantID != tenantID {
		return &domain.CampaignRun{
			AgentID: agentID,
			Status:  domain.CampaignIdle,
			TaskLog: []domain.CampaignTask{},
		}, nil
	}

	snapshot := &domain.CampaignRun{
		AgentID:        run.AgentID,
		TenantID:       run.TenantID,
		Status:         run.Status,
		Concurrency:    run.Concurrency,
		StartedAt:      run.StartedAt,
		TotalTasks:     run.TotalTasks,
		CompletedTasks: run.CompletedTasks,
		FailedTasks:    run.FailedTasks,
		ErrorMsg:       run.ErrorMsg,
		TaskLog:        make([]domain.CampaignTask, len(run.TaskLog)),
	}
	copy(snapshot.TaskLog, run.TaskLog)

	return snapshot, nil
}

// GetRun returns the live CampaignRun reference (not a snapshot). Used by the
// campaign WebSocket handler to read the AudioOut and EventOut channels for
// real-time streaming. Returns nil if no campaign exists for this agent.
func (s *campaignService) GetRun(tenantID, agentID string) *domain.CampaignRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.running[agentID]
	if !ok {
		return nil
	}
	run.Mu.Lock()
	defer run.Mu.Unlock()
	if run.TenantID != tenantID {
		return nil
	}
	return run
}

// List returns snapshots of all campaigns (running, stopped, completed, failed)
// across all agents. Each entry is a copy with summary fields only (no task log)
// to keep the response lightweight.
func (s *campaignService) List(_ context.Context, tenantID string) ([]*domain.CampaignRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result []*domain.CampaignRun
	for _, run := range s.running {
		run.Mu.Lock()
		if run.TenantID != tenantID {
			run.Mu.Unlock()
			continue
		}
		snapshot := &domain.CampaignRun{
			AgentID:        run.AgentID,
			TenantID:       run.TenantID,
			Status:         run.Status,
			Concurrency:    run.Concurrency,
			StartedAt:      run.StartedAt,
			TotalTasks:     run.TotalTasks,
			CompletedTasks: run.CompletedTasks,
			FailedTasks:    run.FailedTasks,
		}
		run.Mu.Unlock()
		result = append(result, snapshot)
	}
	return result, nil
}

// truncate shortens a string to max characters for log output readability.
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
