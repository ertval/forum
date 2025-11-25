// Package database provides database connection management and migrations.
//
// The migration system uses industry-standard practices:
//   - Transactions wrap each migration (with SQLite DDL awareness)
//   - go:embed bundles migrations into the binary
//   - Migration locking prevents concurrent runs
//   - SHA256 checksums detect changed migration content
//   - Separate .up.sql and .down.sql files for clarity
//   - Version() and Rollback() methods for migration management
package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Migrator handles database schema migrations.
// It executes SQL migration files in order to initialize and update the database schema.
// All migrations are wrapped in transactions where possible (SQLite has DDL transaction limitations).
type Migrator struct {
	conn         *Connection
	migrationsFS fs.FS
}

// migration represents a single database migration with up and down SQL.
type migration struct {
	version  int
	name     string
	upSQL    string
	downSQL  string
	checksum string // SHA256 of upSQL
}

// NewMigrator creates a new database migrator.
// The migrator uses the provided filesystem to load migration files.
// Typically, you pass migrations.FS() from the migrations package which embeds .sql files.
func NewMigrator(conn *Connection, migrationsFS fs.FS) *Migrator {
	return &Migrator{
		conn:         conn,
		migrationsFS: migrationsFS,
	}
}

// Migrate runs all pending migrations.
// Migrations are executed in order based on their version numbers.
// Each migration runs in a transaction where SQLite permits (most DDL is transactional).
// Returns an error if any migration fails, including the migration name and SQL for debugging.
func (m *Migrator) Migrate(ctx context.Context) error {
	// Initialize migration infrastructure
	if err := m.initMigrationTables(ctx); err != nil {
		return fmt.Errorf("failed to initialize migration tables: %w", err)
	}

	// Acquire migration lock to prevent concurrent migrations
	if err := m.acquireLock(ctx); err != nil {
		return fmt.Errorf("failed to acquire migration lock: %w", err)
	}
	defer m.releaseLock(ctx)

	// Load migrations from embedded filesystem
	migrations, err := m.loadMigrations()
	if err != nil {
		return fmt.Errorf("failed to load migrations: %w", err)
	}

	// Get applied migrations
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Apply pending migrations
	for _, mig := range migrations {
		if appliedMig, exists := applied[mig.version]; exists {
			// Verify checksum matches (skip verification if applied checksum is empty - backward compatibility)
			if appliedMig.checksum != "" && appliedMig.checksum != mig.checksum {
				return fmt.Errorf(
					"migration %03d_%s has been modified (checksum mismatch)\nExpected: %s\nGot: %s",
					mig.version, mig.name, appliedMig.checksum, mig.checksum,
				)
			}
			continue // already applied
		}

		// Apply the migration in a transaction
		if err := m.applyMigration(ctx, mig); err != nil {
			return err // error already includes migration details
		}
	}

	return nil
}

// Rollback rolls back the last applied migration.
// Returns an error if no migrations have been applied or if the rollback fails.
func (m *Migrator) Rollback(ctx context.Context) error {
	// Get current version
	version, err := m.Version(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}
	if version == 0 {
		return fmt.Errorf("no migrations to rollback")
	}

	// Acquire migration lock
	if err := m.acquireLock(ctx); err != nil {
		return fmt.Errorf("failed to acquire migration lock: %w", err)
	}
	defer m.releaseLock(ctx)

	// Load migrations to find the one to rollback
	migrations, err := m.loadMigrations()
	if err != nil {
		return fmt.Errorf("failed to load migrations: %w", err)
	}

	var targetMigration *migration
	for _, mig := range migrations {
		if mig.version == version {
			targetMigration = &mig
			break
		}
	}
	if targetMigration == nil {
		return fmt.Errorf("migration version %d not found in migration files", version)
	}

	if targetMigration.downSQL == "" {
		return fmt.Errorf("migration %03d_%s has no down migration", version, targetMigration.name)
	}

	// Apply rollback in a transaction
	if err := m.rollbackMigration(ctx, *targetMigration); err != nil {
		return err
	}

	return nil
}

// Version returns the current database schema version.
// Returns 0 if no migrations have been applied.
func (m *Migrator) Version(ctx context.Context) (int, error) {
	var version int
	err := m.conn.DB().QueryRowContext(ctx,
		"SELECT COALESCE(MAX(version), 0) FROM schema_migrations",
	).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to query version: %w", err)
	}
	return version, nil
}

