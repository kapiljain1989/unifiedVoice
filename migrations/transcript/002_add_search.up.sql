ALTER TABLE transcripts ADD COLUMN IF NOT EXISTS search_vector tsvector;

UPDATE transcripts SET search_vector = to_tsvector('english', COALESCE(full_text, ''))
WHERE search_vector IS NULL;

CREATE INDEX IF NOT EXISTS idx_transcripts_search_vector ON transcripts USING GIN (search_vector);

CREATE OR REPLACE FUNCTION update_search_vector()
RETURNS TRIGGER AS $$
BEGIN
    NEW.search_vector := to_tsvector('english', COALESCE(NEW.full_text, ''));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_transcripts_search_vector ON transcripts;
CREATE TRIGGER trg_transcripts_search_vector
    BEFORE INSERT OR UPDATE OF full_text ON transcripts
    FOR EACH ROW EXECUTE FUNCTION update_search_vector();
