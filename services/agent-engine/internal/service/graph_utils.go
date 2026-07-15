package service

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// topologicalSort orders graph nodes for execution following their dependencies.
// Uses Kahn's algorithm to produce a valid execution order where all inputs are processed before outputs.
func (e *graphExecutionEngine) topologicalSort(graph *CompiledGraph) []string {
	inDegree := map[string]int{}
	outEdges := map[string][]string{}
	allNodes := map[string]bool{}

	for _, edge := range graph.Edges {
		allNodes[edge.Source] = true
		allNodes[edge.Target] = true
	}
	for id := range allNodes {
		inDegree[id] = 0
	}
	for _, edge := range graph.Edges {
		inDegree[edge.Target]++
		outEdges[edge.Source] = append(outEdges[edge.Source], edge.Target)
	}

	var queue []string
	for id := range allNodes {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	var sorted []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		sorted = append(sorted, node)
		for _, next := range outEdges[node] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return sorted
}

// getNodeType looks up the type of a node in a compiled graph by its ID.
// Returns the domain.NodeType as a string, or empty string if not found.
func (e *graphExecutionEngine) getNodeType(graph *CompiledGraph, nodeID string) string {
	if graph.VoiceTrigger.ID == nodeID {
		return string(graph.VoiceTrigger.Type)
	}
	if graph.LLMNode.ID != "" && graph.LLMNode.ID == nodeID {
		return string(domain.NodeLLMBrain)
	}
	for _, n := range graph.TextNodes {
		if n.ID == nodeID {
			return string(domain.NodeText)
		}
	}
	for _, pt := range graph.PreTemplateNodes {
		if pt.NodeID == nodeID {
			return string(domain.NodeTextTemplate)
		}
	}
	for _, pt := range graph.PreTranslateNodes {
		if pt.NodeID == nodeID {
			return string(domain.NodeTranslate)
		}
	}
	for _, pr := range graph.PreRAGNodes {
		if pr.NodeID == nodeID {
			return string(domain.NodeRAGFlow)
		}
	}
	for _, pq := range graph.PreQueryNodes {
		if pq.NodeID == nodeID {
			return string(domain.NodeDatabase)
		}
	}
	for _, out := range graph.OutputNodes {
		if out.NodeID == nodeID {
			switch out.OutputType {
			case "voice":
				return string(domain.NodeOutputVoice)
			case "text":
				return string(domain.NodeOutputText)
			case "end":
				return string(domain.NodeOutputEnd)
			}
		}
	}
	if graph.OutboundDialNode != nil && graph.OutboundDialNode.ID == nodeID {
		return string(domain.NodeOutboundDial)
	}
	if graph.SIPGateway != nil && graph.SIPGateway.ID == nodeID {
		return string(domain.NodeSIPGateway)
	}
	if graph.MemoryNode != nil && graph.MemoryNode.ID == nodeID {
		return string(domain.NodeConversationMemory)
	}
	if graph.STTNode.ID == nodeID {
		return string(domain.NodeSTT)
	}
	if graph.TTSNode.ID == nodeID {
		return string(domain.NodeTTS)
	}
	for _, n := range graph.ToolNodes {
		if n.ID == nodeID {
			return string(n.Type)
		}
	}
	for _, n := range graph.Conditionals {
		if n.ID == nodeID {
			return string(domain.NodeConditional)
		}
	}
	for _, n := range graph.Variables {
		if n.ID == nodeID {
			return string(domain.NodeVariable)
		}
	}
	for _, n := range graph.WaitNodes {
		if n.ID == nodeID {
			return string(domain.NodeWait)
		}
	}
	return ""
}

// isAncestor checks if ancestorID is upstream (ancestor) of nodeID in the graph.
// Uses BFS to traverse backward from nodeID following incoming edges.
func (e *graphExecutionEngine) isAncestor(edges []domain.GraphEdge, ancestorID, nodeID string) bool {
	visited := map[string]bool{}
	queue := []string{nodeID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, edge := range edges {
			if edge.Target == cur && !visited[edge.Source] {
				if edge.Source == ancestorID {
					return true
				}
				visited[edge.Source] = true
				queue = append(queue, edge.Source)
			}
		}
	}
	return false
}

// isNodeConnected checks if a node has any incoming or outgoing edges in the graph.
func isNodeConnected(edges []domain.GraphEdge, nodeID string) bool {
	for _, e := range edges {
		if e.Source == nodeID || e.Target == nodeID {
			return true
		}
	}
	return false
}

// findChunkBoundary locates a split point in text for TTS chunking.
// Sentence-ending punctuation (.!?\n) always qualifies.
// Clause-level punctuation (,;:) qualifies only when the buffer is >= 20 chars
// to avoid splitting short phrases like "Hi, I'm...".
func findChunkBoundary(text string) int {
	clauseBoundary := -1
	for i := len(text) - 1; i >= 0; i-- {
		switch text[i] {
		case '.', '!', '?', '\n':
			return i
		case ',', ';', ':':
			if clauseBoundary < 0 && len(text) >= 20 {
				clauseBoundary = i
			}
		}
	}
	return clauseBoundary
}

// parseNodeConfig deserializes the config object from a graph node into a typed struct.
// Used to extract provider-specific settings (STT, LLM, TTS, tool configs) from node.Data.Config.
//
// Example:
//   cfg, err := parseNodeConfig[domain.LLMBrainConfig](llmNode)
//   if err != nil {
//       return fmt.Errorf("parsing LLM config: %w", err)
//   }
func parseNodeConfig[T any](node domain.GraphNode) (T, error) {
	var cfg T
	if node.Data.Config == nil {
		return cfg, fmt.Errorf("no config")
	}

	data, err := json.Marshal(node.Data.Config)
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

// ParseChunkFields extracts key-value pairs from RAG chunk content in multiple formats.
// Supports YAML-like "key: value" lines, pipe-delimited markdown tables, and CSV headers.
// Used to map chunk fields to session variables for downstream use in the graph.
//
// Example:
//   content := "Name: Alice\nAge: 30\nCity: NYC"
//   fields := ParseChunkFields(content)  // {"Name": "Alice", "Age": "30", "City": "NYC"}
func ParseChunkFields(content string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(strings.TrimSpace(content), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			line = line[2:]
		}
		if idx := strings.Index(line, ": "); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+2:])
			if key != "" {
				result[key] = val
			}
		}
	}

	if len(result) > 0 {
		return result
	}

	var dataLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		if strings.Contains(line, "---") && strings.Contains(line, "|") {
			continue
		}
		if strings.HasPrefix(line, "|") {
			dataLines = append(dataLines, line)
		}
	}
	if len(dataLines) >= 2 {
		headers := splitPipeLine(dataLines[0])
		values := splitPipeLine(dataLines[1])
		for i, h := range headers {
			if i < len(values) && h != "" {
				result[h] = values[i]
			}
		}
		return result
	}

	var nonEmpty []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t != "" && t != "---" {
			nonEmpty = append(nonEmpty, t)
		}
	}
	if len(nonEmpty) >= 2 && strings.Contains(nonEmpty[0], ",") {
		headers := strings.Split(nonEmpty[0], ",")
		values := strings.Split(nonEmpty[1], ",")
		for i, h := range headers {
			h = strings.TrimSpace(h)
			if i < len(values) && h != "" {
				result[h] = strings.TrimSpace(values[i])
			}
		}
	}

	return result
}

