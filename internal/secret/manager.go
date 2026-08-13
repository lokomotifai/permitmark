package secret

import (
	"context"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
)

type Manager struct {
	store   store
	catalog *Catalog
	now     func() time.Time
}

// NewNative constructs the only production managed-value backend.
func NewNative(catalogPath string) *Manager {
	return &Manager{
		store:   newNativeStore(),
		catalog: NewCatalog(catalogPath),
		now:     time.Now,
	}
}

func newManager(backend store, catalog *Catalog, now func() time.Time) *Manager {
	return &Manager{store: backend, catalog: catalog, now: now}
}

func managedAccount(name core.SecretName) string { return "secret/" + name.String() }

func (manager *Manager) Set(ctx context.Context, name string, value []byte) error {
	parsed, err := core.ParseSecretName(name)
	if err != nil {
		return newError(CodeInvalidInput, "name", "")
	}
	if err := ValidateValue(value); err != nil {
		return err
	}
	if err := manager.store.Set(ctx, Service, managedAccount(parsed), value); err != nil {
		return err
	}
	if err := manager.catalog.Upsert(parsed.String(), manager.now().UTC()); err != nil {
		return &ReconcileError{Name: parsed.String()}
	}
	return nil
}

// SetOwned consumes value and zeroes it before returning on every path.
func (manager *Manager) SetOwned(ctx context.Context, name string, value []byte) error {
	defer Zero(value)
	return manager.Set(ctx, name, value)
}

// Get returns a newly owned buffer. The caller must call Zero after use.
func (manager *Manager) Get(ctx context.Context, name string) ([]byte, error) {
	parsed, err := core.ParseSecretName(name)
	if err != nil {
		return nil, newError(CodeInvalidInput, "name", "")
	}
	value, err := manager.store.Get(ctx, Service, managedAccount(parsed))
	if err != nil {
		return nil, err
	}
	if err := ValidateValue(value); err != nil {
		Zero(value)
		return nil, newError(CodeCorrupt, "get", parsed.String())
	}
	return value, nil
}

// Delete removes one explicitly named account. It is used for replacement and
// bounded native-test cleanup; there is no public export or enumeration path.
func (manager *Manager) Delete(ctx context.Context, name string) error {
	parsed, err := core.ParseSecretName(name)
	if err != nil {
		return newError(CodeInvalidInput, "name", "")
	}
	if err := manager.store.Delete(ctx, Service, managedAccount(parsed)); err != nil {
		return err
	}
	return manager.catalog.Remove(parsed.String())
}

// ReconcileName repairs one name after a catalog-write failure. It never lists
// or enumerates the native store.
func (manager *Manager) ReconcileName(ctx context.Context, name string) error {
	parsed, err := core.ParseSecretName(name)
	if err != nil {
		return newError(CodeInvalidInput, "name", "")
	}
	value, err := manager.store.Get(ctx, Service, managedAccount(parsed))
	if err != nil {
		return err
	}
	defer Zero(value)
	if err := ValidateValue(value); err != nil {
		return newError(CodeCorrupt, "reconcile", parsed.String())
	}
	return manager.catalog.Upsert(parsed.String(), manager.now().UTC())
}

func (manager *Manager) Names() ([]CatalogEntry, error) {
	return manager.catalog.List()
}
