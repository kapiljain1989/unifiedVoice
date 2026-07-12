package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const createSessionSQL = `
	INSERT INTO agent_sessions (session_id, agent_id, agent_version, tenant_id,
	                            user_id, caller_identity, status, client_info, pod_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

const updateSessionSQL = `
	UPDATE agent_sessions
	SET status = $1, end_reason = $2, turn_count = $3, total_duration_ms = $4,
	    stt_duration_ms = $5, llm_tokens_used = $6, tts_characters = $7,
	    tool_calls_count = $8, avg_turn_latency_ms = $9, error_message = $10, ended_at = $11
	WHERE session_id = $12`

const getSessionSQL = `
	SELECT session_id, agent_id, agent_version, tenant_id, user_id, caller_identity,
	       status, end_reason, turn_count, total_duration_ms, stt_duration_ms,
	       llm_tokens_used, tts_characters, tool_calls_count, avg_turn_latency_ms,
	       client_info, error_message, pod_id, started_at, ended_at, updated_at
	FROM agent_sessions
	WHERE session_id = $1 AND tenant_id = $2`

const getSessionInternalSQL = `
	SELECT session_id, agent_id, agent_version, tenant_id, user_id, caller_identity,
	       status, end_reason, turn_count, total_duration_ms, stt_duration_ms,
	       llm_tokens_used, tts_characters, tool_calls_count, avg_turn_latency_ms,
	       client_info, error_message, pod_id, started_at, ended_at, updated_at
	FROM agent_sessions
	WHERE session_id = $1`

const getTurnsBySessionSQL = `
	SELECT turn_id, session_id, tenant_id, turn_number, user_text, agent_text,
	       was_interrupted, interrupted_at_char, tool_calls,
	       stt_latency_ms, llm_latency_ms, tts_latency_ms, total_latency_ms,
	       llm_tokens_in, llm_tokens_out, tts_characters, started_at, completed_at
	FROM agent_session_turns
	WHERE session_id = $1 AND tenant_id = $2
	ORDER BY turn_number ASC`

const bulkInsertTurnsSQL = `
	INSERT INTO agent_session_turns (turn_id, session_id, tenant_id, turn_number,
	    user_text, agent_text, was_interrupted, interrupted_at_char, tool_calls,
	    stt_latency_ms, llm_latency_ms, tts_latency_ms, total_latency_ms,
	    llm_tokens_in, llm_tokens_out, tts_characters, started_at, completed_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`

const findActiveSessionsSQL = `
	SELECT session_id, agent_id, agent_version, tenant_id, user_id, caller_identity,
	       status, end_reason, turn_count, total_duration_ms, stt_duration_ms,
	       llm_tokens_used, tts_characters, tool_calls_count, avg_turn_latency_ms,
	       client_info, error_message, pod_id, started_at, ended_at, updated_at
	FROM agent_sessions
	WHERE status IN ('connecting', 'active')`

// PostgresSessionRepo implements SessionRepo using PostgreSQL (pgxpool).
// It persists agent session data, including conversation turns, metrics, and analytics.
// Sessions represent individual user interactions with an agent.
// Tables: agent_sessions (session_id ULID PRIMARY KEY, tenant_id for isolation),
// agent_session_turns (turn_id ULID PRIMARY KEY, session_id foreign key).
type PostgresSessionRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresSessionRepo creates a new PostgreSQL-backed session repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	sessionRepo := repository.NewPostgresSessionRepo(pool)
func NewPostgresSessionRepo(pool *pgxpool.Pool) *PostgresSessionRepo {
	return &PostgresSessionRepo{pool: pool}
}

// Create inserts a new agent session record.
// Serializes ClientInfo as JSONB.
// session.SessionID (ULID), session.TenantID, session.AgentID, and session.AgentVersion
// must be set by the caller.
func (r *PostgresSessionRepo) Create(ctx context.Context, session *domain.AgentSession) error {
	clientInfoJSON, err := json.Marshal(session.ClientInfo)
	if err != nil {
		return fmt.Errorf("marshaling client_info: %w", err)
	}

	_, err = r.pool.Exec(ctx, createSessionSQL,
		session.SessionID, session.AgentID, session.AgentVersion, session.TenantID,
		session.UserID, session.CallerIdentity, session.Status, clientInfoJSON, session.PodID,
	)
	if err != nil {
		return fmt.Errorf("inserting session: %w", err)
	}
	return nil
}

// Update modifies an existing session record by SessionID.
// Updates status, end_reason, turn_count, metrics (duration, latency, tokens, etc.),
// error_message, and ended_at timestamp.
func (r *PostgresSessionRepo) Update(ctx context.Context, session *domain.AgentSession) error {
	_, err := r.pool.Exec(ctx, updateSessionSQL,
		session.Status, session.EndReason, session.TurnCount, session.TotalDurationMs,
		session.STTDurationMs, session.LLMTokensUsed, session.TTSCharacters,
		session.ToolCallsCount, session.AvgTurnLatencyMs, session.ErrorMessage, session.EndedAt,
		session.SessionID,
	)
	if err != nil {
		return fmt.Errorf("updating session: %w", err)
	}
	return nil
}

// GetByID retrieves a session by ID, scoped to a specific tenant.
// Returns nil if not found or if the session belongs to a different tenant.
func (r *PostgresSessionRepo) GetByID(ctx context.Context, tenantID, sessionID string) (*domain.AgentSession, error) {
	return r.scanSession(r.pool.QueryRow(ctx, getSessionSQL, sessionID, tenantID))
}

// GetByIDInternal retrieves a session by ID without tenant filtering.
// For system-level operations only (e.g., session cleanup on pod recovery).
func (r *PostgresSessionRepo) GetByIDInternal(ctx context.Context, sessionID string) (*domain.AgentSession, error) {
	return r.scanSession(r.pool.QueryRow(ctx, getSessionInternalSQL, sessionID))
}

// ListByAgent retrieves paginated sessions for an agent with optional filtering and sorting.
// Supports filtering by status.
// Returns (sessions slice, total count, error).
// If PageSize <= 0, defaults to 20; if Page <= 0, defaults to 1.
func (r *PostgresSessionRepo) ListByAgent(ctx context.Context, tenantID, agentID string, filter SessionFilter) ([]domain.AgentSession, int, error) {
	countQuery := "SELECT COUNT(*) FROM agent_sessions WHERE agent_id = $1 AND tenant_id = $2"
	args := []interface{}{agentID, tenantID}
	argIdx := 3

	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting sessions: %w", err)
	}

	sortBy := "started_at"
	allowed := map[string]bool{"started_at": true, "ended_at": true, "turn_count": true, "total_duration_ms": true, "status": true}
	if filter.SortBy != "" && allowed[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	query := `
		SELECT session_id, agent_id, agent_version, tenant_id, user_id, caller_identity,
		       status, end_reason, turn_count, total_duration_ms, stt_duration_ms,
		       llm_tokens_used, tts_characters, tool_calls_count, avg_turn_latency_ms,
		       client_info, error_message, pod_id, started_at, ended_at, updated_at
		FROM agent_sessions
		WHERE agent_id = $1 AND tenant_id = $2`

	filterArgs := []interface{}{agentID, tenantID}
	filterIdx := 3

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", filterIdx)
		filterArgs = append(filterArgs, *filter.Status)
		filterIdx++
	}

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize

	query += fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortBy, sortOrder, filterIdx, filterIdx+1)
	filterArgs = append(filterArgs, pageSize, offset)

	rows, err := r.pool.Query(ctx, query, filterArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing sessions: %w", err)
	}
	defer rows.Close()

	var sessions []domain.AgentSession
	for rows.Next() {
		s, err := r.scanSessionRow(rows)
		if err != nil {
			return nil, 0, err
		}
		sessions = append(sessions, *s)
	}

	return sessions, total, nil
}

// GetTurnsBySession retrieves all conversation turns for a session in turn_number order.
// Returns empty slice if no turns exist.
// Deserializes ToolCalls from JSONB.
func (r *PostgresSessionRepo) GetTurnsBySession(ctx context.Context, tenantID, sessionID string) ([]domain.SessionTurn, error) {
	rows, err := r.pool.Query(ctx, getTurnsBySessionSQL, sessionID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("querying turns: %w", err)
	}
	defer rows.Close()

	var turns []domain.SessionTurn
	for rows.Next() {
		var t domain.SessionTurn
		var toolCallsJSON []byte

		if err := rows.Scan(
			&t.TurnID, &t.SessionID, &t.TenantID, &t.TurnNumber, &t.UserText, &t.AgentText,
			&t.WasInterrupted, &t.InterruptedAtChar, &toolCallsJSON,
			&t.STTLatencyMs, &t.LLMLatencyMs, &t.TTSLatencyMs, &t.TotalLatencyMs,
			&t.LLMTokensIn, &t.LLMTokensOut, &t.TTSCharacters, &t.StartedAt, &t.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning turn: %w", err)
		}

		if err := json.Unmarshal(toolCallsJSON, &t.ToolCalls); err != nil {
			return nil, fmt.Errorf("unmarshaling tool_calls: %w", err)
		}

		turns = append(turns, t)
	}

	return turns, nil
}

// BulkInsertTurns performs a batch insert of multiple conversation turns for efficiency.
// Uses pgx.Batch to insert all turns in a single round-trip.
// Serializes ToolCalls as JSONB for each turn.
func (r *PostgresSessionRepo) BulkInsertTurns(ctx context.Context, turns []domain.SessionTurn) error {
	batch := &pgx.Batch{}
	for _, t := range turns {
		toolCallsJSON, err := json.Marshal(t.ToolCalls)
		if err != nil {
			return fmt.Errorf("marshaling tool_calls: %w", err)
		}
		batch.Queue(bulkInsertTurnsSQL,
			t.TurnID, t.SessionID, t.TenantID, t.TurnNumber,
			t.UserText, t.AgentText, t.WasInterrupted, t.InterruptedAtChar, toolCallsJSON,
			t.STTLatencyMs, t.LLMLatencyMs, t.TTSLatencyMs, t.TotalLatencyMs,
			t.LLMTokensIn, t.LLMTokensOut, t.TTSCharacters, t.StartedAt, t.CompletedAt,
		)
	}
	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range turns {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("inserting turn: %w", err)
		}
	}
	return nil
}

// FindActiveSessions retrieves all sessions with status 'connecting' or 'active'.
// Used to recover and reconnect sessions after a pod restart.
// Returns empty slice if no active sessions exist.
func (r *PostgresSessionRepo) FindActiveSessions(ctx context.Context) ([]domain.AgentSession, error) {
	rows, err := r.pool.Query(ctx, findActiveSessionsSQL)
	if err != nil {
		return nil, fmt.Errorf("querying active sessions: %w", err)
	}
	defer rows.Close()

	var sessions []domain.AgentSession
	for rows.Next() {
		s, err := r.scanSessionRow(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *s)
	}

	return sessions, nil
}

// GetAnalytics computes session-level analytics for an agent within a time range.
// Calculates: total sessions, active sessions, average duration/latency, error rate,
// total turns, average turns per session, and sessions grouped by day.
// from and to are ISO 8601 timestamps (e.g., "2024-01-01T00:00:00Z").
func (r *PostgresSessionRepo) GetAnalytics(ctx context.Context, tenantID, agentID string, from, to string) (*domain.AgentAnalytics, error) {
	analytics := &domain.AgentAnalytics{}

	summarySQL := `
		SELECT
			COUNT(*) AS total_sessions,
			COUNT(*) FILTER (WHERE status IN ('connecting', 'active')) AS active_sessions,
			COALESCE(AVG(total_duration_ms) / 1000.0, 0) AS avg_duration_s,
			COALESCE(AVG(avg_turn_latency_ms), 0) AS avg_latency_ms,
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE status = 'error')::float / COUNT(*)::float * 100
				ELSE 0
			END AS error_rate,
			COALESCE(SUM(turn_count), 0) AS total_turns,
			CASE WHEN COUNT(*) > 0
				THEN COALESCE(SUM(turn_count)::float / COUNT(*)::float, 0)
				ELSE 0
			END AS avg_turns_per_session
		FROM agent_sessions
		WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz`

	err := r.pool.QueryRow(ctx, summarySQL, agentID, tenantID, from, to).Scan(
		&analytics.TotalSessions, &analytics.ActiveSessions,
		&analytics.AvgDurationS, &analytics.AvgLatencyMs, &analytics.ErrorRate,
		&analytics.TotalTurns, &analytics.AvgTurnsPerSession,
	)
	if err != nil {
		return nil, fmt.Errorf("querying analytics summary: %w", err)
	}

	dailySQL := `
		SELECT started_at::date::text AS day, COUNT(*) AS count
		FROM agent_sessions
		WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz
		GROUP BY day
		ORDER BY day`

	rows, err := r.pool.Query(ctx, dailySQL, agentID, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("querying daily sessions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var dc domain.DayCount
		if err := rows.Scan(&dc.Day, &dc.Count); err != nil {
			return nil, fmt.Errorf("scanning daily count: %w", err)
		}
		analytics.SessionsByDay = append(analytics.SessionsByDay, dc)
	}

	if analytics.SessionsByDay == nil {
		analytics.SessionsByDay = []domain.DayCount{}
	}

	if err := r.queryTalkMinutes(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryTransferAnalytics(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryInterruptionAnalytics(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryToolUsage(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryCostEstimate(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryCallOutcomes(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}
	if err := r.queryLatencyTrend(ctx, analytics, tenantID, agentID, from, to); err != nil {
		return nil, err
	}

	return analytics, nil
}

func (r *PostgresSessionRepo) queryTalkMinutes(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		SELECT
			COALESCE(SUM(total_duration_ms) / 60000.0, 0) AS total_minutes,
			COALESCE(AVG(total_duration_ms) / 60000.0, 0) AS avg_minutes
		FROM agent_sessions
		WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz
		  AND total_duration_ms > 0`

	return r.pool.QueryRow(ctx, sql, agentID, tenantID, from, to).Scan(
		&a.TalkMinutes.TotalMinutes, &a.TalkMinutes.AvgMinutes,
	)
}

