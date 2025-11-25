# Migrations Guide — Quick Reference

This is a practical quick-reference guide for creating migrations. For comprehensive documentation, see **[docs/MIGRATION_SYSTEM.md](../docs/MIGRATION_SYSTEM.md)**.

## Quick Start

### Creating a New Migration

1. **Determine next version number** (check existing files: `ls migrations/*.up.sql`)
2. **Create two files**:
   - `NNN_module_description.up.sql` - forward migration
   - `NNN_module_description.down.sql` - rollback migration

3. **Example**:

```bash
# migrations/008_user_add_email_verification.up.sql
ALTER TABLE users ADD COLUMN email_verified INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN verification_token TEXT;
CREATE INDEX idx_users_verification_token ON users(verification_token);
```

```bash
# migrations/008_user_add_email_verification.down.sql
DROP INDEX IF EXISTS idx_users_verification_token;
-- Note: SQLite doesn't support DROP COLUMN easily
-- See full documentation for table rebuild pattern
```

4. **Test locally**: `make go` (migrations run automatically)
5. **Commit both files**

## File Naming

- Format: `NNN_module_description.{up|down}.sql`
- NNN: Zero-padded version (001, 002, etc.)
- module: auth, user, post, comment, etc.
- description: What it does (create_sessions, add_password_hash, etc.)

## Running Migrations

**Automatic**: Migrations run on application startup

**Manual**:
```bash
go run scripts/seed/run_migrations.go
```

**Check version**:
```bash
sqlite3 data/forum.db "SELECT version, name FROM schema_migrations ORDER BY version;"
```

## SQLite Quick Tips

### ✅ Safe Operations
- `CREATE TABLE`
- `DROP TABLE`
- `ALTER TABLE ... ADD COLUMN`
- `CREATE INDEX`
- `DROP INDEX`

### ⚠️ Requires Table Rebuild
- DROP COLUMN
- Rename column
- Change column type
- Change constraints

**Table rebuild pattern**: See [docs/MIGRATION_SYSTEM.md](../docs/MIGRATION_SYSTEM.md#limited-operations-require-table-rebuild)

## Backup First

Always backup before migrating in production:

```bash
cp data/forum.db data/forum.db.backup
```

## Golden Rules

1. **Never modify applied migrations** - Create new ones instead
2. **Keep migrations sequential** - Don't skip version numbers
3. **Test on a copy** - Especially table rebuilds
4. **Write down migrations** - Even if SQLite doesn't support all rollbacks

## Need Help?

See comprehensive documentation: **[docs/MIGRATION_SYSTEM.md](../docs/MIGRATION_SYSTEM.md)**

Topics covered:
- Checksum verification
- Migration locking
- Error handling
- Testing strategies
- Troubleshooting
- Best practices

