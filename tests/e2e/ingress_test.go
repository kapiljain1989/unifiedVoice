package e2e

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIngressRouting(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"healthz", "GET", "/healthz", 200, "UP"},
		{"auth_register_get", "GET", "/v1/auth/register", 404, ""},
		{"auth_users_me", "GET", "/v1/users/me", 401, "UNAUTHORIZED"},
		{"jobs_no_auth", "GET", "/v1/jobs", 401, "UNAUTHORIZED"},
		{"pipelines_no_auth", "GET", "/v1/pipelines", 401, "UNAUTHORIZED"},
		{"transcripts_no_auth", "GET", "/v1/transcripts", 401, "UNAUTHORIZED"},
		{"webhooks_no_auth", "GET", "/v1/webhooks", 401, "UNAUTHORIZED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, body := doRaw(t, tt.method, "http://localhost"+tt.path, "")
			assert.Equal(t, tt.wantStatus, code, "path %s returned %d", tt.path, code)
			if tt.wantBody != "" {
				assert.Contains(t, body, tt.wantBody)
			}
		})
	}
}

func TestIngressCORS(t *testing.T) {
	paths := []string{
		"/v1/auth/login",
		"/v1/audio/upload",
		"/v1/pipelines",
		"/v1/transcripts",
		"/v1/webhooks",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req, err := http.NewRequest("OPTIONS", "http://localhost"+path, nil)
			require.NoError(t, err)
			req.Header.Set("Origin", "http://localhost:3000")
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")

			resp, err := httpClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, 204, resp.StatusCode, "CORS preflight should return 204")
			allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
			assert.True(t, allowOrigin == "http://localhost:3000" || allowOrigin == "*",
				"CORS should allow localhost origin, got: %s", allowOrigin)
			assert.Contains(t, resp.Header.Get("Access-Control-Allow-Methods"), "POST")
			assert.Contains(t, resp.Header.Get("Access-Control-Allow-Headers"), "Authorization")
			assert.Contains(t, resp.Header.Get("Access-Control-Expose-Headers"), "X-Request-Id")
		})
	}
}

func TestIngressWebSocket(t *testing.T) {
	token := register(t,
		fmt.Sprintf("e2e-ingress-ws-%d@test.com", time.Now().UnixNano()),
		testPassword, "Ingress WS", "IngressOrg",
	)

	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	conn, resp, err := dialer.Dial(
		"ws://localhost/v1/stream/stt?token="+token,
		nil,
	)
	require.NoError(t, err, "WebSocket upgrade through ingress should succeed")
	defer conn.Close()

	assert.Equal(t, 101, resp.StatusCode)

	err = conn.WriteJSON(map[string]interface{}{
		"language":    "en",
		"sample_rate": 16000,
		"encoding":    "pcm_s16le",
	})
	require.NoError(t, err)

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var msg map[string]interface{}
	err = conn.ReadJSON(&msg)
	require.NoError(t, err)
	assert.Equal(t, "session_started", msg["type"], "should receive session_started through ingress")

	conn.WriteJSON(map[string]string{"type": "end_of_stream"})
}

func TestIngressAuthenticatedRouting(t *testing.T) {
	token := register(t,
		fmt.Sprintf("e2e-ingress-route-%d@test.com", time.Now().UnixNano()),
		testPassword, "Ingress Route", "IngressOrg",
	)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"list_jobs", "GET", "/v1/jobs", 200},
		{"list_pipelines", "GET", "/v1/pipelines", 200},
		{"list_transcripts", "GET", "/v1/transcripts", 200},
		{"user_profile", "GET", "/v1/users/me", 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _ := doRaw(t, tt.method, "http://localhost"+tt.path, token)
			assert.Equal(t, tt.wantStatus, code)
		})
	}
}

