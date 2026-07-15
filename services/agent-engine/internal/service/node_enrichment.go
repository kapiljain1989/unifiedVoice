package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// executePreQueryNode runs a saved database query before the LLM turn.
// Maps query results to session variables for context injection into the LLM prompt.
// Used for enriching user input with real-time data (e.g., customer account info from a lookup).
func (e *graphExecutionEngine) executePreQueryNode(ctx context.Context, session *ExecutionSession, pq PreQueryNode, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pq.NodeID,
		NodeType:  string(domain.NodeDatabase),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()
	result, err := session.DatabaseService.ExecuteSavedQuery(ctx, session.TenantID, session.UserID, pq.SavedQueryID, pq.Params)
	elapsed := int(time.Since(start).Milliseconds())
	if err != nil {
		e.logger.Warn("pre-query failed", zap.String("query", pq.QueryName), zap.Error(err))
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     pq.NodeID,
			NodeType:   string(domain.NodeDatabase),
			Event:      "error",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return
	}
	if len(pq.OutputMapping) > 0 && len(result.Rows) > 0 {
		if session.Variables == nil {
			session.Variables = make(domain.SessionVariables)
		}
		row := result.Rows[0]
		for srcCol, varName := range pq.OutputMapping {
			if val, ok := row[srcCol]; ok {
				session.Variables[varName] = fmt.Sprintf("%v", val)
			}
		}
	}
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     pq.NodeID,
		NodeType:   string(domain.NodeDatabase),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
	e.logger.Info("pre-query executed",
		zap.String("query", pq.QueryName),
		zap.Int("rows", result.RowCount),
		zap.Int("ms", result.ExecutionMs),
	)
}

// executePreRAGNode retrieves context from RAGFlow before the LLM turn.
// Supports three modes:
//   - fetch_all: retrieves all chunks from a dataset
//   - chat: stateful multi-turn conversation with RAGFlow chat assistant
//   - retrieve: semantic similarity search on a dataset
// Maps chunk fields to session variables for downstream use in the LLM system prompt.
func (e *graphExecutionEngine) executePreRAGNode(ctx context.Context, session *ExecutionSession, pr PreRAGNode, userText string, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pr.NodeID,
		NodeType:  string(domain.NodeRAGFlow),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()

	e.logger.Info("RAGFlow pre-enrichment starting",
		zap.String("node_id", pr.NodeID),
		zap.String("credential_id", pr.CredentialID),
		zap.String("dataset_id", pr.DatasetID),
		zap.String("chat_id", pr.ChatID),
		zap.String("user_text", userText),
		zap.Int("output_mapping_count", len(pr.OutputMapping)),
	)
	ragClient, err := e.resolveRAGFlowClient(ctx, session.TenantID, pr.CredentialID)
	if err != nil {
		elapsed := int(time.Since(start).Milliseconds())
		e.logger.Warn("failed to resolve RAGFlow client", zap.Error(err))
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     pr.NodeID,
			NodeType:   string(domain.NodeRAGFlow),
			Event:      "error",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return
	}

	var contextText string
	var retrievedChunks []integration.RetrievedChunk
	if pr.FetchMode == "fetch_all" && pr.DatasetID != "" {
		chunks, err := ragClient.FetchAllChunks(ctx, pr.DatasetID)
		if err != nil {
			elapsed := int(time.Since(start).Milliseconds())
			e.logger.Warn("RAGFlow fetch all failed", zap.Error(err))
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pr.NodeID,
				NodeType:   string(domain.NodeRAGFlow),
				Event:      "error",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			ragClient.Close()
			return
		}
		retrievedChunks = chunks
		var sb strings.Builder
		for _, chunk := range retrievedChunks {
			sb.WriteString(chunk.Content)
			sb.WriteString("\n---\n")
		}
		contextText = sb.String()
	} else if pr.ChatID != "" {
		convResp, err := ragClient.Converse(ctx, integration.ConversationRequest{
			ChatID:   pr.ChatID,
			Question: userText,
		})
		if err != nil {
			elapsed := int(time.Since(start).Milliseconds())
			e.logger.Warn("RAGFlow converse failed", zap.Error(err))
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pr.NodeID,
				NodeType:   string(domain.NodeRAGFlow),
				Event:      "error",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			ragClient.Close()
			return
		}
		contextText = convResp.Answer
	} else if pr.DatasetID != "" {
		topK := pr.TopK
		if topK == 0 {
			topK = 5
		}
		result, err := ragClient.Retrieve(ctx, integration.RetrievalRequest{
			DatasetIDs:          []string{pr.DatasetID},
			Question:            userText,
			TopK:                topK,
			SimilarityThreshold: pr.SimilarityThreshold,
			RerankID:            pr.RerankID,
		})
		if err != nil {
			elapsed := int(time.Since(start).Milliseconds())
			e.logger.Warn("RAGFlow retrieve failed", zap.Error(err))
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pr.NodeID,
				NodeType:   string(domain.NodeRAGFlow),
				Event:      "error",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			ragClient.Close()
			return
		}
		retrievedChunks = result.Chunks
		e.logger.Info("RAGFlow retrieve result",
			zap.Int("chunks_returned", len(retrievedChunks)),
			zap.Float64("threshold", pr.SimilarityThreshold),
			zap.Int("top_k", topK),
		)
		var sb strings.Builder
		for _, chunk := range retrievedChunks {
			sb.WriteString(chunk.Content)
			sb.WriteString("\n---\n")
		}
		contextText = sb.String()
	}
	ragClient.Close()

	elapsed := int(time.Since(start).Milliseconds())
	if len(pr.OutputMapping) > 0 && len(retrievedChunks) > 0 {
		if session.Variables == nil {
			session.Variables = make(domain.SessionVariables)
		}
		row := ParseChunkFields(retrievedChunks[0].Content)
		for srcCol, varName := range pr.OutputMapping {
			col := strings.TrimPrefix(srcCol, "- ")
			if val, ok := row[col]; ok {
				session.Variables[varName] = val
			} else if val, ok := row[srcCol]; ok {
				session.Variables[varName] = val
			}
		}
		e.logger.Info("RAGFlow output mapping applied",
			zap.Int("mappings", len(pr.OutputMapping)),
			zap.Any("session_vars", session.Variables),
		)
	}
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     pr.NodeID,
		NodeType:   string(domain.NodeRAGFlow),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
	e.logger.Info("RAGFlow pre-enrichment done", zap.Int("ms", elapsed), zap.Int("context_len", len(contextText)))
}

