-- Change agents.user_id from UUID to TEXT so it can store auth service ULIDs
ALTER TABLE agents DROP CONSTRAINT IF EXISTS agents_user_id_fkey;
ALTER TABLE agents ALTER COLUMN user_id TYPE TEXT USING user_id::TEXT;
