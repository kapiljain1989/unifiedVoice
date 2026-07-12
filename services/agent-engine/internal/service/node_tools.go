package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// pendingToolCall represents an LLM tool call being accumulated from streaming chunks.
type pendingToolCall struct {
	ID              string // Tool call ID from LLM
	Name            string // Tool name (e.g., "query_database", "transfer_call")
	ArgumentsBuffer string // JSON arguments accumulated from stream chunks
}

// toolResult is the result of executing a tool call.
type toolResult struct {
	CallID  string // Tool call ID
	Content string // Tool result content
	Error   error  // Error if tool execution failed
}

// parallelToolDispatch executes multiple tool calls concurrently.
// Each tool runs in its own goroutine with a timeout (30s default, 60s for database queries).
// Returns results in the order received, with error handling for timeouts and execution failures.
// Emits trace events and tool_call_start/end events to the client for real-time visibility.
func (e *graphExecutionEngine) parallelToolDispatch(
	ctx context.Context,
	session *ExecutionSession,
	toolCalls map[string]*pendingToolCall,
	traceOut chan<- domain.OutTraceEvent,
) []toolResult {
	var wg sync.WaitGroup
	results := make([]toolResult, 0, len(toolCalls))
	resultsCh := make(chan toolResult, len(toolCalls))

	for _, tc := range toolCalls {
		wg.Add(1)
		go func(call *pendingToolCall) {
			defer wg.Done()

			sourceNodeID := e.findToolSourceNode(session, call.Name)

			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    sourceNodeID,
				NodeType:  "tool",
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}

			if session.TextOut != nil {
				session.TextOut <- domain.OutLLMToken{Type: "tool_call_start", Token: call.Name}
			}

			start := time.Now()
			timeout := 30 * time.Second
			if call.Name == "query_database" || call.Name == "execute_saved_query" {
				timeout = 60 * time.Second
			}
			toolCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			result, err := e.dispatchToolCall(toolCtx, session, call)

			elapsed := int(time.Since(start).Milliseconds())
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     sourceNodeID,
				NodeType:   "tool",
				Event:      "exit",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}

			if session.TextOut != nil {
				resultPreview := result
				if len(resultPreview) > 500 {
					resultPreview = resultPreview[:500] + "..."
				}
				session.TextOut <- domain.OutLLMToken{Type: "tool_call_end", Token: resultPreview}
			}

			resultsCh <- toolResult{CallID: call.ID, Content: result, Error: err}
		}(tc)
	}

	wg.Wait()
	close(resultsCh)

	for r := range resultsCh {
		results = append(results, r)
	}

	return results
}

// dispatchToolCall routes a tool call to the appropriate handler based on the tool name and source node type.
// Supports: RAGFlow chat/retrieval, MCP tools, database queries (text-to-SQL or saved queries),
// DTMF collection, call transfer, call control, outbound dialing, and conferencing.
func (e *graphExecutionEngine) dispatchToolCall(ctx context.Context, session *ExecutionSession, call *pendingToolCall) (string, error) {
	for _, toolDef := range session.Graph.ToolDefs {
		if toolDef.Function.Name != call.Name {
			continue
		}

		sourceNode := e.findNode(session, toolDef.SourceNodeID)
		if sourceNode == nil {
			continue
		}

		switch sourceNode.Type {
		case domain.NodeRAGFlow:
			return e.dispatchRAGFlowTool(ctx, session, sourceNode, call)
		case domain.NodeMCPTool:
			return e.dispatchMCPTool(ctx, session, sourceNode, call)
		case domain.NodeDatabase:
			return e.dispatchDatabaseTool(ctx, session, sourceNode, call)
		case domain.NodeDTMF:
			return e.dispatchDTMF(ctx, session, sourceNode, call)
		case domain.NodeCallTransfer:
			return e.dispatchCallTransfer(ctx, session, sourceNode, call)
		case domain.NodeCallControl:
			return e.dispatchCallControl(ctx, session, sourceNode, call)
		case domain.NodeOutboundDial:
			return e.dispatchOutboundDialTool(ctx, session, sourceNode, call)
		case domain.NodeConference:
			return e.dispatchConference(ctx, session, sourceNode, call)
		case domain.NodeDTMFSurvey:
			return e.dispatchDTMFSurvey(ctx, session, sourceNode, call)
		}
	}

	return "", fmt.Errorf("unknown tool: %s", call.Name)
}

