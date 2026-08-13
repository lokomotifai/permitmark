package execbroker

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/policy"
)

type EvidenceStore interface {
	Append(context.Context, evidence.EvidenceInput) (evidence.EvidenceRecord, error)
	Verify(context.Context) (evidence.VerificationResult, error)
}

type PolicyLoader interface {
	Load(context.Context, string, string) (policy.Document, error)
	Confirm(context.Context, policy.Document) error
}

type OSFilePolicyLoader struct{ Filesystem policy.DiscoveryFS }

func (loader OSFilePolicyLoader) Load(_ context.Context, explicitPath, workingDir string) (policy.Document, error) {
	filesystem := loader.Filesystem
	if filesystem.Open == nil {
		filesystem = policy.OSDiscoveryFS()
	}
	loaded, err := policy.Discover(filesystem, explicitPath, workingDir)
	if err != nil {
		return policy.Document{}, err
	}
	return policy.LoadDocument(loaded)
}
func (loader OSFilePolicyLoader) Confirm(ctx context.Context, document policy.Document) error {
	confirmed, err := loader.Load(ctx, document.Path, "/")
	if err != nil || confirmed.Path != document.Path || confirmed.Digest.String() != document.Digest.String() {
		return core.NewError(core.ErrPolicyUnavailable)
	}
	return nil
}

type DependencyCheck struct {
	Name  string
	Check func(context.Context) error
}

type BrokerConfig struct {
	Runtime      *RuntimeStore
	Evidence     EvidenceStore
	Policies     PolicyLoader
	Clock        func() time.Time
	Random       io.Reader
	TicketTTL    time.Duration
	Dependencies []DependencyCheck
}

type Broker struct {
	config   BrokerConfig
	randomMu sync.Mutex
}

func New(config BrokerConfig) (*Broker, error) {
	if config.Runtime == nil || config.Evidence == nil || config.Policies == nil {
		return nil, ErrRuntimeUnavailable
	}
	if config.Clock == nil {
		config.Clock = time.Now
	}
	if config.Random == nil {
		config.Random = rand.Reader
	}
	if config.TicketTTL <= 0 {
		config.TicketTTL = DefaultTicketTTL
	}
	if config.TicketTTL < time.Second || config.TicketTTL > time.Hour {
		return nil, ErrRuntimeUnsafe
	}
	return &Broker{config: config}, nil
}

type EvaluateRequest struct {
	Agent              string   `json:"agent"`
	Session            string   `json:"session"`
	Task               string   `json:"task"`
	WorkingDir         string   `json:"working_dir"`
	ExplicitPolicyPath string   `json:"explicit_policy_path"`
	OriginalCommand    string   `json:"original_command"`
	DirectArguments    []string `json:"direct_arguments,omitempty"`
	EntropyOptIn       bool     `json:"entropy_opt_in"`
}

type EvaluateResponse struct {
	Decision     string `json:"decision"`
	PolicyRule   string `json:"policy_rule"`
	PolicyDigest string `json:"policy_digest"`
	UserReason   string `json:"user_reason"`
	TicketID     string `json:"ticket_id"`
	TicketState  string `json:"ticket_state"`
	Duplicate    bool   `json:"duplicate"`
}

