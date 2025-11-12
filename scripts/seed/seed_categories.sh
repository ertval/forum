#!/bin/bash
# Script to seed initial categories into the database

DB_PATH=${1:-"./data/forum.db"}

echo "Seeding categories into database: $DB_PATH"

if [ ! -f "$DB_PATH" ]; then
    echo "Error: Database file $DB_PATH not found!"
    echo "Please run the application first to create the database."
    exit 1
fi

sqlite3 "$DB_PATH" < scripts/seed/seed_categories.sql

if [ $? -eq 0 ]; then
    echo "✓ Categories seeded successfully!"
    sqlite3 "$DB_PATH" "SELECT COUNT(*) as 'Categories count:' FROM categories;"
else
    echo "✗ Failed to seed categories"
    exit 1
fi
