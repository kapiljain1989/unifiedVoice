package observability

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type contextKey string

const tenantLogKey contextKey = "obs_tenant_id"

func ContextWithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantLogKey, tenantID)
}

// ContextLogger returns a logger enriched with trace_id, span_id, and tenant_id from context.
func ContextLogger(ctx context.Context) *zap.Logger {
	l := Logger()

	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		l = l.With(
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()),
		)
	}

	if tenantID, ok := ctx.Value(tenantLogKey).(string); ok && tenantID != "" {
		l = l.With(zap.String("tenant_id", tenantID))
	}

	return l
}
