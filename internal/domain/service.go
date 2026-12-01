package domain

import "net/url"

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
	URL    *url.URL
	Active bool
}
