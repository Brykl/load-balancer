// Package health provides the HTTP health check handler.
package health

import "net/http"

// Handler responds with HTTP 200 OK to indicate the service is alive.
//
// @Summary      Health check
// @Description  Checks whether the control plane server is alive.
// @Tags         health
// @Produce      plain
// @Success      200  {string}  string  "ok"
// @Router       /health [get]
func Handler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
