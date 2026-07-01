package service

import (
	"context"
	"io"
	"time"

	"github.com/unifiedvoice/services/ingestion/internal/domain"
)

type IngestionService interface {
	UploadFile(ctx context.Context, req UploadRequest) (*UploadResponse, error)
	GetJob(ctx context.Context, tenantID, jobID string) (*domain.Job, error)
	ListJobs(ctx context.Context, tenantID string, filter ListFilter) ([]domain.Job, int, error)
	CancelJob(ctx context.Context, tenantID, jobID string) error
}

type UploadRequest struct {
	TenantID           string
	UserID             string
	File               io.Reader
	FileName           string
	FileSize           int64
	ContentType        string
	Language           string
	Pipeline           string
	Priority           string
	Provider           string
	Diarization        *bool
	ExpectedSpeakers   *int
	TranslationTargets []string
	CallbackURL        string
	Metadata           map[string]string
	RetentionDays      int
}

type UploadResponse struct {
	JobID         string     `json:"job_id"`
	Status        string     `json:"status"`
	FileName      string     `json:"file_name"`
	FileSizeBytes int64      `json:"file_size_bytes"`
	Pipeline      string     `json:"pipeline"`
	Priority      string     `json:"priority"`
	Provider      string     `json:"provider"`
	Language      string     `json:"language"`
	RetentionDays int        `json:"retention_days"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ListFilter struct {
	Status    *string
	Priority  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}
