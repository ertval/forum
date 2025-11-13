# Database Seed Scripts

This directory contains scripts to seed the forum database with mock data for testing and development.

## Available Scripts

### Bash Version (Recommended)
- **`seed.sh`** - Bash script that executes the accompanying `seed_data.sql` file
- **Features:**
  - Colored output for better readability
  - Database existence check
  - Data verification counts after seeding
  - Simple and clean like the categories script

### Go Version
- **`seed.go`** - Go implementation of the seeding logic
- **Features:**
  - Uses Go's database/sql package
  - Transaction-based execution
  - Basic error handling

### SQL Files
- **`seed_data.sql`** - Comprehensive seed data (users, categories, posts, comments, reactions)
- **`seed_categories.sh`** and **`seed_categories.sql`** - Category-specific seeding

## Usage

### Prerequisites
1. Database must exist at `./data/forum.db`
2. All migrations must be run first
3. SQLite3 command-line tool must be available

### Running the Bash Script
```bash
# From the project root directory
./scripts/seed/seed.sh
```

### Running the Go Script
```bash
# From the project root directory
go run scripts/seed/seed.go
```

## What Gets Seeded

The scripts create comprehensive test data including:

### Users (8 total)
- alice, bob, charlie (original users)
- diana, eve (moderator), frank, grace, henry (additional users)

### Categories (10 total)
- General, Technology, Gaming, Science, Entertainment (original)
- Sports, Health, Education, Travel, Food (additional)

### Posts (14 total)
- 6 original posts covering various topics
- 8 additional posts on diverse subjects

### Comments (14 total)
- Comments on various posts with realistic content

### Reactions
- Likes and dislikes on posts and comments
- Distributed across different users

## Data Verification

Both scripts display final counts of seeded data:
- Users
- Categories
- Posts
- Comments
- Reactions

## Safety Features

- Uses `INSERT OR IGNORE` to prevent duplicate data
- Checks for database existence before proceeding
- Verifies required tables exist
- Transaction-based execution where applicable
- Comprehensive error handling and user feedback

## Troubleshooting

### Database Not Found
```
[ERROR] Database file ./data/forum.db not found!
[ERROR] Please run the application first to create the database.
```
**Solution:** Run the forum application first to create the database schema.

### Permission Denied
**Solution:** Make sure the script is executable:
```bash
chmod +x scripts/seed/seed.sh
```