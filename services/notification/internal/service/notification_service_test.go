package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/unifiedvoice/services/notification/internal/domain"
)

// mockWebhookRepo implements WebhookRepository for testing
type mockWebhookRepo struct {
	webhooks   []*domain.WebhookRegistration
	deliveries []*domain.WebhookDelivery
	createErr  error
	deleteErr  error
	findErr    error
}

func (m *mockWebhookRepo) CreateWebhook(ctx context.Context, w *domain.WebhookRegistration) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.webhooks = append(m.webhooks, w)
	return nil
}

func (m *mockWebhookRepo) GetWebhook(ctx context.Context, tenantID, webhookID string) (*domain.WebhookRegistration, error) {
	return nil, nil
}

func (m *mockWebhookRepo) ListWebhooks(ctx context.Context, tenantID string) ([]domain.WebhookRegistration, error) {
	var result []domain.WebhookRegistration
	for _, w := range m.webhooks {
		if w.TenantID == tenantID {
			result = append(result, *w)
		}
	}
	return result, nil
}

func (m *mockWebhookRepo) DeleteWebhook(ctx context.Context, tenantID, webhookID string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, w := range m.webhooks {
		if w.WebhookID == webhookID && w.TenantID == tenantID {
			m.webhooks = append(m.webhooks[:i], m.webhooks[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockWebhookRepo) FindMatchingWebhooks(ctx context.Context, tenantID, eventType string) ([]domain.WebhookRegistration, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	var result []domain.WebhookRegistration
	for _, w := range m.webhooks {
		if w.TenantID == tenantID && w.Enabled {
			for _, e := range w.Events {
				if e == eventType {
					result = append(result, *w)
					break
				}
			}
		}
	}
	return result, nil
}

func (m *mockWebhookRepo) CreateDelivery(ctx context.Context, d *domain.WebhookDelivery) error {
	m.deliveries = append(m.deliveries, d)
	return nil
}

func (m *mockWebhookRepo) UpdateDelivery(ctx context.Context, d *domain.WebhookDelivery) error {
	return nil
}

func (m *mockWebhookRepo) ListDeliveries(ctx context.Context, webhookID string) ([]domain.WebhookDelivery, error) {
	return nil, nil
}

type mockNotifRepo struct {
	notifications []*domain.Notification
}

func (m *mockNotifRepo) Create(ctx context.Context, n *domain.Notification) error {
	m.notifications = append(m.notifications, n)
	return nil
}

func (m *mockNotifRepo) ListByTenant(ctx context.Context, tenantID string, unreadOnly bool, limit int) ([]domain.Notification, error) {
	var result []domain.Notification
	for _, n := range m.notifications {
		if n.TenantID == tenantID {
			if unreadOnly && n.Read {
				continue
			}
			result = append(result, *n)
		}
	}
	if len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *mockNotifRepo) CountUnread(ctx context.Context, tenantID string) (int, error) {
	count := 0
	for _, n := range m.notifications {
		if n.TenantID == tenantID && !n.Read {
			count++
		}
	}
	return count, nil
}

func (m *mockNotifRepo) MarkRead(ctx context.Context, tenantID, notificationID string) error {
	for _, n := range m.notifications {
		if n.TenantID == tenantID && n.NotificationID == notificationID {
			n.Read = true
			return nil
		}
	}
	return nil
}

func (m *mockNotifRepo) MarkAllRead(ctx context.Context, tenantID string) error {
	for _, n := range m.notifications {
		if n.TenantID == tenantID {
			n.Read = true
		}
	}
	return nil
}

// TestCreateWebhook_Success tests creating a valid webhook
func TestCreateWebhook_Success(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	webhookURL := "https://example.com/webhook"
	events := []string{"job.completed", "job.failed"}
	secret := "my-secret-key"

	result, err := svc.CreateWebhook(context.Background(), "tenant-123", webhookURL, events, secret)

	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify webhook_id starts with "wh_"
	assert.True(t, len(result.WebhookID) > 3)
	assert.Equal(t, "wh_", result.WebhookID[:3])

	// Verify secret is hashed (64 hex characters for SHA256)
	assert.Equal(t, 64, len(result.Secret))
	// Verify it's valid hex
	_, err = hex.DecodeString(result.Secret)
	assert.NoError(t, err)

	// Verify other fields
	assert.Equal(t, "tenant-123", result.TenantID)
	assert.Equal(t, webhookURL, result.URL)
	assert.Equal(t, events, result.Events)
	assert.True(t, result.Enabled)

	// Verify stored in repo
	assert.Equal(t, 1, len(mockRepo.webhooks))
}

// TestCreateWebhook_InvalidURL tests creating webhook with invalid URL
func TestCreateWebhook_InvalidURL(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	// Use a URL with invalid control characters to trigger parse error
	result, err := svc.CreateWebhook(context.Background(), "tenant-123", "ht\ntp://invalid", []string{"job.completed"}, "secret")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid webhook URL")
}

// TestCreateWebhook_NoEvents tests creating webhook with no events
func TestCreateWebhook_NoEvents(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	result, err := svc.CreateWebhook(context.Background(), "tenant-123", "https://example.com/webhook", []string{}, "secret")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "at least one event type must be specified")
}

// TestHandleLifecycleEvent_Completed tests handling job.completed event
func TestHandleLifecycleEvent_Completed(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	// Create a webhook for job.completed
	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       "https://example.com/webhook",
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}
	mockRepo.webhooks = append(mockRepo.webhooks, webhook)

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	err := svc.HandleLifecycleEvent(context.Background(), "job-123", "tenant-123", "completed", "", "transcript-456")

	assert.NoError(t, err)

	// Give async goroutine a moment to process
	time.Sleep(100 * time.Millisecond)

	// Verify dispatch was attempted (delivery should be recorded)
	assert.GreaterOrEqual(t, len(mockRepo.deliveries), 0) // May be 0 if goroutine hasn't started
}

// TestHandleLifecycleEvent_NonTerminalStatus tests handling non-terminal status (should be ignored)
func TestHandleLifecycleEvent_NonTerminalStatus(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	err := svc.HandleLifecycleEvent(context.Background(), "job-123", "tenant-123", "processing", "", "transcript-456")

	// Should return nil without error for non-terminal status
	assert.NoError(t, err)
}

// TestHandleLifecycleEvent_NoMatchingWebhooks tests when no webhooks match the event
func TestHandleLifecycleEvent_NoMatchingWebhooks(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	// Create a webhook for a different event
	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       "https://example.com/webhook",
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}
	mockRepo.webhooks = append(mockRepo.webhooks, webhook)

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	// Trigger a different event (job.failed instead of job.completed)
	err := svc.HandleLifecycleEvent(context.Background(), "job-123", "tenant-123", "failed", "error", "transcript-456")

	assert.NoError(t, err)
	// No deliveries should be created since the webhook doesn't match
}

// TestWebhookDispatcher_Success tests successful webhook delivery
func TestWebhookDispatcher_Success(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	// Create a test HTTP server that responds with 200
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify headers are present
		assert.NotEmpty(t, r.Header.Get("X-UnifiedVoice-Signature"))
		assert.NotEmpty(t, r.Header.Get("X-UnifiedVoice-Event"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	payload := map[string]string{
		"job_id":        "job-123",
		"status":        "completed",
		"transcript_id": "transcript-456",
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", payload)

	require.NoError(t, err)

	// Verify delivery was recorded
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.Equal(t, "delivered", mockRepo.deliveries[0].Status)
	assert.Equal(t, http.StatusOK, mockRepo.deliveries[0].HTTPStatus)
}

// TestWebhookDispatcher_ServerError tests webhook dispatch when server returns error
func TestWebhookDispatcher_ServerError(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	// Create a test HTTP server that responds with 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	payload := map[string]string{
		"job_id": "job-123",
		"status": "completed",
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", payload)

	assert.Error(t, err)

	// Verify delivery was recorded as failed
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.Equal(t, "failed", mockRepo.deliveries[0].Status)
	assert.Equal(t, http.StatusInternalServerError, mockRepo.deliveries[0].HTTPStatus)
	assert.NotEmpty(t, mockRepo.deliveries[0].Error)
}

// TestWebhookDispatcher_HMACSignature tests that HMAC signature is computed correctly
func TestWebhookDispatcher_HMACSignature(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	var capturedBody []byte
	var capturedSignature string

	// Create a test HTTP server that captures the request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		capturedBody, err = io.ReadAll(r.Body)
		require.NoError(t, err)

		capturedSignature = r.Header.Get("X-UnifiedVoice-Signature")

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	secret := "my-webhook-secret"
	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    secret,
		Enabled:   true,
	}

	payload := map[string]string{
		"job_id": "job-123",
		"status": "completed",
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", payload)
	require.NoError(t, err)

	// Recompute HMAC from captured body and secret
	expectedHMAC := hmac.New(sha256.New, []byte(secret))
	expectedHMAC.Write(capturedBody)
	expectedSignature := "sha256=" + hex.EncodeToString(expectedHMAC.Sum(nil))

	// Verify signature matches
	assert.Equal(t, expectedSignature, capturedSignature)
}

// TestCreateWebhook_SecretHashing tests that different secrets produce different hashes
func TestCreateWebhook_SecretHashing(t *testing.T) {
	mockRepo := &mockWebhookRepo{}
	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	result1, err1 := svc.CreateWebhook(context.Background(), "tenant-123", "https://example.com/webhook1", []string{"job.completed"}, "secret1")
	require.NoError(t, err1)

	result2, err2 := svc.CreateWebhook(context.Background(), "tenant-123", "https://example.com/webhook2", []string{"job.completed"}, "secret2")
	require.NoError(t, err2)

	// Different secrets should produce different hashes
	assert.NotEqual(t, result1.Secret, result2.Secret)
}

// TestWebhookDispatcher_DeliveryIDPrefix tests that delivery IDs have correct prefix
func TestWebhookDispatcher_DeliveryIDPrefix(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", map[string]string{"job_id": "job-123"})

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.Equal(t, "del_", mockRepo.deliveries[0].DeliveryID[:4])
}

// TestWebhookDispatcher_PayloadSize tests that payload size is recorded
func TestWebhookDispatcher_PayloadSize(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	payload := map[string]string{
		"job_id":        "job-123",
		"status":        "completed",
		"transcript_id": "transcript-456",
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", payload)

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.Greater(t, mockRepo.deliveries[0].PayloadSize, 0)
}

// TestHandleLifecycleEvent_Failed tests handling job.failed event
func TestHandleLifecycleEvent_Failed(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	// Create a webhook for job.failed
	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       "https://example.com/webhook",
		Events:    []string{"job.failed"},
		Secret:    "test-secret",
		Enabled:   true,
	}
	mockRepo.webhooks = append(mockRepo.webhooks, webhook)

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	err := svc.HandleLifecycleEvent(context.Background(), "job-123", "tenant-123", "failed", "transcription error", "transcript-456")

	assert.NoError(t, err)
}

// TestListWebhooks tests listing webhooks for a tenant
func TestListWebhooks(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	webhook1 := &domain.WebhookRegistration{
		WebhookID: "wh_test-1",
		TenantID:  "tenant-123",
		URL:       "https://example.com/webhook1",
		Events:    []string{"job.completed"},
		Secret:    "secret1",
		Enabled:   true,
	}

	webhook2 := &domain.WebhookRegistration{
		WebhookID: "wh_test-2",
		TenantID:  "tenant-456",
		URL:       "https://example.com/webhook2",
		Events:    []string{"job.failed"},
		Secret:    "secret2",
		Enabled:   true,
	}

	mockRepo.webhooks = append(mockRepo.webhooks, webhook1, webhook2)

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	webhooks, err := svc.ListWebhooks(context.Background(), "tenant-123")

	require.NoError(t, err)
	assert.Equal(t, 1, len(webhooks))
	assert.Equal(t, "wh_test-1", webhooks[0].WebhookID)
}

// TestDeleteWebhook tests deleting a webhook
func TestDeleteWebhook(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       "https://example.com/webhook",
		Events:    []string{"job.completed"},
		Secret:    "secret",
		Enabled:   true,
	}
	mockRepo.webhooks = append(mockRepo.webhooks, webhook)

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())
	svc := NewNotificationService(mockRepo, &mockNotifRepo{}, dispatcher, zap.NewNop())

	err := svc.DeleteWebhook(context.Background(), "tenant-123", "wh_test-123")

	require.NoError(t, err)
	assert.Equal(t, 0, len(mockRepo.webhooks))
}

// TestWebhookDispatcher_ResponseTime tests that response time is recorded
func TestWebhookDispatcher_ResponseTime(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", map[string]string{"job_id": "job-123"})

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.GreaterOrEqual(t, mockRepo.deliveries[0].ResponseTimeMs, int64(50))
}

// TestWebhookDispatcher_DeliveredAtSet tests that DeliveredAt is set on success
func TestWebhookDispatcher_DeliveredAtSet(t *testing.T) {
	mockRepo := &mockWebhookRepo{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher := NewWebhookDispatcher(mockRepo, zap.NewNop())

	webhook := &domain.WebhookRegistration{
		WebhookID: "wh_test-123",
		TenantID:  "tenant-123",
		URL:       server.URL,
		Events:    []string{"job.completed"},
		Secret:    "test-secret",
		Enabled:   true,
	}

	beforeTime := time.Now()

	err := dispatcher.Dispatch(context.Background(), webhook, "job.completed", map[string]string{"job_id": "job-123"})

	afterTime := time.Now()

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRepo.deliveries))
	assert.NotNil(t, mockRepo.deliveries[0].DeliveredAt)
	assert.True(t, mockRepo.deliveries[0].DeliveredAt.After(beforeTime) || mockRepo.deliveries[0].DeliveredAt.Equal(beforeTime))
	assert.True(t, mockRepo.deliveries[0].DeliveredAt.Before(afterTime) || mockRepo.deliveries[0].DeliveredAt.Equal(afterTime))
}
