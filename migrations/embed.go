// Package migrations provides embedded migration files for the forum application.
// This package uses go:embed to bundle all migration files into the application binary.
package migrations

import (
	"embed"
	"io/fs"
)

//go:embed *.sql
var files embed.FS

// FS returns the embedded filesystem containing all migration files.
// This is used by the database migrator to load and execute migrations.
func FS() fs.FS {
	return files
}
