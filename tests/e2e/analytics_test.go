package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestAnalyticsHealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", analyticsURL+"/healthz", "")
	if code != http.StatusOK {
		t.Fatalf("analytics healthz returned %d, want 200", code)
	}
}

func TestAnalyticsOverviewEmpty(t *testing.T) {
	email := fmt.Sprintf("analytics-empty-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Analytics Tester", "AnalyticsEmptyOrg")

	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/overview", nil, token)
	if resp.Error != nil {
		t.Fatalf("overview failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var overview struct {
		TotalJobs     int64   `json:"total_jobs"`
		CompletedJobs int64   `json:"completed_jobs"`
		FailedJobs    int64   `json:"failed_jobs"`
		SuccessRate   float64 `json:"success_rate"`
	}
	if err := json.Unmarshal(resp.Data, &overview); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}

	if overview.TotalJobs != 0 {
		t.Errorf("expected total_jobs=0 for new tenant, got %d", overview.TotalJobs)
	}
}

func TestAnalyticsDailyStats(t *testing.T) {
	email := fmt.Sprintf("analytics-daily-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Daily Tester", "AnalyticsDailyOrg")

	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	to := now.Format("2006-01-02")

	resp := doJSON(t, "GET", fmt.Sprintf("%s/v1/analytics/pipelines/daily?from=%s&to=%s", analyticsURL, from, to), nil, token)
	if resp.Error != nil {
		t.Fatalf("daily stats failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestAnalyticsStepPerformance(t *testing.T) {
	email := fmt.Sprintf("analytics-steps-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Steps Tester", "AnalyticsStepsOrg")

	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/steps", nil, token)
	if resp.Error != nil {
		t.Fatalf("step performance failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestAnalyticsTopErrors(t *testing.T) {
	email := fmt.Sprintf("analytics-errors-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Errors Tester", "AnalyticsErrorsOrg")

	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/errors?limit=5", nil, token)
	if resp.Error != nil {
		t.Fatalf("top errors failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestAnalyticsAfterJobCompletion(t *testing.T) {
	email := fmt.Sprintf("analytics-job-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Analytics Job Tester", "AnalyticsJobOrg")

	wavPath := createTestAudio(t, "analytics test audio")

	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
		"pipeline": "quick",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s — %s", uploadResp.Error.Code, uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)

	pipeline := pollPipeline(t, job.JobID, token, 120*time.Second)
	status, _ := pipeline["status"].(string)
	if status != "completed" {
		t.Fatalf("pipeline status=%s, want completed", status)
	}

	time.Sleep(3 * time.Second)

	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/overview", nil, token)
	if resp.Error != nil {
		t.Fatalf("overview after job failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var overview struct {
		TotalJobs     int64 `json:"total_jobs"`
		CompletedJobs int64 `json:"completed_jobs"`
	}
	if err := json.Unmarshal(resp.Data, &overview); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}

	if overview.TotalJobs < 1 {
		t.Errorf("expected total_jobs >= 1 after job completion, got %d", overview.TotalJobs)
	}
	if overview.CompletedJobs < 1 {
		t.Errorf("expected completed_jobs >= 1, got %d", overview.CompletedJobs)
	}

	// Also verify daily stats and step performance have data
	dailyResp := doJSON(t, "GET", analyticsURL+"/v1/analytics/pipelines/daily", nil, token)
	if dailyResp.Error != nil {
		t.Fatalf("daily stats after job failed: %s", dailyResp.Error.Message)
	}

	stepsResp := doJSON(t, "GET", analyticsURL+"/v1/analytics/steps", nil, token)
	if stepsResp.Error != nil {
		t.Fatalf("step performance after job failed: %s", stepsResp.Error.Message)
	}

	var steps []struct {
		StepName  string `json:"step_name"`
		TotalRuns int64  `json:"total_runs"`
	}
	json.Unmarshal(stepsResp.Data, &steps)
	if len(steps) == 0 {
		t.Error("expected step performance data after job completion, got empty")
	}
}

func TestAnalyticsNoAuth(t *testing.T) {
	req, err := http.NewRequest("GET", analyticsURL+"/v1/analytics/overview", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d", resp.StatusCode)
	}
}

func TestAnalyticsOverviewSuccessRate(t *testing.T) {
	email := fmt.Sprintf("analytics-rate-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Rate Tester", "AnalyticsRateOrg")

	wavPath := createTestAudio(t, "success rate test audio")

	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"language": "en",
		"pipeline": "quick",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s — %s", uploadResp.Error.Code, uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)

	pipeline := pollPipeline(t, job.JobID, token, 120*time.Second)
	pStatus, _ := pipeline["status"].(string)
	if pStatus != "completed" {
		t.Fatalf("pipeline status=%s, want completed", pStatus)
	}

	time.Sleep(3 * time.Second)

	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/overview", nil, token)
	if resp.Error != nil {
		t.Fatalf("overview failed: %s", resp.Error.Message)
	}

	var overview struct {
		TotalJobs     int64   `json:"total_jobs"`
		CompletedJobs int64   `json:"completed_jobs"`
		SuccessRate   float64 `json:"success_rate"`
		AvgDurationMs int64   `json:"avg_duration_ms"`
	}
	json.Unmarshal(resp.Data, &overview)

	if overview.SuccessRate <= 0 {
		t.Errorf("expected success_rate > 0 after completion, got %f", overview.SuccessRate)
	}
	if overview.AvgDurationMs <= 0 {
		t.Errorf("expected avg_duration_ms > 0 after completion, got %d", overview.AvgDurationMs)
	}
}

func TestAnalyticsDateRangeFilter(t *testing.T) {
	email := fmt.Sprintf("analytics-range-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Range Tester", "AnalyticsRangeOrg")

	// Query with a past range that should have no data for this new tenant
	resp := doJSON(t, "GET", analyticsURL+"/v1/analytics/overview?from=2020-01-01&to=2020-01-31", nil, token)
	if resp.Error != nil {
		t.Fatalf("overview with date range failed: %s", resp.Error.Message)
	}

	var overview struct {
		TotalJobs int64 `json:"total_jobs"`
	}
	json.Unmarshal(resp.Data, &overview)

	if overview.TotalJobs != 0 {
		t.Errorf("expected 0 jobs for past date range, got %d", overview.TotalJobs)
	}
}

func TestAnalyticsErrorsNoAuth(t *testing.T) {
	b, _ := json.Marshal(map[string]string{})
	req, err := http.NewRequest("GET", analyticsURL+"/v1/analytics/errors", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth on errors endpoint, got %d", resp.StatusCode)
	}
}
