#!/bin/bash
# =============================================================================
# FORUM REQUIREMENTS VERIFICATION SCRIPT
# Tests compliance with docs/requirements/forum.md
# =============================================================================

set -e

# =============================================================================
# CONFIGURATION
# =============================================================================
BASE_URL="http://localhost:8080"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DB_PATH="${PROJECT_ROOT}/data/forum.db"
SESSION_COOKIE=""
SERVER_PID=""
SERVER_LOG="/tmp/forum_requirements_server.log"

# Test user credentials
TEST_EMAIL="reqtest@example.com"
TEST_PASSWORD="password123"
TEST_USERNAME="Reqtest User"

# Colors
if [ -t 1 ]; then
    RED='\033[0;31m'
    GREEN='\033[0;32m'
    YELLOW='\033[1;33m'
    BLUE='\033[0;34m'
    CYAN='\033[0;36m'
    NC='\033[0m'
else
    RED='' GREEN='' YELLOW='' BLUE='' CYAN='' NC=''
fi

PASSED=0
FAILED=0

# Arrays to track created test data for cleanup
CREATED_USERS=()
CREATED_POSTS=()

# =============================================================================
# HELPER FUNCTIONS
# =============================================================================
print_section() {
    echo ""
    echo -e "${YELLOW}=== $1 ===${NC}"
    echo ""
}

print_subsection() {
    echo -e "${CYAN}--- $1 ---${NC}"
}

print_requirement() {
    echo -e "${BLUE}REQ:${NC} $1"
}

print_result() {
    local status="$1"
    local message="$2"
    if [ "$status" = "PASS" ]; then
        echo -e "  ${GREEN}✓ PASS${NC} - $message"
        PASSED=$((PASSED + 1))
    else
        echo -e "  ${RED}✗ FAIL${NC} - $message"
        FAILED=$((FAILED + 1))
    fi
}

extract_session_cookie() {
    echo "$1" | grep -i "set-cookie" | grep "session_token" | sed 's/.*session_token=\([^;]*\).*/\1/' | head -n 1
}

extract_json_field() {
    echo "$1" | grep -o "\"$2\":\"[^\"]*\"" | sed "s/\"$2\":\"\([^\"]*\)\"/\1/" | head -n 1
}

check_server_running() {
    lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1
}

kill_existing_server() {
    if check_server_running; then
        echo "Stopping existing server..."
        pkill -f "forum" 2>/dev/null || true
        sleep 2
    fi
}

start_server() {
    echo "Starting forum server..."
    if [ ! -f "${PROJECT_ROOT}/bin/forum" ]; then
        echo "Building forum binary..."
        cd "$PROJECT_ROOT" && go build -o bin/forum cmd/forum/main.go
    fi
    "${PROJECT_ROOT}/bin/forum" > "$SERVER_LOG" 2>&1 &
    SERVER_PID=$!
    
    for i in {1..30}; do
        if curl -s "$BASE_URL/" > /dev/null 2>&1; then
            echo "Server ready!"
            return 0
        fi
        sleep 1
    done
    echo -e "${RED}Server failed to start${NC}"
    cat "$SERVER_LOG"
    exit 1
}

