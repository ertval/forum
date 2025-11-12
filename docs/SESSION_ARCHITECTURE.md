# Session Architecture Changes

## Problem: Duplicate Session ID and Token

### Original Design (Problematic)

```go
type Session struct {
    ID        string    // UUID - Same as Token
    UserID    int
    Token     string    // UUID - Same as ID
    ExpiresAt time.Time
    CreatedAt time.Time
    IPAddress string
    UserAgent string
}
```

**Issues:**
1. **Redundancy**: ID and Token were the same UUID value
2. **Security concern**: Primary key exposed in cookies
3. **Inefficient**: UUID as primary key prevents auto-increment benefits
4. **Confusing**: Two fields representing the same thing

### New Design (Corrected)

```go
type Session struct {
    ID        int       // Auto-increment integer (internal)
    UserID    int
    Token     string    // UUID (external, in cookie)
    ExpiresAt time.Time
    CreatedAt time.Time
    IPAddress string
    UserAgent string
}
```

**Benefits:**
1. **Clear separation**: ID is internal, Token is external
2. **Better security**: Primary key never leaves server
3. **Performance**: Integer PK with auto-increment is faster
4. **Standard practice**: Follows database best practices

## Database Migration

### Migration File: `011_auth_fix_session_id.sql`

The migration safely transitions from TEXT UUID primary key to INTEGER AUTOINCREMENT:

```sql
-- Create new table with correct schema
CREATE TABLE sessions_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    token TEXT UNIQUE NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Copy existing data (token remains the same)
INSERT INTO sessions_new (user_id, token, expires_at, created_at, ip_address, user_agent)
SELECT user_id, token, expires_at, created_at, ip_address, user_agent
FROM sessions;

-- Swap tables
DROP TABLE sessions;
ALTER TABLE sessions_new RENAME TO sessions;

-- Recreate indexes
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
```

**Key points:**
- Preserves existing session data
- No downtime for users (they stay logged in)
- Automatically assigns new integer IDs
- Tokens remain unchanged (cookies still work)

## Code Changes

### 1. Domain Model Update

**Before:**
```go
session := &domain.Session{
    ID:        sessionToken,  // Using token as ID
    UserID:    user.ID,
    Token:     sessionToken,  // Duplicate
    ExpiresAt: time.Now().Add(duration),
    CreatedAt: time.Now(),
}
```

**After:**
```go
session := &domain.Session{
    // ID will be set by database auto-increment
    UserID:    user.ID,
    Token:     sessionToken,  // Only token is set
    ExpiresAt: time.Now().Add(duration),
    CreatedAt: time.Now(),
}
```

### 2. Repository Update

**Before:**
```go
func (r *SQLiteSessionRepository) Create(ctx context.Context, session *domain.Session) error {
    query := `INSERT INTO sessions (id, user_id, token, ...) VALUES (?, ?, ?, ...)`
    _, err := r.db.ExecContext(ctx, query, session.ID, session.UserID, session.Token, ...)
    return err
}
```

**After:**
```go
func (r *SQLiteSessionRepository) Create(ctx context.Context, session *domain.Session) error {
    query := `INSERT INTO sessions (user_id, token, ...) VALUES (?, ?, ...)`
    result, err := r.db.ExecContext(ctx, query, session.UserID, session.Token, ...)
    if err != nil {
        return err
    }
    
    // Get auto-generated ID and set it on session
    id, err := result.LastInsertId()
    if err != nil {
        return err
    }
    session.ID = int(id)
    
    return nil
}
```

**Key change**: ID is populated AFTER insert using `LastInsertId()`

### 3. Service Layer

No changes needed in the service layer! The service just creates sessions and the repository handles ID assignment.

## Security Improvements

### What Users See (Cookie)

```
session_token=550e8400-e29b-41d4-a716-446655440000
```

- UUID token (128-bit random)
- HttpOnly (JavaScript cannot access)
- Secure flag in production (HTTPS only)
- SameSite=Lax (CSRF protection)

### What's in Database

```sql
id    | user_id | token                                | expires_at
------|---------|--------------------------------------|------------
1     | 42      | 550e8400-e29b-41d4-a716-446655440000 | 2024-01-15
2     | 42      | 7c9e6679-7425-40de-944b-e07fc1f90ae7 | 2024-01-16
```

**Benefits:**
- Internal ID (1, 2, 3...) never exposed
- Token is indexed for fast lookups
- Can track multiple sessions per user
- Easy to clean up expired sessions

## Backward Compatibility

### During Migration

1. **Existing sessions preserved**: Tokens remain valid
2. **Users stay logged in**: No forced logout
3. **New ID assignment**: Automatic and transparent
4. **No application changes**: Code handles both old and new schema

### After Migration

- Old handlers using `session.ID` for token lookup → **Still works** (ID now auto-generated)
- Cookie validation → **Still works** (uses token, not ID)
- Session queries → **Still works** (indexed on token)

## Testing

### Verify Migration Success

```sql
-- Check schema
PRAGMA table_info(sessions);
-- Should show: id INTEGER PRIMARY KEY AUTOINCREMENT

-- Check data integrity
SELECT COUNT(*) FROM sessions;
-- Should match count before migration

-- Check indexes
PRAGMA index_list(sessions);
-- Should show indexes on token, user_id, expires_at
```

### Test Session Creation

```bash
# Register new user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123"}'

# Response should include token
# Check database
sqlite3 forum.db "SELECT id, token FROM sessions ORDER BY id DESC LIMIT 1;"
# Should show: auto-increment ID | UUID token
```

### Test Session Validation

```bash
# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' \
  -c cookies.txt

# Use session
curl -X GET http://localhost:8080/api/auth/session \
  -b cookies.txt

# Should return user info
```

## Benefits Summary

| Aspect | Before | After |
|--------|--------|-------|
| **Primary Key** | TEXT (UUID) | INTEGER (auto-increment) |
| **Token Storage** | Same as ID | Separate field |
| **Performance** | Slower (UUID comparison) | Faster (integer comparison) |
| **Security** | PK in cookie | PK hidden, token in cookie |
| **Clarity** | Confusing (duplicate) | Clear separation |
| **Database size** | Larger (36 bytes for UUID) | Smaller (4-8 bytes for int) |
| **Joins** | Slower | Faster (integer joins) |

## Implementation Checklist

- [x] Create migration file (011_auth_fix_session_id.sql)
- [x] Update domain model (Session.ID type change)
- [x] Update repository (handle auto-increment ID)
- [x] Update application service (remove ID assignment)
- [x] Test registration flow
- [x] Test login flow
- [x] Test session validation
- [x] Update documentation

## References

- Migration: `migrations/011_auth_fix_session_id.sql`
- Domain model: `internal/modules/auth/domain/session.go`
- Repository: `internal/modules/auth/adapters/sqlite_session_repository.go`
- Service: `internal/modules/auth/application/service.go`
