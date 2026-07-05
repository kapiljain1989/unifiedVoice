package domain

import (
	"testing"
)

func TestValidate_ValidGraph(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeVoiceTrigger},
			{ID: "n2", Type: NodeSTT},
			{ID: "n3", Type: NodeLLMBrain},
			{ID: "n4", Type: NodeTTS},
		},
		Edges: []GraphEdge{
			{ID: "e1", Source: "n1", Target: "n2", Type: EdgeAudio},
			{ID: "e2", Source: "n2", Target: "n3", Type: EdgeText},
			{ID: "e3", Source: "n3", Target: "n4", Type: EdgeText},
		},
	}
	errs := g.Validate()
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}

func TestValidate_MissingTrigger(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeSTT},
			{ID: "n2", Type: NodeLLMBrain},
			{ID: "n3", Type: NodeTTS},
		},
	}
	errs := g.Validate()
	found := false
	for _, e := range errs {
		if e.Message == "graph must have at least one trigger node (Start, Voice Trigger, SIP Gateway, or Text)" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected missing trigger error, got %v", errs)
	}
}

func TestValidate_MultipleTriggers(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeVoiceTrigger},
			{ID: "n2", Type: NodeVoiceTrigger},
			{ID: "n3", Type: NodeSTT},
			{ID: "n4", Type: NodeLLMBrain},
			{ID: "n5", Type: NodeTTS},
		},
	}
	errs := g.Validate()
	found := false
	for _, e := range errs {
		if e.Message == "graph must have exactly one trigger node" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected exactly-one trigger error, got %v", errs)
	}
}

func TestValidate_MissingRequiredNodes(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeVoiceTrigger},
		},
	}
	errs := g.Validate()
	messages := make(map[string]bool)
	for _, e := range errs {
		messages[e.Message] = true
	}
	if !messages["graph must have at least one STT node"] {
		t.Error("expected missing STT error")
	}
	if !messages["graph must have at least one LLM Brain node"] {
		t.Error("expected missing LLM error")
	}
}

func TestValidate_NoTTSRequired(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeVoiceTrigger},
			{ID: "n2", Type: NodeSTT},
			{ID: "n3", Type: NodeLLMBrain},
		},
		Edges: []GraphEdge{
			{ID: "e1", Source: "n1", Target: "n2", Type: EdgeAudio},
			{ID: "e2", Source: "n2", Target: "n3", Type: EdgeText},
		},
	}
	errs := g.Validate()
	for _, e := range errs {
		if e.Message == "graph must have at least one TTS node" {
			t.Error("TTS should not be required")
		}
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors for graph without TTS, got %v", errs)
	}
}

func TestValidate_InvalidEdgeReference(t *testing.T) {
	g := GraphDefinition{
		Nodes: []GraphNode{
			{ID: "n1", Type: NodeVoiceTrigger},
			{ID: "n2", Type: NodeSTT},
			{ID: "n3", Type: NodeLLMBrain},
			{ID: "n4", Type: NodeTTS},
		},
		Edges: []GraphEdge{
			{ID: "e1", Source: "n1", Target: "nonexistent", Type: EdgeAudio},
		},
	}
	errs := g.Validate()
	found := false
	for _, e := range errs {
		if e.Message == "edge references nonexistent target node" {
			found = true
		}
	}
	if !found {
		t.Error("expected nonexistent target node error")
	}
}

func TestValidate_TooManyNodes(t *testing.T) {
	nodes := make([]GraphNode, 51)
	nodes[0] = GraphNode{ID: "n0", Type: NodeVoiceTrigger}
	nodes[1] = GraphNode{ID: "n1", Type: NodeSTT}
	nodes[2] = GraphNode{ID: "n2", Type: NodeLLMBrain}
	nodes[3] = GraphNode{ID: "n3", Type: NodeTTS}
	for i := 4; i < 51; i++ {
		nodes[i] = GraphNode{ID: "n" + string(rune('a'+i)), Type: NodeVariable}
	}
	g := GraphDefinition{Nodes: nodes}
	errs := g.Validate()
	found := false
	for _, e := range errs {
		if e.Message == "graph exceeds maximum of 50 nodes" {
			found = true
		}
	}
	if !found {
		t.Error("expected max nodes error")
	}
}
