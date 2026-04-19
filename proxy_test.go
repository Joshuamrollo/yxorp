package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// simple test
func TestProxyFlow(t *testing.T) {
	// mock backend server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("backend reached"))
	}))
	defer backend.Close()

	// init components
	auditChan := make(chan string, 10)
	var wg sync.WaitGroup
	StartWorkerPool(1, auditChan, &wg)
	
	limiter := NewLimiter(5)
	proxy, _ := NewProxyHandler(backend.URL, auditChan, limiter)

	// test cases
	tests := []struct {
		name       string
		authHeader string
		userID     string
		expectCode int
	}{
		{
			name:       "Valid Request",
			authHeader: "Bearer valid-token",
			userID:     "user1",
			expectCode: http.StatusOK,
		},
		{
			name:       "Missing Auth (Security Failure)",
			authHeader: "",
			userID:     "user2",
			expectCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "http://proxy.com/test", nil)
			req.Header.Set("Authorization", tt.authHeader)
			req.Header.Set("X-User-ID", tt.userID)
			
			rr := httptest.NewRecorder()
			proxy.ServeHTTP(rr, req)

			if rr.Code != tt.expectCode {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectCode, rr.Code)
			}
		})
	}

	// rate limit test
	t.Run("Rate Limiter Enforcement", func(t *testing.T) {
		userID := "limit-user"
		// 5 requests is limit atm
		for i := 0; i < 5; i++ {
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", "Bearer token")
			req.Header.Set("X-User-ID", userID)
			proxy.ServeHTTP(httptest.NewRecorder(), req)
		}

		// 6th should fail
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer token")
		req.Header.Set("X-User-ID", userID)
		rr := httptest.NewRecorder()
		proxy.ServeHTTP(rr, req)

		if rr.Code != http.StatusTooManyRequests {
			t.Errorf("Expected 429, got %d", rr.Code)
		}
	})

	// clean up workers
	close(auditChan)
	wg.Wait()
}