func (r *PostgresSessionRepo) queryTransferAnalytics(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		WITH transfers AS (
			SELECT
				tc->>'tool_name' AS tool_name,
				tc->'arguments'->>'mode' AS mode,
				tc->'arguments'->>'target' AS target
			FROM agent_session_turns t
			JOIN agent_sessions s ON s.session_id = t.session_id,
			LATERAL jsonb_array_elements(t.tool_calls) AS tc
			WHERE s.agent_id = $1 AND s.tenant_id = $2
			  AND s.started_at >= $3::timestamptz AND s.started_at <= $4::timestamptz
			  AND tc->>'tool_name' = 'transfer_call'
		),
		session_count AS (
			SELECT COUNT(*) AS cnt FROM agent_sessions
			WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz
		)
		SELECT
			(SELECT COUNT(*) FROM transfers) AS total_transfers,
			CASE WHEN sc.cnt > 0
				THEN (SELECT COUNT(*) FROM transfers)::float / sc.cnt * 100
				ELSE 0
			END AS transfer_rate,
			(SELECT COUNT(*) FROM transfers WHERE mode = 'blind') AS blind_transfers,
			(SELECT COUNT(*) FROM transfers WHERE mode = 'attended') AS attended_transfers,
			CASE WHEN (SELECT COUNT(*) FROM transfers) > 0
				THEN (SELECT COUNT(*) FROM transfers WHERE target LIKE '%human%' OR target LIKE '%agent%')::float
				     / (SELECT COUNT(*) FROM transfers)::float * 100
				ELSE 0
			END AS transfer_to_human_rate
		FROM session_count sc`

	err := r.pool.QueryRow(ctx, sql, agentID, tenantID, from, to).Scan(
		&a.Transfers.TotalTransfers, &a.Transfers.TransferRate,
		&a.Transfers.BlindTransfers, &a.Transfers.AttendedTransfers,
		&a.Transfers.TransferToHumanRate,
	)
	if err != nil {
		return fmt.Errorf("querying transfer analytics: %w", err)
	}

	destSQL := `
		SELECT target, COUNT(*) AS cnt
		FROM (
			SELECT tc->'arguments'->>'target' AS target
			FROM agent_session_turns t
			JOIN agent_sessions s ON s.session_id = t.session_id,
			LATERAL jsonb_array_elements(t.tool_calls) AS tc
			WHERE s.agent_id = $1 AND s.tenant_id = $2
			  AND s.started_at >= $3::timestamptz AND s.started_at <= $4::timestamptz
			  AND tc->>'tool_name' = 'transfer_call'
			  AND tc->'arguments'->>'target' IS NOT NULL
		) sub
		GROUP BY target
		ORDER BY cnt DESC
		LIMIT 10`

	rows, err := r.pool.Query(ctx, destSQL, agentID, tenantID, from, to)
	if err != nil {
		return fmt.Errorf("querying transfer destinations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d domain.TransferDestination
		if err := rows.Scan(&d.Target, &d.Count); err != nil {
			return fmt.Errorf("scanning transfer destination: %w", err)
		}
		a.Transfers.TopDestinations = append(a.Transfers.TopDestinations, d)
	}
	if a.Transfers.TopDestinations == nil {
		a.Transfers.TopDestinations = []domain.TransferDestination{}
	}

	return nil
}

func (r *PostgresSessionRepo) queryInterruptionAnalytics(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		WITH turn_stats AS (
			SELECT
				COUNT(*) FILTER (WHERE t.was_interrupted = true) AS total_interruptions,
				COUNT(*) AS total_turns,
				AVG(CASE WHEN t.was_interrupted = true THEN t.interrupted_at_char ELSE NULL END) AS avg_interrupt_point
			FROM agent_session_turns t
			JOIN agent_sessions s ON s.session_id = t.session_id
			WHERE s.agent_id = $1 AND s.tenant_id = $2
			  AND s.started_at >= $3::timestamptz AND s.started_at <= $4::timestamptz
		)
		SELECT
			total_interruptions,
			CASE WHEN total_turns > 0
				THEN total_interruptions::float / total_turns * 100
				ELSE 0
			END AS barge_in_rate,
			COALESCE(avg_interrupt_point, 0) AS avg_interrupt_point
		FROM turn_stats`

	return r.pool.QueryRow(ctx, sql, agentID, tenantID, from, to).Scan(
		&a.Interruptions.TotalInterruptions,
		&a.Interruptions.BargeInRate,
		&a.Interruptions.AvgInterruptPoint,
	)
}

