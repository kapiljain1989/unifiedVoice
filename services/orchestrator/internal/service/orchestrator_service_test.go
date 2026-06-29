package service

import (
	"context"
	"testing"
	"time"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/repository"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type mockPipelineRepo struct {
	pipeline *domain.JobPipeline
	updated  *domain.JobPipeline
	createErr error
	getErr    error
	updateErr error
}

func (m *mockPipelineRepo) Create(ctx context.Context, p *domain.JobPipeline) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.pipeline = p
	p.CreatedAt = time.Now().Add(-5 * time.Minute)
	return nil
}

func (m *mockPipelineRepo) GetByID(ctx context.Context, tenantID, jobID string) (*domain.JobPipeline, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.pipeline, nil
}

func (m *mockPipelineRepo) Update(ctx context.Context, p *domain.JobPipeline) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.updated = p
	return nil
}

func (m *mockPipelineRepo) ListByTenant(ctx context.Context, tenantID string, filter repository.PipelineFilter) ([]domain.JobPipeline, int, error) {
	return nil, 0, nil
}

func (m *mockPipelineRepo) FindStalePipelines(ctx context.Context, updatedBefore time.Time) ([]domain.JobPipeline, error) {
	return nil, nil
}

type mockDispatcher struct {
	dispatched []dispatchCall
}

type dispatchCall struct {
	jobID    string
	tenantID string
	step     domain.StepName
}

func (m *mockDispatcher) Dispatch(ctx context.Context, jobID, tenantID string, step domain.StepName, params map[string]string) error {
	m.dispatched = append(m.dispatched, dispatchCall{jobID, tenantID, step})
	return nil
}

type mockLifecyclePublisher struct {
	events []*orchestratorv1.JobLifecycleEvent
}

func (m *mockLifecyclePublisher) PublishLifecycleEvent(ctx context.Context, event *orchestratorv1.JobLifecycleEvent) error {
	m.events = append(m.events, event)
	return nil
}

func newTestService() (*orchestratorService, *mockPipelineRepo, *mockDispatcher, *mockLifecyclePublisher) {
	repo := &mockPipelineRepo{}
	dispatcher := &mockDispatcher{}
	lifecycle := &mockLifecyclePublisher{}
	svc := NewOrchestratorService(repo, dispatcher, lifecycle, nil).(*orchestratorService)
	return svc, repo, dispatcher, lifecycle
}

func TestCompletePipeline_PublishesLifecycleEvent(t *testing.T) {
	svc, repo, _, lifecycle := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:    "job-1",
		TenantID: "tenant-1",
		Status:   domain.PipelineProcessing,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepSTT, Status: domain.StepCompleted},
		},
		CreatedAt: time.Now().Add(-5 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.completePipeline(ctx, pipeline)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineCompleted {
		t.Fatalf("expected status completed, got %s", pipeline.Status)
	}
	if pipeline.CompletedAt == nil {
		t.Fatal("expected CompletedAt to be set")
	}

	if len(lifecycle.events) != 1 {
		t.Fatalf("expected 1 lifecycle event, got %d", len(lifecycle.events))
	}
	event := lifecycle.events[0]
	if event.JobId != "job-1" {
		t.Fatalf("expected job_id job-1, got %s", event.JobId)
	}
	if event.Status != "completed" {
		t.Fatalf("expected status completed, got %s", event.Status)
	}
	if event.TenantId != "tenant-1" {
		t.Fatalf("expected tenant_id tenant-1, got %s", event.TenantId)
	}
	if event.ErrorMessage != "" {
		t.Fatalf("expected empty error_message, got %s", event.ErrorMessage)
	}
}

func TestHandleStepFailed_MaxRetries_PublishesFailedEvent(t *testing.T) {
	svc, repo, dispatcher, lifecycle := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:      "job-2",
		TenantID:   "tenant-1",
		Status:     domain.PipelineProcessing,
		RetryCount: 3,
		MaxRetries: 3,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepSTT, Status: domain.StepInProgress},
		},
		CreatedAt: time.Now().Add(-2 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepFailed(ctx, "job-2", "tenant-1", domain.StepSTT, "whisper timeout")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineFailed {
		t.Fatalf("expected pipeline failed, got %s", pipeline.Status)
	}

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("expected no dispatch after max retries")
	}

	if len(lifecycle.events) != 1 {
		t.Fatalf("expected 1 lifecycle event, got %d", len(lifecycle.events))
	}
	event := lifecycle.events[0]
	if event.Status != "failed" {
		t.Fatalf("expected status failed, got %s", event.Status)
	}
	if event.ErrorMessage != "whisper timeout" {
		t.Fatalf("expected error 'whisper timeout', got %s", event.ErrorMessage)
	}
}

