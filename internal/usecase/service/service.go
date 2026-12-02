// Package service implements use cases for managing services and their backends.
package service

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/uuid"

	"github.com/Brykl/load-balancer/internal/entity"
)

// HealthChecker checks the availability of a backend.
type HealthChecker interface {
	CheckBackend(ctx context.Context, url url.URL) bool
}

// Repository defines storage operations for services and backends.
type Repository interface {
	AddService(ctx context.Context, service entity.Service) (entity.Service, error)
	DeleteService(ctx context.Context, id string) error
	GetServiceByDomain(ctx context.Context, domainName string) (entity.Service, error)
	GetServiceByID(ctx context.Context, id string) (entity.Service, error)
	ListServices(ctx context.Context) ([]entity.Service, error)
	ActivateService(ctx context.Context, id string) error
	DeactivateService(ctx context.Context, id string) error

	AddBackend(ctx context.Context, serviceID string, backend entity.Backend) (entity.Backend, error)
	DeleteBackend(ctx context.Context, serviceID string, backendID string) error
	GetBackendsByDomain(ctx context.Context, domainName string) ([]entity.Backend, error)
	GetBackendByID(ctx context.Context, serviceID string, backendID string) (entity.Backend, error)
	ListBackends(ctx context.Context, serviceID string) ([]entity.Backend, error)
	ActivateBackend(ctx context.Context, serviceID string, backendID string) error
	DeactivateBackend(ctx context.Context, serviceID string, backendID string) error
}

// Usecase coordinates business logic for managing services and backends.
type Usecase struct {
	checker HealthChecker
	repo    Repository
}

// NewUsecase creates a new service Usecase.
func NewUsecase(serviceAdapter HealthChecker, repo Repository) *Usecase {
	return &Usecase{
		checker: serviceAdapter,
		repo:    repo,
	}
}

// ============ Service management ============

// AddService creates and stores a new service for the given domain name.
func (s *Usecase) AddService(ctx context.Context, domainName string) (entity.Service, error) {
	svc, err := entity.NewService(uuid.NewString(), domainName)
	if err != nil {
		return entity.Service{}, fmt.Errorf("add service: %w", err)
	}
	return s.repo.AddService(ctx, svc)
}

// DeleteService removes a service by its ID.
func (s *Usecase) DeleteService(ctx context.Context, id string) error {
	return s.repo.DeleteService(ctx, id)
}

// GetServiceByDomain returns a service matching the given domain name.
func (s *Usecase) GetServiceByDomain(ctx context.Context, domainName string) (entity.Service, error) {
	return s.repo.GetServiceByDomain(ctx, entity.NormalizeDomainName(domainName))
}

// GetServiceByID returns a service by its ID.
func (s *Usecase) GetServiceByID(ctx context.Context, id string) (entity.Service, error) {
	return s.repo.GetServiceByID(ctx, id)
}

// ListServices returns all registered services.
func (s *Usecase) ListServices(ctx context.Context) ([]entity.Service, error) {
	return s.repo.ListServices(ctx)
}

// ActivateService marks a service as active.
func (s *Usecase) ActivateService(ctx context.Context, id string) error {
	return s.repo.ActivateService(ctx, id)
}

// DeactivateService marks a service as inactive.
func (s *Usecase) DeactivateService(ctx context.Context, id string) error {
	return s.repo.DeactivateService(ctx, id)
}

// ============ Backend management ============

// AddBackend validates the URL and adds a new backend to the service.
func (s *Usecase) AddBackend(ctx context.Context, serviceID string, backendURL string) (entity.Backend, error) {
	backend, err := entity.NewBackend(uuid.NewString(), backendURL)
	if err != nil {
		return entity.Backend{}, fmt.Errorf("add backend: %w", err)
	}
	return s.repo.AddBackend(ctx, serviceID, backend)
}

// DeleteBackend removes a backend from the specified service.
func (s *Usecase) DeleteBackend(ctx context.Context, serviceID string, backendID string) error {
	return s.repo.DeleteBackend(ctx, serviceID, backendID)
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (s *Usecase) GetBackendsByDomain(ctx context.Context, domainName string) ([]entity.Backend, error) {
	return s.repo.GetBackendsByDomain(ctx, entity.NormalizeDomainName(domainName))
}

// GetBackendByID returns a specific backend of the given service.
func (s *Usecase) GetBackendByID(ctx context.Context, serviceID string, backendID string) (entity.Backend, error) {
	return s.repo.GetBackendByID(ctx, serviceID, backendID)
}

// ListBackends returns all backends belonging to the specified service.
func (s *Usecase) ListBackends(ctx context.Context, serviceID string) ([]entity.Backend, error) {
	return s.repo.ListBackends(ctx, serviceID)
}

// ActivateBackend marks a backend as active.
func (s *Usecase) ActivateBackend(ctx context.Context, serviceID string, backendID string) error {
	return s.repo.ActivateBackend(ctx, serviceID, backendID)
}

// DeactivateBackend marks a backend as inactive.
func (s *Usecase) DeactivateBackend(ctx context.Context, serviceID string, backendID string) error {
	return s.repo.DeactivateBackend(ctx, serviceID, backendID)
}

// BackendIsAvailable checks whether the specified backend is reachable.
func (s *Usecase) BackendIsAvailable(ctx context.Context, serviceID string, backendID string) (bool, error) {
	backend, err := s.GetBackendByID(ctx, serviceID, backendID)
	if err != nil {
		return false, fmt.Errorf("check backend status: %w", err)
	}
	return s.checker.CheckBackend(ctx, backend.URL()), nil
}
