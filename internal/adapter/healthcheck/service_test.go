package healthcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestCheckBackend(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       bool
	}{
		{
			name:       "healthy 200 OK",
			statusCode: http.StatusOK,
			want:       true,
		},
		{
			name:       "healthy 204 No Content",
			statusCode: http.StatusNoContent,
			want:       true,
		},
		{
			name:       "unhealthy 500 Internal Server Error",
			statusCode: http.StatusInternalServerError,
			want:       false,
		},
		{
			name:       "unhealthy 404 Not Found",
			statusCode: http.StatusNotFound,
			want:       false,
		},
	}

	checker := NewChecker(2 * time.Second)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer srv.Close()

			parsed, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatalf("parse server url: %v", err)
			}

			got := checker.CheckBackend(context.Background(), *parsed)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckBackendUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	srv.Close()

	checker := NewChecker(time.Second)
	if checker.CheckBackend(context.Background(), *parsed) {
		t.Fatal("expected false for unreachable backend")
	}
}
