package file

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Brykl/load-balancer/internal/entity"
)

func mustNewService(t *testing.T, id, domain string) entity.Service {
	t.Helper()
	svc, err := entity.NewService(id, domain)
	if err != nil {
		t.Fatalf("NewService(%q, %q): %v", id, domain, err)
	}
	return svc
}

func mustNewBackend(t *testing.T, id, rawURL string) entity.Backend {
	t.Helper()
	b, err := entity.NewBackend(id, rawURL)
	if err != nil {
		t.Fatalf("NewBackend(%q, %q): %v", id, rawURL, err)
	}
	return b
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.tmp-*"))
	if err != nil {
		t.Fatalf("glob temp files: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected no temp files, found: %v", matches)
	}
}

func assertServiceEqual(t *testing.T, got, want entity.Service) {
	t.Helper()
	if got.ID() != want.ID() {
		t.Fatalf("service ID = %q, want %q", got.ID(), want.ID())
	}
	if got.DomainName() != want.DomainName() {
		t.Fatalf("service DomainName = %q, want %q", got.DomainName(), want.DomainName())
	}
	if got.Active() != want.Active() {
		t.Fatalf("service Active = %v, want %v", got.Active(), want.Active())
	}

	gotBackends := got.Backends()
	wantBackends := want.Backends()
	if len(gotBackends) != len(wantBackends) {
		t.Fatalf("service %q backends len = %d, want %d", got.ID(), len(gotBackends), len(wantBackends))
	}
	for i := range wantBackends {
		assertBackendEqual(t, gotBackends[i], wantBackends[i])
	}
}

func assertBackendEqual(t *testing.T, got, want entity.Backend) {
	t.Helper()
	if got.ID() != want.ID() {
		t.Fatalf("backend ID = %q, want %q", got.ID(), want.ID())
	}
	gotURL := got.URL()
	wantURL := want.URL()
	if gotURL.String() != wantURL.String() {
		t.Fatalf("backend %q URL = %q, want %q", got.ID(), gotURL.String(), wantURL.String())
	}
	if got.Active() != want.Active() {
		t.Fatalf("backend %q Active = %v, want %v", got.ID(), got.Active(), want.Active())
	}
}

func TestNewRepoMissingAndEmptyFile(t *testing.T) {
	ctx := context.Background()

	t.Run("missing file starts empty and does not create file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "state.json")

		repo, err := NewRepo(path)
		if err != nil {
			t.Fatalf("NewRepo unexpected error: %v", err)
		}

		services, err := repo.ListServices(ctx)
		if err != nil {
			t.Fatalf("ListServices unexpected error: %v", err)
		}
		if len(services) != 0 {
			t.Fatalf("expected 0 services, got %d", len(services))
		}

		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("expected file not to exist, got stat err: %v", err)
		}
	})

	t.Run("empty file starts empty", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
			t.Fatalf("write empty file: %v", err)
		}

		repo, err := NewRepo(path)
		if err != nil {
			t.Fatalf("NewRepo unexpected error: %v", err)
		}

		services, err := repo.ListServices(ctx)
		if err != nil {
			t.Fatalf("ListServices unexpected error: %v", err)
		}
		if len(services) != 0 {
			t.Fatalf("expected 0 services, got %d", len(services))
		}
	})
}

