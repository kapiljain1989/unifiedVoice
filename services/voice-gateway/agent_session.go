package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)


type AgentProfile struct {
	ID            string   `json:"id"`
	UserID        string   `json:"user_id"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	Extension     string   `json:"extension"`
	Department    string   `json:"department"`
	Expertise     []string `json:"expertise"`
	Languages     []string `json:"languages"`
	Priority      int      `json:"priority"`
	MaxCalls      int      `json:"max_calls"`
	CurrentCalls  int      `json:"current_calls"`
	Status        string   `json:"status"`
	CustomerTiers []string `json:"customer_tiers"`
	Queues        []string `json:"queues"`
}

type AgentSessionManager struct {
	db       *sql.DB
	sessions map[string]*AgentOnlineSession // agentID → session
	mu       sync.RWMutex
}

type AgentOnlineSession struct {
	AgentID   string
	UserID    string
	Status    string
	SSEChans  []chan []byte
	LoginTime time.Time
}

func NewAgentSessionManager(db *sql.DB) *AgentSessionManager {
	return &AgentSessionManager{
		db:       db,
		sessions: make(map[string]*AgentOnlineSession),
	}
}

func (m *AgentSessionManager) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/agent/me", m.handleAgentMe)
	mux.HandleFunc("/api/agent/me/status", m.handleUpdateStatus)
	mux.HandleFunc("/api/agent/me/queues", m.handleMyQueues)
	mux.HandleFunc("/api/agent/me/events", m.handleAgentSSE)
	mux.HandleFunc("/api/agents/online", m.handleOnlineAgents)
	mux.HandleFunc("/api/agents/assign-queue", m.handleAssignQueue)
	mux.HandleFunc("/api/agents/link-user", m.handleLinkUser)
	mux.HandleFunc("/api/agents/sync-member", m.handleSyncMember)
	mux.HandleFunc("/api/agents/by-users", m.handleAgentsByUsers)
}

// Get agent profile for the logged-in user
func (m *AgentSessionManager) handleAgentMe(w http.ResponseWriter, r *http.Request) {
	userID := getUserIDFromRequest(r)
	if userID == "" {
		http.Error(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	profile, err := m.getAgentByUserID(r.Context(), userID)
	if err != nil || profile == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"linked": false,
			"message": "No agent profile linked to this user account. Ask an admin to link your account.",
		})
		return
	}

	if profile.Status == "Disabled" {
		writeJSON(w, http.StatusOK, map[string]any{
			"linked":  false,
			"message": "Your calling agent profile has been disabled. Contact an admin to re-enable it.",
		})
		return
	}

	// Mark agent as online
	m.mu.Lock()
	if sess, ok := m.sessions[profile.ID]; ok {
		profile.Status = sess.Status
	} else {
		m.sessions[profile.ID] = &AgentOnlineSession{
			AgentID:   profile.ID,
			UserID:    userID,
			Status:    "Available",
			LoginTime: time.Now(),
		}
		profile.Status = "Available"
		if m.db != nil {
			m.db.ExecContext(r.Context(), `UPDATE agents SET status='Available' WHERE id=$1`, profile.ID)
		}
	}
	m.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"linked":  true,
		"profile": profile,
	})
}

func (m *AgentSessionManager) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	userID := getUserIDFromRequest(r)
	profile, _ := m.getAgentByUserID(r.Context(), userID)
	if profile == nil {
		http.Error(w, "no agent profile", http.StatusNotFound)
		return
	}

	var body struct{ Status string `json:"status"` }
	json.NewDecoder(r.Body).Decode(&body)

	validStatuses := map[string]bool{"Available": true, "Busy": true, "On Break": true, "Wrap-up": true, "Offline": true, "Disabled": true}
	if !validStatuses[body.Status] {
		http.Error(w, "invalid status", http.StatusBadRequest)
		return
	}

	if m.db != nil {
		m.db.ExecContext(r.Context(), `UPDATE agents SET status=$1, updated_at=NOW() WHERE id=$2`, body.Status, profile.ID)
	}

	m.mu.Lock()
	if sess, ok := m.sessions[profile.ID]; ok {
		sess.Status = body.Status
	}
	m.mu.Unlock()

	slog.Info("agent status changed", "agent", profile.Name, "status", body.Status)
	writeJSON(w, http.StatusOK, map[string]string{"status": body.Status})
}

func (m *AgentSessionManager) handleMyQueues(w http.ResponseWriter, r *http.Request) {
	userID := getUserIDFromRequest(r)
	profile, _ := m.getAgentByUserID(r.Context(), userID)
	if profile == nil {
		writeJSON(w, http.StatusOK, []string{})
		return
	}
	writeJSON(w, http.StatusOK, profile.Queues)
}

func (m *AgentSessionManager) handleAgentSSE(w http.ResponseWriter, r *http.Request) {
	userID := getUserIDFromRequest(r)
	profile, _ := m.getAgentByUserID(r.Context(), userID)
	if profile == nil {
		http.Error(w, "no agent profile", http.StatusNotFound)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 10)

	m.mu.Lock()
	if sess, ok := m.sessions[profile.ID]; ok {
		sess.SSEChans = append(sess.SSEChans, ch)
	}
	m.mu.Unlock()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-ch:
			if !ok {
				return
			}
			w.Write([]byte("data: "))
			w.Write(data)
			w.Write([]byte("\n\n"))
			flusher.Flush()
		}
	}
}

// Send a ring event to a specific agent
func (m *AgentSessionManager) RingAgent(agentID, callID, callerNumber, queueName string, waitSec int) {
	m.mu.RLock()
	sess, ok := m.sessions[agentID]
	m.mu.RUnlock()

	if !ok {
		slog.Info("ACD ring: agent not connected to SSE", "agent_id", agentID)
		return
	}

	evt, _ := json.Marshal(map[string]any{
		"type":         "ring",
		"call_id":      callID,
		"caller":       callerNumber,
		"queue":        queueName,
		"wait_seconds": waitSec,
	})

	for _, ch := range sess.SSEChans {
		select {
		case ch <- evt:
		default:
		}
	}
}

func (m *AgentSessionManager) handleOnlineAgents(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	var online []map[string]any
	for id, sess := range m.sessions {
		online = append(online, map[string]any{
			"agent_id": id,
			"status":   sess.Status,
			"since":    sess.LoginTime,
		})
	}
	m.mu.RUnlock()
	writeJSON(w, http.StatusOK, online)
}

func (m *AgentSessionManager) handleAssignQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		AgentID string `json:"agent_id"`
		Queue   string `json:"queue"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	if m.db == nil {
		http.Error(w, "database required", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, `
		INSERT INTO agent_queues (agent_id, queue_id)
		SELECT $1, id FROM queues WHERE name=$2
		ON CONFLICT DO NOTHING`, body.AgentID, body.Queue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "assigned"})
}

