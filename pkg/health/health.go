package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
)

type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

type Check struct {
	Name    string `json:"name"`
	Status  Status `json:"status"`
	Latency string `json:"latency,omitempty"`
}

type Report struct {
	Status Status  `json:"status"`
	Checks []Check `json:"checks"`
}

// Checker is a small, focused interface (Interface Segregation).
// Each dependency implements its own checker.
type Checker interface {
	Check(ctx context.Context) Check
}

type Registry struct {
	checkers []Checker
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Register(checker Checker) {
	r.checkers = append(r.checkers, checker)
}

func (r *Registry) RunAll(ctx context.Context) Report {
	report := Report{Status: StatusUp}
	for _, checker := range r.checkers {
		check := checker.Check(ctx)
		report.Checks = append(report.Checks, check)
		if check.Status == StatusDown {
			report.Status = StatusDown
		}
	}
	return report
}

// GinHandler registers GET /healthz and GET /readyz endpoints.
func GinHandler(r *gin.Engine, registry *Registry) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	r.GET("/readyz", func(c *gin.Context) {
		report := registry.RunAll(c.Request.Context())
		status := http.StatusOK
		if report.Status == StatusDown {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, report)
	})
}

// PostgresChecker checks database connectivity.
type postgresChecker struct {
	pool *pgxpool.Pool
}

func PostgresChecker(pool *pgxpool.Pool) Checker {
	return &postgresChecker{pool: pool}
}

func (p *postgresChecker) Check(ctx context.Context) Check {
	start := time.Now()
	err := p.pool.Ping(ctx)
	latency := time.Since(start)

	if err != nil {
		return Check{Name: "postgres", Status: StatusDown, Latency: latency.String()}
	}
	return Check{Name: "postgres", Status: StatusUp, Latency: latency.String()}
}

// RedisChecker checks Redis connectivity.
type redisChecker struct {
	client redis.UniversalClient
}

func RedisChecker(client redis.UniversalClient) Checker {
	return &redisChecker{client: client}
}

func (r *redisChecker) Check(ctx context.Context) Check {
	start := time.Now()
	err := r.client.Ping(ctx).Err()
	latency := time.Since(start)

	if err != nil {
		return Check{Name: "redis", Status: StatusDown, Latency: latency.String()}
	}
	return Check{Name: "redis", Status: StatusUp, Latency: latency.String()}
}

// MinIOChecker checks MinIO connectivity.
type minioChecker struct {
	client *minio.Client
}

func MinIOChecker(client *minio.Client) Checker {
	return &minioChecker{client: client}
}

func (m *minioChecker) Check(ctx context.Context) Check {
	start := time.Now()
	_, err := m.client.ListBuckets(ctx)
	latency := time.Since(start)

	if err != nil {
		return Check{Name: "minio", Status: StatusDown, Latency: latency.String()}
	}
	return Check{Name: "minio", Status: StatusUp, Latency: latency.String()}
}

// KafkaChecker checks Kafka broker connectivity.
type kafkaChecker struct {
	brokers []string
}

func KafkaChecker(brokers []string) Checker {
	return &kafkaChecker{brokers: brokers}
}

func (k *kafkaChecker) Check(ctx context.Context) Check {
	start := time.Now()
	for _, broker := range k.brokers {
		conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "tcp", broker)
		if err == nil {
			conn.Close()
			return Check{Name: "kafka", Status: StatusUp, Latency: time.Since(start).String()}
		}
	}
	return Check{Name: "kafka", Status: StatusDown, Latency: fmt.Sprintf("%v", time.Since(start))}
}
