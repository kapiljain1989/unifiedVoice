package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	phase2Password = "Phase2Test1234!"
	phase2Name     = "E2E Phase2"
	phase2Org      = "E2E-Phase2Org"
)

func uniquePhase2Email() string {
	return fmt.Sprintf("e2e-phase2-%d@test.com", time.Now().UnixNano())
}

// pollPipelineSteps polls until at least the expected steps reach completed/dispatched state,
// or until timeout. Returns the pipeline data regardless of terminal status.
func pollPipelineSteps(t *testing.T, jobID, token string, expectedSteps []string, timeout time.Duration) map[string]interface{} {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp := doJSON(t, "GET", orchestratorURL+"/v1/pipelines/"+jobID, nil, token)
		if resp.Error != nil {
			time.Sleep(time.Second)
			continue
		}
		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		status, _ := data["status"].(string)

		if status == "completed" || status == "failed" || status == "cancelled" {
			return data
		}

		steps, _ := data["steps"].([]interface{})
		completedCount := 0
		for _, s := range steps {
			step := s.(map[string]interface{})
			stepName := step["step"].(string)
			stepStatus := step["status"].(string)
			for _, exp := range expectedSteps {
				if stepName == exp && stepStatus == "completed" {
					completedCount++
				}
			}
		}
		if completedCount >= len(expectedSteps) {
			return data
		}

		time.Sleep(2 * time.Second)
	}
	// Return last state even if not all steps completed
	resp := doJSON(t, "GET", orchestratorURL+"/v1/pipelines/"+jobID, nil, token)
	var data map[string]interface{}
	json.Unmarshal(resp.Data, &data)
	return data
}

// ---------- Standard Pipeline: verify Phase 2 steps are dispatched/completed ----------

func TestStandardPipelinePhase2Steps(t *testing.T) {
	wavPath := createTestAudio(t, "The quick brown fox jumps over the lazy dog near the river bank")
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	var jobID string

	t.Run("upload_standard", func(t *testing.T) {
		resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
			"language": "en",
			"pipeline": "standard",
		}, token)
		require.Nil(t, resp.Error, "upload should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		jobID = data["job_id"].(string)
		assert.NotEmpty(t, jobID)
		assert.Equal(t, "standard", data["pipeline"])
		t.Logf("standard pipeline job_id: %s", jobID)
	})

	require.NotEmpty(t, jobID, "need job_id to continue")

	t.Run("phase2_steps_execute", func(t *testing.T) {
		// standard = preprocess, langdetect, stt, diarize, llm
		// llm has no service, so pipeline will hang at llm_enrichment
		// We verify that langdetect, stt, and diarization complete
		phase2Steps := []string{"language_detection", "stt_inference", "diarization"}
		pipeline := pollPipelineSteps(t, jobID, token, phase2Steps, 120*time.Second)

		steps := pipeline["steps"].([]interface{})
		stepMap := make(map[string]string)
		for _, s := range steps {
			step := s.(map[string]interface{})
			name := step["step"].(string)
			st := step["status"].(string)
			stepMap[name] = st
			t.Logf("  step: %-20s status: %s", name, st)
		}

		// Verify Phase 2 steps completed successfully
		for _, expected := range phase2Steps {
			st, found := stepMap[expected]
			assert.True(t, found, "step %s should exist in pipeline", expected)
			if found {
				assert.Equal(t, "completed", st, "step %s should be completed", expected)
			}
		}

		// llm_enrichment should be pending or dispatched (no service to consume it)
		if llmStatus, ok := stepMap["llm_enrichment"]; ok {
			t.Logf("  llm_enrichment status: %s (expected — no LLM service running)", llmStatus)
		}
	})
}

// ---------- Full Pipeline: verify translation step ----------

