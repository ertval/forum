package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	authAdapters "forum/internal/modules/auth/adapters"
	"forum/internal/modules/auth/application"
	authPorts "forum/internal/modules/auth/ports"
	userAdapters "forum/internal/modules/user/adapters"
	"forum/internal/platform/config"

	_ "github.com/mattn/go-sqlite3"
)

// Minimal service container that provides Auth() for the API handler constructor
type apiServices struct{ a authPorts.AuthService }

func (s *apiServices) Auth() authPorts.AuthService { return s.a }

// TestHTMLFlowSimple verifies cookie is set by register and accepted by session endpoint.
func TestHTMLFlowSimple(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
        CREATE TABLE users (
            id INTEGER PRIMARY KEY,
            email TEXT UNIQUE NOT NULL,
            username TEXT UNIQUE NOT NULL,
            password_hash TEXT NOT NULL,
            role TEXT NOT NULL DEFAULT 'user',
            created_at DATETIME NOT NULL,
            updated_at DATETIME NOT NULL,
            is_active INTEGER NOT NULL DEFAULT 1
        );
        CREATE TABLE sessions (
            id TEXT PRIMARY KEY,
            user_id INTEGER NOT NULL,
            token TEXT UNIQUE NOT NULL,
            expires_at DATETIME NOT NULL,
            created_at DATETIME NOT NULL,
            ip_address TEXT,
            user_agent TEXT,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        );
        CREATE INDEX idx_sessions_token ON sessions(token);
    `)
	if err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}

	sessionRepo := authAdapters.NewSQLiteSessionRepository(db)
	userRepo := userAdapters.NewSQLiteUserRepository(db)

	cfg := &config.Config{}
	cfg.Session.CookieName = "session_token"
	cfg.Session.Duration = 24 * time.Hour
	cfg.Session.HttpOnly = true
	cfg.Session.Secure = false

	authService := application.NewService(sessionRepo, userRepo, cfg.Session.Duration)

	authAPI := authAdapters.NewAPIHandler(&apiServices{a: authService}, cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/auth/register", authAPI.Register)
	mux.HandleFunc("/auth/session", authAPI.GetSession)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	payload := map[string]string{"email": "u@example.com", "username": "user1", "password": "pass1234"}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", srv.URL+"/auth/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("register request failed: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d; body: %s", resp.StatusCode, string(bodyBytes))
	}

	// Decode register response to inspect returned user id/token
	var regResp struct {
		UserID int    `json:"user_id"`
		Email  string `json:"email"`
		Token  string `json:"token"`
	}
	if err := json.Unmarshal(bodyBytes, &regResp); err != nil {
		t.Fatalf("failed to decode register response: %v; body: %s", err, string(bodyBytes))
	}
	if regResp.UserID == 0 {
		t.Fatalf("register response returned user id 0; body: %s", string(bodyBytes))
	}

	resp2, err := client.Get(srv.URL + "/auth/session")
	if err != nil {
		t.Fatalf("session request failed: %v", err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d; body: %s", resp2.StatusCode, string(body2))
	}

	var got struct {
		UserID  int    `json:"user_id"`
		Token   string `json:"token"`
		Expires string `json:"expires_at"`
	}
	if err := json.Unmarshal(body2, &got); err != nil {
		t.Fatalf("failed to decode session response: %v; body: %s", err, string(body2))
	}
	if got.UserID == 0 || got.Token == "" {
		t.Fatalf("unexpected session response: %+v; raw: %s", got, string(body2))
	}
}