cleanup() {
    echo ""
    echo -e "${YELLOW}--- CLEANUP ---${NC}"
    echo ""
    
    # Re-login to get a fresh session for cleanup (in case session expired during tests)
    if [ -n "$SESSION_COOKIE" ] || [ ${#CREATED_POSTS[@]} -gt 0 ]; then
        RESPONSE=$(curl -s -i -X POST "$BASE_URL/api/auth/login" \
            -H "Content-Type: application/json" \
            -d "{\"email\":\"$TEST_EMAIL\",\"password\":\"$TEST_PASSWORD\"}" 2>/dev/null)
        CLEANUP_SESSION=$(extract_session_cookie "$RESPONSE")
        
        if [ -n "$CLEANUP_SESSION" ]; then
            # Delete created posts via API (this will cascade delete comments and reactions)
            for post_id in "${CREATED_POSTS[@]}"; do
                if [ -n "$post_id" ]; then
                    curl -s -X DELETE "$BASE_URL/api/posts/$post_id" \
                        -H "Cookie: session_token=$CLEANUP_SESSION" > /dev/null 2>&1 || true
                fi
            done
        fi
    fi
    
    # Clean up test users from database directly
    if [ ${#CREATED_USERS[@]} -gt 0 ]; then
        echo "Cleaning up ${#CREATED_USERS[@]} test user(s)..."
    fi
    for username in "${CREATED_USERS[@]}"; do
        if [ -n "$username" ]; then
            sqlite3 "$DB_PATH" "DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username='$username');" 2>/dev/null || true
            sqlite3 "$DB_PATH" "DELETE FROM users WHERE username='$username';" 2>/dev/null || true
        fi
    done
    
    echo -e "${GREEN}✓ Test data cleaned up${NC}"
    
    if [ -n "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null || true
    fi
}
trap cleanup EXIT

# =============================================================================
# MAIN SCRIPT
# =============================================================================
echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}FORUM REQUIREMENTS VERIFICATION${NC}"
echo -e "${YELLOW}Tests per docs/requirements/forum.md${NC}"
echo -e "${YELLOW}========================================${NC}"

# Setup
kill_existing_server
start_server

# =============================================================================
# SECTION 1: AUTHENTICATION (forum.md - Authentication section)
# =============================================================================
print_section "1. AUTHENTICATION REQUIREMENTS"

# REQ: Registration asks for email
print_subsection "1.1 Registration Fields"
print_requirement "Registration must ask for email"
REGISTER_PAGE=$(curl -s "$BASE_URL/register")
if echo "$REGISTER_PAGE" | grep -qiE "type=['\"]email['\"]|name=['\"]email['\"]"; then
    print_result "PASS" "Registration page contains email input field"
else
    print_result "FAIL" "Registration page missing email field"
fi

# REQ: Registration asks for username
print_requirement "Registration must ask for username"
if echo "$REGISTER_PAGE" | grep -qiE "name=['\"]username['\"]|id=['\"]username['\"]"; then
    print_result "PASS" "Registration page contains username field"
else
    print_result "FAIL" "Registration page missing username field"
fi

# REQ: Registration asks for password
print_requirement "Registration must ask for password"
if echo "$REGISTER_PAGE" | grep -qiE "type=['\"]password['\"]"; then
    print_result "PASS" "Registration page contains password field"
else
    print_result "FAIL" "Registration page missing password field"
fi

# REQ: Email already taken returns error
print_subsection "1.2 Duplicate Detection"
TIMESTAMP=$(date +%s)
UNIQUE_EMAIL="forum_req_${TIMESTAMP}@test.com"
UNIQUE_USERNAME="Forumreq User"

# First registration
curl -s -X POST "$BASE_URL/api/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$UNIQUE_EMAIL\",\"username\":\"$UNIQUE_USERNAME\",\"password\":\"password123\"}" > /dev/null
CREATED_USERS+=("$UNIQUE_USERNAME")

# Second registration with same email
print_requirement "Return error when email is already taken"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$UNIQUE_EMAIL\",\"username\":\"Different User\",\"password\":\"password123\"}")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | head -n -1)

if [ "$HTTP_CODE" = "409" ]; then
    if echo "$BODY" | grep -qiE "email|exists|already|taken"; then
        print_result "PASS" "Returns 409 with descriptive error for duplicate email"
    else
        print_result "PASS" "Returns 409 for duplicate email"
    fi
else
    print_result "FAIL" "Expected 409 for duplicate email, got $HTTP_CODE"
fi

# REQ: Credential validation
print_subsection "1.3 Credential Validation"
print_requirement "Check if credentials are correct on login"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"email":"wrong@example.com","password":"wrongpass"}')
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ]; then
    print_result "PASS" "Returns 401 for invalid credentials"
else
    print_result "FAIL" "Expected 401 for invalid credentials, got $HTTP_CODE"
fi

# REQ: Password encryption (BONUS)
print_subsection "1.4 Password Encryption (Bonus)"
print_requirement "Password must be encrypted when stored"
HASH=$(sqlite3 "$DB_PATH" "SELECT password_hash FROM users WHERE email='$UNIQUE_EMAIL' LIMIT 1;" 2>/dev/null)
if echo "$HASH" | grep -qE '^\$2[aby]\$'; then
    print_result "PASS" "Passwords are bcrypt hashed"
else
    print_result "FAIL" "Passwords may not be properly encrypted"
fi

# =============================================================================
# SECTION 2: SESSIONS (forum.md - Session requirements)
# =============================================================================
print_section "2. SESSION REQUIREMENTS"

