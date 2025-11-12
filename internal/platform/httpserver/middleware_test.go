package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRecoveryMiddleware verifies panic recovery works
func TestRecoveryMiddleware(t *testing.T) {
	middleware := Recovery()

	// Create a handler that panics
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	// Wrap with recovery middleware
	handler := middleware(panicHandler)

	// Create test request
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	// Should not panic
	handler.ServeHTTP(w, req)

	// Should return 500
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}

	// Should return JSON error
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", contentType)
	}
}

// TestLoggerMiddleware verifies request logging
func TestLoggerMiddleware(t *testing.T) {
	middleware := Logger()

	// Create a simple handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Wrap with logger middleware
	wrappedHandler := middleware(handler)

	// Create test request
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	// Should not panic or error
	wrappedHandler.ServeHTTP(w, req)

	// Should return 200
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// TestCORSMiddleware verifies CORS headers are set
func TestCORSMiddleware(t *testing.T) {
	middleware := CORS([]string{"http://example.com"})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrappedHandler := middleware(handler)

	// Test with matching origin
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w, req)

	// Should have CORS headers
	allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://example.com" {
		t.Errorf("Expected Allow-Origin header, got %s", allowOrigin)
	}
}

// TestCORSPreflightRequest verifies OPTIONS requests are handled
func TestCORSPreflightRequest(t *testing.T) {
	middleware := CORS([]string{"*"})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called for OPTIONS request")
	})

	wrappedHandler := middleware(handler)

	// Create OPTIONS request
	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w, req)

	// Should return 200 without calling handler
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for preflight, got %d", w.Code)
	}
}

// TestRateLimitMiddleware verifies rate limiting works
func TestRateLimitMiddleware(t *testing.T) {
	// Create middleware with very low limit for testing
	middleware := RateLimit(2, 1) // 2 requests per second

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrappedHandler := middleware(handler)

	// First request should succeed
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w1 := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("First request should succeed, got %d", w1.Code)
	}

	// Second request should succeed
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w2 := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Second request should succeed, got %d", w2.Code)
	}

	// Third request should be rate limited
	req3 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w3 := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(w3, req3)

	if w3.Code != http.StatusTooManyRequests {
		t.Errorf("Third request should be rate limited, got %d", w3.Code)
	}

	// Wait for window to reset
	time.Sleep(1100 * time.Millisecond)

	// Fourth request should succeed after reset
	req4 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w4 := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(w4, req4)

	if w4.Code != http.StatusOK {
		t.Errorf("Request after window should succeed, got %d", w4.Code)
	}
}

// TestMiddlewareChain verifies multiple middleware work together
func TestMiddlewareChain(t *testing.T) {
	// Create chain with multiple middleware
	recovery := Recovery()
	logger := Logger()
	cors := CORS([]string{"*"})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	})

	// Apply middleware in order
	chained := recovery(logger(cors(handler)))

	// Test request
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()

	chained.ServeHTTP(w, req)

	// Should succeed with all middleware applied
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Should have CORS headers
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("CORS headers not set")
	}
}
