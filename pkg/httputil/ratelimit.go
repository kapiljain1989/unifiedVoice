package httputil

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/pkg/cache"
	apperrors "github.com/unifiedvoice/pkg/errors"
)

func RateLimitMiddleware(c *cache.Cache, limit int, window time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		uc, ok := auth.FromGinContext(ctx)
		if !ok {
			ctx.Next()
			return
		}

		key := fmt.Sprintf("ratelimit:%s:%s:%d", uc.TenantID, ctx.FullPath(), int(window.Seconds()))
		count, err := c.Increment(ctx.Request.Context(), key, window)
		if err != nil {
			ctx.Next()
			return
		}

		remaining := int64(limit) - count
		if remaining < 0 {
			remaining = 0
		}

		resetAt := time.Now().Add(window).Unix()
		ctx.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		ctx.Header("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		ctx.Header("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))

		if count > int64(limit) {
			retryAfter := int(window.Seconds())
			ctx.Header("Retry-After", strconv.Itoa(retryAfter))
			Error(ctx, apperrors.RateLimited("rate limit exceeded"))
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