// initMigrationTables creates the schema_migrations and migrations_lock tables if they don't exist.
func (m *Migrator) initMigrationTables(ctx context.Context) error {
	// Create schema_migrations table with checksum column
	_, err := m.conn.DB().ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at DATETIME NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Create migrations_lock table for preventing concurrent migrations
	// SQLite doesn't support row-level locking well, so we use a simple lock table
	_, err = m.conn.DB().ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS migrations_lock (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			locked INTEGER NOT NULL DEFAULT 0,
			locked_at DATETIME,
			locked_by TEXT
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations_lock table: %w", err)
	}

	// Initialize lock row if it doesn't exist
	_, err = m.conn.DB().ExecContext(ctx, `
		INSERT OR IGNORE INTO migrations_lock (id, locked) VALUES (1, 0);
	`)
	if err != nil {
		return fmt.Errorf("failed to initialize migrations_lock: %w", err)
	}

	// Check if checksum column exists in schema_migrations (for backward compatibility)
	// If not, add it - this handles upgrading from old migration system
	var checksumExists bool
	rows, err := m.conn.DB().QueryContext(ctx, "PRAGMA table_info(schema_migrations)")
	if err != nil {
		return fmt.Errorf("failed to check schema_migrations columns: %w", err)
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return fmt.Errorf("failed to scan table_info: %w", err)
		}
		if name == "checksum" {
			checksumExists = true
			break
		}
	}
	rows.Close()

	if !checksumExists {
		// Add checksum column to existing schema_migrations table
		// Use empty string default for backward compatibility with older migrations
		_, err = m.conn.DB().ExecContext(ctx, `
			ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT '';
		`)
		if err != nil {
			return fmt.Errorf("failed to add checksum column to schema_migrations: %w", err)
		}
	}

	return nil
}

// acquireLock acquires the migration lock to prevent concurrent migrations.
// Uses a simple spinlock with timeout.
func (m *Migrator) acquireLock(ctx context.Context) error {
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	hostname := "unknown"
	// Try to get hostname for debugging

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			var lockedBy string
			var lockedAt string
			err := m.conn.DB().QueryRowContext(ctx,
				"SELECT locked_by, locked_at FROM migrations_lock WHERE id = 1",
			).Scan(&lockedBy, &lockedAt)
			if err != nil {
				return fmt.Errorf("migration lock timeout (unable to read lock info: %w)", err)
			}
			return fmt.Errorf("migration lock timeout (locked by %s at %s)", lockedBy, lockedAt)
		case <-ticker.C:
			// Attempt to acquire lock
			result, err := m.conn.DB().ExecContext(ctx, `
				UPDATE migrations_lock 
				SET locked = 1, locked_at = datetime('now'), locked_by = ?
				WHERE id = 1 AND locked = 0
			`, hostname)
			if err != nil {
				return fmt.Errorf("failed to acquire lock: %w", err)
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("failed to check lock acquisition: %w", err)
			}
			if rowsAffected > 0 {
				return nil // lock acquired
			}
		}
	}
}

// releaseLock releases the migration lock.
func (m *Migrator) releaseLock(ctx context.Context) error {
	_, err := m.conn.DB().ExecContext(ctx, `
		UPDATE migrations_lock 
		SET locked = 0, locked_at = NULL, locked_by = NULL
		WHERE id = 1
	`)
	if err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}
	return nil
}

