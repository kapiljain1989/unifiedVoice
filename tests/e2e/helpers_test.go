package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"
)

var (
	authURL          = envOr("AUTH_URL", "http://localhost:8081")
	ingestionURL     = envOr("INGESTION_URL", "http://localhost:8082")
	orchestratorURL  = envOr("ORCHESTRATOR_URL", "http://localhost:8083")
	transcriptURL    = envOr("TRANSCRIPT_URL", "http://localhost:8086")
	langdetectURL    = envOr("LANGDETECT_URL", "http://localhost:8087")
	diarizationURL   = envOr("DIARIZATION_URL", "http://localhost:8088")
	translationURL   = envOr("TRANSLATION_URL", "http://localhost:8089")
	notificationURL  = envOr("NOTIFICATION_URL", "http://localhost:8090")
	streamingSTTURL  = envOr("STREAMING_STT_URL", "http://localhost:8091")
	billingURL       = envOr("BILLING_URL", "http://localhost:8092")
	analyticsURL     = envOr("ANALYTICS_URL", "http://localhost:8093")
	adminURL         = envOr("ADMIN_URL", "http://localhost:8094")
	ttsURL           = envOr("TTS_URL", "http://localhost:8095")
	agentEngineURL   = envOr("AGENT_ENGINE_URL", "http://localhost:8097")
	ragflowURL       = envOr("RAGFLOW_URL", "http://localhost:9380")
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type apiResponse struct {
	Data       json.RawMessage `json:"data"`
	Error      *apiError       `json:"error"`
	Meta       json.RawMessage `json:"meta"`
	Pagination *pagination     `json:"pagination"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type pagination struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

func doJSON(t *testing.T, method, url string, body interface{}, token string) apiResponse {
	t.Helper()
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	var result apiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("unmarshal response from %s %s: %v\nbody: %s", method, url, err, string(respBody))
	}
	return result
}

func doUpload(t *testing.T, url string, filePath string, fields map[string]string, token string) apiResponse {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	f, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("open file %s: %v", filePath, err)
	}
	defer f.Close()

	part, err := writer.CreateFormFile("file", "test-audio.wav")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		t.Fatalf("copy file: %v", err)
	}

	for k, v := range fields {
		writer.WriteField(k, v)
	}
	writer.Close()

	req, err := http.NewRequest(http.MethodPost, url, &body)
	if err != nil {
		t.Fatalf("create upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("upload request: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read upload response: %v", err)
	}

	var result apiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("unmarshal upload response: %v\nbody: %s", err, string(respBody))
	}
	return result
}

func doRaw(t *testing.T, method, url, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func register(t *testing.T, email, password, fullName, orgName string) string {
	t.Helper()
	resp := doJSON(t, "POST", authURL+"/v1/auth/register", map[string]string{
		"email":             email,
		"password":          password,
		"full_name":         fullName,
		"organization_name": orgName,
	}, "")

	if resp.Error != nil {
		if resp.Error.Code == "CONFLICT" {
			return login(t, email, password)
		}
		t.Fatalf("register failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	return login(t, email, password)
}

func login(t *testing.T, email, password string) string {
	t.Helper()
	resp := doJSON(t, "POST", authURL+"/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "")

	if resp.Error != nil {
		t.Fatalf("login failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		AccessToken string `json:"access_token"`
	}
	json.Unmarshal(resp.Data, &data)
	if data.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return data.AccessToken
}

func pollPipeline(t *testing.T, jobID, token string, timeout time.Duration) map[string]interface{} {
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
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("pipeline %s did not complete within %v", jobID, timeout)
	return nil
}

func registerSuperAdmin(t *testing.T) string {
	t.Helper()
	email := fmt.Sprintf("superadmin-%d@test.com", time.Now().UnixNano())
	register(t, email, "SuperAdmin123!", "Super Admin", "Admin Org")

	dbUser := envOr("AUTH_DB_USER", "unifiedvoice")
	dbName := envOr("AUTH_DB_NAME", "unifiedvoice_auth")
	sql := fmt.Sprintf("UPDATE org_members SET role = 'super_admin' WHERE user_id = (SELECT user_id FROM users WHERE email = '%s')", email)

	var cmd *exec.Cmd
	if ns := os.Getenv("PG_K8S_NAMESPACE"); ns != "" {
		pgPod := envOr("PG_K8S_POD", "postgres-0")
		cmd = exec.Command("kubectl", "exec", "-n", ns, pgPod, "--", "psql", "-U", dbUser, "-d", dbName, "-c", sql)
	} else {
		pgContainer := envOr("PG_CONTAINER", "unifiedvoice-postgres-1")
		cmd = exec.Command("docker", "exec", pgContainer, "psql", "-U", dbUser, "-d", dbName, "-c", sql)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to set super_admin role: %v\n%s", err, string(out))
	}

	return login(t, email, "SuperAdmin123!")
}

func createTestAudio(t *testing.T, text string) string {
	t.Helper()
	ts := time.Now().UnixNano()
	aiffPath := fmt.Sprintf("/tmp/e2e-test-%d.aiff", ts)
	wavPath := fmt.Sprintf("/tmp/e2e-test-%d.wav", ts)

	if err := exec.Command("say", "-o", aiffPath, text).Run(); err != nil {
		t.Skipf("skipping: macOS 'say' not available: %v", err)
	}
	if err := exec.Command("ffmpeg", "-i", aiffPath, "-ar", "16000", "-ac", "1", wavPath, "-y").Run(); err != nil {
		os.Remove(aiffPath)
		t.Skipf("skipping: ffmpeg not available: %v", err)
	}

	t.Cleanup(func() {
		os.Remove(aiffPath)
		os.Remove(wavPath)
	})
	return wavPath
}
