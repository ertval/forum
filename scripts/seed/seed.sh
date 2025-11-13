#!/bin/bash

# Script to seed comprehensive test data into the forum database
# This script executes the accompanying seed_data.sql file

DB_PATH=${1:-"./data/forum.db"}

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

echo "Seeding comprehensive test data into database: $DB_PATH"

if [ ! -f "$DB_PATH" ]; then
    print_error "Database file $DB_PATH not found!"
    print_error "Please run the application first to create the database."
    exit 1
fi

print_info "Executing seed data SQL file..."
sqlite3 "$DB_PATH" < scripts/seed/seed_data.sql

if [ $? -eq 0 ]; then
    print_info "✓ Test data seeded successfully!"
    echo
    print_info "Data verification:"
    sqlite3 "$DB_PATH" << 'EOF'
SELECT 'Users: ' || COUNT(*) FROM users;
SELECT 'Categories: ' || COUNT(*) FROM categories;
SELECT 'Posts: ' || COUNT(*) FROM posts;
SELECT 'Comments: ' || COUNT(*) FROM comments;
SELECT 'Reactions: ' || COUNT(*) FROM reactions;
EOF
else
    print_error "✗ Failed to seed test data"
    exit 1
fi