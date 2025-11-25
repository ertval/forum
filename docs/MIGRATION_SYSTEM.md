# Migration System Documentation

## Overview

The Forum application uses an idiomatic, industry-standard Go migration system with the following features:

- **Transaction-wrapped migrations**: Each migration runs in a transaction with SQLite DDL awareness
- **Embedded migrations**: `go:embed` bundles all migrations into the application binary
- **Migration locking**: Prevents concurrent migration execution using a lock table
- **SHA256 checksums**: Detects if migration files have been modified after being applied
- **Separate .up/.down files**: Clear separation of forward and rollback migrations
- **Robust version tracking**: Complete migration history with checksums
- **Comprehensive error handling**: Clear failure messages with migration name and SQL content

## File Structure

```
migrations/
├── embed.go                          # Embeds *.sql files using go:embed
├── 001_auth_create_sessions.up.sql   # Migration 1 - forward
├── 001_auth_create_sessions.down.sql # Migration 1 - rollback
├── 002_user_create_users.up.sql     # Migration 2 - forward
├── 002_user_create_users.down.sql   # Migration 2 - rollback
└── ...
```

### File Naming Convention

- **Format**: `NNN_module_description.{up|down}.sql`
- **NNN**: Zero-padded version number (001, 002, 003, etc.)
- **module**: Which module this migration belongs to (auth, user, post, etc.)
- **description**: Brief description of what the migration does
- **Suffix**: `.up.sql` for forward migrations, `.down.sql` for rollbacks

**Examples**:
- `001_auth_create_sessions.up.sql`
- `002_user_create_users.up.sql`
- `003_post_create_tables.up.sql`

## Migration Tables

The system creates and manages two tables:

### schema_migrations

Tracks which migrations have been applied:

```sql
CREATE TABLE schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    checksum TEXT NOT NULL,  -- SHA256 of the up SQL
    applied_at DATETIME NOT NULL
);
```

### migrations_lock

Prevents concurrent migration execution:

```sql
CREATE TABLE migrations_lock (
    id INTEGER PRIMARY KEY CHECK (id = 1),  -- Always 1 (singleton)
    locked INTEGER NOT NULL DEFAULT 0,
    locked_at DATETIME,
    locked_by TEXT
);
```

## Usage

### Running Migrations

Migrations run automatically on application startup. In your main application:

```go
import (
    "context"
    "forum/internal/platform/database"
    "forum/migrations"
)

func initDatabase(ctx context.Context) error {
    conn, err := database.NewConnection(cfg.DatabasePath)
    if err != nil {
        return err
    }
    
    migrator := database.NewMigrator(conn, migrations.FS())
    if err := migrator.Migrate(ctx); err != nil {
        return fmt.Errorf("migrations failed: %w", err)
    }
    
    return nil
}
```

### Checking Current Version

```go
version, err := migrator.Version(ctx)
if err != nil {
    log.Fatalf("failed to get version: %v", err)
}
fmt.Printf("Database schema version: %d\n", version)
```

### Rolling Back a Migration

**⚠️ Use with caution in production!**

```go
err := migrator.Rollback(ctx)
if err != nil {
    log.Fatalf("rollback failed: %v", err)
}
```

Rollback will:
1. Execute the `.down.sql` for the latest applied migration
2. Remove the migration record from `schema_migrations`
3. Both operations happen in a transaction

## Creating New Migrations

### 1. Create Forward Migration

Create `NNN_module_description.up.sql`:

```sql
-- migrations/008_user_add_email_verification.up.sql
ALTER TABLE users ADD COLUMN email_verified INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN verification_token TEXT;
CREATE INDEX idx_users_verification_token ON users(verification_token);
```

### 2. Create Rollback Migration

Create `NNN_module_description.down.sql`:

```sql
-- migrations/008_user_add_email_verification.down.sql
DROP INDEX IF EXISTS idx_users_verification_token;
-- Note: SQLite doesn't support DROP COLUMN directly
-- For column removal, you need to rebuild the table (see SQLite migration guide)
```

### 3. Test Locally

```bash
# Run migrations
make go

# Or run migration script directly
go run scripts/seed/run_migrations.go

# Check version
sqlite3 data/forum.db "SELECT version, name, applied_at FROM schema_migrations ORDER BY version;"
```

## SQLite Migration Considerations

### Supported Operations (Transactional)

✅ **These work well in transactions and can be rolled back:**

- `CREATE TABLE`
- `DROP TABLE`
- `ALTER TABLE ... ADD COLUMN`
- `CREATE INDEX`
- `DROP INDEX`
- `INSERT`, `UPDATE`, `DELETE` (data migrations)

### Limited Operations (Require Table Rebuild)

⚠️ **These require recreating the table:**

- Dropping a column
- Changing column type
- Changing column constraints
- Renaming columns (pre-SQLite 3.25.0)

**Pattern for table rebuilds:**

```sql
-- Create new table with desired schema
CREATE TABLE users_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE
    -- password_hash column removed
);

-- Copy data
INSERT INTO users_new (id, username, email)
SELECT id, username, email FROM users;

-- Drop old table
DROP TABLE users;

-- Rename new table
ALTER TABLE users_new RENAME TO users;

-- Recreate indexes
CREATE UNIQUE INDEX idx_users_username ON users(username);
CREATE UNIQUE INDEX idx_users_email ON users(email);
```

