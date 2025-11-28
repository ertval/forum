package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"forum/cmd/forum/wire"
	"forum/internal/platform/config"
	"forum/internal/platform/logger"
)

func setupTestApp(t *testing.T) *wire.App {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Path:          ":memory:",
			MigrationsDir: "../../migrations",
		},
		Server:   config.ServerConfig{Port: 8080},
		Session:  config.SessionConfig{Duration: 24 * time.Hour},
		Security: config.SecurityConfig{RateLimitRequests: 1000, RateLimitWindow: time.Minute},
	}

	lgr := logger.New(logger.InfoLevel, os.Stdout)
	app, err := wire.InitializeApp(cfg, lgr)
	if err != nil {
		t.Fatalf("Failed to init app: %v", err)
	}

	return app
}

func registerAndLogin(t *testing.T, app *wire.App, email, username, password string) string {
	regData := map[string]string{"email": email, "username": username, "password": password}
	body, _ := json.Marshal(regData)
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to register: %s", w.Body.String())
	}

	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "session_token" {
			return cookie.Value
		}
	}

	t.Fatal("No session token returned after registration")
	return ""
}

func createCategory(t *testing.T, app *wire.App, name string) {
	// categories.id is an INTEGER autoincrement in migrations; insert into
	// `public_id` instead to avoid datatype mismatches during tests.
	query := `INSERT OR IGNORE INTO categories (public_id, name, description, created_at) VALUES (?, ?, ?, ?)`
	_, err := app.Database.DB().Exec(query, name+"-public", name, "", time.Now())
	if err != nil {
		t.Logf("Category error: %v", err)
	}
}

func createPost(t *testing.T, app *wire.App, sessionToken, title, content string, categories []string) string {
	postData := map[string]interface{}{"title": title, "content": content, "categories": categories}
	body, _ := json.Marshal(postData)
	req := httptest.NewRequest("POST", "/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: sessionToken})

	w := httptest.NewRecorder()
	app.Server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create post: %s", w.Body.String())
	}

	var response map[string]interface{}
	json.NewDecoder(w.Body).Decode(&response)
	postID, ok := response["id"]
	if !ok {
		t.Fatalf("Response does not contain 'id' field: %v", response)
	}
	idStr, ok := postID.(string)
	if !ok {
		t.Fatalf("Post ID is not a string: %v", postID)
	}
	return idStr
}
