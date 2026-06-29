DROP TRIGGER IF EXISTS trg_transcripts_search_vector ON transcripts;
DROP FUNCTION IF EXISTS update_search_vector();
DROP INDEX IF EXISTS idx_transcripts_search_vector;
ALTER TABLE transcripts DROP COLUMN IF EXISTS search_vector;
