#!/bin/bash
# ============================================================================
# E2E Comment Module Test Script
# ============================================================================
# This script performs end-to-end testing of the comment module functionality
# based on the audit requirements in docs/requirements/audit.md
#
# Usage: ./scripts/tests/e2e_comment_test.sh [base_url]
#        Default base_url: http://localhost:8080
#
# Prerequisites:
#   - Forum server must be running (make go)
#   - curl must be installed
#   - sqlite3 must be installed (for database verification)
# ============================================================================

# Don't use set -e because arithmetic with 0 returns non-zero exit code
# We handle errors manually instead

# Configuration
BASE_URL="${1:-http://localhost:8080}"
DB_PATH="data/forum.db"
TIMESTAMP=$(date +%s)
TEST_EMAIL="e2e_test_${TIMESTAMP}@test.com"
TEST_USERNAME="e2e_user_${TIMESTAMP}"
TEST_PASSWORD="TestPass123!"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_TOTAL=0

# ============================================================================
# Helper Functions
# ============================================================================

print_header() {
    echo ""
    echo -e "${BLUE}============================================================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}============================================================================${NC}"
}

print_test() {
    echo -e "\n${YELLOW}[TEST]${NC} $1"
    ((TESTS_TOTAL++))
}

print_pass() {
    echo -e "${GREEN}[PASS]${NC} $1"
    ((TESTS_PASSED++))
}

print_fail() {
    echo -e "${RED}[FAIL]${NC} $1"
    ((TESTS_FAILED++))
}

print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

# Check HTTP status code
check_status() {
    local expected=$1
    local actual=$2
    local test_name=$3
    
    if [ "$actual" -eq "$expected" ]; then
        print_pass "$test_name (HTTP $actual)"
        return 0
    else
        print_fail "$test_name - Expected HTTP $expected, got HTTP $actual"
        return 1
    fi
}

# Check if response contains expected string
check_contains() {
    local response="$1"
    local expected="$2"
    local test_name="$3"
    
    if echo "$response" | grep -q "$expected"; then
        print_pass "$test_name"
        return 0
    else
        print_fail "$test_name - Response did not contain: $expected"
        echo "Response was: $response"
        return 1
    fi
}

# ============================================================================
# Pre-flight Checks
# ============================================================================

print_header "Pre-flight Checks"

# Check if server is running
print_info "Checking if server is running at $BASE_URL..."
if ! curl -s -o /dev/null -w "%{http_code}" "$BASE_URL" | grep -q "200\|301\|302"; then
    echo -e "${RED}ERROR: Server is not running at $BASE_URL${NC}"
    echo "Please start the server with: make go"
    exit 1
fi
print_pass "Server is running"

# Check if database exists
if [ ! -f "$DB_PATH" ]; then
    echo -e "${RED}ERROR: Database not found at $DB_PATH${NC}"
    exit 1
fi
print_pass "Database found at $DB_PATH"

# Get a post ID from the database for testing
POST_PUBLIC_ID=$(sqlite3 "$DB_PATH" "SELECT public_id FROM posts LIMIT 1;")
if [ -z "$POST_PUBLIC_ID" ]; then
    echo -e "${RED}ERROR: No posts found in database. Please seed the database first.${NC}"
    exit 1
fi
print_pass "Found test post: $POST_PUBLIC_ID"

# ============================================================================
# Test 1: Non-registered user cannot create comment
# ============================================================================

print_header "Test 1: Non-registered User Cannot Create Comment"

print_test "Attempting to create comment without authentication"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -d '{"content": "Unauthorized comment attempt"}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 401 "$HTTP_CODE" "Non-authenticated user gets 401"
check_contains "$BODY" "Authentication required" "Response contains auth error"

# ============================================================================
# Test 2: User Registration
# ============================================================================

print_header "Test 2: User Registration"