func TestHandleStepFailed_WithRetriesRemaining_Retries(t *testing.T) {
	svc, repo, dispatcher, lifecycle := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:      "job-3",
		TenantID:   "tenant-1",
		Status:     domain.PipelineProcessing,
		RetryCount: 0,
		MaxRetries: 3,
		Steps: []domain.PipelineStep{
			{Step: domain.StepSTT, Status: domain.StepFailed, ErrorMessage: "timeout"},
		},
		CreatedAt: time.Now(),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepFailed(ctx, "job-3", "tenant-1", domain.StepSTT, "timeout")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.RetryCount != 1 {
		t.Fatalf("expected retry_count 1, got %d", pipeline.RetryCount)
	}
	if len(dispatcher.dispatched) != 1 {
		t.Fatalf("expected 1 dispatch for retry, got %d", len(dispatcher.dispatched))
	}
	if len(lifecycle.events) != 0 {
		t.Fatal("should not publish lifecycle event on retry")
	}
}

func TestCancelPipeline_PublishesCancelledEvent(t *testing.T) {
	svc, repo, _, lifecycle := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:    "job-4",
		TenantID: "tenant-1",
		Status:   domain.PipelineProcessing,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepSTT, Status: domain.StepPending},
		},
		CreatedAt: time.Now().Add(-1 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.CancelPipeline(ctx, "tenant-1", "job-4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineCancelled {
		t.Fatalf("expected cancelled, got %s", pipeline.Status)
	}

	for _, step := range pipeline.Steps {
		if step.Step == domain.StepSTT && step.Status != domain.StepSkipped {
			t.Fatalf("expected pending step to be skipped, got %s", step.Status)
		}
	}

	if len(lifecycle.events) != 1 {
		t.Fatalf("expected 1 lifecycle event, got %d", len(lifecycle.events))
	}
	if lifecycle.events[0].Status != "cancelled" {
		t.Fatalf("expected status cancelled, got %s", lifecycle.events[0].Status)
	}
}

func TestCancelPipeline_AlreadyCompleted_ReturnsError(t *testing.T) {
	svc, repo, _, _ := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:    "job-5",
		TenantID: "tenant-1",
		Status:   domain.PipelineCompleted,
	}
	repo.pipeline = pipeline

	err := svc.CancelPipeline(ctx, "tenant-1", "job-5")
	if err == nil {
		t.Fatal("expected error when cancelling completed pipeline")
	}
}

func TestHandleStepTimeout_OptionalStep_Skips(t *testing.T) {
	svc, repo, dispatcher, lifecycle := newTestService()
	ctx := context.Background()

	startedAt := time.Now().Add(-10 * time.Minute)
	pipeline := &domain.JobPipeline{
		JobID:    "job-timeout-1",
		TenantID: "tenant-1",
		Status:   domain.PipelineProcessing,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepLangDetect, Status: domain.StepCompleted},
			{Step: domain.StepSTT, Status: domain.StepCompleted},
			{Step: domain.StepLLMEnrichment, Status: domain.StepDispatched, StartedAt: &startedAt},
		},
		CurrentStep:    domain.StepLLMEnrichment,
		DispatchParams: map[string]string{"job_id": "job-timeout-1"},
		CreatedAt:      time.Now().Add(-15 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepTimeout(ctx, "job-timeout-1", "tenant-1", domain.StepLLMEnrichment)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineCompleted {
		t.Fatalf("expected pipeline completed after optional step skipped, got %s", pipeline.Status)
	}

	skipped := false
	for _, step := range pipeline.Steps {
		if step.Step == domain.StepLLMEnrichment {
			if step.Status != domain.StepSkipped {
				t.Fatalf("expected llm_enrichment to be skipped, got %s", step.Status)
			}
			skipped = true
		}
	}
	if !skipped {
		t.Fatal("llm_enrichment step not found")
	}

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("should not dispatch after last optional step skipped")
	}

	if len(lifecycle.events) != 1 {
		t.Fatalf("expected 1 lifecycle event, got %d", len(lifecycle.events))
	}
	if lifecycle.events[0].Status != "completed" {
		t.Fatalf("expected lifecycle status completed, got %s", lifecycle.events[0].Status)
	}
}

