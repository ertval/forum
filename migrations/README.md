# Database Migrations

This directory contains SQL migration files for the Forum application.

## 🚀 Quick Reference

**See**: [MIGRATIONS_GUIDE.md](MIGRATIONS_GUIDE.md) for quick start  
**Full docs**: [../docs/MIGRATION_SYSTEM.md](../docs/MIGRATION_SYSTEM.md) for comprehensive documentation

## Migration System Features

✅ **Embedded in binary** - Uses `go:embed` to bundle migrations  
✅ **Transaction-wrapped** - Each migration runs in a transaction  
✅ **Checksum verification** - SHA256 checksums detect modified files  
✅ **Migration locking** - Prevents concurrent execution  
✅ **Rollback support** - `.down.sql` files for rollback  
✅ **Version tracking** - Complete migration history

## File Structure

```
migrations/
├── embed.go                         # Embeds all *.sql files
├── 001_auth_create_sessions.up.sql  # Migration 1 - forward
├── 001_auth_create_sessions.down.sql # Migration 1 - rollback
├── 002_user_create_users.up.sql    # Migration 2 - forward
├── 002_user_create_users.down.sql  # Migration 2 - rollback
└── template/                        # Templates for new migrations
    ├── migration.up.sql
    └── migration.down.sql
```

## Migration Naming Convention

**Format**: `NNN_module_description.{up|down}.sql`

- **NNN**: Zero-padded version number (001, 002, 003, etc.)
- **module**: Which module (auth, user, post, comment, moderation, etc.)
- **description**: Brief description (create_sessions, add_email_verification, etc.)
- **Suffix**: `.up.sql` for forward, `.down.sql` for rollback

**Examples**:
- `001_auth_create_sessions.up.sql`
- `002_user_create_users.up.sql`
- `003_post_create_tables.up.sql`

## Module Organization

Migrations are organized by module prefix:

- `00X_auth_*`: Authentication and session tables
- `00X_user_*`: User management tables
- `00X_post_*`: Post and category tables
- `00X_comment_*`: Comment tables
- `00X_reaction_*`: Reaction (likes/dislikes) tables
- `00X_moderation_*`: Moderation and report tables
- `00X_notification_*`: Notification tables

## Applying Migrations

**Automatic**: Migrations run on application startup

**Manual**:
```bash
go run scripts/seed/run_migrations.go
```

**Check version**:
```bash
sqlite3 data/forum.db "SELECT version, name, checksum FROM schema_migrations ORDER BY version;"
```

## Creating New Migrations

1. Copy templates from `template/` directory
2. Rename with next version number and description
3. Edit `.up.sql` with forward migration SQL
4. Edit `.down.sql` with rollback SQL
5. Test locally
6. Commit both files

See [MIGRATIONS_GUIDE.md](MIGRATIONS_GUIDE.md) for detailed instructions.

## Important Notes

⚠️ **Never modify applied migrations** - Create new migrations instead  
⚠️ **Always backup before production migration** - `cp data/forum.db data/forum.db.backup`  
⚠️ **Test rollbacks** - SQLite has limitations on column drops  
✅ **Keep migrations sequential** - Don't skip version numbers