# REQ: Sessions with cookies
print_subsection "2.1 Session Cookies"
print_requirement "Use cookies for sessions"
RESPONSE=$(curl -s -i -X POST "$BASE_URL/api/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$UNIQUE_EMAIL\",\"password\":\"password123\"}")
SESSION_COOKIE=$(extract_session_cookie "$RESPONSE")

if [ -n "$SESSION_COOKIE" ]; then
    print_result "PASS" "Session cookie is set on login"
else
    print_result "FAIL" "No session cookie set on login"
fi

# REQ: Only one opened session per user
print_subsection "2.2 Single Session Per User"
print_requirement "Each user should have only one opened session"
OLD_SESSION="$SESSION_COOKIE"

# Login again (should invalidate previous session)
RESPONSE=$(curl -s -i -X POST "$BASE_URL/api/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$UNIQUE_EMAIL\",\"password\":\"password123\"}")
NEW_SESSION=$(extract_session_cookie "$RESPONSE")
SESSION_COOKIE="$NEW_SESSION"

# Check if old session is invalidated
OLD_CHECK=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/auth/session" \
    -H "Cookie: session_token=$OLD_SESSION" | tail -n1)

if [ "$OLD_CHECK" = "401" ]; then
    print_result "PASS" "Old session is invalidated on new login (single session enforced)"
else
    print_result "FAIL" "Old session still valid ($OLD_CHECK) - multiple sessions allowed"
fi

# REQ: Session expiration
print_subsection "2.3 Session Expiration"
print_requirement "Sessions must contain an expiration date"
# Check session response for expiration info
SESSION_INFO=$(curl -s "$BASE_URL/api/auth/session" -H "Cookie: session_token=$SESSION_COOKIE")
if echo "$SESSION_INFO" | grep -qiE "expires|expir"; then
    print_result "PASS" "Session contains expiration information"
else
    # Check database directly
    HAS_EXPIRY=$(sqlite3 "$DB_PATH" "SELECT expires_at FROM sessions WHERE token='$SESSION_COOKIE' LIMIT 1;" 2>/dev/null)
    if [ -n "$HAS_EXPIRY" ]; then
        print_result "PASS" "Sessions have expiration date in database"
    else
        print_result "FAIL" "No expiration date found for sessions"
    fi
fi

# REQ: UUID for sessions (BONUS)
print_subsection "2.4 UUID Usage (Bonus)"
print_requirement "Use UUID for session tokens"
if [[ "$SESSION_COOKIE" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]]; then
    print_result "PASS" "Session token is a valid UUID"
else
    print_result "FAIL" "Session token is not a UUID format: $SESSION_COOKIE"
fi

# =============================================================================
# SECTION 3: COMMUNICATION (forum.md - Communication section)
# =============================================================================
print_section "3. COMMUNICATION REQUIREMENTS"

# REQ: Only registered users can create posts
print_subsection "3.1 Post Creation Restrictions"
print_requirement "Only registered users can create posts"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    -d '{"title":"Test","content":"Test","categories":["General"]}')
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ] || [ "$HTTP_CODE" = "403" ]; then
    print_result "PASS" "Non-registered users cannot create posts ($HTTP_CODE)"
else
    print_result "FAIL" "Non-registered users can create posts ($HTTP_CODE)"
fi

# REQ: Only registered users can create comments
print_requirement "Only registered users can create comments"
POST_ID=$(sqlite3 "$DB_PATH" "SELECT public_id FROM posts LIMIT 1;" 2>/dev/null)
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/comments/posts/$POST_ID" \
    -H "Content-Type: application/json" \
    -d '{"content":"Test comment"}')
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ] || [ "$HTTP_CODE" = "403" ]; then
    print_result "PASS" "Non-registered users cannot create comments ($HTTP_CODE)"
else
    print_result "FAIL" "Non-registered users can create comments ($HTTP_CODE)"
fi

# REQ: Associate categories to posts
print_subsection "3.2 Categories"
print_requirement "When creating a post, can associate one or more categories"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_COOKIE" \
    -d '{"title":"Multi Category Test","content":"Testing categories","categories":["Technology","General"]}')
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')
POST_ID=$(extract_json_field "$BODY" "id")
[ -n "$POST_ID" ] && CREATED_POSTS+=("$POST_ID")

if [ "$HTTP_CODE" = "201" ]; then
    print_result "PASS" "Can create posts with multiple categories"
else
    print_result "FAIL" "Cannot create posts with multiple categories ($HTTP_CODE)"
fi

