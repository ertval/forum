# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed - 2025-11-25

#### Migration System Refactoring
Complete rewrite of the database migration system to follow industry-standard Go practices.

**Breaking Changes**:
- `database.NewMigrator()` now requires `migrationsFS fs.FS` parameter
- `migrator.Migrate()` now requires `context.Context` parameter and no longer takes a path string
- Migration files split from single `.sql` files into `.up.sql` and `.down.sql` pairs

**New Features**:
- ✅ Embedded migrations via `go:embed` - no runtime file dependencies
- ✅ Transaction-wrapped execution with automatic rollback on failure
- ✅ SHA256 checksum verification to detect modified migrations
- ✅ Migration locking to prevent concurrent execution
- ✅ `Version()` method to query current schema version
- ✅ `Rollback()` method to rollback last applied migration
- ✅ Backward compatibility with existing databases (auto-upgrade)

**Technical Details**:
- New `migrations/embed.go` package for bundling `.sql` files
- New `migrations_lock` table for concurrency control
- Added `checksum` column to `schema_migrations` table
- Enhanced error messages include migration name and full SQL
- Automatic schema upgrade for existing databases

**Documentation**:
- Added `docs/MIGRATION_SYSTEM.md` - Comprehensive 400+ line guide
- Updated `migrations/MIGRATIONS_GUIDE.md` - Quick reference
- Updated `migrations/README.md` - Migration system overview
- Added `migrations/template/` - Templates for new migrations
- Added `docs/MIGRATION_REFACTOR_SUMMARY.md` - Refactoring summary
- Updated `docs/ARCHITECTURE.md` - Migration system section

**Testing**:
- ✅ Fresh database migration verified
- ✅ Idempotent migrations verified
- ✅ Checksum verification tested
- ✅ Migration locking tested
- ✅ Seed script compatibility verified
- ✅ Schema verification script added

**Files Changed**:
- `internal/platform/database/migrator.go` - Complete rewrite (149 → 486 lines)
- `migrations/` - All 7 migrations split into .up/.down files
- `scripts/seed/run_migrations.go` - Updated for new API
- Multiple new documentation and script files

See `docs/MIGRATION_REFACTOR_SUMMARY.md` for complete details.

## [0.1.0] - 2024-XX-XX

### Added
- Initial implementation of forum application
- Auth module (registration, login, sessions)
- Post module (CRUD, categories, filtering)
- User module (partial implementation)
- Comment, reaction, moderation, notification modules (scaffolded)
- Hexagonal architecture implementation
- SQLite database with migrations
- Integration and unit tests
- Docker support

[Unreleased]: https://github.com/username/forum/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/username/forum/releases/tag/v0.1.0
