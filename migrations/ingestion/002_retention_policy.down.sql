-- Rollback retention policy columns
DROP INDEX IF EXISTS idx_jobs_tenant_expires_at;
DROP INDEX IF EXISTS idx_jobs_expires_at;
ALTER TABLE jobs DROP COLUMN IF EXISTS retention_days;
ALTER TABLE jobs DROP COLUMN IF EXISTS expires_at;
