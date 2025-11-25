package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"forum/internal/platform/database"
	"forum/migrations"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := "./data/forum.db"
	conn, err := database.NewConnection(dbPath)
	if err != nil {
		log.Fatalf("failed to open DB: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	migrator := database.NewMigrator(conn, migrations.FS())
	if err := migrator.Migrate(ctx); err != nil {
		log.Fatalf("migrate failed: %v", err)
	}

	fmt.Println("✅ Migrations applied")

	// Verify `users` table columns
	rows, err := conn.DB().Query("PRAGMA table_info(users);")
	if err != nil {
		log.Fatalf("failed to query table info: %v", err)
	}
	defer rows.Close()

	fmt.Println("users table columns:")
	for rows.Next() {
		var cid int
		var name string
		var ctype string
		var notnull int
		var dflt interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			log.Fatalf("scan failed: %v", err)
		}
		fmt.Printf("- %s (%s)\n", name, ctype)
	}

	// Optional: quick sanity check if password_hash exists
	var exists int
	err = conn.DB().QueryRow("SELECT COUNT(1) FROM pragma_table_info('users') WHERE name='password_hash'").Scan(&exists)
	if err != nil && err != sql.ErrNoRows {
		log.Fatalf("failed to check column existence: %v", err)
	}
	if exists > 0 {
		fmt.Println("password_hash column exists ✅")
	} else {
		fmt.Println("password_hash column NOT found — something went wrong")
	}
}
