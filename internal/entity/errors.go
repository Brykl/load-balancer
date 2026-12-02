// Package entity defines core domain entities and errors for the load balancer.
package entity

import "errors"

// Domain sentinel errors returned by service and backend operations.
var (
	ErrServiceNotFound      = errors.New("service not found")
	ErrServiceIDExists      = errors.New("service with this id already exists")
	ErrServiceDomainExists  = errors.New("service with this domain name already exists")
	ErrBackendNotFound      = errors.New("backend not found")
	ErrBackendAlreadyExists = errors.New("backend with this id already exists")
	ErrNoAvailableBackends  = errors.New("no available backend for this service")
	ErrNoAvailableService   = errors.New("no available service")
	ErrDomainNotValid       = errors.New("domain name is not valid")
	ErrDomainNotFound       = errors.New("domain name not found")
)
