package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type RetentionConfig struct {
	JobDataTTL      time.Duration
	CleanupInterval time.Duration
}

func DefaultRetentionConfig() RetentionConfig {
	return RetentionConfig{
		JobDataTTL:      90 * 24 * time.Hour,
		CleanupInterval: 24 * time.Hour,
	}
}

type RetentionService struct {
	pool   *pgxpool.Pool
	config RetentionConfig
	logger *zap.Logger
}

func NewRetentionService(pool *pgxpool.Pool, config RetentionConfig, logger *zap.Logger) *RetentionService {
	return &RetentionService{
		pool:   pool,
		config: config,
		logger: logger.Named("retention"),
	}
}

// Start begins the retention cleanup background process
func (s *RetentionService) Start(ctx context.Context) {
	ticker := time.NewTicker(s.config.CleanupInterval)
	defer ticker.Stop()

	s.logger.Info("retention service started",
		zap.Duration("job_data_ttl", s.config.JobDataTTL),
		zap.Duration("cleanup_interval", s.config.CleanupInterval))

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("retention service stopped")
			return
		case <-ticker.C:
			s.cleanup(ctx)
		}
	}
}

// cleanup deletes expired job records from the database
func (s *RetentionService) cleanup(ctx context.Context) {
	cleanCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	result, err := s.pool.Exec(cleanCtx, `
		DELETE FROM jobs
		WHERE expires_at IS NOT NULL AND expires_at < NOW()`)
	if err != nil {
		s.logger.Error("retention cleanup failed", zap.Error(err))
		return
	}

	if result.RowsAffected() > 0 {
		s.logger.Info("retention cleanup completed", zap.Int64("deleted_jobs", result.RowsAffected()))
	}
}

// PurgeTenantData removes all job data for a specific tenant (for data deletion compliance)
func (s *RetentionService) PurgeTenantData(ctx context.Context, tenantID string) (int64, error) {
	result, err := s.pool.Exec(ctx, `
		DELETE FROM jobs WHERE tenant_id = $1`, tenantID)
	if err != nil {
		s.logger.Error("failed to purge tenant data",
			zap.String("tenant_id", tenantID),
			zap.Error(err))
		return 0, err
	}

	deletedCount := result.RowsAffected()
	s.logger.Info("tenant data purged",
		zap.String("tenant_id", tenantID),
		zap.Int64("jobs_deleted", deletedCount))

	return deletedCount, nil
}

// SetExpirationForJob sets the expiration date for a specific job based on retention_days
func (s *RetentionService) SetExpirationForJob(ctx context.Context, jobID string, tenantID string, retentionDays int) error {
	if retentionDays <= 0 {
		retentionDays = int(s.config.JobDataTTL.Hours() / 24)
	}

	expiresAt := time.Now().AddDate(0, 0, retentionDays)

	_, err := s.pool.Exec(ctx, `
		UPDATE jobs
		SET expires_at = $1, retention_days = $2
		WHERE id = $3 AND tenant_id = $4`,
		expiresAt, retentionDays, jobID, tenantID)

	if err != nil {
		s.logger.Error("failed to set job expiration",
			zap.String("job_id", jobID),
			zap.String("tenant_id", tenantID),
			zap.Int("retention_days", retentionDays),
			zap.Error(err))
		return err
	}

	s.logger.Debug("job expiration set",
		zap.String("job_id", jobID),
		zap.Time("expires_at", expiresAt),
		zap.Int("retention_days", retentionDays))

	return nil
}

// GetExpiringJobs returns jobs that are approaching expiration (within warning window)
func (s *RetentionService) GetExpiringJobs(ctx context.Context, tenantID string, warningDays int) ([]string, error) {
	warningTime := time.Now().AddDate(0, 0, warningDays)

	rows, err := s.pool.Query(ctx, `
		SELECT id FROM jobs
		WHERE tenant_id = $1
		AND expires_at IS NOT NULL
		AND expires_at <= $2
		AND expires_at > NOW()
		ORDER BY expires_at ASC`,
		tenantID, warningTime)

	if err != nil {
		s.logger.Error("failed to get expiring jobs",
			zap.String("tenant_id", tenantID),
			zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var jobIDs []string
	for rows.Next() {
		var jobID string
		if err := rows.Scan(&jobID); err != nil {
			s.logger.Error("failed to scan job id", zap.Error(err))
			continue
		}
		jobIDs = append(jobIDs, jobID)
	}

	return jobIDs, rows.Err()
}