func (broker *Broker) EvaluateAndIssue(ctx context.Context, request EvaluateRequest) (EvaluateResponse, error) {
	validated, err := validateEvaluateRequest(request)
	if err != nil {
		return EvaluateResponse{}, err
	}
	deliveryKey := newDeliveryKey(validated.agent, validated.session, validated.task)
	fingerprint := requestFingerprint(request)
	document, err := broker.config.Policies.Load(ctx, request.ExplicitPolicyPath, request.WorkingDir)
	if err != nil {
		return EvaluateResponse{}, core.NewError(core.ErrPolicyUnavailable)
	}
	result, err := policy.Evaluate(document.Policy, validated.original, validated.commandNames)
	if err != nil {
		return EvaluateResponse{}, err
	}
	if confirmErr := broker.config.Policies.Confirm(ctx, document); confirmErr != nil {
		return EvaluateResponse{}, core.NewError(core.ErrPolicyUnavailable)
	}
	now := broker.config.Clock().UTC()
	requestKeys := make(map[string]string, len(validated.commandNames))
	for _, name := range validated.commandNames {
		requestKey := core.NewRequestKey(validated.agent, validated.session, validated.task, name)
		requestKeys[requestKey.String()] = name.String()
		input := evidence.EvidenceInput{RequestKey: requestKey.String(), Agent: request.Agent, Session: request.Session, Task: request.Task, PolicyDigest: document.Digest.String(), PolicyRule: result.RuleID, SecretName: name.String(), Decision: result.Decision, Timestamp: now}
		record, appendErr := broker.config.Evidence.Append(ctx, input)
		if appendErr != nil || !recordMatchesInput(record, input) {
			return EvaluateResponse{}, ErrEvidenceUnavailable
		}
	}
	stored := StoredResult{DeliveryKey: deliveryKey, Fingerprint: fingerprint, Decision: string(result.Decision), PolicyRule: result.RuleID, PolicyDigest: document.Digest.String(), CreatedAt: now, UpdatedAt: now}
	var ticket *Ticket
	switch result.Decision {
	case core.DecisionDeny:
		stored.State = StateDenied
	case core.DecisionAllow, core.DecisionAsk:
		id, idErr := broker.newTicketID(now)
		if idErr != nil {
			return EvaluateResponse{}, ErrRuntimeUnavailable
		}
		state := StateIssuedAllow
		if result.Decision == core.DecisionAsk {
			state = StateIssuedAsk
		}
		stored.TicketID = id
		stored.State = state
		names := make([]string, 0, len(validated.commandNames))
		for _, name := range validated.commandNames {
			names = append(names, name.String())
		}
		ticket = &Ticket{ID: id, DeliveryKey: deliveryKey, OriginalCommand: validated.original, RewrittenCommand: validated.rewritten, DirectArguments: append([]string(nil), validated.direct...), WorkingDir: request.WorkingDir, SecretNames: names, PolicyPath: document.Path, PolicyDigest: document.Digest.String(), PolicyRule: result.RuleID, Agent: request.Agent, Session: request.Session, Task: request.Task, Decision: string(result.Decision), EntropyOptIn: request.EntropyOptIn, State: state, CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(broker.config.TicketTTL)}
	default:
		return EvaluateResponse{}, ErrRuntimeUnsafe
	}
	storedResult, created, err := broker.config.Runtime.PutIssue(ctx, IssueRecord{Result: stored, Ticket: ticket, RequestKeys: requestKeys})
	if err != nil {
		return EvaluateResponse{}, err
	}
	return resultResponse(storedResult, !created, result.UserReason), nil
}

func (broker *Broker) newTicketID(timestamp time.Time) (string, error) {
	broker.randomMu.Lock()
	defer broker.randomMu.Unlock()
	return newUUIDv7(timestamp, broker.config.Random)
}

var ErrEvidenceUnavailable = errors.New("permitmark broker: evidence unavailable")

type validatedRequest struct {
	agent        core.AgentID
	session      core.SessionID
	task         core.TaskID
	original     string
	rewritten    string
	direct       []string
	commandNames []core.SecretName
}

