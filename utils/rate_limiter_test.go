package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestRateLimiterSharesBudgetAcrossRequests(t *testing.T) {
	router := mux.NewRouter()
	router.Use(NewRateLimitMiddleware(0, 1))
	ok := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
	router.HandleFunc("/api/users", ok)
	router.HandleFunc("/metrics", ok)

	requests := []struct {
		path string
		want int
	}{
		{"/api/users", http.StatusOK},
		{"/api/users", http.StatusTooManyRequests},
		{"/metrics", http.StatusOK},
	}

	for _, request := range requests {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, request.path, nil))
		if response.Code != request.want {
			t.Fatalf("GET %s: got %d, want %d", request.path, response.Code, request.want)
		}
	}
}