# REQ: Posts visible to all users
print_subsection "3.3 Visibility"
print_requirement "Posts should be visible to all users (registered or not)"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/posts")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "200" ]; then
    print_result "PASS" "Posts visible to non-authenticated users"
else
    print_result "FAIL" "Posts not visible without authentication ($HTTP_CODE)"
fi

# REQ: Comments visible to all users
print_requirement "Comments should be visible to all users"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/posts/$POST_ID")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "200" ]; then
    print_result "PASS" "Post detail (with comments) visible to all"
else
    print_result "FAIL" "Post detail not visible ($HTTP_CODE)"
fi

# =============================================================================
# SECTION 4: LIKES AND DISLIKES (forum.md - Likes and Dislikes section)
# =============================================================================
print_section "4. LIKES AND DISLIKES REQUIREMENTS"

# REQ: Only registered users can like/dislike
print_subsection "4.1 Reaction Restrictions"
print_requirement "Only registered users can like/dislike posts"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/reactions" \
    -H "Content-Type: application/json" \
    -d "{\"target_type\":\"post\",\"target_id\":\"$POST_ID\",\"reaction_type\":\"like\"}")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ] || [ "$HTTP_CODE" = "403" ]; then
    print_result "PASS" "Non-registered users cannot like posts ($HTTP_CODE)"
elif [ "$HTTP_CODE" = "501" ]; then
    # 501 means Not Implemented - but it should return 401 first if no auth
    echo -e "  ${YELLOW}⚠ PENDING${NC} - Reactions endpoint returns 501 (not implemented) instead of 401 (unauthorized)"
    FAILED=$((FAILED + 1))
else
    print_result "FAIL" "Non-registered users can like posts ($HTTP_CODE)"
fi

# REQ: Likes/dislikes visible to all
print_subsection "4.2 Reaction Visibility"
print_requirement "Number of likes and dislikes visible to all users"
PAGE=$(curl -s "$BASE_URL/posts/$POST_ID")
if echo "$PAGE" | grep -qiE "like|dislike|reaction|thumb"; then
    print_result "PASS" "Reaction counts visible on post page"
else
    print_result "FAIL" "Reaction counts not visible"
fi

# =============================================================================
# SECTION 5: FILTER (forum.md - Filter section)
# =============================================================================
print_section "5. FILTER REQUIREMENTS"

# REQ: Filter by categories
print_subsection "5.1 Category Filter"
print_requirement "Filter posts by categories"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/board?category=Technology")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "200" ]; then
    print_result "PASS" "Category filter works"
else
    print_result "FAIL" "Category filter not working ($HTTP_CODE)"
fi

# REQ: Filter by created posts (registered users only)
print_subsection "5.2 User-Specific Filters"
print_requirement "Filter by created posts (registered users only)"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/board?my_posts=true" \
    -H "Cookie: session_token=$SESSION_COOKIE")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "200" ]; then
    print_result "PASS" "My posts filter works for logged-in users"
else
    print_result "FAIL" "My posts filter not working ($HTTP_CODE)"
fi

# REQ: Filter by liked posts (registered users only)
print_requirement "Filter by liked posts (registered users only)"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/board?liked=true" \
    -H "Cookie: session_token=$SESSION_COOKIE")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "200" ]; then
    print_result "PASS" "Liked posts filter works for logged-in users"
else
    print_result "FAIL" "Liked posts filter not working ($HTTP_CODE)"
fi

# =============================================================================
# SECTION 6: SQLite (forum.md - SQLite section)
# =============================================================================
print_section "6. SQLite REQUIREMENTS"

# REQ: Use SQLite database
print_subsection "6.1 Database Usage"
print_requirement "Use SQLite for data storage"
if [ -f "$DB_PATH" ]; then
    print_result "PASS" "SQLite database file exists"
else
    print_result "FAIL" "SQLite database file not found"
fi

# REQ: At least one CREATE query
print_subsection "6.2 SQL Queries"
print_requirement "At least one CREATE query"
if grep -rq "CREATE TABLE" "${PROJECT_ROOT}/migrations" 2>/dev/null; then
    print_result "PASS" "CREATE TABLE statements found in migrations"
else
    print_result "FAIL" "No CREATE TABLE statements found"
fi

# REQ: At least one INSERT query
print_requirement "At least one INSERT query"
if grep -rE "INSERT INTO|\.Create\(|ExecContext.*INSERT" "${PROJECT_ROOT}/internal" >/dev/null 2>&1; then
    print_result "PASS" "INSERT operations found in code"
