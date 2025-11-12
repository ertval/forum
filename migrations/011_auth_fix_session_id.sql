-- Migration: Fix sessions table to use integer auto-increment ID
-- Module: auth
-- Version: 011
-- Description: Changes primary key from TEXT (UUID) to INTEGER AUTOINCREMENT
--              This separates the session ID (internal) from token (external)

-- +migrate Up

-- Create new sessions table with proper schema
CREATE TABLE IF NOT EXISTS sessions_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    token TEXT UNIQUE NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Copy existing data if any (token becomes both id reference during migration)
INSERT INTO sessions_new (user_id, token, expires_at, created_at, ip_address, user_agent)
SELECT user_id, token, expires_at, created_at, ip_address, user_agent
FROM sessions
WHERE EXISTS (SELECT 1 FROM sessions LIMIT 1);

-- Drop old table
DROP TABLE IF EXISTS sessions;

-- Rename new table
ALTER TABLE sessions_new RENAME TO sessions;

-- Recreate indexes
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

-- +migrate Down

-- Recreate old table structure
CREATE TABLE IF NOT EXISTS sessions_old (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    token TEXT UNIQUE NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Copy data back (use token as id since we can't recover original UUID)
INSERT INTO sessions_old (id, user_id, token, expires_at, created_at, ip_address, user_agent)
SELECT token, user_id, token, expires_at, created_at, ip_address, user_agent
FROM sessions
WHERE EXISTS (SELECT 1 FROM sessions LIMIT 1);

-- Drop new table
DROP TABLE IF EXISTS sessions;

-- Rename old table back
ALTER TABLE sessions_old RENAME TO sessions;

-- Recreate indexes
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
