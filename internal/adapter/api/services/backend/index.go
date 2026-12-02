// Package backend provides HTTP handlers for managing service backends.
package backend

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Brykl/load-balancer/internal/entity"
)

// Usecase defines business operations required by backend HTTP handlers.
type Usecase interface {
	AddBackend(ctx context.Context, serviceID string, backendURL string) (entity.Backend, error)
	DeleteBackend(ctx context.Context, serviceID string, backendID string) error
	GetBackendsByDomain(ctx context.Context, domainName string) ([]entity.Backend, error)
	GetBackendByID(ctx context.Context, serviceID string, backendID string) (entity.Backend, error)
	ListBackends(ctx context.Context, serviceID string) ([]entity.Backend, error)
	ActivateBackend(ctx context.Context, serviceID string, backendID string) error
	DeactivateBackend(ctx context.Context, serviceID string, backendID string) error
	BackendIsAvailable(ctx context.Context, serviceID string, backendID string) (bool, error)
}

// Handler handles HTTP requests for backend management.
type Handler struct {
	svc Usecase
	log *slog.Logger
}

type backendRequest struct {
	URL string `json:"url"`
}

type backendResponse struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

type availabilityResponse struct {
	ServiceID string `json:"service_id"`
	BackendID string `json:"backend_id"`
	Available bool   `json:"available"`
}

func toBackendResponse(b entity.Backend) backendResponse {
	u := b.URL()
	return backendResponse{
		ID:     b.ID(),
		URL:    u.String(),
		Active: b.Active(),
	}
}

// NewHandler creates a new backend HTTP handler.
func NewHandler(svc Usecase, log *slog.Logger) *Handler {
	return &Handler{
		svc: svc,
		log: log.With("handler", "backends"),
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
	case errors.Is(err, entity.ErrBackendNotFound):
		h.log.WarnContext(r.Context(), op, "error", err)
		http.Error(w, "Backend not found", http.StatusNotFound)
	case errors.Is(err, entity.ErrBackendAlreadyExists):
		h.log.WarnContext(r.Context(), op, "error", err)
		http.Error(w, "Backend already exists", http.StatusConflict)
	default:
		h.log.ErrorContext(r.Context(), op, "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// AddBackend handles POST requests to add a new backend to a service.
func (h *Handler) AddBackend(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	if serviceID == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	var body backendRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.log.WarnContext(r.Context(), "invalid json body", "error", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if body.URL == "" {
		http.Error(w, "Backend URL is required", http.StatusBadRequest)
		return
	}

	created, err := h.svc.AddBackend(r.Context(), serviceID, body.URL)
	if err != nil {
		h.handleError(w, r, "add backend", err)
		return
	}

	u := created.URL()
	h.log.InfoContext(r.Context(), "backend added", "service_id", serviceID, "backend_id", created.ID(), "url", u.String())
	h.writeJSON(w, r, http.StatusCreated, toBackendResponse(created))
}

// ListBackends handles GET requests to retrieve all backends of a service.
func (h *Handler) ListBackends(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	if serviceID == "" {
		http.Error(w, "Service ID is required", http.StatusBadRequest)
		return
	}

	backends, err := h.svc.ListBackends(r.Context(), serviceID)
	if err != nil {
		h.handleError(w, r, "list backends", err)
		return
	}

	resp := make([]backendResponse, 0, len(backends))
	for _, b := range backends {
		resp = append(resp, toBackendResponse(b))
	}

	h.writeJSON(w, r, http.StatusOK, resp)
}

// GetBackendsByDomain handles GET requests to retrieve all backends for a domain name.
func (h *Handler) GetBackendsByDomain(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	if domain == "" {
		http.Error(w, "Domain name is required", http.StatusBadRequest)
		return
	}

	backends, err := h.svc.GetBackendsByDomain(r.Context(), domain)
	if err != nil {
		h.handleError(w, r, "get backends by domain", err)
		return
	}

	resp := make([]backendResponse, 0, len(backends))
	for _, b := range backends {
		resp = append(resp, toBackendResponse(b))
	}

	h.writeJSON(w, r, http.StatusOK, resp)
}

// GetBackendByID handles GET requests to retrieve a specific backend of a service.
func (h *Handler) GetBackendByID(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	backendID := r.PathValue("backendID")
	if serviceID == "" || backendID == "" {
		http.Error(w, "Service ID and backend ID are required", http.StatusBadRequest)
		return
	}

	b, err := h.svc.GetBackendByID(r.Context(), serviceID, backendID)
	if err != nil {
		h.handleError(w, r, "get backend by id", err)
		return
	}

	h.writeJSON(w, r, http.StatusOK, toBackendResponse(b))
}

// DeleteBackend handles DELETE requests to remove a backend from a service.
func (h *Handler) DeleteBackend(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	backendID := r.PathValue("backendID")
	if serviceID == "" || backendID == "" {
		http.Error(w, "Service ID and backend ID are required", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeleteBackend(r.Context(), serviceID, backendID); err != nil {
		h.handleError(w, r, "delete backend", err)
		return
	}

	h.log.InfoContext(r.Context(), "backend deleted", "service_id", serviceID, "backend_id", backendID)
	w.WriteHeader(http.StatusNoContent)
}

// ActivateBackend handles POST requests to activate a backend of a service.
func (h *Handler) ActivateBackend(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	backendID := r.PathValue("backendID")
	if serviceID == "" || backendID == "" {
		http.Error(w, "Service ID and backend ID are required", http.StatusBadRequest)
		return
	}

	if err := h.svc.ActivateBackend(r.Context(), serviceID, backendID); err != nil {
		h.handleError(w, r, "activate backend", err)
		return
	}

	h.log.InfoContext(r.Context(), "backend activated", "service_id", serviceID, "backend_id", backendID)
	w.WriteHeader(http.StatusNoContent)
}

// DeactivateBackend handles POST requests to deactivate a backend of a service.
func (h *Handler) DeactivateBackend(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	backendID := r.PathValue("backendID")
	if serviceID == "" || backendID == "" {
		http.Error(w, "Service ID and backend ID are required", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeactivateBackend(r.Context(), serviceID, backendID); err != nil {
		h.handleError(w, r, "deactivate backend", err)
		return
	}

	h.log.InfoContext(r.Context(), "backend deactivated", "service_id", serviceID, "backend_id", backendID)
	w.WriteHeader(http.StatusNoContent)
}

// BackendStatus handles GET requests to check whether a backend is reachable.
func (h *Handler) BackendStatus(w http.ResponseWriter, r *http.Request) {
	serviceID := r.PathValue("id")
	backendID := r.PathValue("backendID")
	if serviceID == "" || backendID == "" {
		http.Error(w, "Service ID and backend ID are required", http.StatusBadRequest)
		return
	}

	available, err := h.svc.BackendIsAvailable(r.Context(), serviceID, backendID)
	if err != nil {
		h.handleError(w, r, "check backend status", err)
		return
	}

	h.writeJSON(w, r, http.StatusOK, availabilityResponse{
		ServiceID: serviceID,
		BackendID: backendID,
		Available: available,
	})
}