// loadMigrations loads all migrations from the embedded filesystem.
// Expects files named like: 001_description.up.sql and 001_description.down.sql
func (m *Migrator) loadMigrations() ([]migration, error) {
	migrationMap := make(map[int]*migration)

	err := fs.WalkDir(m.migrationsFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		filename := d.Name()

		// Skip non-SQL files
		if !strings.HasSuffix(filename, ".sql") {
			return nil
		}

		// Skip files that don't match .up.sql or .down.sql pattern
		if !strings.HasSuffix(filename, ".up.sql") && !strings.HasSuffix(filename, ".down.sql") {
			return nil
		}

		// Parse version from filename: NNN_description.{up|down}.sql
		parts := strings.SplitN(filename, "_", 2)
		if len(parts) < 2 {
			return nil // skip files without version prefix
		}

		version, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil // skip files with invalid version
		}

		// Extract name (everything between version and .up/.down.sql)
		var name string
		isUp := strings.HasSuffix(filename, ".up.sql")
		if isUp {
			name = strings.TrimSuffix(strings.TrimPrefix(filename, parts[0]+"_"), ".up.sql")
		} else {
			name = strings.TrimSuffix(strings.TrimPrefix(filename, parts[0]+"_"), ".down.sql")
		}

		// Read file content
		content, err := fs.ReadFile(m.migrationsFS, path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", filename, err)
		}

		// Get or create migration entry
		mig, exists := migrationMap[version]
		if !exists {
			mig = &migration{
				version: version,
				name:    name,
			}
			migrationMap[version] = mig
		}

		// Set SQL content
		if isUp {
			mig.upSQL = strings.TrimSpace(string(content))
			// Calculate checksum of up SQL
			hash := sha256.Sum256([]byte(mig.upSQL))
			mig.checksum = fmt.Sprintf("%x", hash)
		} else {
			mig.downSQL = strings.TrimSpace(string(content))
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk migrations directory: %w", err)
	}

	// Convert map to sorted slice
	migrations := make([]migration, 0, len(migrationMap))
	for _, mig := range migrationMap {
		// Skip migrations without up SQL
		if mig.upSQL == "" {
			continue
		}
		migrations = append(migrations, *mig)
	}
	slices.SortFunc(migrations, func(a, b migration) int {
		return a.version - b.version
	})

	return migrations, nil
}

// getAppliedMigrations returns a map of applied migrations with their checksums.
func (m *Migrator) getAppliedMigrations(ctx context.Context) (map[int]migration, error) {
	rows, err := m.conn.DB().QueryContext(ctx,
		"SELECT version, name, checksum, applied_at FROM schema_migrations ORDER BY version",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]migration)
	for rows.Next() {
		var mig migration
		var appliedAt string
		err := rows.Scan(&mig.version, &mig.name, &mig.checksum, &appliedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan migration row: %w", err)
		}
		applied[mig.version] = mig
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating migration rows: %w", err)
	}

	return applied, nil
}

// applyMigration applies a single migration in a transaction.
// SQLite supports transactions for most DDL, but some operations cannot be rolled back.
func (m *Migrator) applyMigration(ctx context.Context, mig migration) error {
	// Begin transaction
	tx, err := m.conn.DB().BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction for migration %03d_%s: %w", mig.version, mig.name, err)
	}
	defer tx.Rollback() // rollback if we don't commit

	// Execute migration SQL
	_, err = tx.ExecContext(ctx, mig.upSQL)
	if err != nil {
		return fmt.Errorf(
			"failed to execute migration %03d_%s:\nSQL:\n%s\nError: %w",
			mig.version, mig.name, mig.upSQL, err,
		)
	}

	// Record migration in schema_migrations
	_, err = tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, name, checksum, applied_at) 
		 VALUES (?, ?, ?, datetime('now'))`,
		mig.version, mig.name, mig.checksum,
	)
	if err != nil {
		return fmt.Errorf("failed to record migration %03d_%s: %w", mig.version, mig.name, err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration %03d_%s: %w", mig.version, mig.name, err)
	}

	return nil
}

// rollbackMigration rolls back a single migration in a transaction.
// Note: Some SQLite DDL operations cannot be rolled back (e.g., DROP TABLE).
// The down migration should be carefully tested before use in production.
func (m *Migrator) rollbackMigration(ctx context.Context, mig migration) error {
	// Begin transaction
	tx, err := m.conn.DB().BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction for rollback %03d_%s: %w", mig.version, mig.name, err)
	}
	defer tx.Rollback() // rollback if we don't commit

	// Execute down migration SQL
	_, err = tx.ExecContext(ctx, mig.downSQL)
	if err != nil {
		return fmt.Errorf(
			"failed to execute rollback %03d_%s:\nSQL:\n%s\nError: %w",
			mig.version, mig.name, mig.downSQL, err,
		)
	}

	// Remove migration from schema_migrations
	_, err = tx.ExecContext(ctx,
		"DELETE FROM schema_migrations WHERE version = ?",
		mig.version,
	)
	if err != nil {
		return fmt.Errorf("failed to remove migration record %03d_%s: %w", mig.version, mig.name, err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit rollback %03d_%s: %w", mig.version, mig.name, err)
	}

	return nil
}
