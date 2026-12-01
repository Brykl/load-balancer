// Package memory implements an in-memory storage adapter for services and backends.
package memory

import (
	"context"
	"fmt"

	"github.com/Brykl/load-balancer/internal/domain"
)

// Repo stores services and their backends in memory.
type Repo struct {
	storage map[string]domain.Service
}

// NewRepo creates a new in-memory Repo.
func NewRepo(storage map[string]domain.Service) *Repo {
	return &Repo{
		storage: storage,
	}
}

// AddService stores a new service.
func (r *Repo) AddService(ctx context.Context, service domain.Service) (domain.Service, error) {
	return domain.Service{}, fmt.Errorf("Method not implemeted yet")
}

// DeleteService removes a service by its ID.
func (r *Repo) DeleteService(ctx context.Context, id string) error {
	return fmt.Errorf("Method not implemeted yet")
}

// GetServiceByDomain returns a service matching the given domain name.
func (r *Repo) GetServiceByDomain(ctx context.Context, domainName string) (domain.Service, error) {
	return domain.Service{}, fmt.Errorf("Method not implemeted yet")
}

// GetServiceByID returns a service by its ID.
func (r *Repo) GetServiceByID(ctx context.Context, id string) (domain.Service, error) {
	return domain.Service{}, fmt.Errorf("Method not implemeted yet")
}

// ListServices returns all stored services.
func (r *Repo) ListServices(ctx context.Context) ([]domain.Service, error) {
	return []domain.Service{}, fmt.Errorf("Method not implemeted yet")
}

// ActivateService marks a service as active.
func (r *Repo) ActivateService(ctx context.Context, id string) error {
	return fmt.Errorf("Method not implemeted yet")
}

// DeactivateService marks a service as inactive.
func (r *Repo) DeactivateService(ctx context.Context, id string) error {
	return fmt.Errorf("Method not implemeted yet")
}

// AddBackend adds a backend to the specified service.
func (r *Repo) AddBackend(ctx context.Context, serviceID string, backend domain.Backend) (domain.Backend, error) {
	return domain.Backend{}, fmt.Errorf("Method not implemeted yet")
}

// DeleteBackend removes a backend from the specified service.
func (r *Repo) DeleteBackend(ctx context.Context, serviceID string, backendID string) error {
	return fmt.Errorf("Method not implemeted yet")
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (r *Repo) GetBackendsByDomain(ctx context.Context, domainName string) ([]domain.Backend, error) {
	return []domain.Backend{}, fmt.Errorf("Method not implemeted yet")
}

// GetBackendByID returns a specific backend belonging to the given service.
func (r *Repo) GetBackendByID(ctx context.Context, serviceID string, backendID string) (domain.Backend, error) {
	return domain.Backend{}, fmt.Errorf("Method not implemeted yet")
}

// ListBackends returns all backends belonging to the specified service.
func (r *Repo) ListBackends(ctx context.Context, serviceID string) ([]domain.Backend, error) {
	return []domain.Backend{}, fmt.Errorf("Method not implemeted yet")
}

// ActivateBackend marks a backend as active.
func (r *Repo) ActivateBackend(ctx context.Context, serviceID string, backendID string) error {
	return fmt.Errorf("Method not implemeted yet")
}

// DeactivateBackend marks a backend as inactive.
func (r *Repo) DeactivateBackend(ctx context.Context, serviceID string, backendID string) error {
	return fmt.Errorf("Method not implemeted yet")
}
