package proxy

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Brykl/load-balancer/internal/entity"
)

// Repository defines storage operations for services and backends.
type Repository interface {
	GetServiceByDomain(ctx context.Context, domainName string) (entity.Service, error)
	GetBackendsByDomain(ctx context.Context, domainName string) ([]entity.Backend, error)
}

type Usecase struct {
	repo Repository
}

func New(repo Repository) *Usecase {
	return &Usecase{
		repo: repo,
	}
}

func (u *Usecase) GetTargetByDomain(ctx context.Context, domain string) (url.URL, error) {
	domain, err := entity.ValidateDomainName(domain)
	if err != nil {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrDomainNotFound)
	}
	backend, err := u.repo.GetBackendsByDomain(ctx, domain)
	if err != nil {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrDomainNotFound)
	}
	service, err := u.repo.GetServiceByDomain(ctx, domain)
	if err != nil {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrServiceNotFound)
	}
	if !service.Active() {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrNoAvailableService)
	}
	if len(backend) == 0 {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrNoAvailableBackends)
	}
	if !backend[0].Active() {
		return url.URL{}, fmt.Errorf("proxy getting target by domain: %w", entity.ErrNoAvailableBackends)
	}
	return backend[0].URL(), nil
}
