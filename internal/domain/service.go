package domain

import "net/url"

type Service struct {
	ID         string
	DomainName string
	Backends   []Backend
	Active     bool
}

type Backend struct {
	ID     string
	URL    *url.URL
	Active bool
}
