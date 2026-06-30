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
	WHERE session_id = $1`

const getTurnsBySessionSQL = `
	SELECT turn_id, session_id, tenant_id, turn_number, user_text, agent_text,
	       was_interrupted, interrupted_at_char, tool_calls,
	       stt_latency_ms, llm_latency_ms, tts_latency_ms, total_latency_ms,
	       llm_tokens_in, llm_tokens_out, tts_characters, started_at, completed_at
	FROM agent_session_turns
	WHERE session_id = $1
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

type PostgresSessionRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresSessionRepo(pool *pgxpool.Pool) *PostgresSessionRepo {
	return &PostgresSessionRepo{pool: pool}
}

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

func (r *PostgresSessionRepo) GetByID(ctx context.Context, sessionID string) (*domain.AgentSession, error) {
	return r.scanSession(r.pool.QueryRow(ctx, getSessionSQL, sessionID))
}

func (r *PostgresSessionRepo) ListByAgent(ctx context.Context, agentID string, filter SessionFilter) ([]domain.AgentSession, int, error) {
	countQuery := "SELECT COUNT(*) FROM agent_sessions WHERE agent_id = $1"
	args := []interface{}{agentID}
	argIdx := 2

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
		WHERE agent_id = $1`

	filterArgs := []interface{}{agentID}
	filterIdx := 2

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

func (r *PostgresSessionRepo) GetTurnsBySession(ctx context.Context, sessionID string) ([]domain.SessionTurn, error) {
	rows, err := r.pool.Query(ctx, getTurnsBySessionSQL, sessionID)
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

func (r *PostgresSessionRepo) GetAnalytics(ctx context.Context, agentID string, from, to string) (*domain.AgentAnalytics, error) {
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
		WHERE agent_id = $1 AND started_at >= $2::timestamptz AND started_at <= $3::timestamptz`

	err := r.pool.QueryRow(ctx, summarySQL, agentID, from, to).Scan(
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
		WHERE agent_id = $1 AND started_at >= $2::timestamptz AND started_at <= $3::timestamptz
		GROUP BY day
		ORDER BY day`

	rows, err := r.pool.Query(ctx, dailySQL, agentID, from, to)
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

	return analytics, nil
}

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