func TestHandleStepTimeout_RequiredStep_Fails(t *testing.T) {
	svc, repo, dispatcher, lifecycle := newTestService()
	ctx := context.Background()

	startedAt := time.Now().Add(-15 * time.Minute)
	pipeline := &domain.JobPipeline{
		JobID:    "job-timeout-2",
		TenantID: "tenant-1",
		Status:   domain.PipelineProcessing,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepSTT, Status: domain.StepDispatched, StartedAt: &startedAt},
		},
		CurrentStep: domain.StepSTT,
		RetryCount:  3,
		MaxRetries:  3,
		CreatedAt:   time.Now().Add(-20 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepTimeout(ctx, "job-timeout-2", "tenant-1", domain.StepSTT)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineFailed {
		t.Fatalf("expected pipeline failed for required step timeout, got %s", pipeline.Status)
	}

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("should not dispatch after required step timeout with max retries exhausted")
	}

	if len(lifecycle.events) != 1 {
		t.Fatalf("expected 1 lifecycle event, got %d", len(lifecycle.events))
	}
	if lifecycle.events[0].Status != "failed" {
		t.Fatalf("expected lifecycle status failed, got %s", lifecycle.events[0].Status)
	}
	if lifecycle.events[0].ErrorMessage != "step timed out" {
		t.Fatalf("expected error 'step timed out', got %s", lifecycle.events[0].ErrorMessage)
	}
}

func TestHandleStepTimeout_OptionalStep_AdvancesToNextStep(t *testing.T) {
	svc, repo, dispatcher, _ := newTestService()
	ctx := context.Background()

	startedAt := time.Now().Add(-10 * time.Minute)
	pipeline := &domain.JobPipeline{
		JobID:    "job-timeout-3",
		TenantID: "tenant-1",
		Status:   domain.PipelineProcessing,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepCompleted},
			{Step: domain.StepDiarization, Status: domain.StepDispatched, StartedAt: &startedAt},
			{Step: domain.StepTranslation, Status: domain.StepPending},
		},
		CurrentStep:    domain.StepDiarization,
		DispatchParams: map[string]string{"job_id": "job-timeout-3"},
		CreatedAt:      time.Now().Add(-15 * time.Minute),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepTimeout(ctx, "job-timeout-3", "tenant-1", domain.StepDiarization)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pipeline.Status != domain.PipelineProcessing {
		t.Fatalf("expected pipeline still processing, got %s", pipeline.Status)
	}

	for _, step := range pipeline.Steps {
		if step.Step == domain.StepDiarization && step.Status != domain.StepSkipped {
			t.Fatalf("expected diarization skipped, got %s", step.Status)
		}
	}

	if len(dispatcher.dispatched) != 1 {
		t.Fatalf("expected 1 dispatch for next step, got %d", len(dispatcher.dispatched))
	}
	if dispatcher.dispatched[0].step != domain.StepTranslation {
		t.Fatalf("expected dispatch for translation, got %s", dispatcher.dispatched[0].step)
	}
}

func TestHandleStepCompleted_CancelledPipeline_SkipsDispatch(t *testing.T) {
	svc, repo, dispatcher, lifecycle := newTestService()
	ctx := context.Background()

	pipeline := &domain.JobPipeline{
		JobID:    "job-6",
		TenantID: "tenant-1",
		Status:   domain.PipelineCancelled,
		Steps: []domain.PipelineStep{
			{Step: domain.StepPreprocessing, Status: domain.StepInProgress},
			{Step: domain.StepSTT, Status: domain.StepPending},
		},
		CreatedAt: time.Now(),
	}
	repo.pipeline = pipeline

	err := svc.HandleStepCompleted(ctx, "job-6", "tenant-1", domain.StepPreprocessing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("should not dispatch next step when pipeline is cancelled")
	}
	if len(lifecycle.events) != 0 {
		t.Fatal("should not publish lifecycle event for cancelled pipeline step completion")
	}
}
