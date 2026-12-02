package memory

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Brykl/load-balancer/internal/entity"
)

func newTestRepo(t *testing.T, services map[string]entity.Service) *Repo {
	t.Helper()
	if services == nil {
		services = map[string]entity.Service{}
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
	initial map[string]entity.Service
	service entity.Service
	wantErr error
}

func mustNewService(t *testing.T, id, domainName string, active bool) entity.Service {
	t.Helper()
	svc, err := entity.NewService(id, domainName)
	assertNoError(t, err)
	if !active {
		svc.Deactivate()
	}
	return svc
}

func TestAddService(t *testing.T) {
	existing := mustNewService(t, "1", "api.test.com", true)

	tests := []addServiceTestCase{
		{
			name:    "add active service",
			service: mustNewService(t, "1", "api.test.com", true),
			wantErr: nil,
		},
		{
			name:    "add inactive service",
			service: mustNewService(t, "2", "test.kz", false),
			wantErr: nil,
		},
		{
			name:    "duplicate service ID",
			initial: map[string]entity.Service{existing.ID(): existing},
			service: mustNewService(t, "1", "other.test.com", true),
			wantErr: entity.ErrServiceIDExists,
		},
		{
			name:    "duplicate domain name",
			initial: map[string]entity.Service{existing.ID(): existing},
			service: mustNewService(t, "2", "api.test.com", true),
			wantErr: entity.ErrServiceDomainExists,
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

			got, err := repo.GetServiceByID(context.Background(), tc.service.ID())
			assertNoError(t, err)
			assertEqual(t, got, tc.service)
		})
	}
}
