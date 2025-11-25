#!/bin/bash
# Fix compilation errors from migration refactoring

set -e

echo "Fixing cmd/forum/wire/app.go..."
# Add import for migrations package and context
sed -i '/"forum\/internal\/platform\/database"/a\	"forum/migrations"\
	"context"' cmd/forum/wire/app.go

# Fix NewMigrator call to add migrations.FS()
sed -i 's/migrator := database\.NewMigrator(dbConn)/migrator := database.NewMigrator(dbConn, migrations.FS())/' cmd/forum/wire/app.go

# Fix Migrate call to use context and remove path parameter
sed -i 's/if err := migrator\.Migrate(cfg\.Database\.MigrationsDir); err != nil {/if err := migrator.Migrate(context.Background()); err != nil {/' cmd/forum/wire/app.go

echo "✓ Fixed cmd/forum/wire/app.go"

echo "All wire files fixed!"
