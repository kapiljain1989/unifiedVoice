package e2e

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testEmail    = "e2e-sprint5@test.com"
	testPassword = "Test1234!Secure"
	testName     = "E2E Sprint5"
	testOrg      = "E2E-TestOrg"
)

func TestHealthChecks(t *testing.T) {
	services := map[string]string{
		"auth":          authURL,
		"ingestion":     ingestionURL,
		"orchestrator":  orchestratorURL,
		"transcript":    transcriptURL,
		"langdetect":    langdetectURL,
		"diarization":   diarizationURL,
		"translation":   translationURL,
		"notification":  notificationURL,
		"streaming-stt": streamingSTTURL,
	}

	for name, url := range services {
		t.Run(name, func(t *testing.T) {
			code, body := doRaw(t, "GET", url+"/healthz", "")
			assert.Equal(t, 200, code, "health check failed for %s: %s", name, body)
			assert.Contains(t, body, "UP")
		})
	}
}

func TestAuthFlow(t *testing.T) {
	email := fmt.Sprintf("e2e-auth-%d@test.com", time.Now().UnixNano())

	t.Run("register", func(t *testing.T) {
		resp := doJSON(t, "POST", authURL+"/v1/auth/register", map[string]string{
			"email":             email,
			"password":          testPassword,
			"full_name":         "Auth Test",
			"organization_name": "AuthOrg",
		}, "")
		require.Nil(t, resp.Error, "register should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.NotEmpty(t, data["user_id"])
		assert.Equal(t, email, data["email"])
	})

	t.Run("login", func(t *testing.T) {
		resp := doJSON(t, "POST", authURL+"/v1/auth/login", map[string]string{
			"email":    email,
			"password": testPassword,
		}, "")
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.NotEmpty(t, data["access_token"])
		assert.NotEmpty(t, data["refresh_token"])
		assert.Equal(t, "Bearer", data["token_type"])
	})

	t.Run("login_wrong_password", func(t *testing.T) {
		resp := doJSON(t, "POST", authURL+"/v1/auth/login", map[string]string{
			"email":    email,
			"password": "WrongPass!",
		}, "")
		require.NotNil(t, resp.Error)
		assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
	})

	t.Run("profile", func(t *testing.T) {
		token := login(t, email, testPassword)
		resp := doJSON(t, "GET", authURL+"/v1/users/me", nil, token)
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Equal(t, email, data["email"])
	})

	t.Run("profile_no_auth", func(t *testing.T) {
		resp := doJSON(t, "GET", authURL+"/v1/users/me", nil, "")
		require.NotNil(t, resp.Error)
		assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
	})

	t.Run("refresh_token", func(t *testing.T) {
		loginResp := doJSON(t, "POST", authURL+"/v1/auth/login", map[string]string{
			"email":    email,
			"password": testPassword,
		}, "")
		require.Nil(t, loginResp.Error)

		var loginData map[string]interface{}
		json.Unmarshal(loginResp.Data, &loginData)
		refreshToken := loginData["refresh_token"].(string)

		resp := doJSON(t, "POST", authURL+"/v1/auth/refresh", map[string]string{
			"refresh_token": refreshToken,
		}, "")
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.NotEmpty(t, data["access_token"])
	})
}

func TestAuthEnforcement(t *testing.T) {
	endpoints := []struct {
		method string
		url    string
	}{
		{"GET", ingestionURL + "/v1/jobs"},
		{"GET", orchestratorURL + "/v1/pipelines"},
		{"GET", transcriptURL + "/v1/transcripts"},
	}

	for _, ep := range endpoints {
		t.Run(ep.method+"_"+ep.url, func(t *testing.T) {
			resp := doJSON(t, ep.method, ep.url, nil, "")
			require.NotNil(t, resp.Error, "should require auth: %s %s", ep.method, ep.url)
			assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
		})
	}
}

func TestFullPipeline(t *testing.T) {
	wavPath := createTestAudio(t, "The quick brown fox jumps over the lazy dog")
	token := register(t, testEmail, testPassword, testName, testOrg)

	var jobID string

	t.Run("upload_audio", func(t *testing.T) {
		resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
			"language": "en",
			"pipeline": "quick",
		}, token)
		require.Nil(t, resp.Error, "upload should succeed")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		jobID = data["job_id"].(string)
		assert.NotEmpty(t, jobID)
		assert.Equal(t, "queued", data["status"])
		assert.Equal(t, "quick", data["pipeline"])
		t.Logf("job_id: %s", jobID)
	})

	require.NotEmpty(t, jobID, "need job_id to continue")

	t.Run("pipeline_completes", func(t *testing.T) {
		pipeline := pollPipeline(t, jobID, token, 60*time.Second)
		assert.Equal(t, "completed", pipeline["status"])
		assert.Equal(t, float64(100), pipeline["progress_percent"])

		steps := pipeline["steps"].([]interface{})
		require.Len(t, steps, 3) // ingestion, preprocessing, stt_inference
		for _, s := range steps {
			step := s.(map[string]interface{})
			assert.Equal(t, "completed", step["status"], "step %s should be completed", step["step"])
		}
	})

	var transcriptID string

	t.Run("transcript_created", func(t *testing.T) {
		resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts/job/"+jobID, nil, token)
		require.Nil(t, resp.Error, "transcript should exist for job")

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		transcriptID = data["id"].(string)
		assert.NotEmpty(t, transcriptID)
		assert.Equal(t, jobID, data["job_id"])
		assert.Equal(t, "en", data["language"])
		assert.Equal(t, "draft", data["status"])
		assert.NotEmpty(t, data["full_text"], "should have transcribed text")

		wordCount := int(data["word_count"].(float64))
		assert.Greater(t, wordCount, 0, "should have words")
		t.Logf("transcript: %s (words: %d)", data["full_text"], wordCount)
	})

	require.NotEmpty(t, transcriptID, "need transcript_id to continue")

	t.Run("transcript_get_by_id", func(t *testing.T) {
		resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts/"+transcriptID, nil, token)
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Equal(t, transcriptID, data["id"])

		segments := data["segments"].([]interface{})
		assert.Greater(t, len(segments), 0, "should have segments")

		seg := segments[0].(map[string]interface{})
		words := seg["words"].([]interface{})
		assert.Greater(t, len(words), 0, "should have word timestamps")

		word := words[0].(map[string]interface{})
		assert.NotEmpty(t, word["word"])
		assert.NotNil(t, word["start_ms"])
		assert.NotNil(t, word["end_ms"])
	})

	t.Run("transcript_list", func(t *testing.T) {
		resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts", nil, token)
		require.Nil(t, resp.Error)
		require.NotNil(t, resp.Pagination)
		assert.Greater(t, resp.Pagination.Total, 0)

		var data []map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Greater(t, len(data), 0)
	})

	t.Run("transcript_update_status", func(t *testing.T) {
		resp := doJSON(t, "PUT", transcriptURL+"/v1/transcripts/"+transcriptID,
			map[string]string{"status": "finalized"}, token)
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Equal(t, "finalized", data["status"])
	})

	t.Run("transcript_update_text", func(t *testing.T) {
		newText := "Edited transcript text for testing."
		resp := doJSON(t, "PUT", transcriptURL+"/v1/transcripts/"+transcriptID,
			map[string]interface{}{"full_text": newText}, token)
		require.Nil(t, resp.Error)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		assert.Equal(t, newText, data["full_text"])
		assert.Equal(t, float64(5), data["word_count"])
	})

	t.Run("export_srt", func(t *testing.T) {
		code, body := doRaw(t, "GET",
			transcriptURL+"/v1/transcripts/"+transcriptID+"/export?format=srt", token)
		assert.Equal(t, 200, code)
		assert.Contains(t, body, "-->")
		assert.Contains(t, body, "1\n")
	})

	t.Run("export_vtt", func(t *testing.T) {
		code, body := doRaw(t, "GET",
			transcriptURL+"/v1/transcripts/"+transcriptID+"/export?format=vtt", token)
		assert.Equal(t, 200, code)
		assert.Contains(t, body, "WEBVTT")
		assert.Contains(t, body, "-->")
	})

	t.Run("export_txt", func(t *testing.T) {
		code, body := doRaw(t, "GET",
			transcriptURL+"/v1/transcripts/"+transcriptID+"/export?format=txt", token)
		assert.Equal(t, 200, code)
		assert.NotEmpty(t, strings.TrimSpace(body))
	})

	t.Run("export_json", func(t *testing.T) {
		code, body := doRaw(t, "GET",
			transcriptURL+"/v1/transcripts/"+transcriptID+"/export?format=json", token)
		assert.Equal(t, 200, code)
		var data map[string]interface{}
		err := json.Unmarshal([]byte(body), &data)
		require.NoError(t, err)
		assert.NotEmpty(t, data["id"])
	})
}

