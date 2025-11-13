#!/bin/bash
# Post Module Integration Tests
# This script tests the complete functionality of the post module

set -e

BASE_URL="http://localhost:8080"
COOKIES="/tmp/forum_test_cookies.txt"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TESTS_RUN=0
TESTS_PASSED=0
TESTS_FAILED=0

# Cleanup function
cleanup() {
    rm -f $COOKIES
}

# Setup trap to cleanup on exit
trap cleanup EXIT

# Test helper functions
test_start() {
    echo -e "${YELLOW}TEST: $1${NC}"
    TESTS_RUN=$((TESTS_RUN + 1))
}

test_pass() {
    echo -e "${GREEN}✓ PASS${NC}\n"
    TESTS_PASSED=$((TESTS_PASSED + 1))
}

test_fail() {
    echo -e "${RED}✗ FAIL: $1${NC}\n"
    TESTS_FAILED=$((TESTS_FAILED + 1))
}

echo "================================="
echo "Post Module Integration Tests"
echo "================================="
echo ""

# Test 1: Register or Login a test user
test_start "User Registration/Login"
response=$(curl -s -X POST "$BASE_URL/auth/register" \
    -H "Content-Type: application/json" \
    --cookie-jar $COOKIES \
    -d '{"username":"posttest","email":"posttest@example.com","password":"Test123456!"}')

if echo "$response" | grep -q "token"; then
    test_pass
    USER_ID=$(echo "$response" | grep -o '"user_id":[0-9]*' | grep -o '[0-9]*')
    echo "User registered successfully"
    echo "User ID: $USER_ID"
elif echo "$response" | grep -q "user with this email already exists"; then
    echo "User already exists, attempting login..."
    
    # Try to login
    login_response=$(curl -s -X POST "$BASE_URL/auth/login" \
        -H "Content-Type: application/json" \
        --cookie-jar $COOKIES \
        -d '{"email":"posttest@example.com","password":"Test123456!"}')
    
    if echo "$login_response" | grep -q "token"; then
        test_pass
        USER_ID=$(echo "$login_response" | grep -o '"user_id":[0-9]*' | grep -o '[0-9]*')
        echo "User logged in successfully"
        echo "User ID: $USER_ID"
    else
        test_fail "Failed to login existing user"
        echo "Login response: $login_response"
    fi
else
    test_fail "Failed to register or login user"
    echo "Response: $response"
fi
echo ""

# Test 2: List categories
test_start "List Categories"
response=$(curl -s "$BASE_URL/api/categories")
if echo "$response" | grep -q "Technology"; then
    test_pass
    echo "Sample category: $(echo "$response" | grep -o '{[^}]*Technology[^}]*}')"
else
    test_fail "Failed to list categories"
fi
echo ""

# Test 3: Create a post
test_start "Create Post (Authenticated)"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"Integration Test Post","content":"This is a test post created by automated tests","categories":["Technology","Gaming"]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "201" ]; then
    test_pass
    POST_ID=$(echo "$body" | grep -o '"ID":"[^"]*"' | head -1 | cut -d'"' -f4)
    echo "Created Post ID: $POST_ID"
else
    test_fail "Expected 201, got $http_code"
    echo "Response: $body"
fi
echo ""

# Test 4: Get specific post
test_start "Get Post by ID"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/posts/$POST_ID")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "200" ] && echo "$body" | grep -q "Integration Test Post"; then
    test_pass
    echo "Post title: $(echo "$body" | grep -o '"Title":"[^"]*"' | cut -d'"' -f4)"
else
    test_fail "Failed to get post"
fi
echo ""

# Test 5: List all posts
test_start "List All Posts"
response=$(curl -s "$BASE_URL/api/posts")
if echo "$response" | grep -q "Integration Test Post"; then
    test_pass
    post_count=$(echo "$response" | grep -o '"ID":' | wc -l)
    echo "Total posts: $post_count"
else
    test_fail "Failed to list posts"
fi
echo ""

# Test 6: Filter posts by category
test_start "Filter Posts by Category"
response=$(curl -s "$BASE_URL/api/posts?categories=Technology")
if echo "$response" | grep -q '"Categories"' && echo "$response" | grep -q 'Technology'; then
    test_pass
    tech_posts=$(echo "$response" | grep -o '"ID":' | wc -l)
    echo "Technology posts: $tech_posts"
else
    test_fail "Failed to filter by category"
fi
echo ""

# Test 7: Update post
test_start "Update Post (Authorized)"
response=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/api/posts/$POST_ID" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"Updated Integration Test","content":"This post has been updated"}')

http_code=$(echo "$response" | tail -n1)

if [ "$http_code" = "204" ]; then
    test_pass
    # Verify the update
    verify=$(curl -s "$BASE_URL/api/posts/$POST_ID")
    echo "Updated title: $(echo "$verify" | grep -o '"Title":"[^"]*"' | cut -d'"' -f4)"
else
    test_fail "Expected 204, got $http_code"
fi
echo ""

# Test 8: Validation - Empty title
test_start "Validation: Empty Title"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"","content":"Missing title","categories":["Technology"]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "400" ] && echo "$body" | grep -q "title cannot be empty"; then
    test_pass
else
    test_fail "Expected 400 with title error"
fi
echo ""

# Test 9: Validation - Empty content
test_start "Validation: Empty Content"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"Valid Title","content":"","categories":["Technology"]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "400" ] && echo "$body" | grep -q "content cannot be empty"; then
    test_pass