func validateEvaluateRequest(request EvaluateRequest) (validatedRequest, error) {
	agent, err := core.ParseAgentID(request.Agent)
	if err != nil {
		return validatedRequest{}, err
	}
	session, err := core.ParseSessionID(request.Session)
	if err != nil {
		return validatedRequest{}, err
	}
	task, err := core.ParseTaskID(request.Task)
	if err != nil {
		return validatedRequest{}, err
	}
	if !validAbsolutePath(request.WorkingDir) || (request.ExplicitPolicyPath != "" && !validAbsolutePath(request.ExplicitPolicyPath)) {
		return validatedRequest{}, core.NewError(core.ErrInvalidMetadata)
	}
	if request.OriginalCommand != "" && len(request.DirectArguments) != 0 || request.OriginalCommand == "" && len(request.DirectArguments) == 0 {
		return validatedRequest{}, core.NewError(core.ErrUnsafeCommand)
	}
	var original, rewritten string
	var direct []string
	var names []core.SecretName
	if len(request.DirectArguments) != 0 {
		rendered, renderErr := core.RenderArgv(request.DirectArguments)
		if renderErr != nil {
			return validatedRequest{}, renderErr
		}
		parsed, parseErr := core.ParsePlaceholders(rendered)
		if parseErr != nil || len(parsed.Names()) == 0 {
			return validatedRequest{}, core.NewError(core.ErrUnsafeCommand)
		}
		original, rewritten = rendered, rendered
		direct = append([]string(nil), request.DirectArguments...)
		names = parsed.Names()
	} else {
		command, rewriteErr := core.RewriteShell(request.OriginalCommand)
		if rewriteErr != nil {
			return validatedRequest{}, rewriteErr
		}
		original, rewritten = command.Original(), command.Rewritten()
		names = make([]core.SecretName, 0, len(command.Bindings()))
		for _, binding := range command.Bindings() {
			names = append(names, binding.Name())
		}
	}
	slices.SortFunc(names, func(left, right core.SecretName) int {
		if left.String() < right.String() {
			return -1
		}
		if left.String() > right.String() {
			return 1
		}
		return 0
	})
	names = slices.CompactFunc(names, func(left, right core.SecretName) bool { return left.String() == right.String() })
	return validatedRequest{agent: agent, session: session, task: task, original: original, rewritten: rewritten, direct: direct, commandNames: names}, nil
}

func validAbsolutePath(value string) bool {
	if value == "" || len(value) > 4096 || !utf8.ValidString(value) || !filepath.IsAbs(value) || !isLocalAbsolutePath(value) {
		return false
	}
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return false
		}
	}
	return true
}

func recordMatchesInput(record evidence.EvidenceRecord, input evidence.EvidenceInput) bool {
	return record.RequestKey == input.RequestKey && record.Agent == input.Agent && record.Session == input.Session &&
		record.Task == input.Task && record.PolicyDigest == input.PolicyDigest && record.PolicyRule == input.PolicyRule &&
		record.SecretName == input.SecretName && record.Decision == input.Decision
}

func resultResponse(result StoredResult, duplicate bool, userReason string) EvaluateResponse {
	return EvaluateResponse{Decision: result.Decision, PolicyRule: result.PolicyRule, PolicyDigest: result.PolicyDigest, UserReason: userReason, TicketID: result.TicketID, TicketState: string(result.State), Duplicate: duplicate}
}