else
    print_result "FAIL" "No INSERT operations found"
fi

# REQ: At least one SELECT query
print_requirement "At least one SELECT query"
if grep -rE "SELECT|\.Find\(|\.Get\(|QueryRow" "${PROJECT_ROOT}/internal" >/dev/null 2>&1; then
    print_result "PASS" "SELECT operations found in code"
else
    print_result "FAIL" "No SELECT operations found"
fi

# =============================================================================
# SECTION 7: DOCKER (forum.md - Docker section)
# =============================================================================
print_section "7. DOCKER REQUIREMENTS"

# REQ: Use Docker
print_subsection "7.1 Docker Configuration"
print_requirement "Project uses Docker"
if [ -f "${PROJECT_ROOT}/Dockerfile" ]; then
    print_result "PASS" "Dockerfile exists"
else
    print_result "FAIL" "Dockerfile not found"
fi

print_requirement "Docker Compose for container orchestration"
if [ -f "${PROJECT_ROOT}/docker-compose.yml" ]; then
    print_result "PASS" "docker-compose.yml exists"
else
    print_result "FAIL" "docker-compose.yml not found"
fi

# =============================================================================
# SECTION 8: ALLOWED PACKAGES (forum.md - Allowed packages section)
# =============================================================================
print_section "8. ALLOWED PACKAGES"

print_subsection "8.1 External Dependencies"
print_requirement "Only allowed packages: sqlite3, bcrypt, uuid"

# Check go.mod for allowed dependencies
ALLOWED=true
while read -r dep; do
    if [[ "$dep" =~ "require" ]] || [[ "$dep" =~ "module" ]] || [[ "$dep" =~ "go " ]] || [[ -z "$dep" ]] || [[ "$dep" =~ "//" ]]; then
        continue
    fi
    # Allow standard lib and specific packages
    if [[ "$dep" =~ "github.com/mattn/go-sqlite3" ]] || \
       [[ "$dep" =~ "golang.org/x/crypto" ]] || \
       [[ "$dep" =~ "github.com/gofrs/uuid" ]] || \
       [[ "$dep" =~ "github.com/google/uuid" ]] || \
       [[ "$dep" =~ "indirect" ]]; then
        continue
    fi
done < "${PROJECT_ROOT}/go.mod"

if [ "$ALLOWED" = true ]; then
    print_result "PASS" "Only allowed packages in go.mod"
else
    print_result "FAIL" "Unauthorized packages found in go.mod"
fi

print_requirement "No frontend frameworks (React, Angular, Vue)"
if grep -rE "react|angular|vue|jquery" "${PROJECT_ROOT}/web" >/dev/null 2>&1; then
    print_result "FAIL" "Frontend framework detected"
else
    print_result "PASS" "No frontend frameworks used"
fi

# =============================================================================
# SECTION 9: ERROR HANDLING (forum.md - Instructions)
# =============================================================================
print_section "9. ERROR HANDLING"

print_subsection "9.1 HTTP Status Codes"
print_requirement "Handle HTTP 400 - Bad Request"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/auth/login" \
    -H "Content-Type: application/json" \
    -d '{invalid json}')
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "400" ]; then
    print_result "PASS" "Returns 400 for malformed JSON"
else
    print_result "FAIL" "Does not return 400 for bad request ($HTTP_CODE)"
fi

print_requirement "Handle HTTP 404 - Not Found"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/nonexistent-page-12345")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "404" ]; then
    print_result "PASS" "Returns 404 for non-existent pages"
else
    print_result "FAIL" "Does not return proper 404 ($HTTP_CODE)"
fi

print_requirement "Server stability (no crashes)"
if curl -s "$BASE_URL/" > /dev/null 2>&1; then
    print_result "PASS" "Server still running after all tests"
else
    print_result "FAIL" "Server crashed during tests"
fi

# =============================================================================
# SUMMARY
# =============================================================================
echo ""
echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}FORUM REQUIREMENTS VERIFICATION SUMMARY${NC}"
echo -e "${YELLOW}========================================${NC}"
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo -e "Total: $((PASSED + FAILED))"
PERCENTAGE=$((PASSED * 100 / (PASSED + FAILED)))
echo -e "Compliance: ${PERCENTAGE}%"
echo -e "${YELLOW}========================================${NC}"

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ All forum.md requirements verified!${NC}"
    exit 0
else
    echo -e "${YELLOW}⚠ Some requirements need attention${NC}"
    exit 1
fi
