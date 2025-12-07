# Database Migrations

Purpose: concise rules and quick reference for creating, ordering, and running SQLite migrations used by this project.

**Quick Commands:**
- `make migrate`: run the migrator
- `bash scripts/run_migrations.sh`: manual runner

**How migrations run:**
- The migrator creates and tracks applied migrations in the `schema_migrations` table and applies files in numeric order.
- The startup migration runner is in `internal/platform/database/migrations.go`.

## File layout & naming
- Filenames should be short and ordered with a numeric prefix: `NNN_description.sql` (e.g. `008_user_add_password_hash.sql`).
- Timestamps are also acceptable (e.g. `20231101120000_auth_create_sessions_table.sql`); the important part is a monotonic prefix that determines order.

## Migration structure
Each file must include an Up and Down section using these markers:

```sql
-- +migrate Up
-- SQL to apply the change

-- +migrate Down
-- SQL to rollback the change
```

## SQLite guidance (practical rules)
- ADD COLUMN: prefer `ALTER TABLE <table> ADD COLUMN <col> <type>` — fast and avoids full table rebuild.
- DROP/RENAME/TYPE CHANGE: requires table-rebuild pattern — create new table, copy data, drop old table, rename new table, recreate indexes/triggers.
- Indexes and triggers must be recreated when rebuilding tables.

## Idempotence & "already exists" errors
SQLite errors (e.g. `duplicate column name`) can happen when re-running migrations. Options:
1. Check `PRAGMA table_info(...)` before altering (via a wrapper script).
2. Run on a copy first and, if schema is already present, manually record the migration as applied.
3. For safe deployments, test migrations on a copy and mark applied after verification.

## Backfills and data migrations
- You may perform backfills in the same migration after adding a column. For large tables prefer batched backfills or background jobs.

## Rollback caveats
- Down migrations that require table rebuilds are potentially destructive — test on copies. In production prefer forward-only migrations and compensating changes.

## Manually mark a migration applied
If you verified a schema change is already present, mark it applied:

```sql
INSERT INTO schema_migrations (version, name, applied_at)
VALUES (8, '008_user_add_password_hash.sql', datetime('now'));
```

## Templates & examples
- See `migrations/000_template_migration.sql` for a ready template demonstrating both ADD COLUMN and full-table-rebuild patterns.

## Notes
- Always add a new migration file for each schema change; do not edit migrations that have already been applied in any environment.
- Back up the DB before running destructive migrations: `cp data/forum.db data/forum.db.bak`.

This README replaces the separate `MIGRATIONS_GUIDE.md` and aims to keep the rules compact and practical.
