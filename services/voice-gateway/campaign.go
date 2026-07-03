package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type CampaignRunner struct {
	gw      *gateway
	mu      sync.Mutex
	running map[string]*campaignRun
}

type campaignTask struct {
	SessionID     string     `json:"session_id"`
	WorkerID      int        `json:"worker_id"`
	Status        string     `json:"status"`
	DurationMs    int64      `json:"duration_ms"`
	TurnCount     int        `json:"turn_count"`
	EndReason     string     `json:"end_reason"`
	StartedAt     time.Time  `json:"started_at"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
	Error         string     `json:"error,omitempty"`
	ProspectName  string     `json:"prospect_name,omitempty"`
	ProspectPhone string     `json:"prospect_phone,omitempty"`
}

type campaignRun struct {
	AgentID         string         `json:"agent_id"`
	Status          string         `json:"status"`
	Concurrency     int            `json:"concurrency"`
	StartedAt       time.Time      `json:"started_at"`
	Sessions        int            `json:"active_sessions"`
	TotalTasks      int            `json:"total_tasks"`
	CompletedTasks  int            `json:"completed_tasks"`
	FailedTasks     int            `json:"failed_tasks"`
	TaskLog         []campaignTask `json:"task_log"`
	MessageTemplate string         `json:"-"`
	TransferTarget  string         `json:"-"`
	prospectQueue   chan map[string]string
	cancel          context.CancelFunc
	mu              sync.Mutex
}

const maxTaskLogSize = 500

func (r *campaignRun) appendTask(t campaignTask) int {
	idx := len(r.TaskLog)
	r.TaskLog = append(r.TaskLog, t)
	if len(r.TaskLog) > maxTaskLogSize {
		r.TaskLog = r.TaskLog[len(r.TaskLog)-maxTaskLogSize:]
		idx = len(r.TaskLog) - 1
	}
	return idx
}

func NewCampaignRunner(gw *gateway) *CampaignRunner {
	return &CampaignRunner{
		gw:      gw,
		running: make(map[string]*campaignRun),
	}
}

func (cr *CampaignRunner) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/campaign/start", cr.handleStart)
	mux.HandleFunc("/api/campaign/stop", cr.handleStop)
	mux.HandleFunc("/api/campaign/status", cr.handleStatus)
	mux.HandleFunc("/api/campaign/stats", cr.handleStats)
	mux.HandleFunc("/api/campaign/list", cr.handleList)
}

type campaignStartRequest struct {
	AgentID         string              `json:"agent_id"`
	Concurrency     int                 `json:"concurrency"`
	MessageTemplate string              `json:"message_template,omitempty"`
	TransferTarget  string              `json:"transfer_target,omitempty"`
	Prospects       []map[string]string `json:"prospects,omitempty"`
}

func (cr *CampaignRunner) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"POST required"}`, http.StatusMethodNotAllowed)
		return
	}

	var req campaignStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AgentID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "agent_id required"})
		return
	}
	if req.Concurrency < 1 {
		req.Concurrency = 1
	}
	if req.Concurrency > 10 {
		req.Concurrency = 10
	}

	cr.mu.Lock()
	if run, ok := cr.running[req.AgentID]; ok {
		run.mu.Lock()
		if run.Status == "running" {
			run.mu.Unlock()
			cr.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "campaign already running for this agent"})
			return
		}
		run.mu.Unlock()
	}
	cr.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	run := &campaignRun{
		AgentID:         req.AgentID,
		Status:          "running",
		Concurrency:     req.Concurrency,
		StartedAt:       time.Now(),
		TaskLog:         make([]campaignTask, 0),
		MessageTemplate: req.MessageTemplate,
		TransferTarget:  req.TransferTarget,
		cancel:          cancel,
	}

	if len(req.Prospects) > 0 {
		run.prospectQueue = make(chan map[string]string, len(req.Prospects))
		for _, p := range req.Prospects {
			run.prospectQueue <- p
		}
		close(run.prospectQueue)
	}

	cr.mu.Lock()
	cr.running[req.AgentID] = run
	cr.mu.Unlock()

	for i := 0; i < req.Concurrency; i++ {
		run.mu.Lock()
		run.Sessions++
		run.mu.Unlock()
		go cr.runSession(ctx, run, i)
	}

	slog.Info("campaign started", "agent_id", req.AgentID, "concurrency", req.Concurrency)
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "running",
		"agent_id": req.AgentID,
	})
}

