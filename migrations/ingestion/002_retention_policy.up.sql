-- Add retention policy columns for SOC 2 compliance
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS retention_days INTEGER DEFAULT 90;

-- Create index for efficient cleanup of expired records
CREATE INDEX IF NOT EXISTS idx_jobs_expires_at ON jobs(expires_at) WHERE expires_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_jobs_tenant_expires_at ON jobs(tenant_id, expires_at) WHERE expires_at IS NOT NULL;
