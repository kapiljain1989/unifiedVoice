package main

import (
	"context"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	db             *sql.DB
	jwtSecret      []byte
	rsaPublicKey   *rsa.PublicKey
	unifiedVoice   bool
}

type UserClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TenantID string `json:"tenant_id,omitempty"`
	OrgID    string `json:"org_id,omitempty"`
	Exp      int64  `json:"exp"`
}

func NewAuthHandler(db *sql.DB, secret string) *AuthHandler {
	if secret == "" {
		secret = "voiceagent-default-secret-change-in-production"
		slog.Warn("JWT_SECRET not set — using insecure default. Set JWT_SECRET env var for production.")
	}
	ah := &AuthHandler{
		db:        db,
		jwtSecret: []byte(secret),
	}

	if os.Getenv("UNIFIED_VOICE_AUTH") == "true" {
		ah.unifiedVoice = true
		keyPath := envOr("JWT_PUBLIC_KEY_PATH", "/keys/jwt-public.pem")
		pubKey, err := loadRSAPublicKey(keyPath)
		if err != nil {
			slog.Error("failed to load RSA public key — RS256 auth disabled", "path", keyPath, "err", err)
		} else {
			ah.rsaPublicKey = pubKey
			slog.Info("unified voice RS256 auth enabled", "key", keyPath)
		}
	}

	if !ah.unifiedVoice && db != nil {
		ah.initDB()
		if os.Getenv("ENVIRONMENT") != "production" {
			ah.seedDefaultUser()
		}
	}
	return ah
}

func loadRSAPublicKey(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading key file: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in %s", path)
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing public key: %w", err)
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("key is not RSA")
	}
	return rsaPub, nil
}

func (ah *AuthHandler) initDB() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ah.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT DEFAULT 'admin',
			api_key TEXT UNIQUE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
}

func (ah *AuthHandler) seedDefaultUser() {
	var count int
	ah.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		hash := hashPassword("admin")
		apiKey := generateAPIKey("admin")
		ah.db.Exec("INSERT INTO users (username, password_hash, role, api_key) VALUES ($1, $2, $3, $4)",
			"admin", hash, "admin", apiKey)
		slog.Info("default user created", "username", "admin")
	}
}

func (ah *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	if !ah.unifiedVoice {
		mux.HandleFunc("/api/auth/login", ah.handleLogin)
		mux.HandleFunc("/api/auth/me", ah.handleMe)
		mux.HandleFunc("/api/auth/users", ah.handleUsers)
		mux.HandleFunc("/api/auth/apikey", ah.handleAPIKey)
	}
}

// -------------------------------------------------------------------
// RS256 token validation (UnifiedVoice JWTs)
// -------------------------------------------------------------------

func (ah *AuthHandler) validateRS256Token(tokenString string) *UserClaims {
	if ah.rsaPublicKey == nil {
		return nil
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return ah.rsaPublicKey, nil
	}, jwt.WithExpirationRequired())
	if err != nil {
		return nil
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil
	}

	claims := &UserClaims{
		UserID:   claimStr(mapClaims, "sub"),
		TenantID: claimStr(mapClaims, "tenant_id"),
		OrgID:    claimStr(mapClaims, "org_id"),
	}

	if roles, ok := mapClaims["roles"].([]interface{}); ok && len(roles) > 0 {
		if r, ok := roles[0].(string); ok {
			claims.Role = r
		}
	}
	if claims.Role == "" {
		claims.Role = "agent"
	}

	if exp, ok := mapClaims["exp"].(float64); ok {
		claims.Exp = int64(exp)
	}

	return claims
}

func claimStr(m jwt.MapClaims, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// -------------------------------------------------------------------
// Login endpoint (standalone mode only)
// -------------------------------------------------------------------

func (ah *AuthHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password required"})
		return
	}

	var userID, storedHash, role string
	var err error

	if ah.db != nil {
		err = ah.db.QueryRow("SELECT id, password_hash, role FROM users WHERE username = $1", req.Username).
			Scan(&userID, &storedHash, &role)
	} else {
		if req.Username == "admin" && req.Password == "admin" {
			userID = "default"
			storedHash = hashPassword("admin")
			role = "admin"
		} else {
			err = fmt.Errorf("invalid credentials")
		}
	}

	if err != nil || hashPassword(req.Password) != storedHash {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	token := ah.generateToken(UserClaims{
		UserID:   userID,
		Username: req.Username,
		Role:     role,
		Exp:      time.Now().Add(24 * time.Hour).Unix(),
	})

	writeJSON(w, http.StatusOK, map[string]string{
		"token":    token,
		"username": req.Username,
		"role":     role,
	})
}

func (ah *AuthHandler) handleMe(w http.ResponseWriter, r *http.Request) {
	claims := getClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}
	writeJSON(w, http.StatusOK, claims)
}

