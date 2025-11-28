package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"forum/cmd/forum/wire"

	_ "github.com/mattn/go-sqlite3"
)

// TestCommentCreationAndRetrieval tests basic comment creation and retrieval.
// Covers audit requirement: registered users can create comments on posts (audit.md line 99-101).
func TestCommentCreationAndRetrieval(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	// Register user and login
	sessionToken := registerAndLogin(t, app, "commenter@test.com", "commenter1", "pass123")

	// Create category and post
	createCategory(t, app, "discussions")
	postID := createPost(t, app, sessionToken, "Post for Comments", "Post content", []string{"discussions"})

	// Create comment on the post
	commentID := createComment(t, app, sessionToken, postID, "This is a test comment")

	// Get comment (public access - no session required)
	req := httptest.NewRequest("GET", "/api/comments/"+commentID, nil)
	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 when retrieving comment, got %d: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response["id"] != commentID {
		t.Errorf("Expected comment ID %s, got %v", commentID, response["id"])
	}
	if response["content"] != "This is a test comment" {
		t.Errorf("Expected content 'This is a test comment', got %v", response["content"])
	}
}

// TestUnauthorizedCommentCreation tests that guests cannot create comments.
// Covers audit requirement: non-registered users cannot create comments (audit.md line 87-88).
func TestUnauthorizedCommentCreation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	// Register user and create a post
	sessionToken := registerAndLogin(t, app, "poster@test.com", "poster1", "pass123")
	createCategory(t, app, "general")
	postID := createPost(t, app, sessionToken, "Test Post", "Content", []string{"general"})

	// Try to create comment without authentication
	commentData := map[string]string{
		"content": "Unauthorized comment",
	}

	body, _ := json.Marshal(commentData)
	req := httptest.NewRequest("POST", "/api/posts/"+postID+"/comments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	// NO session cookie

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for unauthorized comment creation, got %d: %s", w.Code, w.Body.String())
	}
}

// TestEmptyCommentValidation tests validation for empty comments.
// Covers audit requirement: cannot create empty comments (audit.md line 103-105).
func TestEmptyCommentValidation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user3@test.com", "user3", "pass123")
	createCategory(t, app, "tech")
	postID := createPost(t, app, sessionToken, "Tech Post", "Content", []string{"tech"})

	testCases := []struct {
		name    string
		content string
		wantErr bool
	}{
		{"empty string", "", true},
		{"whitespace only", "   ", true},
		{"newlines only", "\n\n\n", true},
		{"valid content", "This is valid", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			commentData := map[string]string{"content": tc.content}
			body, _ := json.Marshal(commentData)

			req := httptest.NewRequest("POST", "/api/posts/"+postID+"/comments", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

			w := httptest.NewRecorder()
			app.Server.Router().ServeHTTP(w, req)

			if tc.wantErr {
				if w.Code != http.StatusBadRequest {
					t.Errorf("Expected 400 for '%s', got %d: %s", tc.name, w.Code, w.Body.String())
				}
			} else {
				if w.Code != http.StatusCreated {
					t.Errorf("Expected 201 for valid content, got %d: %s", w.Code, w.Body.String())
				}
			}
		})
	}
}

// TestListCommentsForPost tests retrieving all comments for a specific post.
// Covers audit requirement: comments visible to all users (audit.md line 47-49).
func TestListCommentsForPost(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user4@test.com", "user4", "pass123")
	createCategory(t, app, "news")
	postID := createPost(t, app, sessionToken, "News Post", "Breaking news", []string{"news"})

	// Create multiple comments
	comments := []string{
		"First comment",
		"Second comment",
		"Third comment",
	}

	for _, content := range comments {
		createComment(t, app, sessionToken, postID, content)
	}

	// List comments (public access)
	req := httptest.NewRequest("GET", "/api/posts/"+postID+"/comments", nil)
	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 when listing comments, got %d: %s", w.Code, w.Body.String())
	}

	var response struct {
		Comments []map[string]interface{} `json:"comments"`
	}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(response.Comments) != len(comments) {
		t.Errorf("Expected %d comments, got %d", len(comments), len(response.Comments))
	}

	// Verify comments are in chronological order (oldest first)
	for i, comment := range response.Comments {
		if comment["content"] != comments[i] {
			t.Errorf("Comment %d: expected content '%s', got '%v'", i, comments[i], comment["content"])
		}
	}
}

