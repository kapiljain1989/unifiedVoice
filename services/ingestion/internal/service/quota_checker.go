package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type QuotaChecker interface {
	CheckQuota(ctx context.Context, tenantID string) (bool, error)
}

type quotaCheckRequest struct {
	TenantID        string  `json:"tenant_id"`
	Resource        string  `json:"resource"`
	RequestedAmount float64 `json:"requested_amount"`
}

type quotaCheckResponse struct {
	Data struct {
		Allowed bool `json:"allowed"`
	} `json:"data"`
}

type httpQuotaChecker struct {
	billingURL string
	client     *http.Client
}

func NewHTTPQuotaChecker(billingURL string) QuotaChecker {
	return &httpQuotaChecker{
		billingURL: billingURL,
		client: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

func (c *httpQuotaChecker) CheckQuota(ctx context.Context, tenantID string) (bool, error) {
	body, err := json.Marshal(quotaCheckRequest{
		TenantID:        tenantID,
		Resource:        "stt_minutes",
		RequestedAmount: 1,
	})
	if err != nil {
		return true, fmt.Errorf("marshal request: %w", err)
	}

	url := c.billingURL + "/internal/v1/billing/check-quota"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return true, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return true, fmt.Errorf("billing service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return true, fmt.Errorf("billing returned status %d", resp.StatusCode)
	}

	var result quotaCheckResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return true, fmt.Errorf("decode response: %w", err)
	}

	return result.Data.Allowed, nil
}

type noopQuotaChecker struct{}

func NewNoopQuotaChecker() QuotaChecker {
	return &noopQuotaChecker{}
}

func (c *noopQuotaChecker) CheckQuota(_ context.Context, _ string) (bool, error) {
	return true, nil
}

func CheckQuotaFailOpen(ctx context.Context, checker QuotaChecker, tenantID string) bool {
	allowed, err := checker.CheckQuota(ctx, tenantID)
	if err != nil {
		logger := observability.ContextLogger(ctx)
		logger.Warn("quota check failed, allowing request (fail-open)", zap.Error(err))
		return true
	}
	return allowed
}