func TestUploadNoAuth(t *testing.T) {
	wavPath := createTestAudio(t, "test")
	resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
	}, "")
	require.NotNil(t, resp.Error)
	assert.Equal(t, "UNAUTHORIZED", resp.Error.Code)
}

func TestPipelineCancel(t *testing.T) {
	wavPath := createTestAudio(t, "Cancel test audio")
	token := register(t, testEmail, testPassword, testName, testOrg)

	resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
		"pipeline": "quick",
	}, token)
	require.Nil(t, resp.Error)

	var data map[string]interface{}
	json.Unmarshal(resp.Data, &data)
	jobID := data["job_id"].(string)

	time.Sleep(15 * time.Second)

	pipeline := pollPipeline(t, jobID, token, 60*time.Second)
	status := pipeline["status"].(string)

	if status == "processing" {
		cancelResp := doJSON(t, "DELETE", orchestratorURL+"/v1/pipelines/"+jobID, nil, token)
		require.Nil(t, cancelResp.Error)

		var cancelData map[string]interface{}
		json.Unmarshal(cancelResp.Data, &cancelData)
		assert.Equal(t, "cancelled", cancelData["status"])
	} else {
		t.Logf("pipeline already %s, skipping cancel test", status)
	}
}

func TestPipelineList(t *testing.T) {
	token := register(t, testEmail, testPassword, testName, testOrg)

	resp := doJSON(t, "GET", orchestratorURL+"/v1/pipelines", nil, token)
	require.Nil(t, resp.Error)
	require.NotNil(t, resp.Pagination)

	var data []map[string]interface{}
	json.Unmarshal(resp.Data, &data)
	assert.Greater(t, len(data), 0, "should have at least one pipeline")

	for _, p := range data {
		assert.NotEmpty(t, p["job_id"])
		assert.NotEmpty(t, p["status"])
	}
}

func TestJobList(t *testing.T) {
	token := register(t, testEmail, testPassword, testName, testOrg)

	resp := doJSON(t, "GET", ingestionURL+"/v1/jobs", nil, token)
	require.Nil(t, resp.Error)
	require.NotNil(t, resp.Pagination)
}

func TestTranscriptNotFound(t *testing.T) {
	token := register(t, testEmail, testPassword, testName, testOrg)

	resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts/nonexistent-id", nil, token)
	require.NotNil(t, resp.Error)
	assert.Equal(t, "NOT_FOUND", resp.Error.Code)
}
