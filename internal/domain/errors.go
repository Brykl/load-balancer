// Package domain defines core domain entities and errors for the load balancer.
package domain

import "errors"

var (
	ErrServiceNotFound      = errors.New("service not found")
	ErrServiceIDExists      = errors.New("service with this id already exists")
	ErrServiceDomainExists  = errors.New("service with this domain name already exists")
	ErrBackendNotFound      = errors.New("backend not found")
	ErrBackendAlreadyExists = errors.New("backend with this id already exists")
)
