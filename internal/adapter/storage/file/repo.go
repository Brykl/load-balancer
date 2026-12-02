// Package file implements a storage adapter that keeps services in memory
// and persists them to a JSON file on every change.
package file

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/Brykl/load-balancer/internal/entity"
)

// Repo stores services and their backends in memory and persists state to a JSON file.
type Repo struct {
	mu      sync.RWMutex
	path    string
	storage map[string]entity.Service
}

type stateDTO struct {
	Services []serviceDTO `json:"services"`
}

type serviceDTO struct {
	ID         string       `json:"id"`
	DomainName string       `json:"domain_name"`
	Active     bool         `json:"active"`
	Backends   []backendDTO `json:"backends"`
}

type backendDTO struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

// NewRepo creates a Repo backed by the JSON file at path.
// If the file does not exist or is empty, it starts with an empty repository without creating the file.
func NewRepo(path string) (*Repo, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path is provided by the caller
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &Repo{
				path:    path,
				storage: make(map[string]entity.Service),
			}, nil
		}
		return nil, fmt.Errorf("load state: %w", err)
	}

	if len(data) == 0 {
		return &Repo{
			path:    path,
			storage: make(map[string]entity.Service),
		}, nil
	}

	var state stateDTO
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("load state: %w", err)
	}

	storage, err := fromDTO(state)
	if err != nil {
		return nil, fmt.Errorf("load state: %w", err)
	}

	return &Repo{
		path:    path,
		storage: storage,
	}, nil
}

// AddService stores a new service and persists the updated state.
func (r *Repo) AddService(_ context.Context, service entity.Service) (entity.Service, error) {
	err := r.mutate("add service", func(next map[string]entity.Service) error {
		if _, exists := next[service.ID()]; exists {
			return entity.ErrServiceIDExists
		}
		for _, existing := range next {
			if existing.DomainName() == service.DomainName() {
				return entity.ErrServiceDomainExists
			}
		}
		next[service.ID()] = service.Clone()
		return nil
	})
	if err != nil {
		return entity.Service{}, err
	}
	return service.Clone(), nil
}

// DeleteService removes a service by its ID and persists the updated state.
func (r *Repo) DeleteService(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.storage[id]; !exists {
		return nil
	}

	next := cloneMap(r.storage)
	delete(next, id)
	if err := r.persist(next); err != nil {
		return fmt.Errorf("delete service: persist: %w", err)
	}
	r.storage = next
	return nil
}

// GetServiceByDomain returns a service matching the given domain name.
func (r *Repo) GetServiceByDomain(_ context.Context, domainName string) (entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, svc := range r.storage {
		if svc.DomainName() == domainName {
			return svc.Clone(), nil
		}
	}
	return entity.Service{}, fmt.Errorf("getting service by domain: %w", entity.ErrServiceNotFound)
}

// GetServiceByID returns a service by its ID.
func (r *Repo) GetServiceByID(_ context.Context, id string) (entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svc, ok := r.storage[id]
	if !ok {
		return entity.Service{}, fmt.Errorf("getting service by id: %w", entity.ErrServiceNotFound)
	}
	return svc.Clone(), nil
}

// ListServices returns all stored services.
func (r *Repo) ListServices(_ context.Context) ([]entity.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services := make([]entity.Service, 0, len(r.storage))
	for _, svc := range r.storage {
		services = append(services, svc.Clone())
	}
	return services, nil
}

// ActivateService marks a service as active and persists the updated state.
func (r *Repo) ActivateService(_ context.Context, id string) error {
	return r.mutate("activate service by id", func(next map[string]entity.Service) error {
		svc, ok := next[id]
		if !ok {
			return entity.ErrServiceNotFound
		}
		svc.Activate()
		next[id] = svc
		return nil
	})
}

// DeactivateService marks a service as inactive and persists the updated state.
func (r *Repo) DeactivateService(_ context.Context, id string) error {
	return r.mutate("deactivate service by id", func(next map[string]entity.Service) error {
		svc, ok := next[id]
		if !ok {
			return entity.ErrServiceNotFound
		}
		svc.Deactivate()
		next[id] = svc
		return nil
	})
}

// AddBackend adds a backend to the specified service and persists the updated state.
func (r *Repo) AddBackend(_ context.Context, serviceID string, backend entity.Backend) (entity.Backend, error) {
	err := r.mutate("add backend", func(next map[string]entity.Service) error {
		svc, ok := next[serviceID]
		if !ok {
			return entity.ErrServiceNotFound
		}
		if err := svc.AddBackend(backend); err != nil {
			return err
		}
		next[serviceID] = svc
		return nil
	})
	if err != nil {
		return entity.Backend{}, err
	}
	return backend, nil
}

// DeleteBackend removes a backend from the specified service and persists the updated state.
func (r *Repo) DeleteBackend(_ context.Context, serviceID string, backendID string) error {
	return r.mutate("delete backend", func(next map[string]entity.Service) error {
		svc, ok := next[serviceID]
		if !ok {
			return entity.ErrServiceNotFound
		}
		if err := svc.RemoveBackend(backendID); err != nil {
			return err
		}
		next[serviceID] = svc
		return nil
	})
}

