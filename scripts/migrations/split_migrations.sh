#!/bin/bash
# Script to split existing migration files into .up.sql and .down.sql files
# This script processes migration files with -- +migrate Up/Down markers

set -e

MIGRATIONS_DIR="migrations"

echo "Splitting migration files into .up.sql and .down.sql..."

# Process each .sql file that doesn't already have .up or .down suffix
for file in "$MIGRATIONS_DIR"/*.sql; do
    # Skip if file doesn't exist or already is .up.sql or .down.sql
    if [[ ! -f "$file" ]] || [[ "$file" == *.up.sql ]] || [[ "$file" == *.down.sql ]]; then
        continue
    fi
    
    # Skip template files and README
    basename=$(basename "$file")
    if [[ "$basename" == "MIGRATIONS_GUIDE.md" ]] || [[ "$basename" == "README.md" ]] || [[ -d "$file" ]]; then
        continue
    fi
    
    echo "Processing: $basename"
    
    # Extract the base name (without .sql extension)
    basefile="${file%.sql}"
    
    # Create .up.sql file (everything after "-- +migrate Up" until "-- +migrate Down")
    upfile="${basefile}.up.sql"
    downfile="${basefile}.down.sql"
    
    # Extract UP section
    awk '
        /-- \+migrate Up/ {found=1; next} 
        /-- \+migrate Down/ {exit}
        found {print}
    ' "$file" > "$upfile"
    
    # Extract DOWN section
    awk '
        /-- \+migrate Down/ {found=1; next} 
        found {print}
    ' "$file" > "$downfile"
    
    # Trim trailing whitespace
    sed -i 's/[[:space:]]*$//' "$upfile"
    sed -i 's/[[:space:]]*$//' "$downfile"
    
    echo "  Created: $(basename "$upfile")"
    echo "  Created: $(basename "$downfile")"
    
    # Optionally remove the original file
    # Commented out for safety - uncomment after verification
    # rm "$file"
    # echo "  Removed: $basename"
done

echo "Done! Migration files have been split."
echo "NOTE: Original files have been kept for safety."
echo "      Review the .up.sql and .down.sql files, then manually delete the old .sql files."
