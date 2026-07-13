DROP TABLE IF EXISTS llm_usage;
DROP TRIGGER IF EXISTS trg_tenant_settings_updated_at ON tenant_settings;
DROP TABLE IF EXISTS tenant_settings;
DROP INDEX IF EXISTS idx_credentials_scope;
ALTER TABLE agent_credentials DROP COLUMN IF EXISTS scope;
