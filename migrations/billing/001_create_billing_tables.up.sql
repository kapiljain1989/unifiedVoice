CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS usage_events (
    event_id    VARCHAR(64) NOT NULL,
    tenant_id   VARCHAR(64) NOT NULL,
    resource    VARCHAR(30) NOT NULL,
    quantity    DOUBLE PRECISION NOT NULL,
    job_id      VARCHAR(64),
    provider    VARCHAR(30),
    dimensions  JSONB DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (created_at);

CREATE TABLE usage_events_default PARTITION OF usage_events DEFAULT;

CREATE INDEX idx_usage_events_tenant ON usage_events(tenant_id);
CREATE INDEX idx_usage_events_tenant_resource ON usage_events(tenant_id, resource, created_at);
CREATE INDEX idx_usage_events_job ON usage_events(job_id) WHERE job_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS usage_summaries (
    tenant_id   VARCHAR(64) NOT NULL,
    resource    VARCHAR(30) NOT NULL,
    period      VARCHAR(10) NOT NULL,
    total       DOUBLE PRECISION NOT NULL DEFAULT 0,
    count       BIGINT NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, resource, period)
);

CREATE TABLE IF NOT EXISTS plans (
    plan_id     VARCHAR(30) PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    limits      JSONB NOT NULL DEFAULT '{}',
    pricing     JSONB NOT NULL DEFAULT '{}',
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tenant_subscriptions (
    tenant_id   VARCHAR(64) PRIMARY KEY,
    plan_id     VARCHAR(30) NOT NULL REFERENCES plans(plan_id),
    status      VARCHAR(20) NOT NULL DEFAULT 'active',
    started_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_tenant_subscriptions_updated_at
    BEFORE UPDATE ON tenant_subscriptions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

INSERT INTO plans (plan_id, name, limits, pricing) VALUES
    ('free', 'Free', '{
        "stt_minutes": 60,
        "storage_bytes": 5368709120,
        "api_calls": 1000,
        "streaming_minutes": 30,
        "tts_characters": 10000
    }', '{
        "monthly_price_cents": 0
    }'),
    ('pro', 'Professional', '{
        "stt_minutes": 6000,
        "storage_bytes": 53687091200,
        "api_calls": 50000,
        "streaming_minutes": 3000,
        "tts_characters": 500000
    }', '{
        "monthly_price_cents": 4900,
        "stt_per_minute_cents": 0.8,
        "storage_per_gb_month_cents": 5
    }'),
    ('enterprise', 'Enterprise', '{
        "stt_minutes": 100000,
        "storage_bytes": 1099511627776,
        "api_calls": 1000000,
        "streaming_minutes": 50000,
        "tts_characters": 5000000
    }', '{
        "monthly_price_cents": 29900,
        "stt_per_minute_cents": 0.5,
        "storage_per_gb_month_cents": 3
    }')
ON CONFLICT (plan_id) DO NOTHING;
