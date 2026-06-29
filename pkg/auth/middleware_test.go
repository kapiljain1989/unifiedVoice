package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type mockJWTValidator struct {
	returnUC  *UserContext
	returnErr error
}

func (m *mockJWTValidator) ValidateJWT(token string) (*UserContext, error) {
	if m.returnErr != nil {
		return nil, m.returnErr
	}
	return m.returnUC, nil
}

type mockAPIKeyValidator struct {
	returnUC  *UserContext
	returnErr error
}

func (m *mockAPIKeyValidator) ValidateAPIKey(key string) (*UserContext, error) {
	if m.returnErr != nil {
		return nil, m.returnErr
	}
	return m.returnUC, nil
}

func TestGinMiddleware_NoAuthHeader(t *testing.T) {
	jwt := &mockJWTValidator{}
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	r.Use(GinMiddleware(jwt))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED code, got %v", resp)
	}
}

func TestGinMiddleware_ValidBearerJWT(t *testing.T) {
	uc := &UserContext{UserID: "u1", TenantID: "t1", OrgID: "o1"}
	jwt := &mockJWTValidator{returnUC: uc}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	var capturedUC *UserContext
	r.Use(GinMiddleware(jwt))
	r.GET("/test", func(c *gin.Context) {
		uc, ok := FromGinContext(c)
		if ok {
			capturedUC = uc
		}
		c.Status(200)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if capturedUC == nil {
		t.Fatal("expected UserContext to be set")
	}
	if capturedUC.UserID != "u1" {
		t.Fatalf("expected user_id u1, got %s", capturedUC.UserID)
	}
}

func TestGinMiddleware_InvalidJWT(t *testing.T) {
	jwt := &mockJWTValidator{returnErr: fmt.Errorf("token expired")}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.Use(GinMiddleware(jwt))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestGinMiddleware_ApiKeyPrefix(t *testing.T) {
	uc := &UserContext{UserID: "u2", TenantID: "t2"}
	jwtVal := &mockJWTValidator{}
	apiVal := &mockAPIKeyValidator{returnUC: uc}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	var capturedUC *UserContext
	r.Use(GinMiddleware(jwtVal, apiVal))
	r.GET("/test", func(c *gin.Context) {
		uc, _ := FromGinContext(c)
		capturedUC = uc
		c.Status(200)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "ApiKey uv_k_testkey123")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if capturedUC == nil || capturedUC.UserID != "u2" {
		t.Fatal("expected UserContext with user_id u2")
	}
}

func TestGinMiddleware_XAPIKeyHeader(t *testing.T) {
	uc := &UserContext{UserID: "u3", TenantID: "t3"}
	jwtVal := &mockJWTValidator{}
	apiVal := &mockAPIKeyValidator{returnUC: uc}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	var capturedUC *UserContext
	r.Use(GinMiddleware(jwtVal, apiVal))
	r.GET("/test", func(c *gin.Context) {
		uc, _ := FromGinContext(c)
		capturedUC = uc
		c.Status(200)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-API-Key", "uv_k_myapikey")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if capturedUC == nil || capturedUC.UserID != "u3" {
		t.Fatal("expected UserContext with user_id u3")
	}
}

func TestGinMiddleware_ApiKeyNoValidator(t *testing.T) {
	jwtVal := &mockJWTValidator{}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.Use(GinMiddleware(jwtVal))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "ApiKey some-key")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when no API key validator, got %d", w.Code)
	}
}

func TestGinMiddleware_XAPIKeyNoValidator(t *testing.T) {
	jwtVal := &mockJWTValidator{}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.Use(GinMiddleware(jwtVal))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-API-Key", "some-key")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestGinMiddleware_InvalidApiKey(t *testing.T) {
	jwtVal := &mockJWTValidator{}
	apiVal := &mockAPIKeyValidator{returnErr: fmt.Errorf("revoked")}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.Use(GinMiddleware(jwtVal, apiVal))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "ApiKey revoked-key")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestGinMiddleware_InvalidAuthFormat(t *testing.T) {
	jwtVal := &mockJWTValidator{}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.Use(GinMiddleware(jwtVal))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for Basic auth, got %d", w.Code)
	}
}

func TestRequireRole_Allowed(t *testing.T) {
	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set(string(userContextKey), &UserContext{
			UserID: "u1", Roles: []string{"admin"},
		})
		c.Next()
	})
	r.Use(RequireRole("admin", "owner"))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRequireRole_Denied(t *testing.T) {
	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set(string(userContextKey), &UserContext{
			UserID: "u1", Roles: []string{"viewer"},
		})
		c.Next()
	})
	r.Use(RequireRole("admin", "owner"))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestRequirePermission_Allowed(t *testing.T) {
	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set(string(userContextKey), &UserContext{
			UserID: "u1", Permissions: []string{"api_key:manage", "transcript:read"},
		})
		c.Next()
	})
	r.Use(RequirePermission("api_key:manage"))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRequirePermission_Denied(t *testing.T) {
	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set(string(userContextKey), &UserContext{
			UserID: "u1", Permissions: []string{"transcript:read"},
		})
		c.Next()
	})
	r.Use(RequirePermission("api_key:manage"))
	r.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}
