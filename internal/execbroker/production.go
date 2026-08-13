package execbroker

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"time"

	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/ipc"
	"github.com/lokomotifai/permitmark/internal/secret"
)

type ProductionConfig struct {
	Endpoint       string
	RuntimeDB      string
	EvidenceDB     string
	Catalog        string
	StartDashboard func(context.Context, *Broker, DashboardStartRequest) (DashboardStartResponse, error)
}

type nativeIdentityAdapter struct{ manager *secret.Manager }

func (adapter nativeIdentityAdapter) PublicKey(ctx context.Context, chainID string) (ed25519.PublicKey, error) {
	key, err := adapter.manager.PublicKey(ctx, chainID)
	return ed25519.PublicKey(key), err
}
func (adapter nativeIdentityAdapter) SignHash(ctx context.Context, chainID string, hash [32]byte) ([]byte, error) {
	return adapter.manager.SignHash(ctx, chainID, hash[:])
}
func (adapter nativeIdentityAdapter) Get(ctx context.Context, chainID string) (evidence.Anchor, error) {
	anchor, err := adapter.manager.ReadAnchor(ctx, chainID)
	if errors.Is(err, secret.ErrNotFound) {
		return evidence.Anchor{}, evidence.ErrAnchorNotFound
	}
	if err != nil {
		return evidence.Anchor{}, err
	}
	return evidence.Anchor{ChainID: anchor.ChainID, Sequence: anchor.Sequence, Hash: anchor.Hash}, nil
}
func (adapter nativeIdentityAdapter) Put(ctx context.Context, anchor evidence.Anchor) error {
	return adapter.manager.WriteAnchor(ctx, secret.Anchor{ChainID: anchor.ChainID, Sequence: anchor.Sequence, Hash: anchor.Hash})
}

// InitializeProductionStores creates or validates the native identity,
// evidence database, anchor, and runtime schema without starting the broker.
// A newly created identity is retained if later initialization fails so the
// cryptographic state remains recoverable rather than being silently replaced.
func InitializeProductionStores(ctx context.Context, config ProductionConfig) (evidence.VerificationResult, error) {
	manager := secret.NewNative(config.Catalog)
	adapter := nativeIdentityAdapter{manager: manager}
	chainID := ""
	info, statErr := os.Stat(config.EvidenceDB)
	if errors.Is(statErr, os.ErrNotExist) || statErr == nil && info.Size() == 0 {
		identity, err := manager.NewIdentity(ctx)
		if err != nil {
			return evidence.VerificationResult{}, err
		}
		chainID = identity.ChainID
	} else if statErr != nil {
		return evidence.VerificationResult{}, statErr
	}
	store, err := evidence.Open(ctx, config.EvidenceDB, evidence.Config{ChainID: chainID, Signer: adapter, Anchors: adapter})
	if err != nil {
		return evidence.VerificationResult{}, err
	}
	verification, verifyErr := store.Verify(ctx)
	closeErr := store.Close()
	if verifyErr != nil {
		return evidence.VerificationResult{}, verifyErr
	}
	if closeErr != nil {
		return evidence.VerificationResult{}, closeErr
	}
	runtimeStore, err := OpenRuntime(ctx, config.RuntimeDB)
	if err != nil {
		return evidence.VerificationResult{}, err
	}
	checkErr := runtimeStore.Check(ctx)
	closeErr = runtimeStore.Close()
	if checkErr != nil {
		return evidence.VerificationResult{}, checkErr
	}
	if closeErr != nil {
		return evidence.VerificationResult{}, closeErr
	}
	return verification, nil
}

// VerifyProductionEvidence opens the chain read-only and performs no migration
// or anchor recovery.
func VerifyProductionEvidence(ctx context.Context, evidencePath, catalogPath string) (evidence.VerificationResult, error) {
	manager := secret.NewNative(catalogPath)
	store, err := evidence.OpenReadOnly(ctx, evidencePath, nativeIdentityAdapter{manager: manager}, time.Second)
	if err != nil {
		return evidence.VerificationResult{}, err
	}
	defer func() { _ = store.Close() }()
	return store.Verify(ctx)
}

type unavailableEvidence struct{}

func (unavailableEvidence) Append(context.Context, evidence.EvidenceInput) (evidence.EvidenceRecord, error) {
	return evidence.EvidenceRecord{}, ErrEvidenceUnavailable
}
func (unavailableEvidence) Verify(context.Context) (evidence.VerificationResult, error) {
	return evidence.VerificationResult{}, ErrEvidenceUnavailable
}

// ServeProduction binds only the fixed per-user endpoint supplied by the
// platform production-path constructor. Test roots use Serve with injected
// components instead of this composition function.
func ServeProduction(ctx context.Context, config ProductionConfig) error {
	runtimeStore, err := OpenRuntime(ctx, config.RuntimeDB)
	if err != nil {
		return err
	}
	defer func() { _ = runtimeStore.Close() }()
	var evidenceStore EvidenceStore = unavailableEvidence{}
	manager := secret.NewNative(config.Catalog)
	if info, statErr := os.Stat(config.EvidenceDB); statErr == nil && info.Size() > 0 {
		adapter := nativeIdentityAdapter{manager: manager}
		opened, openErr := evidence.Open(ctx, config.EvidenceDB, evidence.Config{Signer: adapter, Anchors: adapter})
		if openErr == nil {
			defer func() { _ = opened.Close() }()
			evidenceStore = opened
		}
	}
	broker, err := New(BrokerConfig{Runtime: runtimeStore, Evidence: evidenceStore, Policies: OSFilePolicyLoader{}})
	if err != nil {
		return err
	}
	var nonceBytes [16]byte
	if _, randomErr := rand.Read(nonceBytes[:]); randomErr != nil {
		return ErrRuntimeUnavailable
	}
	listener, err := ipc.Listen(config.Endpoint)
	if err != nil {
		return err
	}
	serviceConfig := ServiceConfig{Broker: broker, StartNonce: hex.EncodeToString(nonceBytes[:])}
	if config.StartDashboard != nil {
		serviceConfig.StartDashboard = func(_ context.Context, request DashboardStartRequest) (DashboardStartResponse, error) {
			return config.StartDashboard(ctx, broker, request)
		}
	}
	service, err := NewService(serviceConfig)
	if err != nil {
		_ = listener.Close()
		return err
	}
	server, err := ipc.NewServer(listener, service)
	if err != nil {
		_ = listener.Close()
		return err
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		_ = server.Close()
		select {
		case err := <-done:
			return err
		case <-time.After(2 * time.Second):
			return ErrRuntimeUnavailable
		}
	}
}

func EnsureProductionRunning(ctx context.Context, endpoint, lockPath, executable string) error {
	return ipc.EnsureRunning(ctx, endpoint, lockPath, func() error { return ipc.StartDetached(executable, "__broker", "serve") }, HealthProbe)
}
