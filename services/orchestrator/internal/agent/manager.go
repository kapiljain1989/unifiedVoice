package agent

import (
	"context"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
)

type AgentManager struct {
	routing  Agent
	recovery Agent
	quality  Agent
	logger   *zap.Logger
}

func NewAgentManager() *AgentManager {
	return &AgentManager{
		routing:  NewRoutingAgent(),
		recovery: NewRecoveryAgent(),
		quality:  NewQualityAgent(),
		logger:   observability.Logger().Named("agent-manager"),
	}
}

func (m *AgentManager) RouteStep(ctx context.Context, jobID, tenantID string, step domain.StepName, params map[string]string) *Decision {
	d := &Decision{
		JobID:    jobID,
		TenantID: tenantID,
		Step:     step,
		Params:   params,
	}

	result, err := m.routing.Execute(ctx, d)
	if err != nil {
		m.logger.Warn("routing agent error, using default",
			zap.String("job_id", jobID),
			zap.String("step", string(step)),
			zap.Error(err),
		)
		return d
	}

	m.logger.Info("routing decision",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
		zap.String("provider", result.Provider),
		zap.Float64("confidence", result.Confidence),
		zap.String("reason", result.Reason),
	)

	return result
}

func (m *AgentManager) HandleFailure(ctx context.Context, jobID, tenantID string, step domain.StepName, failedProvider string, params map[string]string) *Decision {
	d := &Decision{
		JobID:    jobID,
		TenantID: tenantID,
		Step:     step,
		Provider: failedProvider,
		Params:   params,
	}

	result, err := m.recovery.Execute(ctx, d)
	if err != nil {
		m.logger.Warn("recovery agent error",
			zap.String("job_id", jobID),
			zap.String("step", string(step)),
			zap.Error(err),
		)
		return &Decision{Action: ActionSkip, Reason: "recovery agent error"}
	}

	m.logger.Info("recovery decision",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
		zap.String("action", string(result.Action)),
		zap.String("provider", result.Provider),
		zap.String("reason", result.Reason),
	)

	return result
}

func (m *AgentManager) CheckQuality(ctx context.Context, jobID, tenantID string, step domain.StepName, params map[string]string) *Decision {
	d := &Decision{
		JobID:    jobID,
		TenantID: tenantID,
		Step:     step,
		Params:   params,
	}

	result, err := m.quality.Execute(ctx, d)
	if err != nil {
		m.logger.Warn("quality agent error, accepting result",
			zap.String("job_id", jobID),
			zap.String("step", string(step)),
			zap.Error(err),
		)
		return &Decision{Action: ActionAccept, Reason: "quality agent error, accepting by default"}
	}

	if result.Action != ActionAccept {
		m.logger.Info("quality concern",
			zap.String("job_id", jobID),
			zap.String("step", string(step)),
			zap.String("action", string(result.Action)),
			zap.String("reason", result.Reason),
		)
	}

	return result
}