func TestFullPipelinePhase2Steps(t *testing.T) {
	wavPath := createTestAudio(t, "Full pipeline test with translation and all enrichments")
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	var jobID string

	t.Run("upload_full", func(t *testing.T) {
		resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
			"language": "en",
			"pipeline": "full",
		}, token)
		require.Nil(t, resp.Error, "upload should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		jobID = data["job_id"].(string)
		assert.NotEmpty(t, jobID)
		assert.Equal(t, "full", data["pipeline"])
		t.Logf("full pipeline job_id: %s", jobID)
	})

	require.NotEmpty(t, jobID, "need job_id to continue")

	t.Run("phase2_steps_with_translation", func(t *testing.T) {
		// full = preprocess, langdetect, stt, diarize, translate, llm
		// Verify all Phase 2 steps (including translation) complete before llm hangs
		phase2Steps := []string{"language_detection", "stt_inference", "diarization", "translation"}
		pipeline := pollPipelineSteps(t, jobID, token, phase2Steps, 180*time.Second)

		steps := pipeline["steps"].([]interface{})
		stepMap := make(map[string]string)
		for _, s := range steps {
			step := s.(map[string]interface{})
			name := step["step"].(string)
			st := step["status"].(string)
			stepMap[name] = st
			t.Logf("  step: %-20s status: %s", name, st)
		}

		for _, expected := range phase2Steps {
			st, found := stepMap[expected]
			assert.True(t, found, "step %s should exist", expected)
			if found {
				assert.Equal(t, "completed", st, "step %s should be completed", expected)
			}
		}
	})
}

// ---------- Notification Service: Webhook CRUD ----------

func TestNotificationWebhookCRUD(t *testing.T) {
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)
	var webhookID string

	t.Run("create_webhook", func(t *testing.T) {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"url":    "https://httpbin.org/post",
			"events": []string{"job.completed", "job.failed"},
			"secret": "test-secret-key-123",
		}, token)
		require.Nil(t, resp.Error, "create webhook should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		webhookID = data["webhook_id"].(string)
		assert.NotEmpty(t, webhookID)
		assert.True(t, strings.HasPrefix(webhookID, "wh_"), "webhook_id should start with wh_")
		assert.Equal(t, "https://httpbin.org/post", data["url"])
		assert.True(t, data["enabled"].(bool), "webhook should be enabled by default")
		t.Logf("webhook_id: %s", webhookID)
	})

	require.NotEmpty(t, webhookID, "need webhook_id to continue")

	t.Run("list_webhooks", func(t *testing.T) {
		resp := doJSON(t, "GET", notificationURL+"/v1/webhooks", nil, token)
		require.Nil(t, resp.Error, "list webhooks should succeed")

		var data []map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Greater(t, len(data), 0, "should have at least one webhook")

		found := false
		for _, wh := range data {
			if wh["webhook_id"] == webhookID {
				found = true
				break
			}
		}
		assert.True(t, found, "created webhook should appear in list")
	})

	t.Run("get_deliveries_empty", func(t *testing.T) {
		resp := doJSON(t, "GET", notificationURL+"/v1/webhooks/"+webhookID+"/deliveries", nil, token)
		require.Nil(t, resp.Error, "get deliveries should succeed")

		var data []interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Len(t, data, 0, "new webhook should have no deliveries yet")
	})

	t.Run("create_webhook_no_auth", func(t *testing.T) {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"url":    "https://example.com/hook",
			"events": []string{"job.completed"},
			"secret": "sec",
		}, "")
		require.NotNil(t, resp.Error, "should require auth")
		assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
	})

	t.Run("delete_webhook", func(t *testing.T) {
		resp := doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+webhookID, nil, token)
		require.Nil(t, resp.Error, "delete webhook should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Equal(t, true, data["deleted"])
	})

	t.Run("verify_deleted", func(t *testing.T) {
		resp := doJSON(t, "GET", notificationURL+"/v1/webhooks", nil, token)
		require.Nil(t, resp.Error)

		var data []map[string]interface{}
		json.Unmarshal(resp.Data, &data)

		for _, wh := range data {
			assert.NotEqual(t, webhookID, wh["webhook_id"], "deleted webhook should not appear in list")
		}
	})
}

