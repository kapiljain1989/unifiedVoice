package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// streamLLM executes the LLM node with streaming completion and tool calling.
// Reads LLM tokens and tool calls from a stream, handles tool execution recursively,
// and manages tool call limits to prevent infinite loops.
// Supports agentic loops: if the LLM calls tools, their results are appended to the message history
// and streamLLM is called recursively for another turn.
//
// Tool calling flow:
//   1. LLM emits tool calls with JSON arguments
//   2. parallelToolDispatch executes all tools concurrently with timeout
//   3. Tool results are appended to message history
//   4. Recursively call streamLLM with updated context
//   5. Stop when LLM emits text with no tool calls (final response)
//
// Example:
//   messages := []provider.LLMMessage{
//       {Role: "system", Content: "You are a helpful assistant with access to a search tool."},
//       {Role: "user", Content: "What is the capital of France?"},
//   }
//   tools := []provider.LLMToolDefinition{...}
//   textOut := make(chan string, 100)
//   err := engine.streamLLM(ctx, session, messages, tools, config, textOut, traceOut, 0, 0)
func (e *graphExecutionEngine) streamLLM(
	ctx context.Context,
	session *ExecutionSession,
	messages []provider.LLMMessage,
	tools []provider.LLMToolDefinition,
	llmConfig provider.LLMConfig,
	llmTextOut chan<- string,
	traceOut chan<- domain.OutTraceEvent,
	turnToolCallCount int,
	depth int,
) error {
	if depth == 0 {
		defer close(llmTextOut)
	}

	stream, err := session.LLMProvider.StreamCompletion(ctx, messages, tools, llmConfig)
	if err != nil {
		return fmt.Errorf("starting LLM stream: %w", err)
	}

	fullResponse := ""
	toolCallAccumulator := make(map[string]*pendingToolCall)
	firstToken := true

	for chunk := range stream {
		switch chunk.Type {
		case provider.LLMChunkTextDelta:
			if firstToken {
				session.CurrentTurn.LLMFirstToken = time.Now()
				firstToken = false
			}
			fullResponse += chunk.Text

			if session.TextOut != nil {
				select {
				case session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: chunk.Text}:
				case <-ctx.Done():
					return fmt.Errorf("context cancelled during LLM streaming")
				}
			}

			select {
			case llmTextOut <- chunk.Text:
			case <-ctx.Done():
				return fmt.Errorf("context cancelled during LLM streaming")
			}

		case provider.LLMChunkToolCallDelta:
			tc, ok := toolCallAccumulator[chunk.ToolCallID]
			if !ok {
				tc = &pendingToolCall{ID: chunk.ToolCallID, Name: chunk.ToolCallName}
				toolCallAccumulator[chunk.ToolCallID] = tc
			}
			if chunk.ToolCallName != "" && tc.Name == "" {
				tc.Name = chunk.ToolCallName
			}
			tc.ArgumentsBuffer += chunk.ToolCallArgFragment

		case provider.LLMChunkDone:
			// handled below

		case provider.LLMChunkError:
			return fmt.Errorf("LLM stream error: %w", chunk.Error)
		}
	}

	if len(toolCallAccumulator) > 0 {
		turnToolCallCount += len(toolCallAccumulator)
		if turnToolCallCount > session.MaxToolCalls {
			limitMsg := "I've reached the maximum number of tool calls for this turn."
			session.ConvHistory = append(session.ConvHistory,
				domain.ConversationMessage{Role: "assistant", Content: limitMsg},
			)
			select {
			case llmTextOut <- limitMsg:
			case <-ctx.Done():
			}
			return nil
		}

		session.TotalToolCalls += len(toolCallAccumulator)
		if session.TotalToolCalls > 50 {
			limitMsg := "I've reached the maximum number of tool calls for this session."
			session.ConvHistory = append(session.ConvHistory,
				domain.ConversationMessage{Role: "assistant", Content: limitMsg},
			)
			select {
			case llmTextOut <- limitMsg:
			case <-ctx.Done():
			}
			return nil
		}

		results := e.parallelToolDispatch(ctx, session, toolCallAccumulator, traceOut)

		var llmToolCalls []provider.LLMToolCall
		for _, tc := range toolCallAccumulator {
			llmToolCalls = append(llmToolCalls, provider.LLMToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: provider.LLMFunctionCall{
					Name:      tc.Name,
					Arguments: tc.ArgumentsBuffer,
				},
			})
		}

		messages = append(messages, provider.LLMMessage{
			Role:      "assistant",
			Content:   fullResponse,
			ToolCalls: llmToolCalls,
		})

		for _, r := range results {
			content := r.Content
			if r.Error != nil {
				content = "Error: " + r.Error.Error()
			}
			messages = append(messages, provider.LLMMessage{
				Role:       "tool",
				Content:    content,
				ToolCallID: r.CallID,
			})
		}

		return e.streamLLM(ctx, session, messages, tools, llmConfig, llmTextOut, traceOut, turnToolCallCount, depth+1)
	}

	session.ConvHistory = append(session.ConvHistory,
		domain.ConversationMessage{Role: "assistant", Content: fullResponse},
	)

	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	session.Variables["llm_response"] = fullResponse

	session.CurrentTurn.AgentText = fullResponse
	session.CurrentTurn.CompletedAt = time.Now()

	elapsed := time.Since(session.CurrentTurn.STTStartedAt).Milliseconds()
	elapsedInt := int(elapsed)
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.LLMNode.ID,
		NodeType:   string(domain.NodeLLMBrain),
		Event:      "exit",
		DurationMs: &elapsedInt,
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}

	e.logger.Info("LLM streaming completed", zap.Int("response_len", len(fullResponse)))
	return nil
}

// buildContext constructs the message history for the LLM from system prompt, conversation history, and current user input.
// Applies variable substitution ({{variable}}) to the system prompt using session variables.
// Returns messages in OpenAI format ready for streaming completion.
func (e *graphExecutionEngine) buildContext(session *ExecutionSession, userText string) []provider.LLMMessage {
	var messages []provider.LLMMessage

	if session.Graph.LLMConfig.SystemPrompt != "" {
		prompt := session.Graph.LLMConfig.SystemPrompt
		for k, v := range session.Variables {
			if s, ok := v.(string); ok {
				prompt = strings.ReplaceAll(prompt, "{{"+k+"}}", s)
			}
		}
		messages = append(messages, provider.LLMMessage{
			Role:    "system",
			Content: prompt,
		})
	}

	for _, msg := range session.ConvHistory {
		messages = append(messages, provider.LLMMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	messages = append(messages, provider.LLMMessage{
		Role:    "user",
		Content: userText,
	})

	return messages
}
