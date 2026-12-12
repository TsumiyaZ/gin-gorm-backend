CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_refresh_token_hash
ON sessions (refresh_token_hash);