func (ah *AuthHandler) handleUsers(w http.ResponseWriter, r *http.Request) {
	claims := getClaimsFromContext(r.Context())
	if claims == nil || claims.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin only"})
		return
	}

	switch r.Method {
	case "GET":
		if ah.db == nil {
			writeJSON(w, http.StatusOK, []map[string]string{{"username": "admin", "role": "admin"}})
			return
		}
		rows, _ := ah.db.Query("SELECT id, username, role, created_at FROM users ORDER BY created_at")
		defer rows.Close()
		var users []map[string]any
		for rows.Next() {
			var id, username, role string
			var createdAt time.Time
			rows.Scan(&id, &username, &role, &createdAt)
			users = append(users, map[string]any{"id": id, "username": username, "role": role, "created_at": createdAt})
		}
		if users == nil {
			users = []map[string]any{}
		}
		writeJSON(w, http.StatusOK, users)

	case "POST":
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Role == "" {
			req.Role = "agent"
		}
		if ah.db != nil {
			apiKey := generateAPIKey(req.Username)
			ah.db.Exec("INSERT INTO users (username, password_hash, role, api_key) VALUES ($1,$2,$3,$4)",
				req.Username, hashPassword(req.Password), req.Role, apiKey)
			writeJSON(w, http.StatusCreated, map[string]string{"status": "created", "api_key": apiKey})
		} else {
			writeJSON(w, http.StatusOK, map[string]string{"status": "created (no db)"})
		}

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (ah *AuthHandler) handleAPIKey(w http.ResponseWriter, r *http.Request) {
	claims := getClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}
	if ah.db == nil {
		writeJSON(w, http.StatusOK, map[string]string{"api_key": "no-db-mode"})
		return
	}
	var apiKey string
	ah.db.QueryRow("SELECT api_key FROM users WHERE username = $1", claims.Username).Scan(&apiKey)
	writeJSON(w, http.StatusOK, map[string]string{"api_key": apiKey})
}

// -------------------------------------------------------------------
// HMAC JWT token generation and validation (standalone mode)
// -------------------------------------------------------------------

func (ah *AuthHandler) generateToken(claims UserClaims) string {
	payload, _ := json.Marshal(claims)
	signature := ah.sign(payload)
	return hex.EncodeToString(payload) + "." + signature
}

func (ah *AuthHandler) validateHMACToken(token string) *UserClaims {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil
	}

	payload, err := hex.DecodeString(parts[0])
	if err != nil {
		return nil
	}

	expectedSig := ah.sign(payload)
	if parts[1] != expectedSig {
		return nil
	}

	var claims UserClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil
	}

	if time.Now().Unix() > claims.Exp {
		return nil
	}

	return &claims
}

func (ah *AuthHandler) validateToken(token string) *UserClaims {
	if ah.unifiedVoice {
		return ah.validateRS256Token(token)
	}
	return ah.validateHMACToken(token)
}

func (ah *AuthHandler) sign(data []byte) string {
	h := hmac.New(sha256.New, ah.jwtSecret)
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// -------------------------------------------------------------------
// Auth middleware
// -------------------------------------------------------------------

func (ah *AuthHandler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if path == "/healthz" || strings.HasSuffix(path, "/healthz") ||
			path == "/metrics" || strings.HasSuffix(path, "/metrics") ||
			path == "/api/auth/login" ||
			path == "/call" || path == "/v1/gateway/call" ||
			path == "/ws" || path == "/siprec" || path == "/siprec/events" ||
			strings.HasPrefix(path, "/_next") || path == "/favicon.ico" {
			next.ServeHTTP(w, r)
			return
		}

		// Check API key first (standalone mode only)
		if !ah.unifiedVoice {
			apiKey := r.Header.Get("X-API-Key")
			if apiKey != "" && ah.db != nil {
				var username, role string
				err := ah.db.QueryRow("SELECT username, role FROM users WHERE api_key = $1", apiKey).Scan(&username, &role)
				if err == nil {
					claims := &UserClaims{Username: username, Role: role}
					ctx := context.WithValue(r.Context(), claimsKey, claims)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
		}

		authHeader := r.Header.Get("Authorization")
		token := ""
		if authHeader != "" {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		} else if qToken := r.URL.Query().Get("token"); qToken != "" {
			token = qToken
		}

		if token == "" {
			if !ah.unifiedVoice && envOr("AUTH_ENABLED", "") != "true" {
				next.ServeHTTP(w, r)
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}

		claims := ah.validateToken(token)
		if claims == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type contextKey string

const claimsKey contextKey = "user_claims"

func getClaimsFromContext(ctx context.Context) *UserClaims {
	claims, _ := ctx.Value(claimsKey).(*UserClaims)
	return claims
}

func getTenantIDFromContext(ctx context.Context) string {
	claims := getClaimsFromContext(ctx)
	if claims != nil && claims.TenantID != "" {
		return claims.TenantID
	}
	return ""
}

// -------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------

func hashPassword(password string) string {
	h := sha256.Sum256([]byte("voiceagent:" + password))
	return hex.EncodeToString(h[:])
}

func generateAPIKey(username string) string {
	data := fmt.Sprintf("%s:%d", username, time.Now().UnixNano())
	h := sha256.Sum256([]byte(data))
	return "va_" + hex.EncodeToString(h[:16])
}
