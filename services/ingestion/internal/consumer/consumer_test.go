package consumer

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/services/ingestion/internal/domain"
	"github.com/unifiedvoice/services/ingestion/internal/repository"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type mockJobRepo struct {
	completionCalls []completionCall
	updateErr       error
}

type completionCall struct {
	jobID        string
	status       domain.JobStatus
	errMsg       string
	transcriptID string
}

func (m *mockJobRepo) Create(ctx context.Context, job *domain.Job) error { return nil }
func (m *mockJobRepo) GetByID(ctx context.Context, tenantID, jobID string) (*domain.Job, error) {
	return nil, nil
}
func (m *mockJobRepo) UpdateStatus(ctx context.Context, jobID string, status domain.JobStatus, errMsg string) error {
	return nil
}
func (m *mockJobRepo) ListByTenant(ctx context.Context, tenantID string, filter repository.JobFilter) ([]domain.Job, int, error) {
	return nil, 0, nil
}
func (m *mockJobRepo) UpdateJobCompletion(ctx context.Context, jobID string, status domain.JobStatus, errMsg, transcriptID string) error {
	m.completionCalls = append(m.completionCalls, completionCall{jobID, status, errMsg, transcriptID})
	return m.updateErr
}

func newTestConsumer(repo *mockJobRepo) *LifecycleConsumer {
	return &LifecycleConsumer{
		jobRepo: repo,
		logger:  zap.NewNop(),
	}
}

func makeMessage(event *orchestratorv1.JobLifecycleEvent) kafka.Message {
	data, _ := proto.Marshal(event)
	return kafka.Message{
		Key:   event.JobId,
		Value: data,
	}
}

func TestHandleLifecycleEvent_Completed(t *testing.T) {
	repo := &mockJobRepo{}
	lc := newTestConsumer(repo)

	event := &orchestratorv1.JobLifecycleEvent{
		JobId:        "job-1",
		TenantId:     "tenant-1",
		Status:       "completed",
		TranscriptId: "transcript-abc",
		Timestamp:    timestamppb.Now(),
	}

	err := lc.handleLifecycleEvent(context.Background(), makeMessage(event))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repo.completionCalls) != 1 {
		t.Fatalf("expected 1 completion call, got %d", len(repo.completionCalls))
	}
	call := repo.completionCalls[0]
	if call.jobID != "job-1" {
		t.Fatalf("expected job_id job-1, got %s", call.jobID)
	}
	if call.status != domain.JobStatusCompleted {
		t.Fatalf("expected status completed, got %s", call.status)
	}
	if call.transcriptID != "transcript-abc" {
		t.Fatalf("expected transcript_id transcript-abc, got %s", call.transcriptID)
	}
	if call.errMsg != "" {
		t.Fatalf("expected empty error, got %s", call.errMsg)
	}
}

func TestHandleLifecycleEvent_Failed(t *testing.T) {
	repo := &mockJobRepo{}
	lc := newTestConsumer(repo)

	event := &orchestratorv1.JobLifecycleEvent{
		JobId:        "job-2",
		TenantId:     "tenant-1",
		Status:       "failed",
		ErrorMessage: "whisper crashed",
		Timestamp:    timestamppb.Now(),
	}

	err := lc.handleLifecycleEvent(context.Background(), makeMessage(event))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := repo.completionCalls[0]
	if call.status != domain.JobStatusFailed {
		t.Fatalf("expected status failed, got %s", call.status)
	}
	if call.errMsg != "whisper crashed" {
		t.Fatalf("expected error 'whisper crashed', got %s", call.errMsg)
	}
}

func TestHandleLifecycleEvent_Cancelled(t *testing.T) {
	repo := &mockJobRepo{}
	lc := newTestConsumer(repo)

	event := &orchestratorv1.JobLifecycleEvent{
		JobId:    "job-3",
		TenantId: "tenant-1",
		Status:   "cancelled",
		Timestamp: timestamppb.Now(),
	}

	err := lc.handleLifecycleEvent(context.Background(), makeMessage(event))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	call := repo.completionCalls[0]
	if call.status != domain.JobStatusCancelled {
		t.Fatalf("expected status cancelled, got %s", call.status)
	}
}

func TestHandleLifecycleEvent_UnknownStatus(t *testing.T) {
	repo := &mockJobRepo{}
	lc := newTestConsumer(repo)

	event := &orchestratorv1.JobLifecycleEvent{
		JobId:    "job-4",
		TenantId: "tenant-1",
		Status:   "unknown_status",
		Timestamp: timestamppb.Now(),
	}

	err := lc.handleLifecycleEvent(context.Background(), makeMessage(event))
	if err != nil {
		t.Fatalf("unexpected error for unknown status: %v", err)
	}

	if len(repo.completionCalls) != 0 {
		t.Fatal("should not call UpdateJobCompletion for unknown status")
	}
}

func TestHandleLifecycleEvent_InvalidProtobuf(t *testing.T) {
	repo := &mockJobRepo{}
	lc := newTestConsumer(repo)

	msg := kafka.Message{
		Key:   "job-5",
		Value: []byte("not valid protobuf"),
	}

	err := lc.handleLifecycleEvent(context.Background(), msg)
	if err == nil {
		t.Fatal("expected error for invalid protobuf")
	}
}