func (cr *CampaignRunner) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"POST required"}`, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AgentID string `json:"agent_id"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	cr.mu.Lock()
	run, ok := cr.running[req.AgentID]
	cr.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no campaign running for this agent"})
		return
	}

	run.mu.Lock()
	run.Status = "stopped"
	run.mu.Unlock()
	run.cancel()

	slog.Info("campaign stopped", "agent_id", req.AgentID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (cr *CampaignRunner) handleStatus(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "agent_id required"})
		return
	}

	cr.mu.Lock()
	run, ok := cr.running[agentID]
	cr.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id": agentID,
			"status":   "idle",
		})
		return
	}

	run.mu.Lock()
	result := map[string]any{
		"agent_id":        run.AgentID,
		"status":          run.Status,
		"concurrency":     run.Concurrency,
		"active_sessions": run.Sessions,
		"started_at":      run.StartedAt,
		"running_for":     time.Since(run.StartedAt).Truncate(time.Second).String(),
		"total_tasks":     run.TotalTasks,
		"completed_tasks": run.CompletedTasks,
		"failed_tasks":    run.FailedTasks,
	}
	run.mu.Unlock()

	writeJSON(w, http.StatusOK, result)
}

func (cr *CampaignRunner) handleStats(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "agent_id required"})
		return
	}

	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}

	cr.mu.Lock()
	run, ok := cr.running[agentID]
	cr.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id": agentID,
			"status":   "idle",
			"summary":  map[string]any{"total": 0, "completed": 0, "failed": 0, "in_progress": 0, "avg_duration_ms": 0, "error_rate": 0},
			"task_log": []campaignTask{},
		})
		return
	}

	run.mu.Lock()
	inProgress := 0
	var totalDuration int64
	completedCount := 0
	for _, t := range run.TaskLog {
		if t.Status == "in_progress" {
			inProgress++
		}
		if t.Status == "completed" && t.DurationMs > 0 {
			totalDuration += t.DurationMs
			completedCount++
		}
	}

	var avgDuration int64
	if completedCount > 0 {
		avgDuration = totalDuration / int64(completedCount)
	}

	var errorRate float64
	if run.TotalTasks > 0 {
		errorRate = float64(run.FailedTasks) / float64(run.TotalTasks) * 100
	}

	logLen := len(run.TaskLog)
	start := 0
	if logLen > limit {
		start = logLen - limit
	}
	recentLog := make([]campaignTask, logLen-start)
	copy(recentLog, run.TaskLog[start:])
	for i, j := 0, len(recentLog)-1; i < j; i, j = i+1, j-1 {
		recentLog[i], recentLog[j] = recentLog[j], recentLog[i]
	}

	result := map[string]any{
		"agent_id":        run.AgentID,
		"status":          run.Status,
		"started_at":      run.StartedAt,
		"running_for":     time.Since(run.StartedAt).Truncate(time.Second).String(),
		"concurrency":     run.Concurrency,
		"active_sessions": run.Sessions,
		"summary": map[string]any{
			"total":           run.TotalTasks,
			"completed":       run.CompletedTasks,
			"failed":          run.FailedTasks,
			"in_progress":     inProgress,
			"avg_duration_ms": avgDuration,
			"error_rate":      errorRate,
		},
		"task_log": recentLog,
	}
	run.mu.Unlock()

	writeJSON(w, http.StatusOK, result)
}

