package e2e

import (
	"encoding/json"
	"testing"
)

func TestTTSHealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", ttsURL+"/healthz", "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
}

func TestTTSNoAuth(t *testing.T) {
	resp := doJSON(t, "GET", ttsURL+"/v1/tts/voices", nil, "")
	if resp.Error == nil {
		t.Fatal("expected error for unauthenticated request")
	}
	if resp.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED, got %s", resp.Error.Code)
	}
}

func TestTTSListVoices(t *testing.T) {
	token := register(t, "tts-voices@test.com", "Password123!", "TTS Tester", "TTS Org")

	resp := doJSON(t, "GET", ttsURL+"/v1/tts/voices", nil, token)
	if resp.Error != nil {
		t.Fatalf("list voices failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var voices []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Provider string `json:"provider"`
	}
	json.Unmarshal(resp.Data, &voices)

	if len(voices) == 0 {
		t.Fatal("expected at least one voice")
	}
}

func TestTTSSynthesize(t *testing.T) {
	token := register(t, "tts-synth@test.com", "Password123!", "TTS Synth", "TTS Org")

	resp := doJSON(t, "POST", ttsURL+"/v1/tts/synthesize", map[string]string{
		"text":     "Hello, this is a test.",
		"voice_id": "alloy",
		"format":   "wav",
		"language": "en",
	}, token)
	if resp.Error != nil {
		t.Fatalf("synthesize failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var result struct {
		ID         string `json:"id"`
		Status     string `json:"status"`
		Text       string `json:"text"`
		Characters int    `json:"characters"`
		Format     string `json:"format"`
	}
	json.Unmarshal(resp.Data, &result)

	if result.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if result.Status != "completed" {
		t.Fatalf("expected status completed, got %s", result.Status)
	}
	if result.Characters != 22 {
		t.Fatalf("expected 22 characters, got %d", result.Characters)
	}
}

func TestTTSRequestList(t *testing.T) {
	token := register(t, "tts-list@test.com", "Password123!", "TTS List", "TTS Org")

	doJSON(t, "POST", ttsURL+"/v1/tts/synthesize", map[string]string{
		"text": "First request for listing.",
	}, token)
	doJSON(t, "POST", ttsURL+"/v1/tts/synthesize", map[string]string{
		"text": "Second request for listing.",
	}, token)

	resp := doJSON(t, "GET", ttsURL+"/v1/tts/requests?limit=10&offset=0", nil, token)
	if resp.Error != nil {
		t.Fatalf("list requests failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var requests []struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	json.Unmarshal(resp.Data, &requests)

	if len(requests) < 2 {
		t.Fatalf("expected at least 2 requests, got %d", len(requests))
	}

	if resp.Pagination == nil {
		t.Fatal("expected pagination metadata")
	}
	if resp.Pagination.Total < 2 {
		t.Fatalf("expected total >= 2, got %d", resp.Pagination.Total)
	}
}

func TestTTSGetRequest(t *testing.T) {
	token := register(t, "tts-get@test.com", "Password123!", "TTS Get", "TTS Org")

	createResp := doJSON(t, "POST", ttsURL+"/v1/tts/synthesize", map[string]string{
		"text": "Get request test.",
	}, token)
	if createResp.Error != nil {
		t.Fatalf("synthesize failed: %s", createResp.Error.Message)
	}

	var created struct {
		ID string `json:"id"`
	}
	json.Unmarshal(createResp.Data, &created)

	getResp := doJSON(t, "GET", ttsURL+"/v1/tts/requests/"+created.ID, nil, token)
	if getResp.Error != nil {
		t.Fatalf("get request failed: %s: %s", getResp.Error.Code, getResp.Error.Message)
	}

	var fetched struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Text   string `json:"text"`
	}
	json.Unmarshal(getResp.Data, &fetched)

	if fetched.ID != created.ID {
		t.Fatalf("expected ID %s, got %s", created.ID, fetched.ID)
	}
}