print_test "Registering new test user: $TEST_USERNAME"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/auth/register" \
    -H "Content-Type: application/json" \
    -D /tmp/e2e_headers.txt \
    -d "{\"email\": \"$TEST_EMAIL\", \"username\": \"$TEST_USERNAME\", \"password\": \"$TEST_PASSWORD\"}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 201 "$HTTP_CODE" "User registration successful"

# Extract session token from Set-Cookie header
SESSION_TOKEN=$(grep -i "Set-Cookie" /tmp/e2e_headers.txt | grep -o "session_token=[^;]*" | cut -d= -f2)

if [ -z "$SESSION_TOKEN" ]; then
    print_fail "Failed to extract session token from registration response"
    exit 1
fi
print_pass "Session token obtained: ${SESSION_TOKEN:0:20}..."

# Verify user was created in database
USER_EXISTS=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM users WHERE email='$TEST_EMAIL';")
if [ "$USER_EXISTS" -eq 1 ]; then
    print_pass "User verified in database"
else
    print_fail "User not found in database"
fi

# ============================================================================
# Test 3: Registered User Can Create Comment
# ============================================================================

print_header "Test 3: Registered User Can Create Comment"

COMMENT_CONTENT="E2E Test Comment - Created at $(date)"

print_test "Creating comment as authenticated user"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d "{\"content\": \"$COMMENT_CONTENT\"}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 201 "$HTTP_CODE" "Comment creation successful"
check_contains "$BODY" "id" "Response contains comment ID"

# Extract comment ID for later tests
COMMENT_ID=$(echo "$BODY" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
print_info "Created comment ID: $COMMENT_ID"

# Verify comment in database
COMMENT_EXISTS=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM comments WHERE public_id='$COMMENT_ID';")
if [ "$COMMENT_EXISTS" -eq 1 ]; then
    print_pass "Comment verified in database"
else
    print_fail "Comment not found in database"
fi

# ============================================================================
# Test 4: Empty Comment is Forbidden
# ============================================================================

print_header "Test 4: Empty Comment is Forbidden"

print_test "Attempting to create empty comment"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d '{"content": ""}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 400 "$HTTP_CODE" "Empty comment rejected with 400"
check_contains "$BODY" "required\|empty" "Response indicates content required"

print_test "Attempting to create whitespace-only comment"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d '{"content": "   "}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 400 "$HTTP_CODE" "Whitespace-only comment rejected with 400"

# ============================================================================
# Test 5: Comments Visible to All Users (Public Access)
# ============================================================================

print_header "Test 5: Comments Visible to All Users"

print_test "Listing comments without authentication"
RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 200 "$HTTP_CODE" "Comments list accessible without auth"
check_contains "$BODY" "comments" "Response contains comments array"

print_test "Getting single comment without authentication"
RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/comments/$COMMENT_ID")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 200 "$HTTP_CODE" "Single comment accessible without auth"
check_contains "$BODY" "$COMMENT_ID" "Response contains correct comment"

# ============================================================================
# Test 6: Update Own Comment
# ============================================================================

print_header "Test 6: Update Own Comment"

UPDATED_CONTENT="Updated E2E Test Comment - Modified at $(date)"

print_test "Updating own comment"
RESPONSE=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/api/comments/$COMMENT_ID" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d "{\"content\": \"$UPDATED_CONTENT\"}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 200 "$HTTP_CODE" "Comment update successful"

# Verify update in database
DB_CONTENT=$(sqlite3 "$DB_PATH" "SELECT content FROM comments WHERE public_id='$COMMENT_ID';")
if echo "$DB_CONTENT" | grep -q "Updated E2E Test Comment"; then
    print_pass "Comment update verified in database"
else
    print_fail "Comment update not reflected in database"
fi

# ============================================================================
# Test 7: Cannot Update Another User's Comment
# ============================================================================

print_header "Test 7: Cannot Update Another User's Comment"

# Find a comment from another user
OTHER_COMMENT=$(sqlite3 "$DB_PATH" "SELECT public_id FROM comments WHERE author_id != (SELECT id FROM users WHERE email='$TEST_EMAIL') LIMIT 1;")

if [ -n "$OTHER_COMMENT" ]; then
    print_test "Attempting to update another user's comment"
    RESPONSE=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/api/comments/$OTHER_COMMENT" \
        -H "Content-Type: application/json" \
        -H "Cookie: session_token=$SESSION_TOKEN" \
        -d '{"content": "Trying to edit someone elses comment!"}')
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | sed '$d')
    
    check_status 403 "$HTTP_CODE" "Editing other's comment forbidden"
    check_contains "$BODY" "Not authorized\|Forbidden" "Response indicates authorization error"
else
    print_info "No other user's comments found, skipping test"
fi

# ============================================================================
# Test 8: Cannot Delete Another User's Comment
# ============================================================================

print_header "Test 8: Cannot Delete Another User's Comment"

if [ -n "$OTHER_COMMENT" ]; then
    print_test "Attempting to delete another user's comment"
    RESPONSE=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL/api/comments/$OTHER_COMMENT" \
        -H "Cookie: session_token=$SESSION_TOKEN")
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | sed '$d')
    
    check_status 403 "$HTTP_CODE" "Deleting other's comment forbidden"
    check_contains "$BODY" "Not authorized\|Forbidden" "Response indicates authorization error"
else
    print_info "No other user's comments found, skipping test"
fi

# ============================================================================
# Test 9: Form-based Comment Creation
# ============================================================================

print_header "Test 9: Form-based Comment Creation"

print_test "Creating comment via HTML form submission"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/posts/$POST_PUBLIC_ID/comments" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -H "Referer: $BASE_URL/posts/$POST_PUBLIC_ID" \
    -d "content=Form-based E2E test comment")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

# Form submission should redirect (303 See Other)
if [ "$HTTP_CODE" -eq 303 ] || [ "$HTTP_CODE" -eq 302 ]; then
    print_pass "Form submission redirects correctly (HTTP $HTTP_CODE)"
    ((TESTS_PASSED++))
    ((TESTS_TOTAL++))
else
    print_fail "Form submission should redirect - got HTTP $HTTP_CODE"
    ((TESTS_FAILED++))
    ((TESTS_TOTAL++))
fi

# Verify in database
FORM_COMMENT=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM comments WHERE content='Form-based E2E test comment';")
if [ "$FORM_COMMENT" -ge 1 ]; then
    print_pass "Form-based comment verified in database"
else
    print_fail "Form-based comment not found in database"
fi

# ============================================================================
# Test 10: Post Detail Page Shows Comments
# ============================================================================

print_header "Test 10: Post Detail Page Shows Comments (HTML)"

print_test "Fetching post detail page"
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/posts/$POST_PUBLIC_ID")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 200 "$HTTP_CODE" "Post detail page loads"
check_contains "$BODY" "Comments" "Page contains Comments section"
check_contains "$BODY" "comment-" "Page contains comment elements"

# ============================================================================
# Test 11: Delete Own Comment
# ============================================================================

print_header "Test 11: Delete Own Comment"

# First create a comment to delete
print_test "Creating comment for deletion test"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d '{"content": "This comment will be deleted"}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

DELETE_COMMENT_ID=$(echo "$BODY" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

if [ -n "$DELETE_COMMENT_ID" ]; then
    print_pass "Created comment for deletion: $DELETE_COMMENT_ID"
    
    print_test "Deleting own comment"
    RESPONSE=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL/api/comments/$DELETE_COMMENT_ID" \
        -H "Cookie: session_token=$SESSION_TOKEN")
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | sed '$d')
    
    check_status 200 "$HTTP_CODE" "Comment deletion successful"
    
    # Verify deletion in database
    DELETED_CHECK=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM comments WHERE public_id='$DELETE_COMMENT_ID';")
    if [ "$DELETED_CHECK" -eq 0 ]; then
        print_pass "Comment verified deleted from database"
    else
        print_fail "Comment still exists in database after deletion"
    fi
else
    print_fail "Failed to create comment for deletion test"
fi

# ============================================================================
# Test 12: Comment Not Found
# ============================================================================

print_header "Test 12: Comment Not Found Handling"

print_test "Requesting non-existent comment"
RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/comments/00000000-0000-0000-0000-000000000000")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check_status 404 "$HTTP_CODE" "Non-existent comment returns 404"
check_contains "$BODY" "not found\|Not found" "Response indicates not found"

# ============================================================================
# Test 13: Session Validation
# ============================================================================

print_header "Test 13: Session Validation"

print_test "Using invalid session token"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=invalid-token-12345" \
    -d '{"content": "Should not work"}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

check_status 401 "$HTTP_CODE" "Invalid session token rejected"

# ============================================================================
# Test 14: SQL Injection Prevention
# ============================================================================

print_header "Test 14: SQL Injection Prevention"

print_test "Attempting SQL injection in comment content"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d '{"content": "Test comment'\'' OR 1=1; DROP TABLE comments; --"}')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

# Should either succeed (content is escaped) or fail gracefully
if [ "$HTTP_CODE" -eq 201 ] || [ "$HTTP_CODE" -eq 400 ]; then
    print_pass "SQL injection attempt handled safely (HTTP $HTTP_CODE)"
    
    # Verify table still exists
    TABLE_EXISTS=$(sqlite3 "$DB_PATH" "SELECT name FROM sqlite_master WHERE type='table' AND name='comments';")
    if [ "$TABLE_EXISTS" = "comments" ]; then
        print_pass "Comments table still exists (injection failed)"
    else
        print_fail "CRITICAL: Comments table may have been dropped!"
    fi
else
    print_fail "Unexpected response to SQL injection attempt: HTTP $HTTP_CODE"
fi

# ============================================================================
# Test 15: Content Length Validation
# ============================================================================

print_header "Test 15: Content Length Validation"

# Generate a very long comment (over 5000 chars)
LONG_CONTENT=$(printf 'A%.0s' {1..5500})

print_test "Attempting to create comment exceeding max length"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts/$POST_PUBLIC_ID/comments" \
    -H "Content-Type: application/json" \
    -H "Cookie: session_token=$SESSION_TOKEN" \
    -d "{\"content\": \"$LONG_CONTENT\"}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

check_status 400 "$HTTP_CODE" "Over-length comment rejected"

# ============================================================================
# Cleanup
# ============================================================================

print_header "Cleanup"

print_info "Cleaning up test user and comments..."

# Delete test user's comments
sqlite3 "$DB_PATH" "DELETE FROM comments WHERE author_id = (SELECT id FROM users WHERE email='$TEST_EMAIL');"
print_pass "Deleted test comments"

# Delete test user's sessions
sqlite3 "$DB_PATH" "DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE email='$TEST_EMAIL');"
print_pass "Deleted test sessions"

# Delete test user
sqlite3 "$DB_PATH" "DELETE FROM users WHERE email='$TEST_EMAIL';"
print_pass "Deleted test user"

# Clean up temp files
rm -f /tmp/e2e_headers.txt

# ============================================================================
# Summary
# ============================================================================

print_header "Test Summary"

echo ""
echo -e "Total Tests:  ${TESTS_TOTAL}"
echo -e "${GREEN}Passed:       ${TESTS_PASSED}${NC}"
echo -e "${RED}Failed:       ${TESTS_FAILED}${NC}"
echo ""

if [ "$TESTS_FAILED" -eq 0 ]; then
    echo -e "${GREEN}============================================================================${NC}"
    echo -e "${GREEN}All tests passed! Comment module satisfies audit requirements.${NC}"
    echo -e "${GREEN}============================================================================${NC}"
    exit 0
else
    echo -e "${RED}============================================================================${NC}"
    echo -e "${RED}Some tests failed. Please review the output above.${NC}"
    echo -e "${RED}============================================================================${NC}"
    exit 1
fi
