// Package services provides HTTP handlers for managing services.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Brykl/load-balancer/internal/entity"
)

// ServiceUsecase defines business operations required by service HTTP handlers.
type ServiceUsecase interface {
	AddService(ctx context.Context, domainName string) (entity.Service, error)
	DeleteService(ctx context.Context, id string) error
	GetServiceByDomain(ctx context.Context, domainName string) (entity.Service, error)
	GetServiceByID(ctx context.Context, id string) (entity.Service, error)
	ListServices(ctx context.Context) ([]entity.Service, error)
	ActivateService(ctx context.Context, id string) error
	DeactivateService(ctx context.Context, id string) error
}

// Handler handles HTTP requests for service management.
type Handler struct {
	svc ServiceUsecase
	log *slog.Logger
}

type serviceRequest struct {
	DomainName string `json:"domain_name"`
}

type serviceResponse struct {
	ID         string `json:"id"`
	DomainName string `json:"domain_name"`
	Active     bool   `json:"active"`
}

func toServiceResponse(s entity.Service) serviceResponse {
	return serviceResponse{
		ID:         s.ID(),
		DomainName: s.DomainName(),
		Active:     s.Active(),
	}
}

// NewHandler creates a new service HTTP handler.
func NewHandler(svc ServiceUsecase, log *slog.Logger) *Handler {
	return &Handler{
		svc: svc,
		log: log.With("handler", "services"),
	}
}

func (h *Handler) writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.log.ErrorContext(r.Context(), "failed to encode response", "error", err)
	}
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, op string, err error) {
	switch {
	case errors.Is(err, entity.ErrServiceNotFound):
		h.log.WarnContext(r.Context(), op, "error", err)
		http.Error(w, "Service not found", http.StatusNotFound)
	case errors.Is(err, entity.ErrDomainNotValid):
		h.log.WarnContext(r.Context(), op, "error", err)
		http.Error(w, "Invalid domain name", http.StatusBadRequest)
	case errors.Is(err, entity.ErrServiceDomainExists), errors.Is(err, entity.ErrServiceIDExists):
		h.log.WarnContext(r.Context(), op, "error", err)
		http.Error(w, "Service already exists", http.StatusConflict)
	default:
		h.log.ErrorContext(r.Context(), op, "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// NewService handles POST requests to create a new service.
func (h *Handler) NewService(w http.ResponseWriter, r *http.Request) {
	var body serviceRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.log.WarnContext(r.Context(), "invalid json body", "error", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	created, err := h.svc.AddService(r.Context(), body.DomainName)
	if err != nil {
		h.handleError(w, r, "create service", err)
		return
	}

	h.log.InfoContext(r.Context(), "service created", "service_id", created.ID(), "domain_name", created.DomainName())
	h.writeJSON(w, r, http.StatusCreated, toServiceResponse(created))
}

// ListServices handles GET requests to retrieve all services.
func (h *Handler) ListServices(w http.ResponseWriter, r *http.Request) {
	svcs, err := h.svc.ListServices(r.Context())
	if err != nil {
		h.handleError(w, r, "list services", err)
		return
	}

	resp := make([]serviceResponse, 0, len(svcs))
	for _, s := range svcs {
		resp = append(resp, toServiceResponse(s))
	}

	h.writeJSON(w, r, http.StatusOK, resp)
}

// GetServiceByID handles GET requests to retrieve a service by its ID.
func (h *Handler) GetServiceByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	svc, err := h.svc.GetServiceByID(r.Context(), id)
	if err != nil {
		h.handleError(w, r, "get service by id", err)
		return
	}

	h.writeJSON(w, r, http.StatusOK, toServiceResponse(svc))
}

// GetServiceByDomain handles GET requests to retrieve a service by its domain name.
func (h *Handler) GetServiceByDomain(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	if domain == "" {
		http.Error(w, "Domain name is required", http.StatusBadRequest)
		return
	}

	svc, err := h.svc.GetServiceByDomain(r.Context(), domain)
	if err != nil {
		h.handleError(w, r, "get service by domain", err)
		return
	}

	h.writeJSON(w, r, http.StatusOK, toServiceResponse(svc))
}

// DeleteService handles DELETE requests to remove a service by its ID.
func (h *Handler) DeleteService(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeleteService(r.Context(), id); err != nil {
		h.handleError(w, r, "delete service", err)
		return
	}

	h.log.InfoContext(r.Context(), "service deleted", "service_id", id)
	w.WriteHeader(http.StatusNoContent)
}

// ActivateService handles POST requests to activate a service by its ID.
func (h *Handler) ActivateService(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	if err := h.svc.ActivateService(r.Context(), id); err != nil {
		h.handleError(w, r, "activate service", err)
		return
	}

	h.log.InfoContext(r.Context(), "service activated", "service_id", id)
	w.WriteHeader(http.StatusNoContent)
}

// DeactivateService handles POST requests to deactivate a service by its ID.
func (h *Handler) DeactivateService(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeactivateService(r.Context(), id); err != nil {
		h.handleError(w, r, "deactivate service", err)
		return
	}

	h.log.InfoContext(r.Context(), "service deactivated", "service_id", id)
	w.WriteHeader(http.StatusNoContent)
}