// dispatchRAGFlowTool executes a RAG retrieval tool call.
// Supports chat mode (stateful conversation with RAGFlow) and retrieval mode (semantic search).
// Chat mode: maintains a RAGFlow session for multi-turn context. Retrieval mode: performs ad-hoc similarity search.
func (e *graphExecutionEngine) dispatchRAGFlowTool(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	if session.RAGFlowClient == nil {
		return "", fmt.Errorf("RAGFlow client not initialized")
	}
	var args struct {
		Query string `json:"query"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	ragCfg, _ := parseNodeConfig[domain.RAGFlowConfig](*sourceNode)

	if ragCfg.ChatID != "" {
		if session.RAGFlowSessionID == "" {
			sessID, err := session.RAGFlowClient.CreateSession(ctx, ragCfg.ChatID, "session-"+session.SessionID)
			if err != nil {
				return "", fmt.Errorf("creating RAGFlow session: %w", err)
			}
			session.RAGFlowSessionID = sessID
			session.RAGFlowChatID = ragCfg.ChatID
		}

		convResp, err := session.RAGFlowClient.Converse(ctx, integration.ConversationRequest{
			ChatID:    ragCfg.ChatID,
			SessionID: session.RAGFlowSessionID,
			Question:  args.Query,
		})
		if err != nil {
			return "", err
		}
		return convResp.Answer, nil
	}

	result, err := session.RAGFlowClient.Retrieve(ctx, integration.RetrievalRequest{
		DatasetIDs:          []string{ragCfg.DatasetID},
		Question:            args.Query,
		TopK:                ragCfg.TopK,
		SimilarityThreshold: ragCfg.SimilarityThreshold,
		RerankID:            ragCfg.RerankID,
	})
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, chunk := range result.Chunks {
		sb.WriteString(chunk.Content)
		sb.WriteString("\n---\n")
	}
	return sb.String(), nil
}

// dispatchMCPTool executes a tool via the Model Context Protocol (MCP).
// MCP tools are external integrations (e.g., filesystem, web APIs) exposed as remote tools.
func (e *graphExecutionEngine) dispatchMCPTool(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	client, ok := session.MCPClients[sourceNode.ID]
	if !ok {
		return "", fmt.Errorf("MCP client not found for node %s", sourceNode.ID)
	}
	var args interface{}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	result, err := client.CallTool(ctx, call.Name, args)
	if err != nil {
		return "", err
	}
	if result.IsError {
		return "", fmt.Errorf("tool error: %s", result.Content[0].Text)
	}
	var sb strings.Builder
	for _, c := range result.Content {
		if c.Type == "text" {
			sb.WriteString(c.Text)
		}
	}
	return sb.String(), nil
}

// dispatchDatabaseTool executes a database query via natural language (text-to-SQL) or saved query.
// Text-to-SQL mode: LLM generates SQL from the question. Saved query mode: executes pre-configured query with parameters.
func (e *graphExecutionEngine) dispatchDatabaseTool(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	if session.DatabaseService == nil {
		return "", fmt.Errorf("database service not initialized")
	}
	dbCfg, _ := parseNodeConfig[domain.DatabaseConfig](*sourceNode)

	if dbCfg.Mode == "text_to_sql" {
		var args struct {
			Question string `json:"question"`
		}
		json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
		e.logger.Info("database tool call",
			zap.String("mode", "text_to_sql"),
			zap.String("credential_id", dbCfg.CredentialID),
			zap.String("tenant_id", session.TenantID),
			zap.String("question", args.Question),
		)

		result, err := session.DatabaseService.TextToSQL(ctx, session.TenantID, session.UserID, dbCfg.CredentialID, args.Question)
		if err != nil {
			e.logger.Error("database tool call failed", zap.Error(err))
			return "", err
		}
		data, _ := json.Marshal(result.Rows)
		return fmt.Sprintf("Query: %s\nResults (%d rows):\n%s", result.GeneratedSQL, result.RowCount, string(data)), nil
	}

	params := make(map[string]string)
	var args struct {
		Params map[string]string `json:"params"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
	for k, v := range args.Params {
		params[k] = v
	}
	for k, v := range dbCfg.Params {
		params[k] = v
	}

	result, err := session.DatabaseService.ExecuteSavedQuery(ctx, session.TenantID, session.UserID, dbCfg.SavedQueryID, params)
	if err != nil {
		return "", err
	}
	data, _ := json.Marshal(result.Rows)
	return fmt.Sprintf("Results (%d rows):\n%s", result.RowCount, string(data)), nil
}

// dispatchDTMF collects DTMF digits from the caller.
// Prompts the caller with TTS, waits for digit input, and stores result in a session variable.
func (e *graphExecutionEngine) dispatchDTMF(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	dtmfCfg, _ := parseNodeConfig[domain.DTMFConfig](*sourceNode)
	var args struct {
		MaxDigits   int    `json:"max_digits"`
		TimeoutS    int    `json:"timeout_s"`
		FinishOnKey string `json:"finish_on_key"`
		Prompt      string `json:"prompt"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	maxDigits := args.MaxDigits
	if maxDigits == 0 {
		maxDigits = dtmfCfg.MaxDigits
	}
	if maxDigits == 0 {
		maxDigits = 1
	}
	timeoutS := args.TimeoutS
	if timeoutS == 0 {
		timeoutS = dtmfCfg.Timeout
	}
	if timeoutS == 0 {
		timeoutS = 10
	}
	finishKey := args.FinishOnKey
	if finishKey == "" {
		finishKey = dtmfCfg.FinishOnKey
	}
	if finishKey == "" {
		finishKey = "#"
	}

	var digits string
	var err error
	timeout := time.Duration(timeoutS) * time.Second

	if session.TelephonyProvider != nil {
		digits, err = session.TelephonyProvider.CollectDTMF(ctx, session.CallID, maxDigits, timeout, finishKey)
		if err != nil {
			return "", fmt.Errorf("collecting DTMF: %w", err)
		}
	} else if session.DTMFCh != nil {
		var collected []byte
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		for len(collected) < maxDigits {
			select {
			case digit := <-session.DTMFCh:
				if digit == finishKey {
					goto done
				}
				collected = append(collected, digit...)
			case <-timer.C:
				goto done
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
	done:
		digits = string(collected)
		if digits == "" {
			return "No DTMF digits received (timed out)", nil
		}
	} else {
		return "", fmt.Errorf("no DTMF input source available")
	}

	varName := dtmfCfg.VariableName
	if varName == "" {
		varName = "dtmf_input"
	}
	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	session.Variables[varName] = digits

	return fmt.Sprintf("Collected DTMF digits: %s", digits), nil
}

// dispatchCallTransfer transfers the current call to another number or agent.
// Supports blind transfer (immediate) and attended transfer (announce before transferring).
func (e *graphExecutionEngine) dispatchCallTransfer(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	xferCfg, _ := parseNodeConfig[domain.CallTransferConfig](*sourceNode)
	var args struct {
		Target       string `json:"target_number"`
		Mode         string `json:"mode"`
		Announcement string `json:"announcement"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	target := args.Target
	if target == "" {
		target = xferCfg.Target
	}
	if target == "" {
		return "", fmt.Errorf("transfer target number is required")
	}
	mode := args.Mode
	if mode == "" {
		mode = xferCfg.Mode
	}
	if mode == "" {
		mode = "blind"
	}

	if session.TelephonyProvider != nil {
		callerID := xferCfg.CallerID
		switch mode {
		case "attended":
			announcement := args.Announcement
			if announcement == "" {
				announcement = xferCfg.Announcement
			}
			err := session.TelephonyProvider.AttendedTransfer(ctx, session.CallID, target, callerID, announcement)
			if err != nil {
				return "", fmt.Errorf("attended transfer: %w", err)
			}
			return fmt.Sprintf("Call transferred (attended) to %s", target), nil
		default:
			err := session.TelephonyProvider.BlindTransfer(ctx, session.CallID, target, callerID)
			if err != nil {
				return "", fmt.Errorf("blind transfer: %w", err)
			}
			return fmt.Sprintf("Call transferred (blind) to %s", target), nil
		}
	}

	// WebSocket-based call: send transfer request to voice gateway
	if session.ControlCh != nil {
		select {
		case session.ControlCh <- map[string]string{
			"type":   "transfer_call",
			"target": target,
			"mode":   mode,
		}:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return fmt.Sprintf("Call transfer initiated to %s", target), nil
	}

	return "", fmt.Errorf("no telephony provider or control channel available")
}

// dispatchCallControl performs call control actions: hold, resume, mute, unmute, or hangup.
func (e *graphExecutionEngine) dispatchCallControl(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	if session.TelephonyProvider == nil {
		return "", fmt.Errorf("telephony provider not initialized")
	}
	ctrlCfg, _ := parseNodeConfig[domain.CallControlConfig](*sourceNode)
	var args struct {
		Action string `json:"action"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	action := args.Action
	if action == "" {
		action = ctrlCfg.Action
	}

	switch action {
	case "hold":
		err := session.TelephonyProvider.HoldCall(ctx, session.CallID, ctrlCfg.HoldMusic)
		if err != nil {
			return "", fmt.Errorf("hold call: %w", err)
		}
		return "Call placed on hold", nil
	case "resume":
		err := session.TelephonyProvider.ResumeCall(ctx, session.CallID)
		if err != nil {
			return "", fmt.Errorf("resume call: %w", err)
		}
		return "Call resumed", nil
	case "mute":
		err := session.TelephonyProvider.MuteCall(ctx, session.CallID)
		if err != nil {
			return "", fmt.Errorf("mute call: %w", err)
		}
		return "Call muted", nil
	case "unmute":
		err := session.TelephonyProvider.UnmuteCall(ctx, session.CallID)
		if err != nil {
			return "", fmt.Errorf("unmute call: %w", err)
		}
		return "Call unmuted", nil
	case "hangup":
		err := session.TelephonyProvider.EndCall(ctx, session.CallID)
		if err != nil {
			return "", fmt.Errorf("hangup call: %w", err)
		}
		return "Call ended", nil
	default:
		return "", fmt.Errorf("unknown call control action: %s", action)
	}
}

// dispatchOutboundDialTool initiates an outbound call from the LLM.
// Requires a telephony provider and originating trunk.
func (e *graphExecutionEngine) dispatchOutboundDialTool(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	if session.TelephonyProvider == nil {
		return "", fmt.Errorf("telephony provider not initialized")
	}
	dialCfg, _ := parseNodeConfig[domain.OutboundDialConfig](*sourceNode)
	var args struct {
		PhoneNumber string `json:"phone_number"`
		CallerID    string `json:"caller_id"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	phoneNumber := args.PhoneNumber
	if phoneNumber == "" {
		phoneNumber = dialCfg.PhoneNumber
	}
	if phoneNumber == "" {
		return "", fmt.Errorf("phone_number is required for outbound dial")
	}
	callerID := args.CallerID
	if callerID == "" {
		callerID = dialCfg.CallerID
	}

	dialTimeout := time.Duration(dialCfg.DialTimeout) * time.Second
	if dialTimeout == 0 {
		dialTimeout = 30 * time.Second
	}

	callID, err := session.TelephonyProvider.MakeCall(ctx, callerID, phoneNumber, provider.OutboundOpts{
		DialTimeout: dialTimeout,
	})
	if err != nil {
		return "", fmt.Errorf("outbound dial: %w", err)
	}
	return fmt.Sprintf("Outbound call initiated, call_id: %s", callID), nil
}

// dispatchConference manages conference rooms: create, add participant, or remove participant.
func (e *graphExecutionEngine) dispatchConference(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	if session.TelephonyProvider == nil {
		return "", fmt.Errorf("telephony provider not initialized")
	}
	confCfg, _ := parseNodeConfig[domain.ConferenceConfig](*sourceNode)
	var args struct {
		Action            string `json:"action"`
		ParticipantNumber string `json:"participant_number"`
	}
	json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

	switch args.Action {
	case "create":
		maxPart := confCfg.MaxParticipants
		if maxPart == 0 {
			maxPart = 10
		}
		confID, err := session.TelephonyProvider.CreateConference(ctx, provider.ConferenceOpts{
			MaxParticipants: maxPart,
			MuteOnJoin:      confCfg.MuteOnJoin,
			Record:          confCfg.RecordConf,
		})
		if err != nil {
			return "", fmt.Errorf("create conference: %w", err)
		}
		if session.Variables == nil {
			session.Variables = make(domain.SessionVariables)
		}
		session.Variables["conference_id"] = confID
		return fmt.Sprintf("Conference created, conference_id: %s", confID), nil
	case "add":
		confID, _ := session.Variables["conference_id"].(string)
		if confID == "" {
			return "", fmt.Errorf("no active conference found")
		}
		err := session.TelephonyProvider.AddToConference(ctx, confID, session.CallID)
		if err != nil {
			return "", fmt.Errorf("add to conference: %w", err)
		}
		return "Added to conference", nil
	case "remove":
		confID, _ := session.Variables["conference_id"].(string)
		if confID == "" {
			return "", fmt.Errorf("no active conference found")
		}
		err := session.TelephonyProvider.RemoveFromConference(ctx, confID, session.CallID)
		if err != nil {
			return "", fmt.Errorf("remove from conference: %w", err)
		}
		return "Removed from conference", nil
	default:
		return "", fmt.Errorf("unknown conference action: %s (expected create, add, or remove)", args.Action)
	}
}

// findToolSourceNode looks up the graph node ID that defined a tool by its name.
func (e *graphExecutionEngine) findToolSourceNode(session *ExecutionSession, toolName string) string {
	for _, td := range session.Graph.ToolDefs {
		if td.Function.Name == toolName {
			return td.SourceNodeID
		}
	}
	return ""
}

func (e *graphExecutionEngine) dispatchDTMFSurvey(ctx context.Context, session *ExecutionSession, sourceNode *domain.GraphNode, call *pendingToolCall) (string, error) {
	surveyCfg, _ := parseNodeConfig[domain.DTMFSurveyConfig](*sourceNode)

	minRating := surveyCfg.MinRating
	if minRating == 0 {
		minRating = 1
	}
	maxRating := surveyCfg.MaxRating
	if maxRating == 0 {
		maxRating = 5
	}
	timeoutS := surveyCfg.TimeoutS
	if timeoutS == 0 {
		timeoutS = 10
	}

	var digit string
	var err error
	timeout := time.Duration(timeoutS) * time.Second

	if session.TelephonyProvider != nil {
		digit, err = session.TelephonyProvider.CollectDTMF(ctx, session.CallID, 1, timeout, "#")
		if err != nil {
			return "", fmt.Errorf("collecting DTMF survey: %w", err)
		}
	} else if session.DTMFCh != nil {
		select {
		case d := <-session.DTMFCh:
			digit = d
		case <-time.After(timeout):
			return "No rating received within timeout", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	} else {
		return "DTMF survey not available (no telephony provider)", nil
	}

	if len(digit) == 0 {
		return "No rating received", nil
	}

	rating := int(digit[0] - '0')
	if rating < minRating || rating > maxRating {
		return fmt.Sprintf("Invalid rating %d (expected %d-%d)", rating, minRating, maxRating), nil
	}

	if e.feedbackRepo != nil {
		fb := &domain.SessionFeedback{
			FeedbackID: ulid.Make().String(),
			SessionID:  session.SessionID,
			AgentID:    session.AgentID,
			TenantID:   session.TenantID,
			Rating:     rating,
			Source:     "dtmf",
		}
		if err := e.feedbackRepo.Upsert(ctx, fb); err != nil {
			e.logger.Error("failed to save survey feedback", zap.Error(err))
		}
	}

	session.Variables["satisfaction_rating"] = fmt.Sprintf("%d", rating)
	return fmt.Sprintf("Customer rated their experience %d out of %d", rating, maxRating), nil
}

// findNode looks up a tool node in the compiled graph by its ID.
func (e *graphExecutionEngine) findNode(session *ExecutionSession, nodeID string) *domain.GraphNode {
	for _, tn := range session.Graph.ToolNodes {
		if tn.ID == nodeID {
			return &tn
		}
	}
	return nil
}