func (cr *CampaignRunner) handleList(w http.ResponseWriter, r *http.Request) {
	cr.mu.Lock()
	var runs []map[string]any
	for _, run := range cr.running {
		run.mu.Lock()
		runs = append(runs, map[string]any{
			"agent_id":        run.AgentID,
			"status":          run.Status,
			"concurrency":     run.Concurrency,
			"active_sessions": run.Sessions,
			"started_at":      run.StartedAt,
			"total_tasks":     run.TotalTasks,
			"completed_tasks": run.CompletedTasks,
			"failed_tasks":    run.FailedTasks,
		})
		run.mu.Unlock()
	}
	cr.mu.Unlock()

	if runs == nil {
		runs = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, runs)
}

func (cr *CampaignRunner) runSession(ctx context.Context, run *campaignRun, workerID int) {
	log := slog.With("agent_id", run.AgentID, "worker", workerID)

	defer func() {
		run.mu.Lock()
		run.Sessions--
		if run.Sessions <= 0 && run.prospectQueue != nil {
			run.Status = "completed"
		}
		run.mu.Unlock()
	}()

	if run.prospectQueue != nil {
		cr.runProspectLoop(ctx, run, workerID, log)
	} else {
		cr.runInfiniteLoop(ctx, run, workerID, log)
	}
}

func (cr *CampaignRunner) runProspectLoop(ctx context.Context, run *campaignRun, workerID int, log *slog.Logger) {
	for {
		select {
		case <-ctx.Done():
			log.Info("campaign worker stopped")
			return
		case prospect, ok := <-run.prospectQueue:
			if !ok {
				log.Info("prospect queue drained, worker exiting")
				return
			}

			run.mu.Lock()
			if run.Status != "running" {
				run.mu.Unlock()
				return
			}
			run.mu.Unlock()

			message := fillTemplate(run.MessageTemplate, prospect)
			phone := prospect["phone"]
			name := prospect["first_name"] + " " + prospect["last_name"]

			now := time.Now()
			task := campaignTask{
				WorkerID:      workerID,
				Status:        "in_progress",
				StartedAt:     now,
				ProspectName:  name,
				ProspectPhone: phone,
			}

			run.mu.Lock()
			run.TotalTasks++
			taskIdx := run.appendTask(task)
			run.mu.Unlock()

			log.Info("processing prospect", "name", name, "phone", phone)

			result := cr.connectAndRunWithProspect(ctx, run.AgentID, workerID, prospect, message, run.TransferTarget)

			endTime := time.Now()
			run.mu.Lock()
			if taskIdx < len(run.TaskLog) {
				entry := &run.TaskLog[taskIdx]
				entry.SessionID = result.SessionID
				entry.DurationMs = result.DurationMs
				entry.TurnCount = result.TurnCount
				entry.EndReason = result.EndReason
				entry.EndedAt = &endTime
				if result.Error != "" {
					entry.Status = "failed"
					entry.Error = result.Error
					run.FailedTasks++
				} else {
					entry.Status = "completed"
					run.CompletedTasks++
				}
			}
			run.mu.Unlock()

			log.Info("prospect processed",
				"name", name,
				"session_id", result.SessionID,
				"duration_ms", result.DurationMs,
				"turns", result.TurnCount,
			)

			select {
			case <-time.After(3 * time.Second):
			case <-ctx.Done():
				return
			}
		}
	}
}

