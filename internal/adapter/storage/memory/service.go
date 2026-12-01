// Package memory implements an in-memory storage adapter for services and backends.
package memory

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/Brykl/load-balancer/internal/domain"
)

// Repo stores services and their backends in memory.
type Repo struct {
	mu      sync.RWMutex
	storage map[string]domain.Service
}

// NewRepo creates a new in-memory Repo.
func NewRepo(initial map[string]domain.Service) *Repo {
	storage := make(map[string]domain.Service, len(initial))
	for id, svc := range initial {
		svc.Backends = slices.Clone(svc.Backends)
		storage[id] = svc
	}
	return &Repo{
		storage: storage,
	}
}

// AddService stores a new service.
func (r *Repo) AddService(_ context.Context, service domain.Service) (domain.Service, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.storage[service.ID]; exists {
		return domain.Service{}, fmt.Errorf("add service: %w", domain.ErrServiceAlreadyExists)
	}
	for _, existing := range r.storage {
		if existing.DomainName == service.DomainName {
			return domain.Service{}, fmt.Errorf("add service: %w", domain.ErrServiceAlreadyExists)
		}
	}

	stored := service
	stored.Backends = slices.Clone(service.Backends)
	r.storage[service.ID] = stored
	return service, nil
}

// DeleteService removes a service by its ID.
func (r *Repo) DeleteService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.storage, id)
	return nil
}

// GetServiceByDomain returns a service matching the given domain name.
func (r *Repo) GetServiceByDomain(_ context.Context, domainName string) (domain.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.storage {
		if service.DomainName == domainName {
			service.Backends = slices.Clone(service.Backends)
			return service, nil
		}
	}
	return domain.Service{}, fmt.Errorf("getting service by domain: %w", domain.ErrServiceNotFound)
}

// GetServiceByID returns a service by its ID.
func (r *Repo) GetServiceByID(_ context.Context, id string) (domain.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[id]
	if !ok {
		return domain.Service{}, fmt.Errorf("getting service by id: %w", domain.ErrServiceNotFound)
	}
	service.Backends = slices.Clone(service.Backends)
	return service, nil
}

// ListServices returns all stored services.
func (r *Repo) ListServices(_ context.Context) ([]domain.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services := make([]domain.Service, 0, len(r.storage))
	for _, service := range r.storage {
		service.Backends = slices.Clone(service.Backends)
		services = append(services, service)
	}
	return services, nil
}

// ActivateService marks a service as active.
func (r *Repo) ActivateService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[id]
	if !ok {
		return fmt.Errorf("activate service by id: %w", domain.ErrServiceNotFound)
	}
	service.Active = true
	r.storage[id] = service
	return nil
}

// DeactivateService marks a service as inactive.
func (r *Repo) DeactivateService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[id]
	if !ok {
		return fmt.Errorf("deactivate service by id: %w", domain.ErrServiceNotFound)
	}
	service.Active = false
	r.storage[id] = service
	return nil
}

// AddBackend adds a backend to the specified service.
func (r *Repo) AddBackend(_ context.Context, serviceID string, backend domain.Backend) (domain.Backend, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return domain.Backend{}, fmt.Errorf("add backend: %w", domain.ErrServiceNotFound)
	}
	service.Backends = append(service.Backends, backend)
	r.storage[serviceID] = service
	return backend, nil
}

// DeleteBackend removes a backend from the specified service.
func (r *Repo) DeleteBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("delete backend: %w", domain.ErrServiceNotFound)
	}
	for i, backend := range service.Backends {
		if backend.ID == backendID {
			service.Backends = slices.Delete(service.Backends, i, i+1)
			r.storage[serviceID] = service
			return nil
		}
	}
	return fmt.Errorf("delete backend: %w", domain.ErrBackendNotFound)
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (r *Repo) GetBackendsByDomain(_ context.Context, domainName string) ([]domain.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.storage {
		if service.DomainName == domainName {
			return slices.Clone(service.Backends), nil
		}
	}
	return nil, fmt.Errorf("get backends by domain: %w", domain.ErrServiceNotFound)
}

// GetBackendByID returns a specific backend belonging to the given service.
func (r *Repo) GetBackendByID(_ context.Context, serviceID string, backendID string) (domain.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return domain.Backend{}, fmt.Errorf("get backend by id: %w", domain.ErrServiceNotFound)
	}
	for _, backend := range service.Backends {
		if backend.ID == backendID {
			return backend, nil
		}
	}
	return domain.Backend{}, fmt.Errorf("get backend by id: %w", domain.ErrBackendNotFound)
}

// ListBackends returns all backends belonging to the specified service.
func (r *Repo) ListBackends(_ context.Context, serviceID string) ([]domain.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return nil, fmt.Errorf("list backends: %w", domain.ErrServiceNotFound)
	}
	return slices.Clone(service.Backends), nil
}

// ActivateBackend marks a backend as active.
func (r *Repo) ActivateBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("activate backend: %w", domain.ErrServiceNotFound)
	}
	for i := range service.Backends {
		if service.Backends[i].ID == backendID {
			service.Backends[i].Active = true
			r.storage[serviceID] = service
			return nil
		}
	}
	return fmt.Errorf("activate backend: %w", domain.ErrBackendNotFound)
}

// DeactivateBackend marks a backend as inactive.
func (r *Repo) DeactivateBackend(_ context.Context, serviceID string, backendID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, ok := r.storage[serviceID]
	if !ok {
		return fmt.Errorf("deactivate backend: %w", domain.ErrServiceNotFound)
	}
	for i := range service.Backends {
		if service.Backends[i].ID == backendID {
			service.Backends[i].Active = false
			r.storage[serviceID] = service
			return nil
		}
	}
	return fmt.Errorf("deactivate backend: %w", domain.ErrBackendNotFound)
}