func TestRoundTripPersistence(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "services.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	svc1 := mustNewService(t, "11111111-1111-1111-1111-111111111111", "Example.COM")
	svc2 := mustNewService(t, "22222222-2222-2222-2222-222222222222", "api.example.org")

	// Add svc2 first to confirm persisted JSON sorts services deterministically by ID.
	if _, err := repo.AddService(ctx, svc2); err != nil {
		t.Fatalf("AddService svc2: %v", err)
	}
	if _, err := repo.AddService(ctx, svc1); err != nil {
		t.Fatalf("AddService svc1: %v", err)
	}

	b1 := mustNewBackend(t, "b1", "http://10.0.0.1:8080")
	b2 := mustNewBackend(t, "b2", "https://10.0.0.2:8443/api")
	b3 := mustNewBackend(t, "b3", "http://10.0.0.3:9000")

	// Add b2 before b1 to confirm backends preserve stored order rather than sorting by ID.
	if _, err := repo.AddBackend(ctx, svc1.ID(), b2); err != nil {
		t.Fatalf("AddBackend b2: %v", err)
	}
	if _, err := repo.AddBackend(ctx, svc1.ID(), b1); err != nil {
		t.Fatalf("AddBackend b1: %v", err)
	}
	if _, err := repo.AddBackend(ctx, svc2.ID(), b3); err != nil {
		t.Fatalf("AddBackend b3: %v", err)
	}

	if err := repo.DeactivateService(ctx, svc2.ID()); err != nil {
		t.Fatalf("DeactivateService svc2: %v", err)
	}
	if err := repo.DeactivateBackend(ctx, svc1.ID(), b2.ID()); err != nil {
		t.Fatalf("DeactivateBackend b2: %v", err)
	}

	raw, err := os.ReadFile(path) //nolint:gosec // test file in t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if bytes.Index(raw, []byte(svc1.ID())) > bytes.Index(raw, []byte(svc2.ID())) {
		t.Fatalf("expected services in JSON to be sorted by ID:\n%s", raw)
	}

	assertNoTempFiles(t, filepath.Dir(path))

	reloaded, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo reload: %v", err)
	}

	gotList, err := reloaded.ListServices(ctx)
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if len(gotList) != 2 {
		t.Fatalf("expected 2 services, got %d", len(gotList))
	}

	// Build expected entities in the exact state.
	if err := svc1.AddBackend(b2); err != nil {
		t.Fatalf("expected svc1.AddBackend(b2): %v", err)
	}
	if err := svc1.AddBackend(b1); err != nil {
		t.Fatalf("expected svc1.AddBackend(b1): %v", err)
	}
	if err := svc1.DeactivateBackend(b2.ID()); err != nil {
		t.Fatalf("expected svc1.DeactivateBackend(b2): %v", err)
	}
	if err := svc2.AddBackend(b3); err != nil {
		t.Fatalf("expected svc2.AddBackend(b3): %v", err)
	}
	svc2.Deactivate()

	got1, err := reloaded.GetServiceByID(ctx, svc1.ID())
	if err != nil {
		t.Fatalf("GetServiceByID svc1: %v", err)
	}
	assertServiceEqual(t, got1, svc1)

	got2, err := reloaded.GetServiceByDomain(ctx, "api.example.org")
	if err != nil {
		t.Fatalf("GetServiceByDomain svc2: %v", err)
	}
	assertServiceEqual(t, got2, svc2)

	backendsByDomain, err := reloaded.GetBackendsByDomain(ctx, "example.com")
	if err != nil {
		t.Fatalf("GetBackendsByDomain: %v", err)
	}
	if len(backendsByDomain) != 2 {
		t.Fatalf("expected 2 backends, got %d", len(backendsByDomain))
	}
	if backendsByDomain[0].ID() != b2.ID() || backendsByDomain[0].Active() {
		t.Fatalf("expected b2 inactive first, got %+v", backendsByDomain[0])
	}
	assertBackendEqual(t, backendsByDomain[1], b1)

	// Mutating returned values must not mutate stored state.
	got1.Deactivate()
	backendsByDomain[1] = b2
	stillActive, err := reloaded.GetServiceByID(ctx, svc1.ID())
	if err != nil {
		t.Fatalf("GetServiceByID after external mutation: %v", err)
	}
	if !stillActive.Active() || stillActive.Backends()[1].ID() != b1.ID() {
		t.Fatalf("expected repo state to be isolated from caller mutations")
	}

	// Reactivate service and backend and verify persistence.
	if err := reloaded.ActivateService(ctx, svc2.ID()); err != nil {
		t.Fatalf("ActivateService: %v", err)
	}
	if err := reloaded.ActivateBackend(ctx, svc1.ID(), b2.ID()); err != nil {
		t.Fatalf("ActivateBackend: %v", err)
	}

	reloadedAgain, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo second reload: %v", err)
	}
	got2Active, err := reloadedAgain.GetServiceByID(ctx, svc2.ID())
	if err != nil {
		t.Fatalf("GetServiceByID svc2: %v", err)
	}
	if !got2Active.Active() {
		t.Fatalf("expected svc2 to be active after reactivation")
	}
	gotB2, err := reloadedAgain.GetBackendByID(ctx, svc1.ID(), b2.ID())
	if err != nil {
		t.Fatalf("GetBackendByID b2: %v", err)
	}
	if !gotB2.Active() {
		t.Fatalf("expected b2 to be active after reactivation")
	}

	assertNoTempFiles(t, filepath.Dir(path))
}

