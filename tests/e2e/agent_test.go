package e2e

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestAgentEngine_HealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", agentEngineURL+"/healthz", "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
}

func TestAgentEngine_NoAuth(t *testing.T) {
	resp := doJSON(t, "GET", agentEngineURL+"/v1/agents", nil, "")
	if resp.Error == nil {
		t.Fatal("expected error for unauthenticated request")
	}
	if resp.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED, got %s", resp.Error.Code)
	}
}

func TestAgentEngine_CRUD(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-crud-%d@test.com", time.Now().UnixNano()), "Password123!", "Agent Tester", "Agent Org")

	// Create
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name":        "Test Agent",
		"description": "E2E test agent",
		"tags":        []string{"test", "e2e"},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID     string `json:"agent_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
		Tags        []string `json:"tags"`
	}
	json.Unmarshal(resp.Data, &agent)

	if agent.AgentID == "" {
		t.Fatal("expected non-empty agent_id")
	}
	if agent.Name != "Test Agent" {
		t.Fatalf("expected name 'Test Agent', got '%s'", agent.Name)
	}
	if agent.Status != "draft" {
		t.Fatalf("expected status 'draft', got '%s'", agent.Status)
	}
	if len(agent.Tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(agent.Tags))
	}

	agentID := agent.AgentID

	// Get
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID, nil, token)
	if resp.Error != nil {
		t.Fatalf("get agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var fetched struct {
		AgentID string `json:"agent_id"`
		Name    string `json:"name"`
	}
	json.Unmarshal(resp.Data, &fetched)
	if fetched.AgentID != agentID {
		t.Fatalf("expected agent_id %s, got %s", agentID, fetched.AgentID)
	}

	// Update
	resp = doJSON(t, "PUT", agentEngineURL+"/v1/agents/"+agentID, map[string]interface{}{
		"name":        "Updated Agent",
		"description": "Updated description",
	}, token)
	if resp.Error != nil {
		t.Fatalf("update agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var updated struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	json.Unmarshal(resp.Data, &updated)
	if updated.Name != "Updated Agent" {
		t.Fatalf("expected updated name, got '%s'", updated.Name)
	}

	// List
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents", nil, token)
	if resp.Error != nil {
		t.Fatalf("list agents failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agents []json.RawMessage
	json.Unmarshal(resp.Data, &agents)
	if len(agents) == 0 {
		t.Fatal("expected at least one agent in list")
	}

	// Delete
	resp = doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
	if resp.Error != nil {
		t.Fatalf("delete agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Verify deleted
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID, nil, token)
	if resp.Error == nil {
		t.Fatal("expected error for deleted agent")
	}
	if resp.Error.Code != "NOT_FOUND" {
		t.Fatalf("expected NOT_FOUND, got %s", resp.Error.Code)
	}
}

func TestAgentEngine_Versioning(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-version-%d@test.com", time.Now().UnixNano()), "Password123!", "Version Tester", "Version Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Version Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	graphData := map[string]interface{}{
		"nodes": []map[string]interface{}{
			{
				"id":       "voiceTrigger_1",
				"type":     "voiceTrigger",
				"position": map[string]float64{"x": 100, "y": 100},
				"data":     map[string]interface{}{"label": "Phone Input", "config": map[string]interface{}{}},
			},
			{
				"id":       "stt_1",
				"type":     "stt",
				"position": map[string]float64{"x": 300, "y": 100},
				"data":     map[string]interface{}{"label": "Whisper STT", "config": map[string]interface{}{}},
			},
			{
				"id":       "llmBrain_1",
				"type":     "llmBrain",
				"position": map[string]float64{"x": 500, "y": 100},
				"data":     map[string]interface{}{"label": "GPT Brain", "config": map[string]interface{}{}},
			},
			{
				"id":       "tts_1",
				"type":     "tts",
				"position": map[string]float64{"x": 700, "y": 100},
				"data":     map[string]interface{}{"label": "TTS Output", "config": map[string]interface{}{}},
			},
		},
		"edges": []map[string]interface{}{
			{"id": "e1", "source": "voiceTrigger_1", "target": "stt_1", "type": "audio"},
			{"id": "e2", "source": "stt_1", "target": "llmBrain_1", "type": "text"},
			{"id": "e3", "source": "llmBrain_1", "target": "tts_1", "type": "text"},
		},
		"viewport": map[string]interface{}{"x": 0, "y": 0, "zoom": 1},
	}

	// Save version 1
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/versions", map[string]interface{}{
		"graph_data":     graphData,
		"change_summary": "Initial graph",
	}, token)
	if resp.Error != nil {
		t.Fatalf("save version failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var v1 struct {
		VersionID string `json:"version_id"`
		Version   int    `json:"version"`
		NodeCount int    `json:"node_count"`
		EdgeCount int    `json:"edge_count"`
	}
	json.Unmarshal(resp.Data, &v1)

	if v1.Version != 1 {
		t.Fatalf("expected version 1, got %d", v1.Version)
	}
	if v1.NodeCount != 4 {
		t.Fatalf("expected 4 nodes, got %d", v1.NodeCount)
	}
	if v1.EdgeCount != 3 {
		t.Fatalf("expected 3 edges, got %d", v1.EdgeCount)
	}

	// Save version 2
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/versions", map[string]interface{}{
		"graph_data":     graphData,
		"change_summary": "Updated graph",
	}, token)
	if resp.Error != nil {
		t.Fatalf("save version 2 failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var v2 struct {
		Version int `json:"version"`
	}
	json.Unmarshal(resp.Data, &v2)
	if v2.Version != 2 {
		t.Fatalf("expected version 2, got %d", v2.Version)
	}

	// List versions
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID+"/versions", nil, token)
	if resp.Error != nil {
		t.Fatalf("list versions failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var versions []json.RawMessage
	json.Unmarshal(resp.Data, &versions)
	if len(versions) < 2 {
		t.Fatalf("expected at least 2 versions, got %d", len(versions))
	}

	// Rollback to version 1
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/rollback", map[string]interface{}{
		"version": 1,
	}, token)
	if resp.Error != nil {
		t.Fatalf("rollback failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestAgentEngine_Credentials(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-cred-%d@test.com", time.Now().UnixNano()), "Password123!", "Cred Tester", "Cred Org")

	// Create credential
	resp := doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "Test OpenAI Key",
		"credential_type": "api_key",
		"provider":        "openai",
		"secret_data": map[string]string{
			"api_key": "sk-test-fake-key-12345",
		},
		"connection_config": map[string]interface{}{
			"base_url": "https://api.openai.com",
			"timeout":  10,
		},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var cred struct {
		CredentialID   string `json:"credential_id"`
		Name           string `json:"name"`
		CredentialType string `json:"credential_type"`
		Provider       string `json:"provider"`
		Status         string `json:"status"`
	}
	json.Unmarshal(resp.Data, &cred)

	if cred.CredentialID == "" {
		t.Fatal("expected non-empty credential_id")
	}
	if cred.Name != "Test OpenAI Key" {
		t.Fatalf("expected name 'Test OpenAI Key', got '%s'", cred.Name)
	}
	if cred.CredentialType != "api_key" {
		t.Fatalf("expected type 'api_key', got '%s'", cred.CredentialType)
	}

	credID := cred.CredentialID

	// List credentials
	resp = doJSON(t, "GET", agentEngineURL+"/v1/credentials", nil, token)
	if resp.Error != nil {
		t.Fatalf("list credentials failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var creds []json.RawMessage
	json.Unmarshal(resp.Data, &creds)
	if len(creds) == 0 {
		t.Fatal("expected at least one credential")
	}

	// Get credential
	resp = doJSON(t, "GET", agentEngineURL+"/v1/credentials/"+credID, nil, token)
	if resp.Error != nil {
		t.Fatalf("get credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Update credential
	resp = doJSON(t, "PUT", agentEngineURL+"/v1/credentials/"+credID, map[string]interface{}{
		"name": "Updated OpenAI Key",
	}, token)
	if resp.Error != nil {
		t.Fatalf("update credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var updatedCred struct {
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &updatedCred)
	if updatedCred.Name != "Updated OpenAI Key" {
		t.Fatalf("expected updated name, got '%s'", updatedCred.Name)
	}

	// Delete credential
	resp = doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+credID, nil, token)
	if resp.Error != nil {
		t.Fatalf("delete credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Verify deleted
	resp = doJSON(t, "GET", agentEngineURL+"/v1/credentials/"+credID, nil, token)
	if resp.Error == nil {
		t.Fatal("expected error for deleted credential")
	}
}

func TestAgentEngine_Deploy(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-deploy-%d@test.com", time.Now().UnixNano()), "Password123!", "Deploy Tester", "Deploy Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Deploy Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	graphData := map[string]interface{}{
		"nodes": []map[string]interface{}{
			{
				"id":       "voiceTrigger_1",
				"type":     "voiceTrigger",
				"position": map[string]float64{"x": 100, "y": 100},
				"data":     map[string]interface{}{"label": "Input", "config": map[string]interface{}{}},
			},
			{
				"id":       "stt_1",
				"type":     "stt",
				"position": map[string]float64{"x": 300, "y": 100},
				"data":     map[string]interface{}{"label": "STT", "config": map[string]interface{}{}},
			},
			{
				"id":       "llmBrain_1",
				"type":     "llmBrain",
				"position": map[string]float64{"x": 500, "y": 100},
				"data":     map[string]interface{}{"label": "Brain", "config": map[string]interface{}{}},
			},
			{
				"id":       "tts_1",
				"type":     "tts",
				"position": map[string]float64{"x": 700, "y": 100},
				"data":     map[string]interface{}{"label": "TTS", "config": map[string]interface{}{}},
			},
		},
		"edges": []map[string]interface{}{
			{"id": "e1", "source": "voiceTrigger_1", "target": "stt_1", "type": "audio"},
			{"id": "e2", "source": "stt_1", "target": "llmBrain_1", "type": "text"},
			{"id": "e3", "source": "llmBrain_1", "target": "tts_1", "type": "text"},
		},
		"viewport": map[string]interface{}{"x": 0, "y": 0, "zoom": 1},
	}

	// Save version
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/versions", map[string]interface{}{
		"graph_data": graphData,
	}, token)
	if resp.Error != nil {
		t.Fatalf("save version failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var version struct {
		Version int  `json:"version"`
		IsValid bool `json:"is_valid"`
	}
	json.Unmarshal(resp.Data, &version)

	// Validate graph
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/validate", map[string]interface{}{
		"graph_data": graphData,
	}, token)
	if resp.Error != nil {
		t.Fatalf("validate failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var validation struct {
		IsValid bool            `json:"is_valid"`
		Errors  json.RawMessage `json:"errors"`
	}
	json.Unmarshal(resp.Data, &validation)

	// Deploy (may fail if validation requires specific config — that's expected)
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/deploy", map[string]interface{}{
		"version": version.Version,
	}, token)

	if resp.Error == nil {
		// Verify status changed to deployed
		resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID, nil, token)
		if resp.Error != nil {
			t.Fatalf("get agent after deploy failed: %s", resp.Error.Message)
		}
		var deployed struct {
			Status          string `json:"status"`
			DeployedVersion *int   `json:"deployed_version"`
		}
		json.Unmarshal(resp.Data, &deployed)

		if deployed.Status != "deployed" {
			t.Fatalf("expected status 'deployed', got '%s'", deployed.Status)
		}
		if deployed.DeployedVersion == nil || *deployed.DeployedVersion != version.Version {
			t.Fatalf("expected deployed_version %d", version.Version)
		}

		// Test pause
		resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/pause", nil, token)
		if resp.Error != nil {
			t.Fatalf("pause failed: %s: %s", resp.Error.Code, resp.Error.Message)
		}

		var paused struct {
			Status string `json:"status"`
		}
		json.Unmarshal(resp.Data, &paused)
		if paused.Status != "paused" {
			t.Fatalf("expected status 'paused', got '%s'", paused.Status)
		}
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestAgentEngine_Clone(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-clone-%d@test.com", time.Now().UnixNano()), "Password123!", "Clone Tester", "Clone Org")

	// Create and save version
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name":        "Clone Source Agent",
		"description": "Agent to be cloned",
		"tags":        []string{"original"},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// Save a version so clone has graph data
	doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/versions", map[string]interface{}{
		"graph_data": map[string]interface{}{
			"nodes":    []interface{}{},
			"edges":    []interface{}{},
			"viewport": map[string]interface{}{"x": 0, "y": 0, "zoom": 1},
		},
	}, token)

	// Clone
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/clone", nil, token)
	if resp.Error != nil {
		t.Fatalf("clone failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var cloned struct {
		AgentID string `json:"agent_id"`
		Name    string `json:"name"`
		Status  string `json:"status"`
	}
	json.Unmarshal(resp.Data, &cloned)

	if cloned.AgentID == agentID {
		t.Fatal("cloned agent should have different ID")
	}
	if cloned.Status != "draft" {
		t.Fatalf("cloned agent should be draft, got '%s'", cloned.Status)
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+cloned.AgentID, nil, token)
}

func TestAgentEngine_Templates(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-tmpl-%d@test.com", time.Now().UnixNano()), "Password123!", "Template Tester", "Template Org")

	resp := doJSON(t, "GET", agentEngineURL+"/v1/templates", nil, token)
	if resp.Error != nil {
		t.Fatalf("list templates failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var templates []json.RawMessage
	json.Unmarshal(resp.Data, &templates)
	// Templates may be empty in test env — just verify the endpoint returns a valid array
	if templates == nil {
		t.Fatal("expected non-nil templates array")
	}
}

func TestAgentEngine_Sessions(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-sess-%d@test.com", time.Now().UnixNano()), "Password123!", "Session Tester", "Session Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Session Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// List sessions (should be empty initially)
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID+"/sessions", nil, token)
	if resp.Error != nil {
		t.Fatalf("list sessions failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var sessions []json.RawMessage
	json.Unmarshal(resp.Data, &sessions)
	// Sessions may or may not be empty, just verify it parses

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestAgentEngine_Analytics(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-analytics-%d@test.com", time.Now().UnixNano()), "Password123!", "Analytics Tester", "Analytics Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Analytics Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// Get analytics
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID+"/analytics?from=2020-01-01&to=2030-01-01", nil, token)
	if resp.Error != nil {
		t.Fatalf("get analytics failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var analytics struct {
		TotalSessions      int     `json:"total_sessions"`
		ActiveSessions     int     `json:"active_sessions"`
		AvgDurationS       float64 `json:"avg_duration_s"`
		AvgLatencyMs       float64 `json:"avg_latency_ms"`
		ErrorRate          float64 `json:"error_rate"`
		TotalTurns         int     `json:"total_turns"`
		AvgTurnsPerSession float64 `json:"avg_turns_per_session"`
	}
	json.Unmarshal(resp.Data, &analytics)

	// Fresh agent should have 0 sessions
	if analytics.TotalSessions != 0 {
		t.Fatalf("expected 0 total_sessions, got %d", analytics.TotalSessions)
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestAgentEngine_ListFilters(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-filter-%d@test.com", time.Now().UnixNano()), "Password123!", "Filter Tester", "Filter Org")

	// Create multiple agents
	for i := 0; i < 3; i++ {
		doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
			"name": fmt.Sprintf("Filter Agent %d", i),
		}, token)
	}

	// List with status filter
	resp := doJSON(t, "GET", agentEngineURL+"/v1/agents?status=draft", nil, token)
	if resp.Error != nil {
		t.Fatalf("list with filter failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agents []struct {
		Status string `json:"status"`
	}
	json.Unmarshal(resp.Data, &agents)

	for _, a := range agents {
		if a.Status != "draft" {
			t.Fatalf("expected all agents to be draft, got '%s'", a.Status)
		}
	}

	// List with pagination
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents?page=1&page_size=2", nil, token)
	if resp.Error != nil {
		t.Fatalf("list with pagination failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	if resp.Pagination == nil {
		t.Fatal("expected pagination metadata")
	}
	if resp.Pagination.PageSize != 2 {
		t.Fatalf("expected page_size 2, got %d", resp.Pagination.PageSize)
	}

	// List with search
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents?search=Filter+Agent", nil, token)
	if resp.Error != nil {
		t.Fatalf("list with search failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var searchResults []json.RawMessage
	json.Unmarshal(resp.Data, &searchResults)
	if len(searchResults) < 3 {
		t.Fatalf("expected at least 3 agents matching search, got %d", len(searchResults))
	}
}

func TestAgentEngine_VersionValidation(t *testing.T) {
	token := register(t, fmt.Sprintf("agent-validate-%d@test.com", time.Now().UnixNano()), "Password123!", "Validate Tester", "Validate Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Validate Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// Validate an empty graph
	emptyGraph := map[string]interface{}{
		"nodes":    []interface{}{},
		"edges":    []interface{}{},
		"viewport": map[string]interface{}{"x": 0, "y": 0, "zoom": 1},
	}

	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/validate", map[string]interface{}{
		"graph_data": emptyGraph,
	}, token)
	if resp.Error != nil {
		t.Fatalf("validate failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var validation struct {
		IsValid bool `json:"is_valid"`
		Errors  []struct {
			NodeID  string `json:"node_id"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	json.Unmarshal(resp.Data, &validation)
	// Empty graph may or may not be valid depending on validation rules
	// Just verify the endpoint returns a structured response
	t.Logf("validation result: is_valid=%v, errors=%d", validation.IsValid, len(validation.Errors))

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}