func (cr *CampaignRunner) runInfiniteLoop(ctx context.Context, run *campaignRun, workerID int, log *slog.Logger) {
	for {
		select {
		case <-ctx.Done():
			log.Info("campaign session stopped")
			return
		default:
		}

		run.mu.Lock()
		status := run.Status
		run.mu.Unlock()
		if status != "running" {
			return
		}

		now := time.Now()
		task := campaignTask{
			WorkerID:  workerID,
			Status:    "in_progress",
			StartedAt: now,
		}

		run.mu.Lock()
		run.TotalTasks++
		taskIdx := run.appendTask(task)
		run.mu.Unlock()

		result := cr.connectAndRun(ctx, run.AgentID, workerID)

		endTime := time.Now()
		run.mu.Lock()
		if taskIdx < len(run.TaskLog) {
			entry := &run.TaskLog[taskIdx]
			entry.SessionID = result.SessionID
			entry.DurationMs = result.DurationMs
			entry.TurnCount = result.TurnCount
			entry.EndReason = result.EndReason
			entry.EndedAt = &endTime
			if result.Error != "" {
				entry.Status = "failed"
				entry.Error = result.Error
				run.FailedTasks++
			} else {
				entry.Status = "completed"
				run.CompletedTasks++
			}
		}
		run.mu.Unlock()

		run.mu.Lock()
		stillRunning := run.Status == "running"
		run.mu.Unlock()
		if !stillRunning {
			return
		}

		log.Info("campaign session ended, restarting in 5s",
			"session_id", result.SessionID,
			"duration_ms", result.DurationMs,
			"turns", result.TurnCount,
			"end_reason", result.EndReason,
		)
		select {
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return
		}
	}
}

type sessionResult struct {
	SessionID  string
	DurationMs int64
	TurnCount  int
	EndReason  string
	Error      string
}

func fillTemplate(template string, data map[string]string) string {
	result := template
	for k, v := range data {
		result = strings.ReplaceAll(result, "{{"+k+"}}", v)
	}
	return result
}

func (cr *CampaignRunner) connectAndRunWithProspect(ctx context.Context, agentID string, workerID int, prospect map[string]string, filledMessage string, transferTarget string) sessionResult {
	log := slog.With("agent_id", agentID, "worker", workerID)
	result := sessionResult{}

	agentEngineURL := envOr("AGENT_ENGINE_URL", "http://agent-engine:8097")
	agentEngineURL = strings.Replace(agentEngineURL, "http://", "ws://", 1)
	agentEngineURL = strings.Replace(agentEngineURL, "https://", "wss://", 1)

	token := os.Getenv("AGENT_ENGINE_SERVICE_TOKEN")
	if token == "" {
		result.Error = "AGENT_ENGINE_SERVICE_TOKEN not set"
		return result
	}

	wsURL := fmt.Sprintf("%s/v1/agents/%s/connect?token=%s&mode=campaign&worker=%d",
		agentEngineURL, agentID, token, workerID)

	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, resp, err := dialer.DialContext(ctx, wsURL, http.Header{})
	if err != nil {
		if resp != nil {
			result.Error = fmt.Sprintf("connect failed (status %d): %v", resp.StatusCode, err)
		} else {
			result.Error = fmt.Sprintf("connect: %v", err)
		}
		return result
	}
	defer conn.Close()

	endSessionSent := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if !endSessionSent {
					if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseAbnormalClosure) {
						log.Error("agent-engine read error", "err", err)
						result.Error = err.Error()
					}
				}
				return
			}

			var event struct {
				Type       string `json:"type"`
				SessionID  string `json:"session_id"`
				TurnCount  int    `json:"turn_count"`
				DurationMs int64  `json:"duration_ms"`
				EndReason  string `json:"end_reason"`
				Code       string `json:"code"`
				Message    string `json:"message"`
			}
			json.Unmarshal(message, &event)

			switch event.Type {
			case "session_started":
				result.SessionID = event.SessionID
				log.Info("prospect session started", "session_id", event.SessionID)

				vars := make(map[string]interface{})
				for k, v := range prospect {
					vars["prospect_"+k] = v
				}
				vars["campaign_message"] = filledMessage
				if transferTarget != "" {
					vars["transfer_target"] = transferTarget
				}

				updateMsg, _ := json.Marshal(map[string]interface{}{
					"type":      "update_variables",
					"variables": vars,
				})
				conn.WriteMessage(websocket.TextMessage, updateMsg)

				conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"text_input","text":"BEGIN"}`))

			case "tts_end":
				result.TurnCount++
				endSessionSent = true
				conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"end_session"}`))

			case "session_end":
				result.TurnCount = event.TurnCount
				result.DurationMs = event.DurationMs
				result.EndReason = event.EndReason
				log.Info("prospect session ended",
					"session_id", result.SessionID,
					"turns", event.TurnCount,
					"duration_ms", event.DurationMs,
					"end_reason", event.EndReason,
				)
				return

			case "error":
				result.Error = event.Message
				if event.Code != "" {
					result.Error = event.Code + ": " + event.Message
				}
				log.Error("agent-engine error", "code", event.Code, "msg", event.Message)
				return
			}
		}
	}()

	timeout := time.NewTimer(120 * time.Second)
	defer timeout.Stop()

	select {
	case <-ctx.Done():
		conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"end_session"}`))
		return result
	case <-timeout.C:
		log.Info("prospect session timed out")
		conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"end_session"}`))
		result.EndReason = "timeout"
		return result
	case <-done:
		return result
	}
}