func TestDuplicateServiceAndBackendLeaveFileUnchanged(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	svc := mustNewService(t, "11111111-1111-1111-1111-111111111111", "example.com")
	if _, err := repo.AddService(ctx, svc); err != nil {
		t.Fatalf("AddService: %v", err)
	}
	b1 := mustNewBackend(t, "b1", "http://10.0.0.1:8080")
	if _, err := repo.AddBackend(ctx, svc.ID(), b1); err != nil {
		t.Fatalf("AddBackend: %v", err)
	}

	before, err := os.ReadFile(path) //nolint:gosec // test file in t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile before: %v", err)
	}

	_, err = repo.AddService(ctx, mustNewService(t, svc.ID(), "other.com"))
	if !errors.Is(err, entity.ErrServiceIDExists) {
		t.Fatalf("duplicate ID err = %v, want %v", err, entity.ErrServiceIDExists)
	}
	afterDupID, err := os.ReadFile(path) //nolint:gosec // test file in t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile after dup ID: %v", err)
	}
	if !bytes.Equal(before, afterDupID) {
		t.Fatalf("file changed after duplicate ID error")
	}

	_, err = repo.AddService(ctx, mustNewService(t, "22222222-2222-2222-2222-222222222222", "EXAMPLE.COM"))
	if !errors.Is(err, entity.ErrServiceDomainExists) {
		t.Fatalf("duplicate domain err = %v, want %v", err, entity.ErrServiceDomainExists)
	}
	afterDupDomain, err := os.ReadFile(path) //nolint:gosec // test file in t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile after dup domain: %v", err)
	}
	if !bytes.Equal(before, afterDupDomain) {
		t.Fatalf("file changed after duplicate domain error")
	}

	_, err = repo.AddBackend(ctx, svc.ID(), mustNewBackend(t, "b1", "http://10.0.0.9:8080"))
	if !errors.Is(err, entity.ErrBackendAlreadyExists) {
		t.Fatalf("duplicate backend err = %v, want %v", err, entity.ErrBackendAlreadyExists)
	}
	afterDupBackend, err := os.ReadFile(path) //nolint:gosec // test file in t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile after dup backend: %v", err)
	}
	if !bytes.Equal(before, afterDupBackend) {
		t.Fatalf("file changed after duplicate backend error")
	}

	assertNoTempFiles(t, dir)
}

func TestDeleteServiceAndBackendPersists(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	// Deleting a missing service before any file exists returns nil and does not create the file.
	if err := repo.DeleteService(ctx, "nonexistent"); err != nil {
		t.Fatalf("DeleteService missing on empty repo: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected file not to be created on noop DeleteService, stat err: %v", err)
	}

	svc1 := mustNewService(t, "11111111-1111-1111-1111-111111111111", "example.com")
	svc2 := mustNewService(t, "22222222-2222-2222-2222-222222222222", "second.com")
	if _, err := repo.AddService(ctx, svc1); err != nil {
		t.Fatalf("AddService svc1: %v", err)
	}
	if _, err := repo.AddService(ctx, svc2); err != nil {
		t.Fatalf("AddService svc2: %v", err)
	}

	b1 := mustNewBackend(t, "b1", "http://10.0.0.1:8080")
	b2 := mustNewBackend(t, "b2", "http://10.0.0.2:8080")
	if _, err := repo.AddBackend(ctx, svc1.ID(), b1); err != nil {
		t.Fatalf("AddBackend b1: %v", err)
	}
	if _, err := repo.AddBackend(ctx, svc1.ID(), b2); err != nil {
		t.Fatalf("AddBackend b2: %v", err)
	}

	if err := repo.DeleteBackend(ctx, svc1.ID(), b1.ID()); err != nil {
		t.Fatalf("DeleteBackend b1: %v", err)
	}
	if err := repo.DeleteService(ctx, svc2.ID()); err != nil {
		t.Fatalf("DeleteService svc2: %v", err)
	}

	reloaded, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo reload: %v", err)
	}

	services, err := reloaded.ListServices(ctx)
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if len(services) != 1 || services[0].ID() != svc1.ID() {
		t.Fatalf("expected only svc1 after delete, got %+v", services)
	}

	backends, err := reloaded.ListBackends(ctx, svc1.ID())
	if err != nil {
		t.Fatalf("ListBackends: %v", err)
	}
	if len(backends) != 1 || backends[0].ID() != b2.ID() {
		t.Fatalf("expected only b2 after delete, got %+v", backends)
	}

	assertNoTempFiles(t, dir)
}

