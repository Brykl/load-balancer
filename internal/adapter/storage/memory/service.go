// Package memory implements an in-memory storage adapter for services and backends.
package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/Brykl/load-balancer/internal/entity"
)

// Repo stores services and their backends in memory.
type Repo struct {
	mu      sync.RWMutex
	storage map[string]entity.Service
}

// NewRepo creates a new in-memory Repo.
func NewRepo(initial map[string]entity.Service) *Repo {
	storage := make(map[string]entity.Service, len(initial))
	for id, svc := range initial {
		storage[id] = svc.Clone()
	}
	return &Repo{
		storage: storage,
	}
}

// AddService stores a new service.
func (r *Repo) AddService(_ context.Context, service entity.Service) (entity.Service, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.storage[service.ID()]; exists {
		return entity.Service{}, fmt.Errorf("add service: %w", entity.ErrServiceIDExists)
	}
	for _, existing := range r.storage {
		if existing.DomainName() == service.DomainName() {
			return entity.Service{}, fmt.Errorf("add service: %w", entity.ErrServiceDomainExists)
		}
	}

	r.storage[service.ID()] = service.Clone()
	return service.Clone(), nil
}

// DeleteService removes a service by its ID.
func (r *Repo) DeleteService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.storage, id)
	return nil
}

// GetServiceByDomain returns a service matching the given domain name.
func (r *Repo) GetServiceByDomain(_ context.Context, domainName string) (entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.storage {
		if service.DomainName() == domainName {
			return service.Clone(), nil
		}
	}
	return entity.Service{}, fmt.Errorf("getting service by domain: %w", entity.ErrServiceNotFound)
}

// GetServiceByID returns a service by its ID.
func (r *Repo) GetServiceByID(_ context.Context, id string) (entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[id]
	if !ok {
		return entity.Service{}, fmt.Errorf("getting service by id: %w", entity.ErrServiceNotFound)
	}
	return service.Clone(), nil
}

// ListServices returns all stored services.
func (r *Repo) ListServices(_ context.Context) ([]entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services := make([]entity.Service, 0, len(r.storage))
	for _, service := range r.storage {
		services = append(services, service.Clone())
	}
	return services, nil
}

// ActivateService marks a service as active.
func (r *Repo) ActivateService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[id]
	if !ok {
		return fmt.Errorf("activate service by id: %w", entity.ErrServiceNotFound)
	}
	service.Activate()
	r.storage[id] = service
	return nil
}

// DeactivateService marks a service as inactive.
func (r *Repo) DeactivateService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[id]
	if !ok {
		return fmt.Errorf("deactivate service by id: %w", entity.ErrServiceNotFound)
	}
	service.Deactivate()
	r.storage[id] = service
	return nil
}

// AddBackend adds a backend to the specified service.
func (r *Repo) AddBackend(_ context.Context, serviceID string, backend entity.Backend) (entity.Backend, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.storage[serviceID]
	if !ok {
		return entity.Backend{}, fmt.Errorf("add backend: %w", entity.ErrServiceNotFound)
	}
	if err := svc.AddBackend(backend); err != nil {
		return entity.Backend{}, fmt.Errorf("add backend: %w", err)
	}
	r.storage[serviceID] = svc
	return backend, nil
}

// DeleteBackend removes a backend from the specified service.
func (r *Repo) DeleteBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("delete backend: %w", entity.ErrServiceNotFound)
	}
	if err := svc.RemoveBackend(backendID); err != nil {
		return fmt.Errorf("delete backend: %w", err)
	}
	r.storage[serviceID] = svc
	return nil
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (r *Repo) GetBackendsByDomain(_ context.Context, domainName string) ([]entity.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.storage {
		if service.DomainName() == domainName {
			return service.Backends(), nil
		}
	}
	return nil, fmt.Errorf("get backends by domain: %w", entity.ErrServiceNotFound)
}

// GetBackendByID returns a specific backend belonging to the given service.
func (r *Repo) GetBackendByID(_ context.Context, serviceID string, backendID string) (entity.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return entity.Backend{}, fmt.Errorf("get backend by id: %w", entity.ErrServiceNotFound)
	}
	for _, backend := range service.Backends() {
		if backend.ID() == backendID {
			return backend, nil
		}
	}
	return entity.Backend{}, fmt.Errorf("get backend by id: %w", entity.ErrBackendNotFound)
}

// ListBackends returns all backends belonging to the specified service.
func (r *Repo) ListBackends(_ context.Context, serviceID string) ([]entity.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return nil, fmt.Errorf("list backends: %w", entity.ErrServiceNotFound)
	}
	return service.Backends(), nil
}

// ActivateBackend marks a backend as active.
func (r *Repo) ActivateBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("activate backend: %w", entity.ErrServiceNotFound)
	}
	if err := svc.ActivateBackend(backendID); err != nil {
		return fmt.Errorf("activate backend: %w", err)
	}
	r.storage[serviceID] = svc
	return nil
}

// DeactivateBackend marks a backend as inactive.
func (r *Repo) DeactivateBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("deactivate backend: %w", entity.ErrServiceNotFound)
	}
	if err := svc.DeactivateBackend(backendID); err != nil {
		return fmt.Errorf("deactivate backend: %w", err)
	}
	r.storage[serviceID] = svc
	return nil
}