// TestCommentUpdateAndOwnership tests comment editing with ownership verification.
// Covers security requirement: users can only edit their own comments.
func TestCommentUpdateAndOwnership(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	// Create two users
	user1Session := registerAndLogin(t, app, "user5@test.com", "user5", "pass123")
	user2Session := registerAndLogin(t, app, "user6@test.com", "user6", "pass123")

	createCategory(t, app, "forums")
	postID := createPost(t, app, user1Session, "Forum Post", "Discussion", []string{"forums"})

	// User 1 creates a comment
	commentID := createComment(t, app, user1Session, postID, "Original comment by user1")

	// User 1 updates their own comment (should succeed)
	updateData := map[string]string{"content": "Updated by user1"}
	body, _ := json.Marshal(updateData)
	req := httptest.NewRequest("PUT", "/api/comments/"+commentID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: user1Session})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 when owner updates comment, got %d: %s", w.Code, w.Body.String())
	}

	// User 2 tries to update user1's comment (should fail)
	updateData2 := map[string]string{"content": "Hacked by user2"}
	body2, _ := json.Marshal(updateData2)
	req2 := httptest.NewRequest("PUT", "/api/comments/"+commentID, bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	req2.AddCookie(&http.Cookie{Name: "session_token", Value: user2Session})

	w2 := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w2, req2)

	if w2.Code != http.StatusForbidden {
		t.Errorf("Expected 403 when non-owner updates comment, got %d: %s", w2.Code, w2.Body.String())
	}
}

// TestCommentDeletion tests comment deletion with ownership verification.
// Covers security requirement: users can only delete their own comments.
func TestCommentDeletion(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	user1Session := registerAndLogin(t, app, "user7@test.com", "user7", "pass123")
	user2Session := registerAndLogin(t, app, "user8@test.com", "user8", "pass123")

	createCategory(t, app, "delete-test")
	postID := createPost(t, app, user1Session, "Delete Test Post", "Content", []string{"delete-test"})

	// User 1 creates a comment
	commentID := createComment(t, app, user1Session, postID, "Comment to be deleted")

	// User 2 tries to delete user1's comment (should fail)
	req := httptest.NewRequest("DELETE", "/api/comments/"+commentID, nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: user2Session})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected 403 when non-owner deletes comment, got %d: %s", w.Code, w.Body.String())
	}

	// User 1 deletes their own comment (should succeed)
	req2 := httptest.NewRequest("DELETE", "/api/comments/"+commentID, nil)
	req2.AddCookie(&http.Cookie{Name: "session_token", Value: user1Session})

	w2 := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Expected 200 when owner deletes comment, got %d: %s", w2.Code, w2.Body.String())
	}

	// Verify comment is deleted
	req3 := httptest.NewRequest("GET", "/api/comments/"+commentID, nil)
	w3 := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w3, req3)

	if w3.Code != http.StatusNotFound {
		t.Errorf("Expected 404 for deleted comment, got %d", w3.Code)
	}
}

// TestCommentInDatabase verifies comments are stored in SQLite.
// Covers audit requirement: database contains comments (audit.md line 51-53).
func TestCommentInDatabase(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "dbuser@test.com", "dbuser", "pass123")
	createCategory(t, app, "db-test")
	postID := createPost(t, app, sessionToken, "DB Test Post", "Content", []string{"db-test"})

	// Create comment via API
	commentContent := "Database verification comment"
	createComment(t, app, sessionToken, postID, commentContent)

	// Query database directly
	query := "SELECT content FROM comments WHERE content = ?"
	var retrievedContent string
	err := app.Database.DB().QueryRowContext(context.Background(), query, commentContent).Scan(&retrievedContent)
	if err != nil {
		t.Fatalf("Failed to query comment from database: %v", err)
	}

	if retrievedContent != commentContent {
		t.Errorf("Expected content '%s', got '%s'", commentContent, retrievedContent)
	}
}

// TestCommentContentLengthValidation tests maximum content length enforcement.
func TestCommentContentLengthValidation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user9@test.com", "user9", "pass123")
	createCategory(t, app, "length-test")
	postID := createPost(t, app, sessionToken, "Length Test", "Content", []string{"length-test"})

	// Create a comment that exceeds 5000 characters
	longContent := make([]byte, 5001)
	for i := range longContent {
		longContent[i] = 'a'
	}

	commentData := map[string]string{"content": string(longContent)}
	body, _ := json.Marshal(commentData)

	req := httptest.NewRequest("POST", "/api/posts/"+postID+"/comments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for content exceeding max length, got %d: %s", w.Code, w.Body.String())
	}
}

// TestNonExistentPost verifies error handling when commenting on non-existent post.
func TestCommentOnNonExistentPost(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user10@test.com", "user10", "pass123")

	// Try to comment on non-existent post
	commentData := map[string]string{"content": "Comment on ghost post"}
	body, _ := json.Marshal(commentData)

	fakePostID := "00000000-0000-0000-0000-000000000000"
	req := httptest.NewRequest("POST", "/api/posts/"+fakePostID+"/comments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	// Should return error (either 404 or 500 depending on implementation)
	if w.Code == http.StatusCreated {
		t.Errorf("Should not succeed creating comment on non-existent post, got %d", w.Code)
	}
}

// Helper function to create a comment
func createComment(t *testing.T, app *wire.App, sessionToken, postID, content string) string {
	commentData := map[string]string{"content": content}
	body, _ := json.Marshal(commentData)

	req := httptest.NewRequest("POST", "/api/posts/"+postID+"/comments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create comment: %s", w.Body.String())
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode create comment response: %v", err)
	}

	commentID, ok := response["id"].(string)
	if !ok {
		t.Fatalf("Response does not contain valid 'id' field: %v", response)
	}

	return commentID
}
