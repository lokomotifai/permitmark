package execbroker

import (
	"context"
	"time"

	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/secret"
)

type DashboardPolicyRule struct {
	ID       string
	Decision string
	Secrets  []string
}

type DashboardPolicy struct {
	Path          string
	Digest        string
	SchemaVersion int
	Default       string
	Rules         []DashboardPolicyRule
}

type DashboardDecision struct {
	Sequence   uint64
	Timestamp  string
	PolicyRule string
	SecretName string
	Decision   string
}

type DashboardIntegrity struct {
	Valid          bool
	ChainID        string
	RecordsChecked uint64
	FinalSequence  uint64
	ChainHead      string
	AnchorMatch    bool
}

type DashboardSnapshot struct {
	Readiness Readiness
	Policy    DashboardPolicy
	Decisions []DashboardDecision
	Integrity DashboardIntegrity
}

// ProductionDashboardSnapshot obtains readiness through the broker and opens
// evidence separately in immutable read-only mode. Failures are represented by
// typed readiness state; backend error strings never cross this boundary.
func ProductionDashboardSnapshot(ctx context.Context, broker *Broker, config ProductionConfig, request ReadyRequest, limit int) DashboardSnapshot {
	snapshot := DashboardSnapshot{Readiness: broker.Ready(ctx, request), Policy: DashboardPolicy{Default: "deny", Rules: []DashboardPolicyRule{}}, Decisions: []DashboardDecision{}}
	addReadOnlyState := func(err error) {
		state := DependencyState{Name: "dashboard_evidence_readonly", Status: "ready", Code: "ok"}
		if err != nil {
			state.Status, state.Code, snapshot.Readiness.Ready = "blocked", "unavailable", false
		}
		snapshot.Readiness.Components = append(snapshot.Readiness.Components, state)
	}
	document, err := broker.config.Policies.Load(ctx, request.ExplicitPolicyPath, request.WorkingDir)
	if err == nil {
		snapshot.Policy.Path = document.Path
		snapshot.Policy.Digest = document.Digest.String()
		snapshot.Policy.SchemaVersion = document.Policy.Version()
		snapshot.Policy.Default = string(document.Policy.Default())
		for _, rule := range document.Policy.Rules() {
			secrets := rule.Secrets()
			names := make([]string, 0, len(secrets))
			for _, name := range secrets {
				names = append(names, name.String())
			}
			snapshot.Policy.Rules = append(snapshot.Policy.Rules, DashboardPolicyRule{ID: rule.ID().String(), Decision: string(rule.Decision()), Secrets: names})
		}
	}
	manager := secret.NewNative(config.Catalog)
	store, err := evidence.OpenReadOnly(ctx, config.EvidenceDB, nativeIdentityAdapter{manager: manager}, time.Second)
	if err != nil {
		addReadOnlyState(err)
		return snapshot
	}
	defer func() { _ = store.Close() }()
	verification, err := store.Verify(ctx)
	if err != nil {
		addReadOnlyState(err)
		return snapshot
	}
	snapshot.Integrity = DashboardIntegrity{Valid: verification.AnchorMatch, ChainID: verification.ChainID, RecordsChecked: verification.RecordsChecked, FinalSequence: verification.FinalSequence, ChainHead: verification.ChainHead, AnchorMatch: verification.AnchorMatch}
	if limit < 1 {
		addReadOnlyState(nil)
		return snapshot
	}
	records, err := store.Recent(ctx, limit)
	if err != nil {
		addReadOnlyState(err)
		return snapshot
	}
	addReadOnlyState(nil)
	for _, record := range records {
		if record.Sequence > verification.FinalSequence {
			continue
		}
		snapshot.Decisions = append(snapshot.Decisions, DashboardDecision{Sequence: record.Sequence, Timestamp: record.Timestamp, PolicyRule: record.PolicyRule, SecretName: record.SecretName, Decision: string(record.Decision)})
	}
	return snapshot
}