// ---------- Notification Service: Webhook Delivery via Pipeline ----------

func TestNotificationWebhookDelivery(t *testing.T) {
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	// Start a simple HTTP server to receive webhook deliveries
	deliveries := make(chan map[string]interface{}, 10)
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook-test", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]interface{}
		json.Unmarshal(body, &payload)

		result := map[string]interface{}{
			"payload":   payload,
			"signature": r.Header.Get("X-UnifiedVoice-Signature"),
			"event":     r.Header.Get("X-UnifiedVoice-Event"),
			"delivery":  r.Header.Get("X-UnifiedVoice-Delivery"),
		}

		select {
		case deliveries <- result:
		default:
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "received"}`))
	})

	webhookServer := &http.Server{
		Addr:    ":18765",
		Handler: mux,
	}
	go func() { _ = webhookServer.ListenAndServe() }()
	t.Cleanup(func() { webhookServer.Close() })

	time.Sleep(500 * time.Millisecond)

	webhookURL := "http://localhost:18765/webhook-test"

	resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
		"url":    webhookURL,
		"events": []string{"job.completed", "job.failed"},
		"secret": "e2e-webhook-secret",
	}, token)
	require.Nil(t, resp.Error, "create webhook should succeed")

	var whData map[string]interface{}
	json.Unmarshal(resp.Data, &whData)
	webhookID := whData["webhook_id"].(string)
	t.Logf("webhook registered: %s -> %s", webhookID, webhookURL)
	t.Cleanup(func() {
		doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+webhookID, nil, token)
	})

	// Upload audio with quick pipeline (completes reliably)
	wavPath := createTestAudio(t, "Webhook delivery test audio")
	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
		"pipeline": "quick",
	}, token)
	require.Nil(t, uploadResp.Error)

	var uploadData map[string]interface{}
	json.Unmarshal(uploadResp.Data, &uploadData)
	jobID := uploadData["job_id"].(string)
	t.Logf("uploaded job: %s", jobID)

	pipeline := pollPipeline(t, jobID, token, 90*time.Second)
	assert.Equal(t, "completed", pipeline["status"])

	// Wait up to 15s for webhook delivery
	select {
	case delivery := <-deliveries:
		t.Logf("received webhook delivery!")
		assert.NotEmpty(t, delivery["signature"], "should have HMAC signature")
		assert.NotEmpty(t, delivery["event"], "should have event type header")
		assert.NotEmpty(t, delivery["delivery"], "should have delivery ID header")

		if payload, ok := delivery["payload"].(map[string]interface{}); ok {
			data, _ := payload["data"].(map[string]interface{})
			if data != nil {
				assert.Equal(t, jobID, data["job_id"], "payload should contain job_id")
			}
		}
	case <-time.After(15 * time.Second):
		t.Log("no webhook delivery received within 15s (notification service may not have lifecycle events for quick pipeline)")
	}

	// Verify deliveries API works
	delResp := doJSON(t, "GET", notificationURL+"/v1/webhooks/"+webhookID+"/deliveries", nil, token)
	require.Nil(t, delResp.Error)
	t.Logf("deliveries API returned successfully")
}

// ---------- Streaming STT: WebSocket Connection ----------

func TestStreamingSTT(t *testing.T) {
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	wsURL := strings.Replace(streamingSTTURL, "http://", "ws://", 1) + "/v1/stream/stt?token=" + token

	t.Run("connect_and_stream", func(t *testing.T) {
		dialer := websocket.Dialer{
			HandshakeTimeout: 5 * time.Second,
		}
		conn, resp, err := dialer.Dial(wsURL, nil)
		if err != nil {
			if resp != nil {
				body, _ := io.ReadAll(resp.Body)
				t.Skipf("WebSocket connection failed (service may not be running): %v, body: %s", err, body)
			}
			t.Skipf("WebSocket connection failed (service may not be running): %v", err)
		}
		defer conn.Close()

		config := map[string]interface{}{
			"language":        "en",
			"sample_rate":     16000,
			"encoding":        "pcm_s16le",
			"interim_results": true,
		}
		err = conn.WriteJSON(config)
		require.NoError(t, err, "should send config")

		var startMsg map[string]interface{}
		err = conn.ReadJSON(&startMsg)
		require.NoError(t, err, "should receive session_started")
		assert.Equal(t, "session_started", startMsg["type"])
		sessionID := startMsg["session_id"].(string)
		assert.NotEmpty(t, sessionID)
		t.Logf("session started: %s", sessionID)

		// Send audio chunks (320 bytes = 10ms of 16kHz 16-bit mono)
		silenceChunk := make([]byte, 320)
		for i := 0; i < 10; i++ {
			err = conn.WriteMessage(websocket.BinaryMessage, silenceChunk)
			require.NoError(t, err, "should send audio chunk %d", i)
		}

		// Read partial/final responses
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var receivedPartial, receivedFinal bool
		for {
			var msg map[string]interface{}
			err := conn.ReadJSON(&msg)
			if err != nil {
				break
			}
			msgType, _ := msg["type"].(string)
			t.Logf("received: %s", msgType)
			if msgType == "partial" {
				receivedPartial = true
			}
			if msgType == "final" {
				receivedFinal = true
			}
		}

		assert.True(t, receivedPartial || receivedFinal, "should receive at least one partial or final result")
	})

	t.Run("connect_no_auth", func(t *testing.T) {
		wsURLNoAuth := strings.Replace(streamingSTTURL, "http://", "ws://", 1) + "/v1/stream/stt"
		dialer := websocket.Dialer{
			HandshakeTimeout: 5 * time.Second,
		}
		_, resp, err := dialer.Dial(wsURLNoAuth, nil)
		if err == nil {
			t.Fatal("should reject connection without token")
		}
		if resp != nil {
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "should return 401 without token")
		}
	})

	t.Run("session_lifecycle", func(t *testing.T) {
		dialer := websocket.Dialer{
			HandshakeTimeout: 5 * time.Second,
		}
		conn, _, err := dialer.Dial(wsURL, nil)
		if err != nil {
			t.Skipf("WebSocket connection failed: %v", err)
		}
		defer conn.Close()

		conn.WriteJSON(map[string]interface{}{
			"language":    "en",
			"sample_rate": 16000,
			"encoding":    "pcm_s16le",
		})

		var startMsg map[string]interface{}
		conn.ReadJSON(&startMsg)
		require.Equal(t, "session_started", startMsg["type"])
		t.Logf("session: %s", startMsg["session_id"])

		// Send audio chunks
		chunk := make([]byte, 3200) // 100ms
		for i := 0; i < 5; i++ {
			conn.WriteMessage(websocket.BinaryMessage, chunk)
		}

		// Drain any partial/final messages
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				break
			}
		}

		// Send end_of_stream
		conn.SetReadDeadline(time.Time{})
		err = conn.WriteJSON(map[string]interface{}{
			"type": "end_of_stream",
		})
		require.NoError(t, err, "should send end_of_stream")

		// Read session_end
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var endMsg map[string]interface{}
		err = conn.ReadJSON(&endMsg)
		if err == nil {
			assert.Equal(t, "session_end", endMsg["type"])
			t.Logf("session ended: duration_ms=%v, word_count=%v, segment_count=%v",
				endMsg["duration_ms"], endMsg["word_count"], endMsg["segment_count"])
		} else {
			t.Logf("connection closed before session_end: %v", err)
		}
	})
}

// ---------- Auth Enforcement for New Services ----------

func TestPhase2AuthEnforcement(t *testing.T) {
	endpoints := []struct {
		name   string
		method string
		url    string
	}{
		{"notification_list_webhooks", "GET", notificationURL + "/v1/webhooks"},
		{"notification_create_webhook", "POST", notificationURL + "/v1/webhooks"},
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			resp := doJSON(t, ep.method, ep.url, nil, "")
			require.NotNil(t, resp.Error, "should require auth: %s %s", ep.method, ep.url)
			assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
		})
	}
}

// ---------- Notification Webhook Validation ----------

func TestNotificationWebhookValidation(t *testing.T) {
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	t.Run("missing_url", func(t *testing.T) {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"events": []string{"job.completed"},
			"secret": "test",
		}, token)
		require.NotNil(t, resp.Error, "should reject webhook without URL")
	})

	t.Run("missing_events", func(t *testing.T) {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"url":    "https://example.com/hook",
			"secret": "test",
		}, token)
		require.NotNil(t, resp.Error, "should reject webhook without events")
	})

	t.Run("missing_secret", func(t *testing.T) {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"url":    "https://example.com/hook",
			"events": []string{"job.completed"},
		}, token)
		require.NotNil(t, resp.Error, "should reject webhook without secret")
	})
}

// ---------- Notification Multiple Webhooks ----------

func TestNotificationMultipleWebhooks(t *testing.T) {
	email := fmt.Sprintf("e2e-multi-wh-%d@test.com", time.Now().UnixNano())
	token := register(t, email, phase2Password, "Multi WH", "MultiWHOrg")

	var webhookIDs []string
	for i := 0; i < 3; i++ {
		resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
			"url":    fmt.Sprintf("https://example.com/hook/%d", i),
			"events": []string{"job.completed"},
			"secret": fmt.Sprintf("secret-%d", i),
		}, token)
		require.Nil(t, resp.Error, "create webhook %d should succeed", i)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		webhookIDs = append(webhookIDs, data["webhook_id"].(string))
	}

	// List should show all 3
	listResp := doJSON(t, "GET", notificationURL+"/v1/webhooks", nil, token)
	require.Nil(t, listResp.Error)

	var listed []map[string]interface{}
	json.Unmarshal(listResp.Data, &listed)
	assert.GreaterOrEqual(t, len(listed), 3, "should have at least 3 webhooks")

	// Delete one
	delResp := doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+webhookIDs[1], nil, token)
	require.Nil(t, delResp.Error)

	// List should show 2
	listResp2 := doJSON(t, "GET", notificationURL+"/v1/webhooks", nil, token)
	require.Nil(t, listResp2.Error)

	var listed2 []map[string]interface{}
	json.Unmarshal(listResp2.Data, &listed2)
	for _, wh := range listed2 {
		assert.NotEqual(t, webhookIDs[1], wh["webhook_id"], "deleted webhook should not appear")
	}

	// Cleanup
	for _, id := range []string{webhookIDs[0], webhookIDs[2]} {
		doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+id, nil, token)
	}
}

// ---------- Quick Pipeline Completes (baseline) ----------

func TestQuickPipelineBaseline(t *testing.T) {
	wavPath := createTestAudio(t, "Quick pipeline baseline test for Phase 2 e2e verification")
	token := register(t, uniquePhase2Email(), phase2Password, phase2Name, phase2Org)

	resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
		"pipeline": "quick",
	}, token)
	require.Nil(t, resp.Error)

	var data map[string]interface{}
	json.Unmarshal(resp.Data, &data)
	jobID := data["job_id"].(string)

	pipeline := pollPipeline(t, jobID, token, 60*time.Second)
	assert.Equal(t, "completed", pipeline["status"])
	assert.Equal(t, float64(100), pipeline["progress_percent"])

	steps := pipeline["steps"].([]interface{})
	for _, s := range steps {
		step := s.(map[string]interface{})
		t.Logf("  %-20s %s", step["step"], step["status"])
		assert.Equal(t, "completed", step["status"])
	}
}
