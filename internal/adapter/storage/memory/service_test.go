package memory

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Brykl/load-balancer/internal/domain"
)

func newTestRepo(t *testing.T, services map[string]domain.Service) *Repo {
	t.Helper()
	if services == nil {
		services = map[string]domain.Service{}
	}
	repo := NewRepo(services)
	return repo
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertErrorIs(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got err %v, want %v", got, want)
	}
}

func assertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

type addServiceTestCase struct {
	name    string
	initial map[string]domain.Service
	service domain.Service
	wantErr error
}

func TestAddService(t *testing.T) {
	existing := domain.Service{
		ID:         "1",
		DomainName: "api.test.com",
		Backends:   []domain.Backend{},
		Active:     true,
	}

	tests := []addServiceTestCase{
		{
			name: "add active service",
			service: domain.Service{
				ID:         "1",
				DomainName: "api.test.com",
				Backends:   []domain.Backend{},
				Active:     true,
			},
			wantErr: nil,
		},
		{
			name: "add inactive service",
			service: domain.Service{
				ID:         "2",
				DomainName: "test.kz",
				Backends:   []domain.Backend{},
				Active:     false,
			},
			wantErr: nil,
		},
		{
			name:    "duplicate service ID",
			initial: map[string]domain.Service{existing.ID: existing},
			service: domain.Service{
				ID:         "1",
				DomainName: "other.test.com",
				Backends:   []domain.Backend{},
				Active:     true,
			},
			wantErr: domain.ErrServiceIDExists,
		},
		{
			name:    "duplicate domain name",
			initial: map[string]domain.Service{existing.ID: existing},
			service: domain.Service{
				ID:         "2",
				DomainName: "api.test.com",
				Backends:   []domain.Backend{},
				Active:     true,
			},
			wantErr: domain.ErrServiceDomainExists,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newTestRepo(t, tc.initial)

			created, err := repo.AddService(context.Background(), tc.service)
			assertErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				return
			}

			assertEqual(t, created, tc.service)

			got, err := repo.GetServiceByID(context.Background(), tc.service.ID)
			assertNoError(t, err)
			assertEqual(t, got, tc.service)
		})
	}
}
