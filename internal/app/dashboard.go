package app

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/lokomotifai/permitmark/internal/dashboard"
	"github.com/lokomotifai/permitmark/internal/execbroker"
)

type dashboardStarter struct {
	mu      sync.Mutex
	manager dashboard.Manager
	request execbroker.DashboardStartRequest
	started bool
}

func (starter *dashboardStarter) Start(ctx context.Context, broker *execbroker.Broker, production execbroker.ProductionConfig, request execbroker.DashboardStartRequest) (execbroker.DashboardStartResponse, error) {
	if request.Port < 1 || request.Port > 65535 || !filepath.IsAbs(request.WorkingDir) || request.ExplicitPolicyPath != "" && !filepath.IsAbs(request.ExplicitPolicyPath) {
		return execbroker.DashboardStartResponse{}, execbroker.ErrRuntimeUnsafe
	}
	starter.mu.Lock()
	defer starter.mu.Unlock()
	if starter.started && request != starter.request {
		return execbroker.DashboardStartResponse{}, execbroker.ErrDashboardConflict
	}
	provider := &productionDashboardProvider{broker: broker, production: production, request: execbroker.ReadyRequest{WorkingDir: request.WorkingDir, ExplicitPolicyPath: request.ExplicitPolicyPath}}
	snapshotContext, cancelSnapshot := context.WithTimeout(ctx, 3*time.Second)
	defer cancelSnapshot()
	snapshot, _ := provider.Snapshot(snapshotContext, 0)
	url, err := starter.manager.Start(ctx, dashboard.Config{Port: request.Port, Version: Version, Target: runtime.GOOS + "/" + runtime.GOARCH, Provider: provider})
	if errors.Is(err, dashboard.ErrPortConflict) {
		return execbroker.DashboardStartResponse{}, execbroker.ErrDashboardConflict
	}
	if err != nil {
		return execbroker.DashboardStartResponse{}, execbroker.ErrRuntimeUnavailable
	}
	starter.request, starter.started = request, true
	return execbroker.DashboardStartResponse{URL: url, Ready: snapshot.Ready}, nil
}

type productionDashboardProvider struct {
	mu         sync.Mutex
	broker     *execbroker.Broker
	production execbroker.ProductionConfig
	request    execbroker.ReadyRequest
	lastPolicy dashboard.Policy
	hasPolicy  bool
}

func (provider *productionDashboardProvider) Snapshot(ctx context.Context, limit int) (dashboard.Snapshot, error) {
	data := execbroker.ProductionDashboardSnapshot(ctx, provider.broker, provider.production, provider.request, limit)
	snapshot := dashboard.Snapshot{
		Ready:     data.Readiness.Ready,
		Policy:    dashboard.Policy{Label: "open-source local policy", Path: data.Policy.Path, Digest: data.Policy.Digest, SchemaVersion: data.Policy.SchemaVersion, Default: data.Policy.Default, Rules: make([]dashboard.PolicyRule, 0, len(data.Policy.Rules))},
		Decisions: make([]dashboard.Decision, 0, len(data.Decisions)),
		Integrity: dashboard.Integrity{SchemaVersion: dashboard.SchemaVersion, Valid: data.Integrity.Valid, ChainID: data.Integrity.ChainID, RecordsChecked: data.Integrity.RecordsChecked, FinalSequence: data.Integrity.FinalSequence, ChainHead: data.Integrity.ChainHead, AnchorMatch: data.Integrity.AnchorMatch},
	}
	for _, component := range data.Readiness.Components {
		snapshot.Components = append(snapshot.Components, dashboard.Component{Name: component.Name, Status: component.Status, Code: component.Code})
	}
	for _, rule := range data.Policy.Rules {
		snapshot.Policy.Rules = append(snapshot.Policy.Rules, dashboard.PolicyRule{ID: rule.ID, Decision: rule.Decision, Secrets: append([]string(nil), rule.Secrets...)})
	}
	provider.mu.Lock()
	if snapshot.Policy.Path != "" && snapshot.Policy.Digest != "" {
		provider.lastPolicy, provider.hasPolicy = snapshot.Policy, true
	} else if provider.hasPolicy {
		snapshot.Policy = provider.lastPolicy
	}
	provider.mu.Unlock()
	for _, decision := range data.Decisions {
		snapshot.Decisions = append(snapshot.Decisions, dashboard.Decision{Sequence: decision.Sequence, Timestamp: decision.Timestamp, PolicyRule: decision.PolicyRule, SecretName: decision.SecretName, Decision: decision.Decision})
	}
	return snapshot, nil
}
