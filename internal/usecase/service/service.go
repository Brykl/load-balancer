// Package service implements use cases for managing services and their backends.
package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/Brykl/load-balancer/internal/domain"
)

// HealthChecker checks the availability of a backend.
type HealthChecker interface {
	CheckBackend(ctx context.Context, url *url.URL) bool
}

// Repository defines storage operations for services and backends.
type Repository interface {
	AddService(ctx context.Context, service domain.Service) (domain.Service, error)
	DeleteService(ctx context.Context, id string) error
	GetServiceByDomain(ctx context.Context, domainName string) (domain.Service, error)
	GetServiceByID(ctx context.Context, id string) (domain.Service, error)
	ListServices(ctx context.Context) ([]domain.Service, error)
	ActivateService(ctx context.Context, id string) error
	DeactivateService(ctx context.Context, id string) error

	AddBackend(ctx context.Context, serviceId string, backend domain.Backend) (domain.Backend, error)
	DeleteBackend(ctx context.Context, serviceId string, backendId string) error
	GetBackendsByDomain(ctx context.Context, domainName string) ([]domain.Backend, error)
	GetBackendByID(ctx context.Context, serviceId string, backendId string) (domain.Backend, error)
	ListBackends(ctx context.Context, serviceId string) ([]domain.Backend, error)
	ActivateBackend(ctx context.Context, serviceId string, backendId string) error
	DeactivateBackend(ctx context.Context, serviceId string, backendId string) error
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
func (s *Usecase) AddService(ctx context.Context, domainName string) (domain.Service, error) {
	domainNameNorm := strings.TrimSpace(strings.ToLower(domainName))
	if domainName == "" {
		return domain.Service{}, fmt.Errorf("add service: err domainName cannot be empty")
	}
	id := uuid.New().String()
	return s.repo.AddService(ctx, domain.Service{
		ID:         id,
		DomainName: domainNameNorm,
		Backends:   []domain.Backend{},
		Active:     true,
	})
}

// DeleteService removes a service by its ID.
func (s *Usecase) DeleteService(ctx context.Context, id string) error {
	return s.repo.DeleteService(ctx, id)
}

// GetServiceByDomain returns a service matching the given domain name.
func (s *Usecase) GetServiceByDomain(ctx context.Context, domainName string) (domain.Service, error) {
	domainNameNorm := strings.TrimSpace(strings.ToLower(domainName))
	return s.repo.GetServiceByDomain(ctx, domainNameNorm)
}

// GetServiceByID returns a service by its ID.
func (s *Usecase) GetServiceByID(ctx context.Context, id string) (domain.Service, error) {
	return s.repo.GetServiceByID(ctx, id)
}

// ListServices returns all registered services.
func (s *Usecase) ListServices(ctx context.Context) ([]domain.Service, error) {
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
func (s *Usecase) AddBackend(ctx context.Context, serviceId string, backendUrl string) (domain.Backend, error) {
	parsedUrl, err := url.Parse(backendUrl)
	if err != nil {
		return domain.Backend{}, fmt.Errorf("parse url: %w", err)
	}
	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return domain.Backend{}, fmt.Errorf("parse url: you must use http or https")
	}
	if parsedUrl.Host == "" {
		return domain.Backend{}, fmt.Errorf("parse url: host is not set up")
	}

	id := uuid.New().String()
	return s.repo.AddBackend(ctx, serviceId, domain.Backend{
		ID:     id,
		URL:    parsedUrl,
		Active: true,
	})
}

// DeleteBackend removes a backend from the specified service.
func (s *Usecase) DeleteBackend(ctx context.Context, serviceId string, backendId string) error {
	return s.repo.DeleteBackend(ctx, serviceId, backendId)
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (s *Usecase) GetBackendsByDomain(ctx context.Context, domainName string) ([]domain.Backend, error) {
	domainNameNorm := strings.TrimSpace(strings.ToLower(domainName))
	return s.repo.GetBackendsByDomain(ctx, domainNameNorm)
}

// GetBackendByID returns a specific backend of the given service.
func (s *Usecase) GetBackendByID(ctx context.Context, serviceId string, backendId string) (domain.Backend, error) {
	return s.repo.GetBackendByID(ctx, serviceId, backendId)
}

// ListBackends returns all backends belonging to the specified service.
func (s *Usecase) ListBackends(ctx context.Context, serviceId string) ([]domain.Backend, error) {
	return s.repo.ListBackends(ctx, serviceId)
}

// ActivateBackend marks a backend as active.
func (s *Usecase) ActivateBackend(ctx context.Context, serviceId string, backendId string) error {
	return s.repo.ActivateBackend(ctx, serviceId, backendId)
}

// DeactivateBackend marks a backend as inactive.
func (s *Usecase) DeactivateBackend(ctx context.Context, serviceId string, backendId string) error {
	return s.repo.DeactivateBackend(ctx, serviceId, backendId)
}

// BackendIsAvailable checks whether the specified backend is reachable.
func (s *Usecase) BackendIsAvailable(ctx context.Context, serviceId string, backendId string) (bool, error) {
	backend, err := s.GetBackendByID(ctx, serviceId, backendId)
	if err != nil {
		return false, fmt.Errorf("check backend status: %w", err)
	}
	if backend.URL == nil {
		return false, fmt.Errorf("check backend status: error backend url is not set up")
	}
	return s.checker.CheckBackend(ctx, backend.URL), nil
}