// GetBackendsByDomain returns all backends associated with the given domain name.
func (r *Repo) GetBackendsByDomain(_ context.Context, domainName string) ([]entity.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, svc := range r.storage {
		if svc.DomainName() == domainName {
			return svc.Backends(), nil
		}
	}
	return nil, fmt.Errorf("get backends by domain: %w", entity.ErrServiceNotFound)
}

// GetBackendByID returns a specific backend belonging to the given service.
func (r *Repo) GetBackendByID(_ context.Context, serviceID string, backendID string) (entity.Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svc, ok := r.storage[serviceID]
	if !ok {
		return entity.Backend{}, fmt.Errorf("get backend by id: %w", entity.ErrServiceNotFound)
	}
	for _, backend := range svc.Backends() {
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

	svc, ok := r.storage[serviceID]
	if !ok {
		return nil, fmt.Errorf("list backends: %w", entity.ErrServiceNotFound)
	}
	return svc.Backends(), nil
}

// ActivateBackend marks a backend as active and persists the updated state.
func (r *Repo) ActivateBackend(_ context.Context, serviceID string, backendID string) error {
	return r.mutate("activate backend", func(next map[string]entity.Service) error {
		svc, ok := next[serviceID]
		if !ok {
			return entity.ErrServiceNotFound
		}
		if err := svc.ActivateBackend(backendID); err != nil {
			return err
		}
		next[serviceID] = svc
		return nil
	})
}

// DeactivateBackend marks a backend as inactive and persists the updated state.
func (r *Repo) DeactivateBackend(_ context.Context, serviceID string, backendID string) error {
	return r.mutate("deactivate backend", func(next map[string]entity.Service) error {
		svc, ok := next[serviceID]
		if !ok {
			return entity.ErrServiceNotFound
		}
		if err := svc.DeactivateBackend(backendID); err != nil {
			return err
		}
		next[serviceID] = svc
		return nil
	})
}

func (r *Repo) mutate(op string, fn func(next map[string]entity.Service) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	next := cloneMap(r.storage)
	if err := fn(next); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := r.persist(next); err != nil {
		return fmt.Errorf("%s: persist: %w", op, err)
	}
	r.storage = next
	return nil
}

func (r *Repo) persist(next map[string]entity.Service) error {
	data, err := json.MarshalIndent(toDTO(next), "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(r.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName) //nolint:gosec // temp file created in the target directory
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpName, r.path); err != nil { //nolint:gosec // path is provided by the caller
		return fmt.Errorf("rename temp file: %w", err)
	}
	cleanup = false
	return nil
}

func cloneMap(m map[string]entity.Service) map[string]entity.Service {
	cloned := make(map[string]entity.Service, len(m))
	for id, svc := range m {
		cloned[id] = svc.Clone()
	}
	return cloned
}

func toDTO(storage map[string]entity.Service) stateDTO {
	ids := make([]string, 0, len(storage))
	for id := range storage {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	services := make([]serviceDTO, 0, len(ids))
	for _, id := range ids {
		svc := storage[id]
		backends := svc.Backends()
		backendDTOs := make([]backendDTO, 0, len(backends))
		for _, b := range backends {
			u := b.URL()
			backendDTOs = append(backendDTOs, backendDTO{
				ID:     b.ID(),
				URL:    u.String(),
				Active: b.Active(),
			})
		}
		services = append(services, serviceDTO{
			ID:         svc.ID(),
			DomainName: svc.DomainName(),
			Active:     svc.Active(),
			Backends:   backendDTOs,
		})
	}

	return stateDTO{Services: services}
}

func fromDTO(state stateDTO) (map[string]entity.Service, error) {
	storage := make(map[string]entity.Service, len(state.Services))
	seenDomains := make(map[string]struct{}, len(state.Services))

	for _, svcDTO := range state.Services {
		svc, err := entity.NewService(svcDTO.ID, svcDTO.DomainName)
		if err != nil {
			return nil, err
		}
		if _, exists := storage[svc.ID()]; exists {
			return nil, fmt.Errorf("service %q: %w", svc.ID(), entity.ErrServiceIDExists)
		}
		if _, exists := seenDomains[svc.DomainName()]; exists {
			return nil, fmt.Errorf("domain %q: %w", svc.DomainName(), entity.ErrServiceDomainExists)
		}
		if !svcDTO.Active {
			svc.Deactivate()
		}
		for _, bDTO := range svcDTO.Backends {
			backend, err := entity.NewBackend(bDTO.ID, bDTO.URL)
			if err != nil {
				return nil, fmt.Errorf("service %q backend %q: %w", svc.ID(), bDTO.ID, err)
			}
			if err := svc.AddBackend(backend); err != nil {
				return nil, fmt.Errorf("service %q backend %q: %w", svc.ID(), bDTO.ID, err)
			}
			if !bDTO.Active {
				if err := svc.DeactivateBackend(bDTO.ID); err != nil {
					return nil, fmt.Errorf("service %q backend %q: %w", svc.ID(), bDTO.ID, err)
				}
			}
		}
		storage[svc.ID()] = svc
		seenDomains[svc.DomainName()] = struct{}{}
	}

	return storage, nil
}
