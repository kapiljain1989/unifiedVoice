ALTER TABLE agents ALTER COLUMN user_id TYPE UUID USING user_id::UUID;
ALTER TABLE agents ADD CONSTRAINT agents_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
