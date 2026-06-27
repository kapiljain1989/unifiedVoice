-- Create separate databases per service (logical isolation)
CREATE DATABASE unifiedvoice_ingestion;
CREATE DATABASE unifiedvoice_orchestrator;
CREATE DATABASE unifiedvoice_transcript;
CREATE DATABASE unifiedvoice_billing;

-- The default database (unifiedvoice_auth) is already created by POSTGRES_DB env var.

-- Shared trigger function for auto-updating updated_at
\c unifiedvoice_auth
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

\c unifiedvoice_ingestion
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

\c unifiedvoice_orchestrator
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

\c unifiedvoice_transcript
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