func (r *PostgresSessionRepo) queryToolUsage(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		SELECT
			tc->>'tool_name' AS tool_name,
			COUNT(*) AS call_count,
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE (tc->>'success')::boolean = true)::float / COUNT(*)::float * 100
				ELSE 0
			END AS success_rate,
			COALESCE(AVG((tc->>'latency_ms')::float), 0) AS avg_latency_ms
		FROM agent_session_turns t
		JOIN agent_sessions s ON s.session_id = t.session_id,
		LATERAL jsonb_array_elements(t.tool_calls) AS tc
		WHERE s.agent_id = $1 AND s.tenant_id = $2
		  AND s.started_at >= $3::timestamptz AND s.started_at <= $4::timestamptz
		  AND tc->>'tool_name' IS NOT NULL
		GROUP BY tool_name
		ORDER BY call_count DESC
		LIMIT 20`

	rows, err := r.pool.Query(ctx, sql, agentID, tenantID, from, to)
	if err != nil {
		return fmt.Errorf("querying tool usage: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m domain.ToolUsageMetric
		if err := rows.Scan(&m.ToolName, &m.CallCount, &m.SuccessRate, &m.AvgLatencyMs); err != nil {
			return fmt.Errorf("scanning tool usage: %w", err)
		}
		a.ToolUsage = append(a.ToolUsage, m)
	}
	if a.ToolUsage == nil {
		a.ToolUsage = []domain.ToolUsageMetric{}
	}

	return nil
}

func (r *PostgresSessionRepo) queryCostEstimate(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	const (
		llmCostPerToken = 0.000003  // $3 per 1M tokens
		ttsCostPerChar  = 0.000016  // $16 per 1M characters
		sttCostPerMinMS = 0.0000004 // $0.024 per minute → per ms
	)

	sql := `
		SELECT
			COALESCE(SUM(llm_tokens_used), 0) AS total_tokens,
			COALESCE(SUM(tts_characters), 0) AS total_tts_chars,
			COALESCE(SUM(stt_duration_ms), 0) AS total_stt_ms
		FROM agent_sessions
		WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz`

	var totalTokens, totalTTSChars, totalSTTMs int64
	err := r.pool.QueryRow(ctx, sql, agentID, tenantID, from, to).Scan(&totalTokens, &totalTTSChars, &totalSTTMs)
	if err != nil {
		return fmt.Errorf("querying cost estimate: %w", err)
	}

	a.CostEstimate.LLMCostUSD = float64(totalTokens) * llmCostPerToken
	a.CostEstimate.TTSCostUSD = float64(totalTTSChars) * ttsCostPerChar
	a.CostEstimate.STTCostUSD = float64(totalSTTMs) * sttCostPerMinMS
	a.CostEstimate.TotalCostUSD = a.CostEstimate.LLMCostUSD + a.CostEstimate.TTSCostUSD + a.CostEstimate.STTCostUSD

	return nil
}

func (r *PostgresSessionRepo) queryCallOutcomes(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		WITH outcomes AS (
			SELECT COALESCE(end_reason, 'unknown') AS end_reason, COUNT(*) AS cnt
			FROM agent_sessions
			WHERE agent_id = $1 AND tenant_id = $2 AND started_at >= $3::timestamptz AND started_at <= $4::timestamptz
			  AND status NOT IN ('connecting', 'active')
			GROUP BY end_reason
		),
		total AS (SELECT COALESCE(SUM(cnt), 1) AS total FROM outcomes)
		SELECT o.end_reason, o.cnt, o.cnt::float / t.total * 100 AS pct
		FROM outcomes o, total t
		ORDER BY o.cnt DESC`

	rows, err := r.pool.Query(ctx, sql, agentID, tenantID, from, to)
	if err != nil {
		return fmt.Errorf("querying call outcomes: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m domain.CallOutcomeMetric
		if err := rows.Scan(&m.EndReason, &m.Count, &m.Percent); err != nil {
			return fmt.Errorf("scanning call outcome: %w", err)
		}
		a.CallOutcomes = append(a.CallOutcomes, m)
	}
	if a.CallOutcomes == nil {
		a.CallOutcomes = []domain.CallOutcomeMetric{}
	}

	return nil
}

