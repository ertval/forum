-- Migration: [Brief description of what this migration does]
-- Module: [module name: auth, user, post, comment, etc.]
-- Version: [NNN]

-- Forward migration: Create or modify schema
-- Examples below - delete what you don't need

-- Example 1: Add a column
ALTER TABLE table_name ADD COLUMN new_column_name TEXT;

-- Example 2: Create a table
CREATE TABLE IF NOT EXISTS table_name (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    column1 TEXT NOT NULL,
    column2 INTEGER,
    created_at DATETIME NOT NULL,
    FOREIGN KEY (column1) REFERENCES other_table(id) ON DELETE CASCADE
);

-- Example 3: Create indexes
CREATE INDEX idx_table_column ON table_name(column_name);
CREATE UNIQUE INDEX idx_table_unique_column ON table_name(unique_column);

-- Example 4: Data migration / backfill
UPDATE table_name SET new_column = 'default_value' WHERE new_column IS NULL;

-- Example 5: Add multiple columns
ALTER TABLE users ADD COLUMN email_verified INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN verification_token TEXT;
ALTER TABLE users ADD COLUMN verification_sent_at DATETIME;