func (cr *CampaignRunner) connectAndRun(ctx context.Context, agentID string, workerID int) sessionResult {
	log := slog.With("agent_id", agentID, "worker", workerID)
	result := sessionResult{}

	agentEngineURL := envOr("AGENT_ENGINE_URL", "http://agent-engine:8097")
	agentEngineURL = strings.Replace(agentEngineURL, "http://", "ws://", 1)
	agentEngineURL = strings.Replace(agentEngineURL, "https://", "wss://", 1)

	token := os.Getenv("AGENT_ENGINE_SERVICE_TOKEN")
	if token == "" {
		result.Error = "AGENT_ENGINE_SERVICE_TOKEN not set"
		return result
	}

	wsURL := fmt.Sprintf("%s/v1/agents/%s/connect?token=%s&mode=campaign&worker=%d",
		agentEngineURL, agentID, token, workerID)

	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, resp, err := dialer.DialContext(ctx, wsURL, http.Header{})
	if err != nil {
		if resp != nil {
			result.Error = fmt.Sprintf("connect failed (status %d): %v", resp.StatusCode, err)
		} else {
			result.Error = fmt.Sprintf("connect: %v", err)
		}
		return result
	}
	defer conn.Close()

	log.Info("connected to agent-engine for campaign")

	endSessionSent := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if !endSessionSent {
					if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseAbnormalClosure) {
						log.Error("agent-engine read error", "err", err)
						result.Error = err.Error()
					}
				}
				return
			}

			var event struct {
				Type       string `json:"type"`
				SessionID  string `json:"session_id"`
				TurnCount  int    `json:"turn_count"`
				DurationMs int64  `json:"duration_ms"`
				EndReason  string `json:"end_reason"`
				Code       string `json:"code"`
				Message    string `json:"message"`
			}
			json.Unmarshal(message, &event)

			switch event.Type {
			case "session_started":
				result.SessionID = event.SessionID
				log.Info("session started", "session_id", event.SessionID)
				conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"text_input","text":"BEGIN"}`))
			case "tts_end":
				result.TurnCount++
				endSessionSent = true
				conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"end_session"}`))
			case "session_end":
				result.TurnCount = event.TurnCount
				result.DurationMs = event.DurationMs
				result.EndReason = event.EndReason
				log.Info("session ended",
					"session_id", result.SessionID,
					"turns", event.TurnCount,
					"duration_ms", event.DurationMs,
					"end_reason", event.EndReason,
				)
				return
			case "error":
				result.Error = event.Message
				if event.Code != "" {
					result.Error = event.Code + ": " + event.Message
				}
				log.Error("agent-engine error", "code", event.Code, "msg", event.Message)
				return
			}
		}
	}()

	select {
	case <-ctx.Done():
		conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"end_session"}`))
		return result
	case <-done:
		return result
	}
}
