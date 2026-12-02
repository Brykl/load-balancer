package entity

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Service represents a logical upstream service bound to a domain name.
type Service struct {
	id         string
	domainName string
	backends   []Backend
	active     bool
}

// Backend represents a single upstream server instance belonging to a service.
type Backend struct {
	id     string
	url    url.URL
	active bool
}

// NormalizeDomainName trims surrounding whitespace and lowercases a domain name.
func NormalizeDomainName(domainName string) string {
	return strings.TrimSpace(strings.ToLower(domainName))
}
func validateDomainName(domainName string) (string, error) {
	domainName = NormalizeDomainName(domainName)
	domainName = strings.TrimPrefix(domainName, "https://")
	domainName = strings.TrimPrefix(domainName, "http://")
	domainName, _, _ = strings.Cut(domainName, "/")
	domainName, _, _ = strings.Cut(domainName, ":")
	if !strings.Contains(domainName, ".") {
		return "", fmt.Errorf("domain name must contain a dot: %w", ErrDomainNotValid)
	}
	if len(domainName) > 253 {
		return "", ErrDomainNotValid
	}

	parts := strings.Split(domainName, ".")
	for _, part := range parts {
		if len(part) == 0 || len(part) > 63 {
			return "", ErrDomainNotValid
		}
		if part[0] == '-' || part[len(part)-1] == '-' {
			return "", ErrDomainNotValid
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			isLetter := c >= 'a' && c <= 'z'
			isDigit := c >= '0' && c <= '9'
			if !isLetter && !isDigit && c != '-' {
				return "", ErrDomainNotValid
			}
		}
	}
	return domainName, nil
}

// ID returns the unique identifier of the service.
func (s Service) ID() string {
	return s.id
}

// DomainName returns the normalized domain name bound to the service.
func (s Service) DomainName() string {
	return s.domainName
}

// Backends returns a copy of the service's backends slice.
func (s Service) Backends() []Backend {
	return slices.Clone(s.backends)
}

// Active reports whether the service is currently active.
func (s Service) Active() bool {
	return s.active
}

// Clone returns a copy of the service with an independent backends slice.
func (s Service) Clone() Service {
	return Service{
		id:         s.id,
		domainName: s.domainName,
		backends:   slices.Clone(s.backends),
		active:     s.active,
	}
}

// Activate marks the service as active.
func (s *Service) Activate() {
	s.active = true
}

// Deactivate marks the service as inactive.
func (s *Service) Deactivate() {
	s.active = false
}

// ID returns the unique identifier of the backend.
func (b Backend) ID() string {
	return b.id
}

// URL returns the parsed upstream URL of the backend.
func (b Backend) URL() url.URL {
	return b.url
}

// Active reports whether the backend is currently active.
func (b Backend) Active() bool {
	return b.active
}

// NewService creates a new active Service after validating its ID and domain name.
func NewService(id, domainName string) (Service, error) {
	if id == "" {
		return Service{}, fmt.Errorf("service id cannot be empty")
	}
	norm, err := validateDomainName(domainName)
	if err != nil {
		return Service{}, err
	}
	return Service{
		id:         id,
		domainName: norm,
		backends:   []Backend{},
		active:     true,
	}, nil
}

// NewBackend creates a new active Backend after validating its ID and HTTP(S) URL.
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
		id:     id,
		url:    *parsed,
		active: true,
	}, nil
}

// AddBackend appends a backend to the service or returns ErrBackendAlreadyExists if its ID is duplicate.
func (s *Service) AddBackend(b Backend) error {
	for _, existing := range s.backends {
		if existing.id == b.id {
			return ErrBackendAlreadyExists
		}
	}
	s.backends = append(s.backends, b)
	return nil
}

// RemoveBackend removes the backend with the given ID or returns ErrBackendNotFound.
func (s *Service) RemoveBackend(backendID string) error {
	for i, b := range s.backends {
		if b.id == backendID {
			s.backends = slices.Delete(s.backends, i, i+1)
			return nil
		}
	}
	return ErrBackendNotFound
}

// ActivateBackend marks the backend with the given ID as active or returns ErrBackendNotFound.
func (s *Service) ActivateBackend(backendID string) error {
	for i := range s.backends {
		if s.backends[i].id == backendID {
			s.backends[i].active = true
			return nil
		}
	}
	return ErrBackendNotFound
}

// DeactivateBackend marks the backend with the given ID as inactive or returns ErrBackendNotFound.
func (s *Service) DeactivateBackend(backendID string) error {
	for i := range s.backends {
		if s.backends[i].id == backendID {
			s.backends[i].active = false
			return nil
		}
	}
	return ErrBackendNotFound
}
