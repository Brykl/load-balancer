package domain

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Service represents a logical upstream service bound to a domain name.
type Service struct {
	ID         string
	DomainName string
	Backends   []Backend
	Active     bool
}

// Backend represents a single upstream server instance belonging to a service.
type Backend struct {
	ID     string
	URL    url.URL
	Active bool
}

func NormalizeDomainName(domainName string) string {
	return strings.TrimSpace(strings.ToLower(domainName))
}

func NewService(id, domainName string) (Service, error) {
	if id == "" {
		return Service{}, fmt.Errorf("service id cannot be empty")
	}
	norm := NormalizeDomainName(domainName)
	if norm == "" {
		return Service{}, fmt.Errorf("domain name cannot be empty")
	}
	return Service{
		ID:         id,
		DomainName: norm,
		Backends:   []Backend{},
		Active:     true,
	}, nil
}

func NewBackend(id, rawURL string) (Backend, error) {
	if id == "" {
		return Backend{}, fmt.Errorf("backend id cannot be empty")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return Backend{}, fmt.Errorf("parse url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return Backend{}, fmt.Errorf("parse url: scheme must be http or https")
	}
	if parsed.Hostname() == "" {
		return Backend{}, fmt.Errorf("parse url: host is required")
	}
	return Backend{
		ID:     id,
		URL:    *parsed,
		Active: true,
	}, nil
}

// ===================

func (s *Service) AddBackend(b Backend) error {
	for _, existing := range s.Backends {
		if existing.ID == b.ID {
			return ErrBackendAlreadyExists
		}
	}
	s.Backends = append(s.Backends, b)
	return nil
}

func (s *Service) RemoveBackend(backendID string) error {
	for i, b := range s.Backends {
		if b.ID == backendID {
			s.Backends = slices.Delete(s.Backends, i, i+1)
			return nil
		}
	}
	return ErrBackendNotFound
}

func (s *Service) ActivateBackend(backendID string) error {
	for i := range s.Backends {
		if s.Backends[i].ID == backendID {
			s.Backends[i].Active = true
			return nil
		}
	}
	return ErrBackendNotFound
}

func (s *Service) DeactivateBackend(backendID string) error {
	for i := range s.Backends {
		if s.Backends[i].ID == backendID {
			s.Backends[i].Active = false
			return nil
		}
	}
	return ErrBackendNotFound
}
