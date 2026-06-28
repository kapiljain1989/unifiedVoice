package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestBillingHealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", billingURL+"/healthz", "")
	if code != http.StatusOK {
		t.Fatalf("billing healthz returned %d, want 200", code)
	}
}

func TestBillingGetPlan(t *testing.T) {
	email := fmt.Sprintf("billing-plan-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Billing Tester", "BillingOrg")

	resp := doJSON(t, "GET", billingURL+"/v1/billing/plan", nil, token)
	if resp.Error != nil {
		t.Fatalf("get plan failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var plan struct {
		PlanID string `json:"plan_id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(resp.Data, &plan); err != nil {
		t.Fatalf("unmarshal plan: %v", err)
	}

	if plan.PlanID != "free" {
		t.Errorf("expected plan_id=free, got %s", plan.PlanID)
	}
	if plan.Status != "active" {
		t.Errorf("expected status=active, got %s", plan.Status)
	}
}

func TestBillingGetUsage(t *testing.T) {
	email := fmt.Sprintf("billing-usage-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Usage Tester", "UsageOrg")

	resp := doJSON(t, "GET", billingURL+"/v1/billing/usage?period=current", nil, token)
	if resp.Error != nil {
		t.Fatalf("get usage failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var usage struct {
		Period string                 `json:"period"`
		PlanID string                 `json:"plan_id"`
		Usage  map[string]interface{} `json:"usage"`
	}
	if err := json.Unmarshal(resp.Data, &usage); err != nil {
		t.Fatalf("unmarshal usage: %v", err)
	}

	if usage.PlanID != "free" {
		t.Errorf("expected plan_id=free, got %s", usage.PlanID)
	}
	if usage.Period == "" {
		t.Error("expected non-empty period")
	}
}

func TestBillingGetQuota(t *testing.T) {
	email := fmt.Sprintf("billing-quota-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Quota Tester", "QuotaOrg")

	resp := doJSON(t, "GET", billingURL+"/v1/billing/quota", nil, token)
	if resp.Error != nil {
		t.Fatalf("get quota failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var quota struct {
		PlanID    string `json:"plan_id"`
		Period    string `json:"period"`
		Resources []struct {
			Resource  string  `json:"resource"`
			Used      float64 `json:"used"`
			Limit     float64 `json:"limit"`
			Remaining float64 `json:"remaining"`
			Percent   float64 `json:"percent"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(resp.Data, &quota); err != nil {
		t.Fatalf("unmarshal quota: %v", err)
	}

	if len(quota.Resources) == 0 {
		t.Fatal("expected at least one resource in quota")
	}

	foundSTT := false
	for _, r := range quota.Resources {
		if r.Resource == "stt_minutes" {
			foundSTT = true
			if r.Limit <= 0 {
				t.Errorf("expected positive STT limit, got %f", r.Limit)
			}
			if r.Used != 0 {
				t.Errorf("expected zero used for new tenant, got %f", r.Used)
			}
		}
	}
	if !foundSTT {
		t.Error("expected stt_minutes resource in quota")
	}
}

func TestBillingQuotaCheck(t *testing.T) {
	email := fmt.Sprintf("billing-check-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Check Tester", "CheckOrg")

	resp := doJSON(t, "GET", billingURL+"/v1/billing/quota", nil, token)
	if resp.Error != nil {
		t.Fatalf("get quota failed: %s", resp.Error.Message)
	}

	var quota struct {
		TenantID  string `json:"tenant_id"`
		Resources []struct {
			Resource  string  `json:"resource"`
			Remaining float64 `json:"remaining"`
			Limit     float64 `json:"limit"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(resp.Data, &quota); err != nil {
		t.Fatalf("unmarshal quota: %v", err)
	}

	if quota.TenantID == "" {
		t.Fatal("expected tenant_id in quota response")
	}

	foundAllowed := false
	for _, r := range quota.Resources {
		if r.Resource == "stt_minutes" {
			foundAllowed = true
			if r.Remaining <= 0 {
				t.Errorf("expected positive remaining quota, got %f", r.Remaining)
			}
			if r.Remaining != r.Limit {
				t.Errorf("expected remaining=limit for new tenant, got remaining=%f limit=%f", r.Remaining, r.Limit)
			}
		}
	}
	if !foundAllowed {
		t.Error("expected stt_minutes resource in quota response")
	}
}

func TestBillingUsageTracking(t *testing.T) {
	email := fmt.Sprintf("billing-track-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Track Tester", "TrackOrg")

	wavPath := createTestAudio(t, "billing usage tracking test")

	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"pipeline": "quick",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s — %s", uploadResp.Error.Code, uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)
	if job.JobID == "" {
		t.Fatal("empty job_id in upload response")
	}

	result := pollPipeline(t, job.JobID, token, 120*time.Second)
	status, _ := result["status"].(string)
	if status != "completed" {
		t.Fatalf("pipeline status=%s, want completed", status)
	}

	// Wait briefly for billing consumer to process the lifecycle event
	time.Sleep(3 * time.Second)

	usageResp := doJSON(t, "GET", billingURL+"/v1/billing/usage?period=current", nil, token)
	if usageResp.Error != nil {
		t.Fatalf("get usage failed: %s", usageResp.Error.Message)
	}

	var usage struct {
		Usage map[string]float64 `json:"usage"`
	}
	json.Unmarshal(usageResp.Data, &usage)

	sttUsed, ok := usage.Usage["stt_minutes"]
	if !ok {
		t.Fatal("expected stt_minutes in usage after completed job")
	}
	if sttUsed <= 0 {
		t.Errorf("expected positive stt_minutes usage, got %f", sttUsed)
	}
	t.Logf("recorded %.4f STT minutes after job completion", sttUsed)
}
