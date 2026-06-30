package integration

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const (
	defaultQueryTimeout = 30 * time.Second
	defaultRowLimit     = 1000
)

type TableSchema struct {
	Name    string         `json:"name"`
	Columns []ColumnSchema `json:"columns"`
}

type ColumnSchema struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

type DatabaseClient struct {
	db       *sql.DB
	dbType   string
	logger   *zap.Logger
	rowLimit int
}

func NewDatabaseClient(cred domain.DecryptedCredential) (*DatabaseClient, error) {
	dbType := cred.Extra["db_type"]
	host := cred.Extra["host"]
	port := cred.Extra["port"]
	dbName := cred.Extra["database"]
	user := cred.Extra["username"]
	password := cred.APIKey
	sslMode := cred.Extra["ssl_mode"]

	var driverName, dsn string

	switch dbType {
	case "postgres":
		if sslMode == "" {
			sslMode = "disable"
		}
		driverName = "postgres"
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbName, sslMode)

	case "mysql":
		driverName = "mysql"
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&timeout=10s",
			user, password, host, port, dbName)

	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &DatabaseClient{
		db:       db,
		dbType:   dbType,
		logger:   observability.Logger().Named("database-client"),
		rowLimit: defaultRowLimit,
	}, nil
}

func (c *DatabaseClient) Close() error {
	return c.db.Close()
}

func (c *DatabaseClient) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return c.db.PingContext(ctx)
}

func ValidateReadOnly(sqlStr string) error {
	normalized := stripSQLComments(sqlStr)
	normalized = strings.TrimSpace(normalized)
	if normalized == "" {
		return fmt.Errorf("empty SQL statement")
	}

	upper := strings.ToUpper(normalized)

	forbidden := []string{
		"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER ", "TRUNCATE ",
		"CREATE ", "GRANT ", "REVOKE ", "EXEC ", "EXECUTE ",
		"CALL ", "MERGE ", "REPLACE ",
	}
	for _, kw := range forbidden {
		if strings.HasPrefix(upper, kw) {
			return fmt.Errorf("write operation not allowed: %s", strings.TrimSpace(kw))
		}
	}

	if !strings.HasPrefix(upper, "SELECT ") &&
		!strings.HasPrefix(upper, "WITH ") &&
		!strings.HasPrefix(upper, "EXPLAIN ") &&
		!strings.HasPrefix(upper, "SHOW ") &&
		!strings.HasPrefix(upper, "DESCRIBE ") &&
		!strings.HasPrefix(upper, "DESC ") {
		return fmt.Errorf("only SELECT, WITH, EXPLAIN, SHOW, and DESCRIBE statements are allowed")
	}

	return nil
}

func (c *DatabaseClient) Query(ctx context.Context, sqlStr string) ([]map[string]interface{}, int, time.Duration, error) {
	if err := ValidateReadOnly(sqlStr); err != nil {
		return nil, 0, 0, err
	}

	queryCtx, cancel := context.WithTimeout(ctx, defaultQueryTimeout)
	defer cancel()

	start := time.Now()

	tx, err := c.db.BeginTx(queryCtx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("beginning read-only transaction: %w", err)
	}
	defer tx.Rollback()

	if c.dbType == "postgres" {
		if _, err := tx.ExecContext(queryCtx, "SET LOCAL statement_timeout = '30s'"); err != nil {
			c.logger.Warn("failed to set statement_timeout", zap.Error(err))
		}
	}

	limitedSQL := fmt.Sprintf("SELECT * FROM (%s) _limited_q LIMIT %d", sqlStr, c.rowLimit)

	rows, err := tx.QueryContext(queryCtx, limitedSQL)
	if err != nil {
		return nil, 0, time.Since(start), fmt.Errorf("executing query: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, 0, time.Since(start), fmt.Errorf("getting columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, 0, time.Since(start), fmt.Errorf("scanning row: %w", err)
		}

		row := make(map[string]interface{}, len(columns))
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, time.Since(start), fmt.Errorf("iterating rows: %w", err)
	}

	elapsed := time.Since(start)
	if results == nil {
		results = []map[string]interface{}{}
	}
	return results, len(results), elapsed, nil
}

func (c *DatabaseClient) GetSchema(ctx context.Context) ([]TableSchema, error) {
	queryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var query string
	switch c.dbType {
	case "postgres":
		query = `
			SELECT table_name, column_name, data_type,
				CASE WHEN is_nullable = 'YES' THEN true ELSE false END as nullable
			FROM information_schema.columns
			WHERE table_schema = 'public'
			ORDER BY table_name, ordinal_position`
	case "mysql":
		query = `
			SELECT table_name, column_name, data_type,
				CASE WHEN is_nullable = 'YES' THEN true ELSE false END as nullable
			FROM information_schema.columns
			WHERE table_schema = DATABASE()
			ORDER BY table_name, ordinal_position`
	default:
		return nil, fmt.Errorf("unsupported database type for schema: %s", c.dbType)
	}

	rows, err := c.db.QueryContext(queryCtx, query)
	if err != nil {
		return nil, fmt.Errorf("querying schema: %w", err)
	}
	defer rows.Close()

	tableMap := make(map[string]*TableSchema)
	var tableOrder []string

	for rows.Next() {
		var tableName, colName, dataType string
		var nullable bool
		if err := rows.Scan(&tableName, &colName, &dataType, &nullable); err != nil {
			return nil, fmt.Errorf("scanning schema row: %w", err)
		}

		if _, exists := tableMap[tableName]; !exists {
			tableMap[tableName] = &TableSchema{Name: tableName}
			tableOrder = append(tableOrder, tableName)
		}
		tableMap[tableName].Columns = append(tableMap[tableName].Columns, ColumnSchema{
			Name:     colName,
			Type:     dataType,
			Nullable: nullable,
		})
	}

	tables := make([]TableSchema, 0, len(tableOrder))
	for _, name := range tableOrder {
		tables = append(tables, *tableMap[name])
	}
	return tables, nil
}

func stripSQLComments(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if i+1 < len(s) && s[i] == '-' && s[i+1] == '-' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			if i+1 < len(s) {
				i += 2
			}
			continue
		}
		result.WriteByte(s[i])
		i++
	}
	return result.String()
}