func (m *AgentSessionManager) handleLinkUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		AgentID string `json:"agent_id"`
		UserID  string `json:"user_id"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	if m.db == nil {
		http.Error(w, "database required", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, `UPDATE agents SET user_id=$1 WHERE id=$2`, body.UserID, body.AgentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "linked"})
}

func (m *AgentSessionManager) handleSyncMember(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if m.db == nil {
		http.Error(w, "database required", http.StatusServiceUnavailable)
		return
	}

	var body struct {
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
		FullName string `json:"full_name"`
		Enabled  bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id required"})
		return
	}

	tenantID := getTenantIDFromContext(r.Context())
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if body.Enabled {
		var agentID string
		err := m.db.QueryRowContext(ctx,
			`SELECT id FROM agents WHERE user_id=$1 AND tenant_id=$2`, body.UserID, tenantID).Scan(&agentID)

		if err == sql.ErrNoRows {
			err = m.db.QueryRowContext(ctx,
				`INSERT INTO agents (name, email, user_id, tenant_id, status, department)
				 VALUES ($1, $2, $3, $4, 'Offline', 'Support')
				 ON CONFLICT (email) DO UPDATE SET user_id=$3, status='Offline', name=$1
				 RETURNING id`,
				body.FullName, body.Email, body.UserID, tenantID).Scan(&agentID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			slog.Info("agent created from member", "agent_id", agentID, "user_id", body.UserID, "name", body.FullName)
		} else if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		} else {
			m.db.ExecContext(ctx, `UPDATE agents SET status='Offline' WHERE id=$1 AND status='Disabled'`, agentID)
		}

		writeJSON(w, http.StatusOK, map[string]any{"agent_id": agentID, "enabled": true})
	} else {
		result, err := m.db.ExecContext(ctx,
			`UPDATE agents SET status='Disabled', updated_at=NOW() WHERE user_id=$1 AND tenant_id=$2`,
			body.UserID, tenantID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		rows, _ := result.RowsAffected()
		slog.Info("agent disabled from member", "user_id", body.UserID, "rows", rows)
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
	}
}

func (m *AgentSessionManager) handleAgentsByUsers(w http.ResponseWriter, r *http.Request) {
	if m.db == nil {
		writeJSON(w, http.StatusOK, []map[string]any{})
		return
	}

	tenantID := getTenantIDFromContext(r.Context())
	query := `SELECT id, COALESCE(user_id::text,''), name, COALESCE(status,'Offline'), COALESCE(department,'Support')
		FROM agents WHERE user_id IS NOT NULL`
	var args []any
	if tenantID != "" {
		query += ` AND tenant_id=$1`
		args = append(args, tenantID)
	}
	query += ` ORDER BY name`

	rows, err := m.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var result []map[string]any
	for rows.Next() {
		var id, userID, name, status, department string
		rows.Scan(&id, &userID, &name, &status, &department)
		result = append(result, map[string]any{
			"agent_id":   id,
			"user_id":    userID,
			"name":       name,
			"status":     status,
			"department": department,
		})
	}
	if result == nil {
		result = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, result)
}

// --- Helpers ---

func (m *AgentSessionManager) getAgentByUserID(ctx context.Context, userID string) (*AgentProfile, error) {
	if m.db == nil || userID == "" {
		return nil, nil
	}

	var p AgentProfile

	err := m.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(user_id::text,''), name, COALESCE(email,''), COALESCE(department,'Support'),
			COALESCE(expertise, '{}'), COALESCE(status, 'Available')
		FROM agents WHERE user_id=$1`, userID).
		Scan(&p.ID, &p.UserID, &p.Name, &p.Email, &p.Department, &p.Expertise, &p.Status)

	// Try loading extended fields (may not exist in old schema)
	m.db.QueryRowContext(ctx, `
		SELECT COALESCE(extension,''), COALESCE(languages,'{English}'), COALESCE(priority,1),
			COALESCE(max_calls,3), COALESCE(current_calls,0), COALESCE(customer_tiers,'{standard}')
		FROM agents WHERE id=$1`, p.ID).
		Scan(&p.Extension, &p.Languages, &p.Priority, &p.MaxCalls, &p.CurrentCalls, &p.CustomerTiers)
	// Load queues
	rows, err := m.db.QueryContext(ctx, `
		SELECT q.name FROM queues q
		JOIN agent_queues aq ON q.id = aq.queue_id
		WHERE aq.agent_id = $1`, p.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var q string
			rows.Scan(&q)
			p.Queues = append(p.Queues, q)
		}
	}

	return &p, nil
}

func getUserIDFromRequest(r *http.Request) string {
	// Prefer claims already set by auth middleware
	if claims := getClaimsFromContext(r.Context()); claims != nil && claims.UserID != "" {
		return claims.UserID
	}

	authHeader := r.Header.Get("Authorization")
	token := ""
	if authHeader != "" {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	} else if qToken := r.URL.Query().Get("token"); qToken != "" {
		token = qToken
	}
	if token == "" {
		return ""
	}

	// HMAC token format: hex(json_payload).signature
	parts := strings.SplitN(token, ".", 2)
	if len(parts) < 1 {
		return ""
	}

	decoded, err := hex.DecodeString(parts[0])
	if err != nil {
		return ""
	}

	var claims struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return ""
	}
	return claims.UserID
}
