package integration

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// TestPostCreationAndRetrieval tests basic post creation and retrieval.
// Covers audit requirements: posts visible to all, registered users can create posts.
func TestPostCreationAndRetrieval(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	// Register user and login
	sessionToken := registerAndLogin(t, app, "user@test.com", "testuser", "pass123")

	// Create category
	createCategory(t, app, "tests")

	// Create post
	postID := createPost(t, app, sessionToken, "Test Post", "Test Content", []string{"tests"})

	// Get post (public access)
	req := httptest.NewRequest("GET", "/posts/"+postID, nil)
	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

// TestUnauthorizedPostCreation tests that guests cannot create posts.
// Covers audit requirement: non-registered users cannot create posts.
func TestUnauthorizedPostCreation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	postData := map[string]interface{}{
		"title":      "Test",
		"content":    "Content",
		"categories": []string{"tests"},
	}

	body, _ := json.Marshal(postData)
	req := httptest.NewRequest("POST", "/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", w.Code)
	}
}

// TestEmptyPostValidation tests validation for empty posts.
// Covers audit requirement: cannot create empty posts.
func TestEmptyPostValidation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user2@test.com", "user2", "pass123")

	// Empty title
	postData := map[string]interface{}{
		"title":      "",
		"content":    "Content",
		"categories": []string{"tests"},
	}

	body, _ := json.Marshal(postData)
	req := httptest.NewRequest("POST", "/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for empty title, got %d", w.Code)
	}
}

// TestFormPostCreation ensures browser form submissions (multipart) succeed with multiple categories.
func TestFormPostCreation(t *testing.T) {
	app := setupTestApp(t)
	defer app.Cleanup()

	sessionToken := registerAndLogin(t, app, "user3@test.com", "user3", "pass123")
	createCategory(t, app, "tests")
	createCategory(t, app, "news")

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("title", "Form Post"); err != nil {
		t.Fatalf("failed to write title field: %v", err)
	}
	if err := writer.WriteField("content", "Form body"); err != nil {
		t.Fatalf("failed to write content field: %v", err)
	}
	if err := writer.WriteField("categories[]", "tests"); err != nil {
		t.Fatalf("failed to write category field: %v", err)
	}
	if err := writer.WriteField("categories[]", "news"); err != nil {
		t.Fatalf("failed to write category field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to finalize multipart body: %v", err)
	}

	req := httptest.NewRequest("POST", "/posts", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for multipart post, got %d: %s", w.Code, w.Body.String())
	}
}

// Helper functions
