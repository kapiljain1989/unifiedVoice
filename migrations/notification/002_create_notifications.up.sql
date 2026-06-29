CREATE TABLE IF NOT EXISTS notifications (
    notification_id VARCHAR(64) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL DEFAULT '',
    type            VARCHAR(50) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    message         TEXT NOT NULL DEFAULT '',
    resource_id     VARCHAR(64) NOT NULL DEFAULT '',
    read            BOOLEAN NOT NULL DEFAULT false,
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_tenant ON notifications(tenant_id, read, created_at DESC);
