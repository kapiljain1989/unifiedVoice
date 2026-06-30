package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type RAGFlowProvisioner interface {
	ProvisionUser(ctx context.Context, tenantID, userID, email, fullName string) error
}

type httpRAGFlowProvisioner struct {
	baseURL string
	client  *http.Client
}

func NewHTTPRAGFlowProvisioner(agentEngineURL string) RAGFlowProvisioner {
	return &httpRAGFlowProvisioner{
		baseURL: agentEngineURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *httpRAGFlowProvisioner) ProvisionUser(ctx context.Context, tenantID, userID, email, fullName string) error {
	body, err := json.Marshal(map[string]string{
		"tenant_id": tenantID,
		"user_id":   userID,
		"email":     email,
		"full_name": fullName,
	})
	if err != nil {
		return fmt.Errorf("marshal provision request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/internal/v1/ragflow/provision-user", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create provision request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("provision request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("provision returned status %d", resp.StatusCode)
	}

	return nil
}