// splitPipeLine splits a pipe-delimited string into trimmed parts.
// Used for parsing markdown table rows in RAG chunk content.
func splitPipeLine(line string) []string {
	line = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(line), "|"), "|")
	parts := strings.Split(line, "|")
	var out []string
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// BuildWAV encodes raw PCM audio into WAV format with the given sample rate, channels, and bit depth.
// Returns a complete WAV file ready for playback or transmission.
//
// Example:
//   pcm := []byte{...}  // 16-bit signed PCM samples
//   wav := BuildWAV(pcm, 16000, 1, 16)  // Mono 16kHz 16-bit WAV
func BuildWAV(pcm []byte, rate, channels, bitsPerSample int) []byte {
	dataLen := len(pcm)
	byteRate := rate * channels * bitsPerSample / 8
	blockAlign := channels * bitsPerSample / 8

	buf := make([]byte, 44+dataLen)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataLen))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(rate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], uint16(bitsPerSample))
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataLen))
	copy(buf[44:], pcm)
	return buf
}

// intPtr returns a pointer to an integer, used for optional trace event durations.
func intPtr(v int) *int { return &v }

// emitTraceEnter sends a trace event marking entry into a graph node.
// Non-blocking send: silently drops if the trace channel is full.
func emitTraceEnter(traceOut chan<- domain.OutTraceEvent, nodeID, nodeType string) {
	if traceOut == nil {
		return
	}
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    nodeID,
		NodeType:  nodeType,
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}:
	default:
	}
}

// emitTraceExit sends a trace event marking exit from a node with execution duration.
// Non-blocking send: silently drops if the trace channel is full.
func emitTraceExit(traceOut chan<- domain.OutTraceEvent, nodeID, nodeType string, start time.Time) {
	if traceOut == nil {
		return
	}
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     nodeID,
		NodeType:   nodeType,
		Event:      "exit",
		DurationMs: intPtr(int(time.Since(start).Milliseconds())),
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}
}

// emitTraceError sends a trace event marking a node execution error.
// Non-blocking send: silently drops if the trace channel is full.
func emitTraceError(traceOut chan<- domain.OutTraceEvent, nodeID, nodeType string, start time.Time) {
	if traceOut == nil {
		return
	}
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     nodeID,
		NodeType:   nodeType,
		Event:      "error",
		DurationMs: intPtr(int(time.Since(start).Milliseconds())),
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}
}
