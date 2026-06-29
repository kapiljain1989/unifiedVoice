package agent

import (
	"context"

	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

type Agent interface {
	Name() string
	Execute(ctx context.Context, decision *Decision) (*Decision, error)
}

type Decision struct {
	JobID      string
	TenantID   string
	Step       domain.StepName
	Action     Action
	Provider   string
	Params     map[string]string
	Confidence float64
	Reason     string
}

type Action string

const (
	ActionRoute   Action = "route"
	ActionRetry   Action = "retry"
	ActionReject  Action = "reject"
	ActionAccept  Action = "accept"
	ActionSkip    Action = "skip"
)
