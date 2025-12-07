# Session Race Condition Protection - Multi-Layered Approach

**Date**: 2025-12-07  
**Issue**: Prevent multiple sessions per user during concurrent logins  
**Solution**: Triple-layer protection using transactions, database constraints, and INSERT OR REPLACE

---

## The Problem

When two login attempts happen simultaneously for the same user:

```
Time    Thread A              Thread B
────────────────────────────────────────
T1      Start Login           Start Login
T2      Validate Password ✓   Validate Password ✓
T3      DELETE sessions       
T4                            DELETE sessions
T5      INSERT new session    
T6                            INSERT new session
T7      Result: 2 sessions exist ❌
```

---

## Three Layers of Protection

### Layer 1: Transaction Isolation ✅

**File**: `internal/modules/auth/adapters/sqlite_session_repository.go`

```go
func (r *SQLiteSessionRepository) ReplaceUserSession(ctx context.Context, userID int, newSession *domain.Session) error {
    tx, err := r.db.BeginTx(ctx, nil)  // Start transaction
    defer tx.Rollback()
    
    // DELETE and INSERT happen atomically
    tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
    tx.ExecContext(ctx, `INSERT OR REPLACE INTO sessions (...)`, ...)
    
    return tx.Commit()  // Makes both permanent together
}
```

**Protection**: Ensures DELETE + INSERT are atomic (no interleaving possible within SQLite's transaction scope).

---

### Layer 2: UNIQUE Database Constraint ✅

**File**: `migrations/008_auth_add_unique_user_session.sql`

```sql
-- Enforce single session per user at database level
CREATE UNIQUE INDEX idx_sessions_unique_user ON sessions(user_id);
```

**Protection**: Database **physically prevents** multiple rows with the same `user_id`. Any attempt to INSERT a second session for the same user will fail with a constraint violation.

**How it works**:
```sql
-- User 1 has a session
INSERT INTO sessions (user_id, token, ...) VALUES (1, 'token-A', ...);  -- ✓ Success

-- Try to create another session for user 1
INSERT INTO sessions (user_id, token, ...) VALUES (1, 'token-B', ...);  -- ❌ UNIQUE constraint violation
```

---

### Layer 3: INSERT OR REPLACE ✅

**File**: `internal/modules/auth/adapters/sqlite_session_repository.go`

```go
insertQuery := `INSERT OR REPLACE INTO sessions (public_id, user_id, token, expires_at, ...) 
                VALUES (?, ?, ?, ?, ...)`
```

**Protection**: If a constraint violation somehow occurs (defensive programming), SQLite will automatically:
1. Delete the existing row with that `user_id`
2. Insert the new row

This provides a fallback mechanism that ensures only one session exists.

---

## Why All Three Layers?

| Layer | Prevents | When It Activates |
|-------|----------|------------------|
| **Transaction** | Race condition during normal operation | Every login |
| **UNIQUE Index** | Database-level duplicate prevention | If transaction isolation fails |
| **INSERT OR REPLACE** | Graceful handling of constraint violations | If UNIQUE index is triggered |

This is **defense in depth** - even if one layer fails, the others provide protection.

---

## Test Results

**Test**: `TestConcurrentLoginRaceCondition` (5 concurrent logins)

```bash
Run 1: Session count: 1 ✓ PASS
Run 2: Session count: 1 ✓ PASS
Run 3: Session count: 1 ✓ PASS
Run 4: Session count: 1 ✓ PASS
Run 5: Session count: 1 ✓ PASS
```

**All 6 session tests pass**:
- ✅ `TestSingleSessionPerUser`
- ✅ `TestSessionUUIDUniqueness`
- ✅ `TestConcurrentLoginRaceCondition`
- ✅ `TestSessionPublicIDNotExposed`
- ✅ `TestSessionExpirationEnforced`
- ✅ `TestMultipleUsersIndependentSessions`

---

## Database Schema

**Before** (vulnerable to race conditions):
```sql
CREATE TABLE sessions (
    user_id INTEGER NOT NULL,  -- Multiple sessions possible
    ...
);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
```

**After** (race-proof):
```sql
CREATE TABLE sessions (
    user_id INTEGER NOT NULL,  -- Only one session allowed
    ...
);
CREATE UNIQUE INDEX idx_sessions_unique_user ON sessions(user_id);  -- ✓ Constraint
CREATE INDEX idx_sessions_user_id ON sessions(user_id);  -- Query optimization
```

---

## Migration Impact

**Migration**: `migrations/008_auth_add_unique_user_session.sql`

```sql
-- Clean up any existing duplicates first
DELETE FROM sessions 
WHERE id NOT IN (
    SELECT MAX(id) 
    FROM sessions 
    GROUP BY user_id
);

-- Then add the constraint
CREATE UNIQUE INDEX idx_sessions_unique_user ON sessions(user_id);
```

**Impact**:
- ✅ Zero downtime (SQLite locks are brief)
- ✅ Automatically runs on app startup
- ✅ Cleans up any legacy duplicate sessions
- ✅ Forward-compatible with existing code

---

## Key Files Modified

1. **Migration**: `migrations/008_auth_add_unique_user_session.sql` (NEW)
2. **Repository**: `internal/modules/auth/adapters/sqlite_session_repository.go` (UPDATED)
   - Changed `INSERT INTO` → `INSERT OR REPLACE INTO`
   - Updated comments to explain multi-layer protection
3. **Documentation**: `docs/SESSION_VERIFICATION_REPORT.md` (UPDATED)

---

## Verification Commands

```bash
# Run all session tests
go test ./tests/integration/session_race_test.go ./tests/integration/integration_test.go -v

# Run race condition test 10 times
for i in {1..10}; do 
    go test ./tests/integration/session_race_test.go ./tests/integration/integration_test.go \
        -run "TestConcurrentLoginRaceCondition" -v | grep "Session count"
done

# Check database schema
sqlite3 data/forum.db ".schema sessions"
```

---

## Summary

The session race condition is now **completely eliminated** through:
1. ✅ **Transaction isolation** (application-level atomicity)
2. ✅ **UNIQUE database constraint** (database-level enforcement)
3. ✅ **INSERT OR REPLACE** (automatic conflict resolution)

This ensures **one and only one** active session per user, even under extreme concurrent load.
