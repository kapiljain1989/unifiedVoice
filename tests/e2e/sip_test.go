package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSIP_RouteCRUD(t *testing.T) {
	token := register(t, fmt.Sprintf("sip-crud-%d@test.com", time.Now().UnixNano()), "Password123!", "SIP Tester", "SIP Org")

	// Create an agent to link to the SIP route
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "SIP Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// Create a telephony credential
	resp = doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "Test Twilio Cred",
		"credential_type": "telephony",
		"provider":        "twilio",
		"secret_data": map[string]string{
			"api_key":  "test-auth-token-fake",
			"base_url": "https://api.twilio.com",
		},
		"connection_config": map[string]interface{}{},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create telephony credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var cred struct {
		CredentialID string `json:"credential_id"`
	}
	json.Unmarshal(resp.Data, &cred)
	credID := cred.CredentialID

	phoneNumber := fmt.Sprintf("+1555%07d", time.Now().UnixNano()%10000000)

	// Create SIP route
	resp = doJSON(t, "POST", agentEngineURL+"/v1/sip/routes", map[string]interface{}{
		"credential_id":  credID,
		"agent_id":       agentID,
		"phone_number":   phoneNumber,
		"description":    "E2E test SIP route",
		"max_concurrent": 5,
	}, token)
	if resp.Error != nil {
		t.Fatalf("create SIP route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var route struct {
		ID            string `json:"id"`
		TenantID      string `json:"tenant_id"`
		CredentialID  string `json:"credential_id"`
		AgentID       string `json:"agent_id"`
		PhoneNumber   string `json:"phone_number"`
		Description   string `json:"description"`
		Active        bool   `json:"active"`
		MaxConcurrent int    `json:"max_concurrent"`
	}
	json.Unmarshal(resp.Data, &route)

	if route.ID == "" {
		t.Fatal("expected non-empty route ID")
	}
	if route.PhoneNumber != phoneNumber {
		t.Fatalf("expected phone %s, got %s", phoneNumber, route.PhoneNumber)
	}
	if route.AgentID != agentID {
		t.Fatalf("expected agent_id %s, got %s", agentID, route.AgentID)
	}
	if !route.Active {
		t.Fatal("expected route to be active by default")
	}
	if route.MaxConcurrent != 5 {
		t.Fatalf("expected max_concurrent 5, got %d", route.MaxConcurrent)
	}

	routeID := route.ID

	// Get route by ID
	resp = doJSON(t, "GET", agentEngineURL+"/v1/sip/routes/"+routeID, nil, token)
	if resp.Error != nil {
		t.Fatalf("get route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var fetched struct {
		ID          string `json:"id"`
		PhoneNumber string `json:"phone_number"`
	}
	json.Unmarshal(resp.Data, &fetched)
	if fetched.ID != routeID {
		t.Fatalf("expected route ID %s, got %s", routeID, fetched.ID)
	}

	// List routes
	resp = doJSON(t, "GET", agentEngineURL+"/v1/sip/routes", nil, token)
	if resp.Error != nil {
		t.Fatalf("list routes failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var routes []json.RawMessage
	json.Unmarshal(resp.Data, &routes)
	if len(routes) == 0 {
		t.Fatal("expected at least one route in list")
	}

	// Update route
	newDesc := "Updated description"
	resp = doJSON(t, "PUT", agentEngineURL+"/v1/sip/routes/"+routeID, map[string]interface{}{
		"description":    newDesc,
		"max_concurrent": 20,
		"active":         false,
	}, token)
	if resp.Error != nil {
		t.Fatalf("update route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var updated struct {
		Description   string `json:"description"`
		Active        bool   `json:"active"`
		MaxConcurrent int    `json:"max_concurrent"`
	}
	json.Unmarshal(resp.Data, &updated)
	if updated.Description != newDesc {
		t.Fatalf("expected description %q, got %q", newDesc, updated.Description)
	}
	if updated.Active {
		t.Fatal("expected route to be inactive after update")
	}
	if updated.MaxConcurrent != 20 {
		t.Fatalf("expected max_concurrent 20, got %d", updated.MaxConcurrent)
	}

	// Delete route
	resp = doJSON(t, "DELETE", agentEngineURL+"/v1/sip/routes/"+routeID, nil, token)
	if resp.Error != nil {
		t.Fatalf("delete route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Verify deleted — get should return nil/not found
	resp = doJSON(t, "GET", agentEngineURL+"/v1/sip/routes/"+routeID, nil, token)
	if resp.Error == nil {
		// The handler returns nil route as NOT_FOUND
		var check struct {
			ID string `json:"id"`
		}
		json.Unmarshal(resp.Data, &check)
		if check.ID != "" {
			t.Fatal("expected route to be deleted")
		}
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+credID, nil, token)
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestSIP_RouteNoAuth(t *testing.T) {
	resp := doJSON(t, "GET", agentEngineURL+"/v1/sip/routes", nil, "")
	if resp.Error == nil {
		t.Fatal("expected error for unauthenticated request")
	}
	if resp.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED, got %s", resp.Error.Code)
	}
}

func TestSIP_RouteDuplicatePhone(t *testing.T) {
	token := register(t, fmt.Sprintf("sip-dup-%d@test.com", time.Now().UnixNano()), "Password123!", "SIP Dup Tester", "SIP Dup Org")

	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "SIP Dup Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)

	resp = doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "Dup Twilio Cred",
		"credential_type": "telephony",
		"provider":        "twilio",
		"secret_data":     map[string]string{"api_key": "fake-key"},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create cred failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var cred struct {
		CredentialID string `json:"credential_id"`
	}
	json.Unmarshal(resp.Data, &cred)

	phone := fmt.Sprintf("+1555%07d", time.Now().UnixNano()%10000000)

	// Create first route
	resp = doJSON(t, "POST", agentEngineURL+"/v1/sip/routes", map[string]interface{}{
		"credential_id": cred.CredentialID,
		"agent_id":      agent.AgentID,
		"phone_number":  phone,
	}, token)
	if resp.Error != nil {
		t.Fatalf("create first route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Create second route with same phone — should fail
	resp = doJSON(t, "POST", agentEngineURL+"/v1/sip/routes", map[string]interface{}{
		"credential_id": cred.CredentialID,
		"agent_id":      agent.AgentID,
		"phone_number":  phone,
	}, token)
	if resp.Error == nil {
		t.Fatal("expected error for duplicate phone number")
	}
}

func TestSIP_TwilioVoiceWebhook(t *testing.T) {
	token := register(t, fmt.Sprintf("sip-twilio-%d@test.com", time.Now().UnixNano()), "Password123!", "Twilio Tester", "Twilio Org")

	// Create agent with greeting
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "Twilio Webhook Agent",
		"settings": map[string]interface{}{
			"greeting_text": "Hello from the test agent!",
		},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)

	resp = doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "Twilio Webhook Cred",
		"credential_type": "telephony",
		"provider":        "twilio",
		"secret_data":     map[string]string{"api_key": "fake-key"},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create cred failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var cred struct {
		CredentialID string `json:"credential_id"`
	}
	json.Unmarshal(resp.Data, &cred)

	phone := fmt.Sprintf("+1555%07d", time.Now().UnixNano()%10000000)

	resp = doJSON(t, "POST", agentEngineURL+"/v1/sip/routes", map[string]interface{}{
		"credential_id": cred.CredentialID,
		"agent_id":      agent.AgentID,
		"phone_number":  phone,
	}, token)
	if resp.Error != nil {
		t.Fatalf("create route failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	// Simulate Twilio voice webhook (POST form data, no auth)
	formData := url.Values{
		"CallSid": {"CA" + fmt.Sprintf("%032d", time.Now().UnixNano())},
		"From":    {"+14155551234"},
		"To":      {phone},
	}
	req, err := http.NewRequest("POST", agentEngineURL+"/v1/sip/twilio/voice",
		strings.NewReader(formData.Encode()))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("twilio voice webhook request failed: %v", err)
	}
	defer httpResp.Body.Close()

	body, _ := io.ReadAll(httpResp.Body)
	twiml := string(body)

	if httpResp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d: %s", httpResp.StatusCode, twiml)
	}

	// Verify response is valid TwiML
	if !strings.Contains(twiml, "<Response>") {
		t.Fatalf("expected TwiML response, got: %s", twiml)
	}
	if !strings.Contains(twiml, "<Connect>") {
		t.Fatalf("expected Connect element in TwiML, got: %s", twiml)
	}
	if !strings.Contains(twiml, "<Stream") {
		t.Fatalf("expected Stream element in TwiML, got: %s", twiml)
	}
	if !strings.Contains(twiml, "media-stream") {
		t.Fatalf("expected media-stream URL in TwiML, got: %s", twiml)
	}
}

func TestSIP_TwilioVoiceWebhookUnrouted(t *testing.T) {
	// Call a phone number that has no route configured
	formData := url.Values{
		"CallSid": {"CA0000000000000000000000000000unrouted"},
		"From":    {"+14155559999"},
		"To":      {"+19999999999"},
	}
	req, err := http.NewRequest("POST", agentEngineURL+"/v1/sip/twilio/voice",
		strings.NewReader(formData.Encode()))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer httpResp.Body.Close()

	body, _ := io.ReadAll(httpResp.Body)
	twiml := string(body)

	if httpResp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", httpResp.StatusCode)
	}
	if !strings.Contains(twiml, "<Say>") {
		t.Fatalf("expected Say rejection in TwiML for unrouted number, got: %s", twiml)
	}
	if !strings.Contains(twiml, "not configured") {
		t.Fatalf("expected 'not configured' message, got: %s", twiml)
	}
}

func TestSIP_TwilioStatusWebhook(t *testing.T) {
	formData := url.Values{
		"CallSid":    {"CA0000000000000000000000000000status"},
		"CallStatus": {"completed"},
	}
	req, err := http.NewRequest("POST", agentEngineURL+"/v1/sip/twilio/status",
		strings.NewReader(formData.Encode()))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", httpResp.StatusCode)
	}
}

func TestSIP_TwilioDTMFWebhook(t *testing.T) {
	formData := url.Values{
		"CallSid": {"CA0000000000000000000000000000dtmf"},
		"Digits":  {"1234#"},
	}
	req, err := http.NewRequest("POST", agentEngineURL+"/v1/sip/twilio/dtmf",
		strings.NewReader(formData.Encode()))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer httpResp.Body.Close()

	body, _ := io.ReadAll(httpResp.Body)
	twiml := string(body)

	if httpResp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", httpResp.StatusCode)
	}
	if !strings.Contains(twiml, "<Response>") {
		t.Fatalf("expected TwiML response, got: %s", twiml)
	}
}

func TestSIP_GraphWithTelephonyNodes(t *testing.T) {
	token := register(t, fmt.Sprintf("sip-graph-%d@test.com", time.Now().UnixNano()), "Password123!", "Graph Tester", "Graph Org")

	// Create agent
	resp := doJSON(t, "POST", agentEngineURL+"/v1/agents", map[string]interface{}{
		"name": "SIP Graph Test Agent",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create agent failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var agent struct {
		AgentID string `json:"agent_id"`
	}
	json.Unmarshal(resp.Data, &agent)
	agentID := agent.AgentID

	// Build a graph with SIP gateway + telephony nodes
	graphData := map[string]interface{}{
		"nodes": []map[string]interface{}{
			{
				"id":       "sipGateway_1",
				"type":     "sipGateway",
				"position": map[string]float64{"x": 100, "y": 100},
				"data": map[string]interface{}{
					"label": "SIP Gateway",
					"config": map[string]interface{}{
						"phone_number":    "+15551234567",
						"welcome_message": "Welcome to the test",
						"record_calls":    true,
					},
				},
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
			{
				"id":       "dtmf_1",
				"type":     "dtmf",
				"position": map[string]float64{"x": 500, "y": 300},
				"data": map[string]interface{}{
					"label": "DTMF Input",
					"config": map[string]interface{}{
						"max_digits":    4,
						"timeout_s":     10,
						"finish_on_key": "#",
						"variable_name": "pin_code",
					},
				},
			},
			{
				"id":       "callTransfer_1",
				"type":     "callTransfer",
				"position": map[string]float64{"x": 700, "y": 300},
				"data": map[string]interface{}{
					"label": "Transfer",
					"config": map[string]interface{}{
						"mode":   "blind",
						"target": "+15559876543",
					},
				},
			},
			{
				"id":       "callControl_1",
				"type":     "callControl",
				"position": map[string]float64{"x": 300, "y": 300},
				"data": map[string]interface{}{
					"label": "Call Control",
					"config": map[string]interface{}{
						"action": "hold",
					},
				},
			},
		},
		"edges": []map[string]interface{}{
			{"id": "e1", "source": "sipGateway_1", "target": "stt_1", "type": "audio"},
			{"id": "e2", "source": "stt_1", "target": "llmBrain_1", "type": "text"},
			{"id": "e3", "source": "llmBrain_1", "target": "tts_1", "type": "text"},
			{"id": "e4", "source": "llmBrain_1", "target": "dtmf_1", "type": "tool"},
			{"id": "e5", "source": "llmBrain_1", "target": "callTransfer_1", "type": "tool"},
			{"id": "e6", "source": "llmBrain_1", "target": "callControl_1", "type": "tool"},
		},
		"viewport": map[string]interface{}{"x": 0, "y": 0, "zoom": 1},
	}

	// Save version — should succeed with SIP gateway as trigger
	resp = doJSON(t, "POST", agentEngineURL+"/v1/agents/"+agentID+"/versions", map[string]interface{}{
		"graph_data":     graphData,
		"change_summary": "SIP gateway with telephony nodes",
	}, token)
	if resp.Error != nil {
		t.Fatalf("save version failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var version struct {
		VersionID string `json:"version_id"`
		Version   int    `json:"version"`
		NodeCount int    `json:"node_count"`
		EdgeCount int    `json:"edge_count"`
		IsValid   bool   `json:"is_valid"`
	}
	json.Unmarshal(resp.Data, &version)

	if version.Version != 1 {
		t.Fatalf("expected version 1, got %d", version.Version)
	}
	if version.NodeCount != 7 {
		t.Fatalf("expected 7 nodes, got %d", version.NodeCount)
	}
	if version.EdgeCount != 6 {
		t.Fatalf("expected 6 edges, got %d", version.EdgeCount)
	}

	// Validate the graph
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
	t.Logf("SIP graph validation: is_valid=%v", validation.IsValid)

	// Get the version back and verify graph data persisted
	resp = doJSON(t, "GET", agentEngineURL+"/v1/agents/"+agentID+"/versions", nil, token)
	if resp.Error != nil {
		t.Fatalf("list versions failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var versions []json.RawMessage
	json.Unmarshal(resp.Data, &versions)
	if len(versions) == 0 {
		t.Fatal("expected at least one version")
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/agents/"+agentID, nil, token)
}

func TestSIP_TelephonyCredentialType(t *testing.T) {
	token := register(t, fmt.Sprintf("sip-credtype-%d@test.com", time.Now().UnixNano()), "Password123!", "CredType Tester", "CredType Org")

	// Create telephony credential
	resp := doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "Twilio Production",
		"credential_type": "telephony",
		"provider":        "twilio",
		"secret_data": map[string]string{
			"api_key":  "test-auth-token-for-twilio",
			"base_url": "https://api.twilio.com",
		},
		"connection_config": map[string]interface{}{
			"timeout_s": 30,
		},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create telephony credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var cred struct {
		CredentialID   string `json:"credential_id"`
		Name           string `json:"name"`
		CredentialType string `json:"credential_type"`
		Provider       string `json:"provider"`
		Status         string `json:"status"`
	}
	json.Unmarshal(resp.Data, &cred)

	if cred.CredentialType != "telephony" {
		t.Fatalf("expected credential_type 'telephony', got '%s'", cred.CredentialType)
	}
	if cred.Provider != "twilio" {
		t.Fatalf("expected provider 'twilio', got '%s'", cred.Provider)
	}
	if cred.Status != "active" {
		t.Fatalf("expected status 'active', got '%s'", cred.Status)
	}

	// List credentials and filter for telephony type
	resp = doJSON(t, "GET", agentEngineURL+"/v1/credentials", nil, token)
	if resp.Error != nil {
		t.Fatalf("list credentials failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var creds []struct {
		CredentialID   string `json:"credential_id"`
		CredentialType string `json:"credential_type"`
	}
	json.Unmarshal(resp.Data, &creds)

	found := false
	for _, c := range creds {
		if c.CredentialID == cred.CredentialID && c.CredentialType == "telephony" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("telephony credential not found in list")
	}

	// Cleanup
	doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+cred.CredentialID, nil, token)
}