func newDeliveryKey(agent core.AgentID, session core.SessionID, task core.TaskID) string {
	return hashFields("permitmark-delivery-key-v1\x00", agent.String(), session.String(), task.String())
}
func requestFingerprint(request EvaluateRequest) string {
	fields := []string{request.Agent, request.Session, request.Task, request.WorkingDir, request.ExplicitPolicyPath, request.OriginalCommand, boolString(request.EntropyOptIn)}
	fields = append(fields, request.DirectArguments...)
	return hashFields("permitmark-request-fingerprint-v1\x00", fields...)
}
func hashFields(domain string, fields ...string) string {
	hasher := sha256.New()
	_, _ = hasher.Write([]byte(domain))
	for _, field := range fields {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(field)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write([]byte(field))
	}
	return hex.EncodeToString(hasher.Sum(nil))
}
func boolString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func newUUIDv7(timestamp time.Time, source io.Reader) (string, error) {
	var identifier [16]byte
	if _, err := io.ReadFull(source, identifier[:]); err != nil {
		return "", err
	}
	milliseconds := uint64(timestamp.UnixMilli())
	identifier[0] = byte(milliseconds >> 40)
	identifier[1] = byte(milliseconds >> 32)
	identifier[2] = byte(milliseconds >> 24)
	identifier[3] = byte(milliseconds >> 16)
	identifier[4] = byte(milliseconds >> 8)
	identifier[5] = byte(milliseconds)
	identifier[6] = (identifier[6] & 0x0f) | 0x70
	identifier[8] = (identifier[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(identifier[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func (broker *Broker) Claim(ctx context.Context, ticketID string, ownerPID int64, ownerStartNonce string) (Ticket, error) {
	if _, err := core.ParseExecutionID(ticketID); err != nil {
		return Ticket{}, err
	}
	persisted, err := broker.config.Runtime.Ticket(ctx, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	document, err := broker.config.Policies.Load(ctx, persisted.PolicyPath, filepath.Dir(persisted.PolicyPath))
	if err != nil || document.Path != persisted.PolicyPath || document.Digest.String() != persisted.PolicyDigest {
		return Ticket{}, core.NewError(core.ErrPolicyUnavailable)
	}
	verification, err := broker.config.Evidence.Verify(ctx)
	if err != nil || !verification.AnchorMatch {
		return Ticket{}, ErrEvidenceUnavailable
	}
	if err := broker.config.Policies.Confirm(ctx, document); err != nil {
		return Ticket{}, core.NewError(core.ErrPolicyUnavailable)
	}
	return broker.config.Runtime.Claim(ctx, ticketID, ownerPID, ownerStartNonce, broker.config.Clock().UTC())
}

type Correlation struct {
	TicketID     string   `json:"ticket_id"`
	Session      string   `json:"session"`
	Task         string   `json:"task"`
	SecretNames  []string `json:"secret_names"`
	EntropyOptIn bool     `json:"entropy_opt_in"`
	State        string   `json:"state"`
}

func (broker *Broker) Correlate(ctx context.Context, ticketID, session, task string) (Correlation, error) {
	if _, err := core.ParseExecutionID(ticketID); err != nil {
		return Correlation{}, err
	}
	if _, err := core.ParseSessionID(session); err != nil {
		return Correlation{}, err
	}
	if _, err := core.ParseTaskID(task); err != nil {
		return Correlation{}, err
	}
	ticket, err := broker.config.Runtime.Ticket(ctx, ticketID)
	if err != nil {
		return Correlation{}, err
	}
	if ticket.Session != session || ticket.Task != task {
		return Correlation{}, ErrTicketNotFound
	}
	return Correlation{TicketID: ticket.ID, Session: ticket.Session, Task: ticket.Task, SecretNames: append([]string(nil), ticket.SecretNames...), EntropyOptIn: ticket.EntropyOptIn, State: string(ticket.State)}, nil
}

type DependencyState struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Code   string `json:"code"`
}
type ReadyRequest struct {
	WorkingDir         string `json:"working_dir"`
	ExplicitPolicyPath string `json:"explicit_policy_path"`
}
type Readiness struct {
	Ready            bool              `json:"ready"`
	Components       []DependencyState `json:"components"`
	PolicyPath       string            `json:"policy_path"`
	PolicyDigest     string            `json:"policy_digest"`
	EvidenceSequence uint64            `json:"evidence_sequence"`
	Integrity        bool              `json:"integrity"`
}

func (broker *Broker) Ready(ctx context.Context, request ReadyRequest) Readiness {
	readiness := Readiness{Ready: true, Components: make([]DependencyState, 0, 3+len(broker.config.Dependencies))}
	add := func(name string, err error) {
		state := DependencyState{Name: name, Status: "ready", Code: "ok"}
		if err != nil {
			state.Status = "blocked"
			state.Code = safeDependencyCode(err)
			readiness.Ready = false
		}
		readiness.Components = append(readiness.Components, state)
	}
	add("runtime", broker.config.Runtime.Check(ctx))
	document, err := broker.config.Policies.Load(ctx, request.ExplicitPolicyPath, request.WorkingDir)
	add("policy", err)
	if err == nil {
		readiness.PolicyPath = document.Path
		readiness.PolicyDigest = document.Digest.String()
	}
	verified, err := broker.config.Evidence.Verify(ctx)
	add("evidence_anchor_signing", err)
	if err == nil {
		readiness.EvidenceSequence = verified.FinalSequence
		readiness.Integrity = verified.AnchorMatch
	}
	for _, dependency := range broker.config.Dependencies {
		if dependency.Check == nil {
			add(dependency.Name, ErrRuntimeUnavailable)
		} else {
			add(dependency.Name, dependency.Check(ctx))
		}
	}
	return readiness
}
func safeDependencyCode(err error) string {
	switch {
	case errors.Is(err, ErrRuntimeUnsafe):
		return "unsafe_permissions"
	case errors.Is(err, core.NewError(core.ErrInvalidPolicy)):
		return "policy_invalid"
	case errors.Is(err, ErrEvidenceUnavailable):
		return "evidence"
	default:
		return "unavailable"
	}
}
