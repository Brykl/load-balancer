package transport

import (
	"log/slog"
	"net/http"

	// Register generated Swagger documentation.
	_ "github.com/Brykl/load-balancer/docs"
	"github.com/Brykl/load-balancer/internal/adapter/api/health"
	"github.com/Brykl/load-balancer/internal/adapter/api/services"
	"github.com/Brykl/load-balancer/internal/adapter/api/services/backend"
	"github.com/Brykl/load-balancer/internal/usecase/service"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// NewRouter creates and configures the HTTP request router.
func NewRouter(log *slog.Logger, srv *service.Usecase) http.Handler {
	svcHandler := services.NewHandler(srv, log)
	backendHandler := backend.NewHandler(srv, log)

	mux := http.NewServeMux()
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /health", health.Handler)

	mux.HandleFunc("POST /services", svcHandler.NewService)
	mux.HandleFunc("GET /services", svcHandler.ListServices)
	mux.HandleFunc("GET /services/{id}", svcHandler.GetServiceByID)
	mux.HandleFunc("DELETE /services/{id}", svcHandler.DeleteService)
	mux.HandleFunc("POST /services/{id}/activate", svcHandler.ActivateService)
	mux.HandleFunc("POST /services/{id}/deactivate", svcHandler.DeactivateService)

	mux.HandleFunc("POST /services/{id}/backends", backendHandler.AddBackend)
	mux.HandleFunc("GET /services/{id}/backends", backendHandler.ListBackends)
	mux.HandleFunc("GET /services/{id}/backends/{backendID}", backendHandler.GetBackendByID)
	mux.HandleFunc("DELETE /services/{id}/backends/{backendID}", backendHandler.DeleteBackend)
	mux.HandleFunc("POST /services/{id}/backends/{backendID}/activate", backendHandler.ActivateBackend)
	mux.HandleFunc("POST /services/{id}/backends/{backendID}/deactivate", backendHandler.DeactivateBackend)
	mux.HandleFunc("GET /services/{id}/backends/{backendID}/status", backendHandler.BackendStatus)

	mux.HandleFunc("GET /domains/{domain}", svcHandler.GetServiceByDomain)
	mux.HandleFunc("GET /domains/{domain}/backends", backendHandler.GetBackendsByDomain)
	return mux
}
