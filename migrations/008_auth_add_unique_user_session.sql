-- Migration: Add unique constraint for single session per user
-- Module: auth
-- Version: 008
-- Description: Enforces one active session per user at the database level to prevent race conditions

-- +migrate Up

-- Step 1: Delete duplicate sessions, keeping only the most recent one per user
DELETE FROM sessions 
WHERE id NOT IN (
    SELECT MAX(id) 
    FROM sessions 
    GROUP BY user_id
);

-- Step 2: Create a unique index on user_id to enforce single session per user
-- This prevents multiple concurrent logins from creating multiple sessions
CREATE UNIQUE INDEX idx_sessions_unique_user ON sessions(user_id);

-- +migrate Down

-- Remove the unique constraint
DROP INDEX IF EXISTS idx_sessions_unique_user;
