-- Migration: Add edit_count column to comments table
-- Module: comment
-- Version: 010

-- +migrate Up
ALTER TABLE comments ADD COLUMN edit_count INTEGER NOT NULL DEFAULT 0;

-- +migrate Down
ALTER TABLE comments DROP COLUMN edit_count;
