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

// TableSchema represents the structure of a database table with its columns.
//
// This is typically returned by GetSchema to describe the structure of tables
// in a database for schema introspection purposes.
type TableSchema struct {
	Name    string         `json:"name"`
	Columns []ColumnSchema `json:"columns"`
}

// ColumnSchema describes a single column in a database table.
type ColumnSchema struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// DatabaseClient provides a read-only SQL database interface for text-to-SQL
// operations in the agent engine. It supports PostgreSQL and MySQL databases
// and enforces read-only query validation to prevent accidental writes.
//
// The client manages connection pooling and enforces statement timeouts.
// All queries are wrapped with LIMIT to prevent excessive data fetching.
//
// Example usage:
//
//	cred := domain.DecryptedCredential{
//		Extra: map[string]string{
//			"db_type": "postgres",
//			"host": "localhost",
//			"port": "5432",
//			"database": "mydb",
//			"username": "user",
//		},
//		APIKey: "password",
//	}
//	client, err := NewDatabaseClient(cred)
//	if err != nil {
//		return err
//	}
//	defer client.Close()
//
//	rows, count, elapsed, err := client.Query(ctx, "SELECT * FROM users WHERE age > 18")
type DatabaseClient struct {
	db       *sql.DB
	dbType   string
	logger   *zap.Logger
	rowLimit int
}

// NewDatabaseClient creates a new DatabaseClient from decrypted credentials.
//
// The credential must contain:
// - Extra["db_type"]: "postgres" or "mysql"
// - Extra["host"]: database server hostname
// - Extra["port"]: database server port
// - Extra["database"]: database name
// - Extra["username"]: database user
// - Extra["ssl_mode"]: (postgres only) "disable", "require", etc. Defaults to "disable"
// - APIKey: database password
//
// The client sets up connection pooling with a max of 5 open connections
// and 2 idle connections, with a 5-minute connection lifetime.
//
// Returns an error if the database type is unsupported or connection fails.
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

// Close closes the database connection pool.
// It should be called when the client is no longer needed.
func (c *DatabaseClient) Close() error {
	return c.db.Close()
}

// Ping verifies that the database connection is alive and working.
// It returns an error if the connection cannot be established within 10 seconds.
func (c *DatabaseClient) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return c.db.PingContext(ctx)
}

// ValidateReadOnly checks that a SQL statement is safe for read-only execution.
//
// It rejects any statement that:
// - Is empty
// - Begins with write operations (INSERT, UPDATE, DELETE, DROP, ALTER, TRUNCATE, CREATE, etc.)
// - Is not a SELECT, WITH (CTE), EXPLAIN, SHOW, or DESCRIBE statement
//
// This function is used to prevent accidental writes when executing user-provided SQL.
// It strips SQL comments before validation.
//
// Returns an error if the SQL statement is not safe to execute as read-only.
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

// Query executes a read-only SQL query and returns results as rows of maps.
//
// The query is validated to ensure it is read-only (SELECT, WITH, EXPLAIN, etc.),
// executed within a 30-second timeout, and limited to defaultRowLimit rows.
// All results are returned as map[string]interface{} with column names as keys.
//
// For PostgreSQL, a statement-level timeout of 30 seconds is set.
// Byte slices are converted to strings in the result maps.
//
// Returns:
// - results: slice of row maps
// - count: number of rows returned
// - elapsed: query execution time (not including validation)
// - error: validation, connection, query execution, or scan errors
//
// Example:
//
//	rows, count, elapsed, err := client.Query(ctx, "SELECT id, name FROM users LIMIT 10")
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, row := range rows {
//		fmt.Printf("ID: %v, Name: %v\n", row["id"], row["name"])
//	}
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

// GetSchema retrieves the schema of all tables in the database.
//
// It queries the information_schema (for PostgreSQL) or information_schema (for MySQL)
// to build a list of all tables and their columns, including column types and nullability.
//
// The method completes within 30 seconds.
//
// Returns a slice of TableSchema, one per table, with columns in their ordinal position order.
// For PostgreSQL, it queries the 'public' schema; for MySQL, it queries the current database.
//
// Example:
//
//	schemas, err := client.GetSchema(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, table := range schemas {
//		fmt.Printf("Table: %s\n", table.Name)
//		for _, col := range table.Columns {
//			fmt.Printf("  Column: %s (%s, nullable: %v)\n", col.Name, col.Type, col.Nullable)
//		}
//	}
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