### Non-Rollbackable Operations

⚠️ **These cannot be fully rolled back:**

- Dropped tables with data
- Deleted data
- Type conversions that lose precision

For production databases with data:
1. Always test migrations on a copy first
2. Backup the database before migration
3. Consider making migrations forward-only

## Checksum Verification

The migrator automatically:
- Calculates SHA256 checksum of each `.up.sql` file when loading
- Stores checksum in `schema_migrations` when applying
- Verifies checksum matches on subsequent runs

**If a migration file changes after being applied:**

```
Error: migration 003_post_create_tables has been modified (checksum mismatch)
Expected: a1b2c3d4e5f6...
Got: f6e5d4c3b2a1...
```

**Resolution:**
1. **Never modify applied migrations** - Create a new migration instead
2. If you must fix an error in development, drop the database and re-migrate
3. In production, this is a hard stop - create a compensating migration

## Migration Locking

**Purpose**: Prevents multiple migration processes from running concurrently

**How it works:**
1. Migrator attempts to acquire lock via `UPDATE ... WHERE locked = 0`
2. Uses 30-second timeout with 100ms retry interval
3. Lock is automatically released on completion or error
4. Lock includes hostname for debugging

**Lock timeout error:**

```
Error: migration lock timeout (locked by hostname at 2024-01-15 10:30:00)
```

**Resolution:**
- Wait for current migration to complete
- If migration crashed, manually release: `UPDATE migrations_lock SET locked = 0 WHERE id = 1`

## Error Handling

All migration errors include:
- Migration version and name
- Full SQL that failed
- Root cause error

**Example error:**

```
failed to execute migration 003_post_create_tables:
SQL:
CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ...
);
Error: table posts already exists
```

## Testing Migrations

### Unit Tests

See `internal/platform/database/migrator_test.go` for examples.

### Integration Tests

```go
func TestMigrations(t *testing.T) {
    // Create temp database
    conn := setupTestDB(t)
    defer conn.Close()
    
    ctx := context.Background()
    migrator := database.NewMigrator(conn, migrations.FS())
    
    // Apply migrations
    err := migrator.Migrate(ctx)
    require.NoError(t, err)
    
    // Verify version
    version, err := migrator.Version(ctx)
    require.NoError(t, err)
    assert.Equal(t, 7, version) // Current number of migrations
    
    // Verify tables exist
    var count int
    err = conn.DB().QueryRow("SELECT COUNT(*) FROM posts").Scan(&count)
    require.NoError(t, err)
}
```

## Best Practices

### ✅ Do

1. **Always add new migrations** - Never modify existing ones
2. **Test on a copy** - Test migrations on a database copy with production-like data
3. **Backup before applying** - `cp data/forum.db data/forum.db.backup`
4. **Make migrations idempotent** - Use `IF NOT EXISTS`, `IF EXISTS` where possible
5. **Keep migrations small** - One logical change per migration
6. **Add comments** - Explain non-obvious changes
7. **Version migrations sequentially** - Use next available number

### ❌ Don't

1. **Don't modify applied migrations** - Create new migrations instead
2. **Don't skip versions** - Keep sequential numbering
3. **Don't mix concerns** - One migration = one logical change
4. **Don't forget down migrations** - Always provide rollback (where possible)
5. **Don't hard-delete in production** - Consider soft deletes for data safety

## Troubleshooting

### "table already exists" Error

**Cause**: Migration was partially applied or manually run

**Solution**:
```sql
-- Mark migration as applied (after verifying schema is correct)
INSERT INTO schema_migrations (version, name, checksum, applied_at)
VALUES (3, 'post_create_tables', 'checksum_here', datetime('now'));
```

### "column already exists" Error

**Cause**: Column was added manually or via partial migration

**Solution**: Same as above - verify schema and mark as applied

### Checksum Mismatch

**Cause**: Migration file was edited after being applied

**Solution**:
1. Development: Drop DB and re-migrate
2. Production: Create compensating migration  - DO NOT modify original

### Lock Timeout

**Cause**: Another migration is running or crashed while holding lock

**Solution**:
```sql
-- Check lock status
SELECT * FROM migrations_lock;

-- If migration crashed, release lock
UPDATE migrations_lock SET locked = 0, locked_at = NULL, locked_by = NULL WHERE id = 1;
```

## Migration Workflow

```
1. Identify schema change needed
   ↓
2. Create NNN_module_description.up.sql
   ↓
3. Create NNN_module_description.down.sql
   ↓
4. Test locally (up → down → up)
   ↓
5. Commit both files
   ↓
6. Deploy (migrations auto-run on startup)
   ↓
7. Verify version and schema
```

## Future Enhancements

Possible improvements (not yet implemented):

- [ ] CLI tool for migration management (`forum migrate up/down/version`)
- [ ] Dry-run mode
- [ ] Migration templates generator
- [ ] Automatic backups before migration
- [ ] Migration dependency graph
- [ ] Parallel migration execution (where safe)
- [ ] Migration validation (SQL parsing)
