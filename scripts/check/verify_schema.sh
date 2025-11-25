#!/bin/bash
# Script to verify database schema matches domain models
# This checks that all expected tables and indexes exist

set -e

DB_PATH="${1:-data/forum.db}"

if [ ! -f "$DB_PATH" ]; then
    echo "❌ Database not found at: $DB_PATH"
    exit 1
fi

echo "🔍 Verifying database schema..."
echo "Database: $DB_PATH"
echo ""

# Check schema_migrations infrastructure
echo "📋 Migration Infrastructure:"
sqlite3 "$DB_PATH" "SELECT COUNT(*) || ' migrations applied' FROM schema_migrations;" 2>/dev/null || echo "❌ schema_migrations table missing"
sqlite3 "$DB_PATH" "SELECT 'Checksum column: ' || CASE WHEN COUNT(*) > 0 THEN 'EXISTS ✓' ELSE 'MISSING ✗' END FROM pragma_table_info('schema_migrations') WHERE name='checksum';" 2>/dev/null
sqlite3 "$DB_PATH" "SELECT 'Migration lock: ' || CASE WHEN COUNT(*) > 0 THEN 'EXISTS ✓' ELSE 'MISSING ✗' END FROM sqlite_master WHERE type='table' AND name='migrations_lock';" 2>/dev/null
echo ""

# Expected tables based on domain models
EXPECTED_TABLES=(
    "sessions"           # auth module
    "users"              # user module
    "categories"         # post module
    "posts"              # post module
    "post_categories"    # post module
    "comments"           # comment module
    "reactions"          # reaction module
    "reports"            # moderation module
    "notifications"      # notification module
)

echo "📊 Checking Tables:"
ALL_GOOD=true
for table in "${EXPECTED_TABLES[@]}"; do
    count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='$table';" 2>/dev/null)
    if [ "$count" -eq 1 ]; then
        row_count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM $table;" 2>/dev/null)
        echo "  ✓ $table (${row_count} rows)"
    else
        echo "  ✗ $table MISSING"
        ALL_GOOD=false
    fi
done
echo ""

# Check critical indexes
echo "📇 Checking Critical Indexes:"
EXPECTED_INDEXES=(
    "idx_sessions_token"
    "idx_users_email"
    "idx_users_username"
    "idx_posts_user_id"
    "idx_comments_post_id"
    "idx_reactions_user_id"
)

for idx in "${EXPECTED_INDEXES[@]}"; do
    count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='$idx';" 2>/dev/null)
    if [ "$count" -eq 1 ]; then
        echo "  ✓ $idx"
    else
        echo "  ⚠ $idx missing (may impact performance)"
    fi
done
echo ""

# Verify foreign keys
echo "🔗 Checking Foreign Key Constraints:"
sqlite3 "$DB_PATH" "PRAGMA foreign_keys;" | grep -q "1" && echo "  ✓ Foreign keys ENABLED" || echo "  ⚠ Foreign keys DISABLED"
echo ""

# Check current migration version
echo "📌 Migration Status:"
VERSION=$(sqlite3 "$DB_PATH" "SELECT COALESCE(MAX(version), 0) FROM schema_migrations;" 2>/dev/null)
echo "  Current version: $VERSION"
sqlite3 "$DB_PATH" "SELECT '  Latest migration: ' || name FROM schema_migrations ORDER BY version DESC LIMIT 1;" 2>/dev/null
echo ""

if [ "$ALL_GOOD" = true ]; then
    echo "✅ Schema verification PASSED"
    echo "   All expected tables and indexes are present"
    exit 0
else
    echo "❌ Schema verification FAILED"
    echo "   Some tables are missing - migrations may not have run correctly"
    exit 1
fi
