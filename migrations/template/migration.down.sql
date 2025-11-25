-- Rollback migration for [same description as .up.sql]
-- This should UNDO everything in the corresponding .up.sql file
-- Order matters: Reverse the order of operations from .up.sql

-- Example 1: Remove indexes first (before dropping table)
DROP INDEX IF EXISTS idx_table_unique_column;
DROP INDEX IF EXISTS idx_table_column;

-- Example 2: Drop table
DROP TABLE IF EXISTS table_name;

-- Example 3: Remove column (SQLite limitation - requires table rebuild)
-- NOTE: SQLite doesn't support DROP COLUMN directly before version 3.35.0
-- For older SQLite versions, you need to rebuild the table:
-- 
-- CREATE TABLE table_name_new (
--     id INTEGER PRIMARY KEY AUTOINCREMENT,
--     column1 TEXT NOT NULL,
--     -- removed: column2 INTEGER,
--     created_at DATETIME NOT NULL
-- );
-- INSERT INTO table_name_new SELECT id, column1, created_at FROM table_name;
-- DROP TABLE table_name;
-- ALTER TABLE table_name_new RENAME TO table_name;
-- Recreate indexes...

-- Example 4: Undo data migration
-- If you set values in .up.sql, reset them here
UPDATE table_name SET new_column = NULL WHERE new_column = 'default_value';

-- Example 5: If you can't rollback (destructive operation)
-- Document why:
-- NOTE: This migration cannot be fully rolled back because it deletes data.
-- Forward-only migration - do not use Rollback() in production.
