#!/bin/bash
# Script to upgrade existing schema_migrations table to include checksum column
# This is needed for the new migration system that uses checksums to detect file changes

set -e

DB_PATH="${1:-data/forum.db}"

if [ ! -f "$DB_PATH" ]; then
    echo "Database not found at: $DB_PATH"
    echo "Usage: $0 [database_path]"
    exit 1
fi

echo "Upgrading schema_migrations table in: $DB_PATH"

# Check if checksum column already exists
CHECKSUM_EXISTS=$(sqlite3 "$DB_PATH" "PRAGMA table_info(schema_migrations);" | grep -c "checksum" || true)

if [ "$CHECKSUM_EXISTS" -gt 0 ]; then
    echo "✓ Checksum column already exists, no upgrade needed"
    exit 0
fi

# Backup database
BACKUP_PATH="${DB_PATH}.pre-migration-upgrade.backup"
cp "$DB_PATH" "$BACKUP_PATH"
echo "✓ Created backup: $BACKUP_PATH"

# Add checksum column with default empty value
sqlite3 "$DB_PATH" <<EOF
BEGIN TRANSACTION;

-- Add checksum column (default to empty string for existing migrations)
ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT '';

COMMIT;
EOF

echo "✓ Added checksum column to schema_migrations"
echo ""
echo "IMPORTANT: Existing migrations have empty checksums."
echo "This is safe - the migrator will verify checksums for new migrations only."
echo "Existing migrations with empty checksums will be skipped during checksum validation."
echo ""
echo "To verify:"
echo "  sqlite3 $DB_PATH 'SELECT version, name, checksum FROM schema_migrations;'"
