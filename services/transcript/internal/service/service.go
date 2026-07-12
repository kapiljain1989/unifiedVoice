package service

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/transcript/internal/domain"
)

type SpeakerSegment struct {
	SpeakerID  string
	StartMs    int64
	EndMs      int64
	Confidence float32
}

type TranscriptService interface {
	Create(ctx context.Context, t *domain.Transcript) error
	GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error)
	GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error)
	GetTextByJobID(ctx context.Context, jobID string) (string, error)
	Update(ctx context.Context, tenantID, id string, req UpdateRequest) (*domain.Transcript, error)
	MergeSpeakers(ctx context.Context, tenantID, jobID string, speakers []SpeakerSegment) error
	List(ctx context.Context, tenantID string, filter ListFilter) ([]domain.Transcript, int, error)
	Search(ctx context.Context, tenantID string, filter SearchFilter) ([]domain.SearchResult, int, error)
	Export(ctx context.Context, tenantID, id, format string) ([]byte, string, error)
}

type UpdateRequest struct {
	FullText *string          `json:"full_text"`
	Segments []domain.Segment `json:"segments,omitempty"`
	Status   *string          `json:"status"`
}

type ListFilter struct {
	Status    *string
	Language  *string
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

type SearchFilter struct {
	Query    string
	Language *string
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}
