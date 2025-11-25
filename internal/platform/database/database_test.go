package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNewConnection(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		wantErr bool
		cleanup func()
	}{
		{
			name:    "in-memory database",
			dsn:     ":memory:",
			wantErr: false,
			cleanup: func() {},
		},
		{
			name:    "file database with simple path",
			dsn:     "./test_forum.db",
			wantErr: false,
			cleanup: func() {
				os.Remove("./test_forum.db")
			},
		},
		{
			name:    "file database with nested directory",
			dsn:     "./testdata/nested/test.db",
			wantErr: false,
			cleanup: func() {
				os.RemoveAll("./testdata")
			},
		},
		{
			name:    "file database with URI and params",
			dsn:     "file:./test_uri.db?cache=shared&mode=rwc",
			wantErr: false,
			cleanup: func() {
				os.Remove("./test_uri.db")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.cleanup()

			conn, err := NewConnection(tt.dsn)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewConnection() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if conn == nil {
					t.Error("NewConnection() returned nil connection")
					return
				}
				if conn.DB() == nil {
					t.Error("NewConnection().DB() returned nil database")
				}

				// Test Ping
				if err := conn.Ping(); err != nil {
					t.Errorf("Connection.Ping() failed: %v", err)
				}

				// Test Close
				if err := conn.Close(); err != nil {
					t.Errorf("Connection.Close() failed: %v", err)
				}

				// Ping should fail after close
				if err := conn.Ping(); err == nil {
					t.Error("Connection.Ping() should fail after Close()")
				}
			}
		})
	}
}

func TestConnection_DirectoryCreation(t *testing.T) {
	testDir := "./testdata/auto_created"
	dbPath := filepath.Join(testDir, "test.db")
	defer os.RemoveAll("./testdata")

	// Ensure directory doesn't exist
	os.RemoveAll("./testdata")

	conn, err := NewConnection(dbPath)
	if err != nil {
		t.Fatalf("NewConnection() failed: %v", err)
	}
	defer conn.Close()

	// Check if directory was created
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		t.Error("Directory was not created")
	}

	// Check if database file exists
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("Database file was not created")
	}
}

func TestConnection_DB(t *testing.T) {
	conn, err := NewConnection(":memory:")
	if err != nil {
		t.Fatalf("NewConnection() failed: %v", err)
	}
	defer conn.Close()

	db := conn.DB()
	if db == nil {
		t.Fatal("DB() returned nil")
	}

	// Test that we can execute a query
	_, err = db.Exec("CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT)")
	if err != nil {
		t.Errorf("Failed to execute query on DB(): %v", err)
	}
}

func TestConnection_Close(t *testing.T) {
	conn, err := NewConnection(":memory:")
	if err != nil {
		t.Fatalf("NewConnection() failed: %v", err)
	}

	// First close should succeed
	if err := conn.Close(); err != nil {
		t.Errorf("First Close() failed: %v", err)
	}

	// Second close should not panic and should succeed (no-op)
	if err := conn.Close(); err != nil {
		t.Errorf("Second Close() failed: %v", err)
	}
}

func TestConnection_Ping(t *testing.T) {
	t.Run("successful ping", func(t *testing.T) {
		conn, err := NewConnection(":memory:")
		if err != nil {
			t.Fatalf("NewConnection() failed: %v", err)
		}
		defer conn.Close()

		if err := conn.Ping(); err != nil {
			t.Errorf("Ping() failed: %v", err)
		}
	})

	t.Run("ping after close", func(t *testing.T) {
		conn, err := NewConnection(":memory:")
		if err != nil {
			t.Fatalf("NewConnection() failed: %v", err)
		}

		conn.Close()

		if err := conn.Ping(); err == nil {
			t.Error("Ping() should fail after Close()")
		}
	})
}

func TestIndexOf(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		ch       byte
		expected int
	}{
		{
			name:     "character found at start",
			s:        "?param=value",
			ch:       '?',
			expected: 0,
		},
		{
			name:     "character found in middle",
			s:        "file:path?param",
			ch:       '?',
			expected: 9,
		},
		{
			name:     "character not found",
			s:        "nospecialchar",
			ch:       '?',
			expected: -1,
		},
		{
			name:     "empty string",
			s:        "",
			ch:       '?',
			expected: -1,
		},
		{
			name:     "multiple occurrences returns first",
			s:        "a?b?c",
			ch:       '?',
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := indexOf(tt.s, tt.ch)
			if result != tt.expected {
				t.Errorf("indexOf(%q, %q) = %d, want %d", tt.s, tt.ch, result, tt.expected)
			}
		})
	}
}

// TestConnection_ConcurrentAccess tests thread-safety of Connection
func TestConnection_ConcurrentAccess(t *testing.T) {
	// Use a file-based database with WAL mode for better concurrent support
	dbPath := "./test_concurrent.db"
	defer os.Remove(dbPath)
	defer os.Remove("./test_concurrent.db-wal")
	defer os.Remove("./test_concurrent.db-shm")

	conn, err := NewConnection(dbPath + "?_journal_mode=WAL")
	if err != nil {
		t.Fatalf("NewConnection() failed: %v", err)
	}
	defer conn.Close()

	// Create a table
	_, err = conn.DB().Exec("CREATE TABLE test (id INTEGER PRIMARY KEY, value INTEGER)")
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	// Run concurrent operations (reduced for SQLite limitations)
	const numGoroutines = 5
	const numOpsPerGoroutine = 50

	done := make(chan int, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(workerID int) {
			successCount := 0
			for j := 0; j < numOpsPerGoroutine; j++ {
				_, err := conn.DB().Exec("INSERT INTO test (value) VALUES (?)", workerID*1000+j)
				if err != nil {
					// SQLite may lock under heavy concurrent writes, that's expected
					continue
				}
				successCount++
			}
			done <- successCount
		}(i)
	}

	// Wait for all goroutines and count successes
	totalSuccess := 0
	for i := 0; i < numGoroutines; i++ {
		totalSuccess += <-done
	}

	// Verify some rows were inserted (may not be all due to locking)
	var count int
	err = conn.DB().QueryRow("SELECT COUNT(*) FROM test").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to count rows: %v", err)
	}

	if count < 1 {
		t.Errorf("Expected at least some rows to be inserted, got %d", count)
	}

	if count != totalSuccess {
		t.Errorf("Mismatch between success count %d and actual rows %d", totalSuccess, count)
	}

	t.Logf("Successfully inserted %d/%d rows with concurrent access", count, numGoroutines*numOpsPerGoroutine)
}

// TestMigrator_WithRealMigrations tests the migrator with actual project migration files
func TestMigrator_WithRealMigrations(t *testing.T) {
	// Skip if migrations directory doesn't exist
	migrationsPath := "../../../../migrations"
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		t.Skip("Migrations directory not found")
	}

	conn, err := NewConnection(":memory:")
	if err != nil {
		t.Fatalf("NewConnection() failed: %v", err)
	}
	defer conn.Close()

	// Create fs.FS from the directory path
	migrationsFS := os.DirFS(migrationsPath)

	migrator := NewMigrator(conn, migrationsFS)
	if err := migrator.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate() with real migrations failed: %v", err)
	}

	// Verify at least one migration was applied
	var count int
	err = conn.DB().QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query schema_migrations: %v", err)
	}
	if count == 0 {
		t.Error("Expected at least one migration to be applied")
	}

	t.Logf("Successfully applied %d migrations", count)
}

// Note: transaction-related tests were moved to `transaction_test.go` to avoid
// duplicate declarations across test files. The transaction test implementations
// live in that file; keep this placeholder comment here to explain the split.