func TestNotFoundErrors(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	svc := mustNewService(t, "11111111-1111-1111-1111-111111111111", "example.com")
	if _, err := repo.AddService(ctx, svc); err != nil {
		t.Fatalf("AddService: %v", err)
	}
	backend := mustNewBackend(t, "b1", "http://10.0.0.1:8080")

	if _, err := repo.GetServiceByID(ctx, "missing"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("GetServiceByID err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if _, err := repo.GetServiceByDomain(ctx, "missing.com"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("GetServiceByDomain err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if err := repo.ActivateService(ctx, "missing"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("ActivateService err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if err := repo.DeactivateService(ctx, "missing"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("DeactivateService err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if _, err := repo.AddBackend(ctx, "missing", backend); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("AddBackend missing svc err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if err := repo.DeleteBackend(ctx, "missing", "b1"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("DeleteBackend missing svc err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if _, err := repo.GetBackendsByDomain(ctx, "missing.com"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("GetBackendsByDomain err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if _, err := repo.GetBackendByID(ctx, "missing", "b1"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("GetBackendByID missing svc err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if _, err := repo.ListBackends(ctx, "missing"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("ListBackends err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if err := repo.ActivateBackend(ctx, "missing", "b1"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("ActivateBackend missing svc err = %v, want %v", err, entity.ErrServiceNotFound)
	}
	if err := repo.DeactivateBackend(ctx, "missing", "b1"); !errors.Is(err, entity.ErrServiceNotFound) {
		t.Fatalf("DeactivateBackend missing svc err = %v, want %v", err, entity.ErrServiceNotFound)
	}

	if err := repo.DeleteBackend(ctx, svc.ID(), "missing-b"); !errors.Is(err, entity.ErrBackendNotFound) {
		t.Fatalf("DeleteBackend missing backend err = %v, want %v", err, entity.ErrBackendNotFound)
	}
	if _, err := repo.GetBackendByID(ctx, svc.ID(), "missing-b"); !errors.Is(err, entity.ErrBackendNotFound) {
		t.Fatalf("GetBackendByID missing backend err = %v, want %v", err, entity.ErrBackendNotFound)
	}
	if err := repo.ActivateBackend(ctx, svc.ID(), "missing-b"); !errors.Is(err, entity.ErrBackendNotFound) {
		t.Fatalf("ActivateBackend missing backend err = %v, want %v", err, entity.ErrBackendNotFound)
	}
	if err := repo.DeactivateBackend(ctx, svc.ID(), "missing-b"); !errors.Is(err, entity.ErrBackendNotFound) {
		t.Fatalf("DeactivateBackend missing backend err = %v, want %v", err, entity.ErrBackendNotFound)
	}
}

func TestCorruptedAndInvalidStateFile(t *testing.T) {
	t.Run("corrupted JSON returns error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(`{"services": [`), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if _, err := NewRepo(path); err == nil {
			t.Fatalf("expected error on corrupted JSON, got nil")
		}
	})

	t.Run("duplicate service ID in JSON returns ErrServiceIDExists", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "state.json")
		content := `{"services":[` +
			`{"id":"s1","domain_name":"a.com","active":true,"backends":[]},` +
			`{"id":"s1","domain_name":"b.com","active":true,"backends":[]}` +
			`]}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		_, err := NewRepo(path)
		if !errors.Is(err, entity.ErrServiceIDExists) {
			t.Fatalf("err = %v, want %v", err, entity.ErrServiceIDExists)
		}
	})

	t.Run("duplicate domain in JSON returns ErrServiceDomainExists", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "state.json")
		content := `{"services":[` +
			`{"id":"s1","domain_name":"Example.com","active":true,"backends":[]},` +
			`{"id":"s2","domain_name":"example.com","active":true,"backends":[]}` +
			`]}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		_, err := NewRepo(path)
		if !errors.Is(err, entity.ErrServiceDomainExists) {
			t.Fatalf("err = %v, want %v", err, entity.ErrServiceDomainExists)
		}
	})
}

func TestPersistFailureKeepsMemoryUnchanged(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	svc1 := mustNewService(t, "11111111-1111-1111-1111-111111111111", "example.com")
	if _, err := repo.AddService(ctx, svc1); err != nil {
		t.Fatalf("AddService svc1: %v", err)
	}
	b1 := mustNewBackend(t, "b1", "http://10.0.0.1:8080")
	if _, err := repo.AddBackend(ctx, svc1.ID(), b1); err != nil {
		t.Fatalf("AddBackend b1: %v", err)
	}

	// Point r.path at an existing non-empty directory so os.Rename fails portably on all OSes.
	unwritableTarget := filepath.Join(dir, "sub")
	if err := os.MkdirAll(unwritableTarget, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(unwritableTarget, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile keep: %v", err)
	}

	repo.mu.Lock()
	repo.path = unwritableTarget
	repo.mu.Unlock()

	svc2 := mustNewService(t, "22222222-2222-2222-2222-222222222222", "other.com")
	if _, err := repo.AddService(ctx, svc2); err == nil {
		t.Fatalf("expected AddService to fail on persist error")
	}
	if err := repo.DeactivateService(ctx, svc1.ID()); err == nil {
		t.Fatalf("expected DeactivateService to fail on persist error")
	}
	if _, err := repo.AddBackend(ctx, svc1.ID(), mustNewBackend(t, "b2", "http://10.0.0.2:8080")); err == nil {
		t.Fatalf("expected AddBackend to fail on persist error")
	}
	if err := repo.DeactivateBackend(ctx, svc1.ID(), b1.ID()); err == nil {
		t.Fatalf("expected DeactivateBackend to fail on persist error")
	}
	if err := repo.DeleteBackend(ctx, svc1.ID(), b1.ID()); err == nil {
		t.Fatalf("expected DeleteBackend to fail on persist error")
	}
	if err := repo.DeleteService(ctx, svc1.ID()); err == nil {
		t.Fatalf("expected DeleteService to fail on persist error")
	}

	services, err := repo.ListServices(ctx)
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if len(services) != 1 {
		t.Fatalf("expected 1 service unchanged in memory, got %d", len(services))
	}

	if err := svc1.AddBackend(b1); err != nil {
		t.Fatalf("expected svc1.AddBackend(b1): %v", err)
	}
	assertServiceEqual(t, services[0], svc1)
	assertNoTempFiles(t, dir)
}

func TestNoTempFilesAfterWrites(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	repo, err := NewRepo(path)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}

	svc := mustNewService(t, "11111111-1111-1111-1111-111111111111", "example.com")
	if _, err := repo.AddService(ctx, svc); err != nil {
		t.Fatalf("AddService: %v", err)
	}
	if _, err := repo.AddBackend(ctx, svc.ID(), mustNewBackend(t, "b1", "http://10.0.0.1:8080")); err != nil {
		t.Fatalf("AddBackend: %v", err)
	}
	if err := repo.DeactivateBackend(ctx, svc.ID(), "b1"); err != nil {
		t.Fatalf("DeactivateBackend: %v", err)
	}
	if err := repo.ActivateBackend(ctx, svc.ID(), "b1"); err != nil {
		t.Fatalf("ActivateBackend: %v", err)
	}
	if err := repo.DeactivateService(ctx, svc.ID()); err != nil {
		t.Fatalf("DeactivateService: %v", err)
	}
	if err := repo.ActivateService(ctx, svc.ID()); err != nil {
		t.Fatalf("ActivateService: %v", err)
	}
	if err := repo.DeleteBackend(ctx, svc.ID(), "b1"); err != nil {
		t.Fatalf("DeleteBackend: %v", err)
	}
	if err := repo.DeleteService(ctx, svc.ID()); err != nil {
		t.Fatalf("DeleteService: %v", err)
	}

	assertNoTempFiles(t, dir)
}