// executePreTemplateNode renders a text template with session variables before the LLM turn.
// Used to compose dynamic prompts, instructions, or context from previous enrichment results.
// Stores rendered output in a session variable for use in downstream output nodes or LLM system prompt.
func (e *graphExecutionEngine) executePreTemplateNode(session *ExecutionSession, pt PreTemplateNode, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pt.NodeID,
		NodeType:  string(domain.NodeTextTemplate),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()
	rendered := pt.Template
	for k, v := range session.Variables {
		if s, ok := v.(string); ok {
			rendered = strings.ReplaceAll(rendered, "{{"+k+"}}", s)
		}
	}
	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	if pt.OutputVariable != "" {
		session.Variables[pt.OutputVariable] = rendered
	} else {
		session.Variables["template_"+pt.NodeID] = rendered
	}
	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     pt.NodeID,
		NodeType:   string(domain.NodeTextTemplate),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
	e.logger.Info("text template rendered",
		zap.String("output_var", pt.OutputVariable),
		zap.Int("rendered_len", len(rendered)),
	)
}

func (e *graphExecutionEngine) executePreTranslateNode(ctx context.Context, session *ExecutionSession, pt PreTranslateNode, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pt.NodeID,
		NodeType:  string(domain.NodeTranslate),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()

	inputVar := pt.InputVariable
	if inputVar == "" {
		inputVar = "user_input"
	}
	var inputText string
	if v, ok := session.Variables[inputVar]; ok {
		if s, ok := v.(string); ok {
			inputText = s
		}
	}
	if inputText == "" {
		elapsed := int(time.Since(start).Milliseconds())
		e.logger.Warn("translate node: no input text", zap.String("var", inputVar))
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     pt.NodeID,
			NodeType:   string(domain.NodeTranslate),
			Event:      "exit",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return
	}

	var llmProv provider.LLMStreamingProvider
	if pt.CredentialID != "" {
		_, cred, err := e.credSvc.GetDecrypted(ctx, session.TenantID, pt.CredentialID)
		if err == nil && cred != nil {
			provName := pt.Provider
			if provName == "" {
				provName = session.Graph.LLMConfig.Provider
			}
			if prov, err := e.providerFactory.CreateLLMProvider(provName, cred); err == nil {
				llmProv = prov
			}
		}
	}
	if llmProv == nil {
		llmProv = session.LLMProvider
	}
	if llmProv == nil {
		llmProv = e.defaultLLMProvider
	}
	if llmProv == nil {
		elapsed := int(time.Since(start).Milliseconds())
		e.logger.Warn("translate node: no LLM provider available")
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     pt.NodeID,
			NodeType:   string(domain.NodeTranslate),
			Event:      "error",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return
	}

	srcLang := pt.SourceLanguage
	if srcLang == "" || srcLang == "auto" {
		srcLang = "the source language"
	}
	systemPrompt := fmt.Sprintf(
		"You are a translation engine. Translate the following text from %s to %s. "+
			"Output ONLY the translated text, with no explanations, notes, or formatting.",
		srcLang, pt.TargetLanguage,
	)
	messages := []provider.LLMMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: inputText},
	}

	model := pt.Model
	if model == "" {
		model = session.Graph.LLMConfig.Model
	}
	llmConfig := provider.LLMConfig{
		Model:       model,
		Temperature: 0.1,
		MaxTokens:   2048,
	}

	chunks, err := llmProv.StreamCompletion(ctx, messages, nil, llmConfig)
	if err != nil {
		elapsed := int(time.Since(start).Milliseconds())
		e.logger.Warn("translate node: LLM call failed", zap.Error(err))
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     pt.NodeID,
			NodeType:   string(domain.NodeTranslate),
			Event:      "error",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return
	}

	var translated strings.Builder
	for chunk := range chunks {
		if chunk.Type == provider.LLMChunkTextDelta {
			translated.WriteString(chunk.Text)
		}
	}

	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	outputVar := pt.OutputVariable
	if outputVar == "" {
		outputVar = "translated_text"
	}
	session.Variables[outputVar] = strings.TrimSpace(translated.String())

	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     pt.NodeID,
		NodeType:   string(domain.NodeTranslate),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
	e.logger.Info("translate node completed",
		zap.String("output_var", outputVar),
		zap.Int("input_len", len(inputText)),
		zap.Int("output_len", translated.Len()),
		zap.Int("ms", elapsed),
	)
}

// resolveRAGFlowClient creates a RAGFlow API client from a stored credential.
func (e *graphExecutionEngine) resolveRAGFlowClient(ctx context.Context, tenantID, credentialID string) (*integration.RAGFlowClient, error) {
	if credentialID == "" {
		return nil, fmt.Errorf("no credential ID for RAGFlow node")
	}
	_, cred, err := e.credSvc.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("resolving RAGFlow credential: %w", err)
	}
	if cred == nil {
		return nil, fmt.Errorf("RAGFlow credential not found")
	}
	return integration.NewRAGFlowClient(cred.BaseURL, cred.APIKey), nil
}