else
    test_fail "Expected 400 with content error"
fi
echo ""

# Test 10: Validation - No categories
test_start "Validation: No Categories"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"No Categories","content":"Missing categories","categories":[]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "400" ] && echo "$body" | grep -q "at least one category"; then
    test_pass
else
    test_fail "Expected 400 with category error"
fi
echo ""

# Test 11: Validation - Invalid category
test_start "Validation: Invalid Category"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    --cookie $COOKIES \
    -d '{"title":"Invalid Cat","content":"Testing","categories":["NonExistent"]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "400" ] && echo "$body" | grep -q "category not found"; then
    test_pass
else
    test_fail "Expected 400 with category not found error"
fi
echo ""

# Test 12: Authorization - Create without auth
test_start "Authorization: Create Post without Auth"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/posts" \
    -H "Content-Type: application/json" \
    -d '{"title":"Unauthorized","content":"Should fail","categories":["Technology"]}')

http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "401" ]; then
    test_pass
else
    test_fail "Expected 401, got $http_code"
fi
echo ""

# Get another user's post for authorization tests
OTHER_USER_POST_ID=""
all_posts=$(curl -s "$BASE_URL/api/posts")
for post_id in $(echo "$all_posts" | grep -o '"ID":"[^"]*"' | cut -d'"' -f4); do
    post_data=$(curl -s "$BASE_URL/api/posts/$post_id")
    post_user_id=$(echo "$post_data" | grep -o '"UserID":"[^"]*"' | cut -d'"' -f4)
    if [ "$post_user_id" != "$USER_ID" ] && [ -n "$post_user_id" ]; then
        OTHER_USER_POST_ID="$post_id"
        echo "Found other user's post: $OTHER_USER_POST_ID (UserID: $post_user_id)"
        break
    fi
done

# Test 13: Authorization - Update another user's post
test_start "Authorization: Update Another User's Post"
if [ -z "$OTHER_USER_POST_ID" ]; then
    echo "Skipping: No other user's post found"
    TESTS_RUN=$((TESTS_RUN - 1))
else
    response=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/api/posts/$OTHER_USER_POST_ID" \
        -H "Content-Type: application/json" \
        --cookie $COOKIES \
        -d '{"title":"Hacked","content":"Should not work"}')

    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    if [ "$http_code" = "403" ] && echo "$body" | grep -q "only edit your own"; then
        test_pass
    else
        test_fail "Expected 403 with ownership error, got $http_code"
        echo "Response: $body"
    fi
fi
echo ""

# Test 14: Authorization - Delete another user's post
test_start "Authorization: Delete Another User's Post"
if [ -z "$OTHER_USER_POST_ID" ]; then
    echo "Skipping: No other user's post found"
    TESTS_RUN=$((TESTS_RUN - 1))
else
    response=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL/api/posts/$OTHER_USER_POST_ID" \
        --cookie $COOKIES)

    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    if [ "$http_code" = "403" ] && echo "$body" | grep -q "only delete your own"; then
        test_pass
    else
        test_fail "Expected 403 with ownership error, got $http_code"
        echo "Response: $body"
    fi
fi
echo ""

# Test 15: Delete post
test_start "Delete Post (Authorized)"
response=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL/api/posts/$POST_ID" \
    --cookie $COOKIES)

http_code=$(echo "$response" | tail -n1)

if [ "$http_code" = "204" ]; then
    test_pass
    # Verify deletion
    verify=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/posts/$POST_ID")
    verify_code=$(echo "$verify" | tail -n1)
    if [ "$verify_code" = "404" ]; then
        echo "Verified: Post no longer exists"
    fi
else
    test_fail "Expected 204, got $http_code"
fi
echo ""

# Test 16: Get non-existent post
test_start "Get Non-Existent Post"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/posts/nonexistent-id")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | sed '$d')

if [ "$http_code" = "404" ]; then
    test_pass
else
    test_fail "Expected 404, got $http_code"
fi
echo ""

# Summary
echo "================================="
echo "Test Summary"
echo "================================="
echo "Total Tests: $TESTS_RUN"
echo -e "${GREEN}Passed: $TESTS_PASSED${NC}"
if [ $TESTS_FAILED -gt 0 ]; then
    echo -e "${RED}Failed: $TESTS_FAILED${NC}"
else
    echo "Failed: $TESTS_FAILED"
fi
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed!${NC}"
    exit 1
fi
