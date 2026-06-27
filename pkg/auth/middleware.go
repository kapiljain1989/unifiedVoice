package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// GinMiddleware validates JWT or API Key from the Authorization header.
// Depends on TokenValidator interface (Dependency Inversion), not a concrete type.
// Optionally accepts APIKeyValidator(s) for API key validation.
func GinMiddleware(jwtValidator TokenValidator, apiKeyValidators ...APIKeyValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			// Check for X-API-Key header as fallback
			header = c.GetHeader("X-API-Key")
			if header == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "missing authorization header"},
				})
				return
			}

			// X-API-Key header found, validate as API key
			if len(apiKeyValidators) == 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "api key authentication not supported"},
				})
				return
			}

			uc, err := apiKeyValidators[0].ValidateAPIKey(header)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired api key"},
				})
				return
			}

			c.Set(string(userContextKey), uc)
			c.Next()
			return
		}

		// Check Authorization header
		token := strings.TrimPrefix(header, "Bearer ")
		if token != header {
			// JWT format
			uc, err := jwtValidator.ValidateJWT(token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired token"},
				})
				return
			}

			c.Set(string(userContextKey), uc)
			c.Next()
			return
		}

		// Check for ApiKey format
		apiKey := strings.TrimPrefix(header, "ApiKey ")
		if apiKey != header {
			// ApiKey format found
			if len(apiKeyValidators) == 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "api key authentication not supported"},
				})
				return
			}

			uc, err := apiKeyValidators[0].ValidateAPIKey(apiKey)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired api key"},
				})
				return
			}

			c.Set(string(userContextKey), uc)
			c.Next()
			return
		}

		// No valid format found
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": gin.H{"code": "UNAUTHORIZED", "message": "invalid authorization format"},
		})
	}
}

// RequireRole returns middleware that enforces the user has one of the given roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		uc, exists := c.Get(string(userContextKey))
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "no user context"},
			})
			return
		}

		userCtx := uc.(*UserContext)
		for _, r := range userCtx.Roles {
			if _, ok := roleSet[r]; ok {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": gin.H{"code": "FORBIDDEN", "message": "insufficient role"},
		})
	}
}

// RequirePermission returns middleware that checks a specific permission.
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uc, exists := c.Get(string(userContextKey))
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "no user context"},
			})
			return
		}

		userCtx := uc.(*UserContext)
		if !userCtx.HasPermission(permission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "FORBIDDEN", "message": "missing permission: " + permission},
			})
			return
		}

		c.Next()
	}
}

// FromGinContext extracts UserContext from gin.Context (set by GinMiddleware).
func FromGinContext(c *gin.Context) (*UserContext, bool) {
	uc, exists := c.Get(string(userContextKey))
	if !exists {
		return nil, false
	}
	userCtx, ok := uc.(*UserContext)
	return userCtx, ok
}
