-- +migrate Up
-- Migration: Add triggers to automatically maintain post_count and comment_count
-- This ensures counters stay in sync even when data is inserted/deleted directly

-- Drop existing triggers if they exist (for idempotency)
DROP TRIGGER IF EXISTS increment_post_count_on_insert;
DROP TRIGGER IF EXISTS decrement_post_count_on_delete;
DROP TRIGGER IF EXISTS increment_comment_count_on_insert;
DROP TRIGGER IF EXISTS decrement_comment_count_on_delete;

-- Trigger to increment post_count when a post is created
CREATE TRIGGER increment_post_count_on_insert
AFTER INSERT ON posts
FOR EACH ROW
BEGIN
    UPDATE users 
    SET post_count = post_count + 1 
    WHERE id = NEW.author_id;
END;

-- Trigger to decrement post_count when a post is deleted
CREATE TRIGGER decrement_post_count_on_delete
AFTER DELETE ON posts
FOR EACH ROW
BEGIN
    UPDATE users 
    SET post_count = MAX(0, post_count - 1) 
    WHERE id = OLD.author_id;
END;

-- Trigger to increment comment_count when a comment is created
CREATE TRIGGER increment_comment_count_on_insert
AFTER INSERT ON comments
FOR EACH ROW
BEGIN
    UPDATE users 
    SET comment_count = comment_count + 1 
    WHERE id = NEW.author_id;
END;

-- Trigger to decrement comment_count when a comment is deleted
CREATE TRIGGER decrement_comment_count_on_delete
AFTER DELETE ON comments
FOR EACH ROW
BEGIN
    UPDATE users 
    SET comment_count = MAX(0, comment_count - 1) 
    WHERE id = OLD.author_id;
END;

-- Recalculate all counters to ensure they're accurate
-- This is important for existing data and seed data
UPDATE users SET post_count = (
    SELECT COUNT(*) FROM posts WHERE posts.author_id = users.id
);

UPDATE users SET comment_count = (
    SELECT COUNT(*) FROM comments WHERE comments.author_id = users.id
);

-- +migrate Down
-- Drop triggers
DROP TRIGGER IF EXISTS increment_post_count_on_insert;
DROP TRIGGER IF EXISTS decrement_post_count_on_delete;
DROP TRIGGER IF EXISTS increment_comment_count_on_insert;
DROP TRIGGER IF EXISTS decrement_comment_count_on_delete;
