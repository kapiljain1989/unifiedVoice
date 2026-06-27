package tenant

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
)

type contextKey string

const tenantKey contextKey = "tenant_id"

func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey, tenantID)
}

func FromContext(ctx context.Context) (string, error) {
	tenantID, ok := ctx.Value(tenantKey).(string)
	if !ok || tenantID == "" {
		return "", fmt.Errorf("tenant_id not found in context")
	}
	return tenantID, nil
}

// GinMiddleware extracts tenant_id from the authenticated user context
// and injects it into both gin.Context and the request context.
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		uc, ok := auth.FromGinContext(c)
		if !ok || uc.TenantID == "" {
			c.Next()
			return
		}

		c.Set(string(tenantKey), uc.TenantID)
		ctx := WithTenantID(c.Request.Context(), uc.TenantID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
