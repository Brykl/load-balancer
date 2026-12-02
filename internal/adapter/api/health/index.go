// Package health provides the HTTP health check handler.
package health

import "net/http"

// Handler responds with HTTP 200 OK to indicate the service is alive.
func Handler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