func (r *PostgresSessionRepo) queryLatencyTrend(ctx context.Context, a *domain.AgentAnalytics, tenantID, agentID, from, to string) error {
	sql := `
		SELECT
			t.started_at::date::text AS day,
			COALESCE(AVG(t.total_latency_ms), 0) AS avg_latency_ms,
			COALESCE(AVG(LENGTH(t.agent_text)), 0) AS avg_response_len
		FROM agent_session_turns t
		JOIN agent_sessions s ON s.session_id = t.session_id
		WHERE s.agent_id = $1 AND s.tenant_id = $2
		  AND s.started_at >= $3::timestamptz AND s.started_at <= $4::timestamptz
		GROUP BY day
		ORDER BY day`

	rows, err := r.pool.Query(ctx, sql, agentID, tenantID, from, to)
	if err != nil {
		return fmt.Errorf("querying latency trend: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d domain.DayLatency
		if err := rows.Scan(&d.Day, &d.AvgLatencyMs, &d.AvgResponseLen); err != nil {
			return fmt.Errorf("scanning latency trend: %w", err)
		}
		a.LatencyTrend = append(a.LatencyTrend, d)
	}
	if a.LatencyTrend == nil {
		a.LatencyTrend = []domain.DayLatency{}
	}

	return nil
}

// scanSession unmarshals a single session row from a pgx.Row.
// Helper method shared by single-row queries.
func (r *PostgresSessionRepo) scanSession(row pgx.Row) (*domain.AgentSession, error) {
	var s domain.AgentSession
	var clientInfoJSON []byte

	err := row.Scan(
		&s.SessionID, &s.AgentID, &s.AgentVersion, &s.TenantID, &s.UserID, &s.CallerIdentity,
		&s.Status, &s.EndReason, &s.TurnCount, &s.TotalDurationMs, &s.STTDurationMs,
		&s.LLMTokensUsed, &s.TTSCharacters, &s.ToolCallsCount, &s.AvgTurnLatencyMs,
		&clientInfoJSON, &s.ErrorMessage, &s.PodID, &s.StartedAt, &s.EndedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying session: %w", err)
	}

	if err := json.Unmarshal(clientInfoJSON, &s.ClientInfo); err != nil {
		return nil, fmt.Errorf("unmarshaling client_info: %w", err)
	}

	return &s, nil
}

// scanSessionRow unmarshals a single session row from pgx.Rows.
// Helper method shared by multi-row queries.
func (r *PostgresSessionRepo) scanSessionRow(rows pgx.Rows) (*domain.AgentSession, error) {
	var s domain.AgentSession
	var clientInfoJSON []byte

	if err := rows.Scan(
		&s.SessionID, &s.AgentID, &s.AgentVersion, &s.TenantID, &s.UserID, &s.CallerIdentity,
		&s.Status, &s.EndReason, &s.TurnCount, &s.TotalDurationMs, &s.STTDurationMs,
		&s.LLMTokensUsed, &s.TTSCharacters, &s.ToolCallsCount, &s.AvgTurnLatencyMs,
		&clientInfoJSON, &s.ErrorMessage, &s.PodID, &s.StartedAt, &s.EndedAt, &s.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("scanning session: %w", err)
	}

	if err := json.Unmarshal(clientInfoJSON, &s.ClientInfo); err != nil {
		return nil, fmt.Errorf("unmarshaling client_info: %w", err)
	}

	return &s, nil
}
