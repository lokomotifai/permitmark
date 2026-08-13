package execbroker

import (
	"context"
	"errors"
	"os"
	"runtime"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/ipc"
)

const (
	MethodHealth           = "health"
	MethodReady            = "ready"
	MethodEvaluateAndIssue = "evaluate_and_issue"
	MethodClaim            = "claim"
	MethodComplete         = "complete"
	MethodCorrelate        = "correlate"
	MethodDashboardStart   = "dashboard_start"
	MethodShutdownTest     = "shutdown_test"
)

type ServiceConfig struct {
	Broker            *Broker
	StartNonce        string
	AllowTestShutdown bool
	Shutdown          func()
	StartDashboard    func(context.Context, DashboardStartRequest) (DashboardStartResponse, error)
}

type Service struct{ config ServiceConfig }

func NewService(config ServiceConfig) (*Service, error) {
	if config.Broker == nil || !validSafeToken(config.StartNonce, 128) {
		return nil, ErrRuntimeUnsafe
	}
	return &Service{config: config}, nil
}

type HealthResponse struct {
	Status          string `json:"status"`
	ProtocolVersion uint64 `json:"protocol_version"`
	PID             int    `json:"pid"`
	StartNonce      string `json:"start_nonce"`
	Target          string `json:"target"`
}
type ClaimRequest struct {
	TicketID        string `json:"ticket_id"`
	OwnerPID        int64  `json:"owner_pid"`
	OwnerStartNonce string `json:"owner_start_nonce"`
}
type ClaimResponse struct {
	Ticket Ticket `json:"ticket"`
}
type CompleteRequest struct {
	TicketID string `json:"ticket_id"`
	Success  bool   `json:"success"`
}
type CorrelateRequest struct {
	TicketID string `json:"ticket_id"`
	Session  string `json:"session"`
	Task     string `json:"task"`
}
type CorrelateResponse struct {
	Correlation Correlation `json:"correlation"`
}
type DashboardStartRequest struct {
	Port               int    `json:"port"`
	WorkingDir         string `json:"working_dir"`
	ExplicitPolicyPath string `json:"explicit_policy_path"`
}
type DashboardStartResponse struct {
	URL   string `json:"url"`
	Ready bool   `json:"ready"`
}
type emptyBody struct{}

func (service *Service) Handle(ctx context.Context, request ipc.Request) ipc.Response {
	switch request.Method {
	case MethodHealth:
		var body emptyBody
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		return mustResponse(request, HealthResponse{Status: "live", ProtocolVersion: ipc.ProtocolVersion, PID: os.Getpid(), StartNonce: service.config.StartNonce, Target: runtime.GOOS + "/" + runtime.GOARCH})
	case MethodReady:
		var body ReadyRequest
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		return mustResponse(request, service.config.Broker.Ready(ctx, body))
	case MethodEvaluateAndIssue:
		var body EvaluateRequest
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		response, err := service.config.Broker.EvaluateAndIssue(ctx, body)
		if err != nil {
			return ipc.ErrorResponse(request, safeServiceError(err))
		}
		return mustResponse(request, response)
	case MethodClaim:
		var body ClaimRequest
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		ticket, err := service.config.Broker.Claim(ctx, body.TicketID, body.OwnerPID, body.OwnerStartNonce)
		if err != nil {
			return ipc.ErrorResponse(request, safeServiceError(err))
		}
		return mustResponse(request, ClaimResponse{Ticket: ticket})
	case MethodComplete:
		var body CompleteRequest
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		state := StateCompleted
		safeError := ""
		if !body.Success {
			state = StateFailed
			safeError = "execution_failed"
		}
		if err := service.config.Broker.config.Runtime.Complete(ctx, body.TicketID, state, safeError, service.config.Broker.config.Clock().UTC()); err != nil {
			return ipc.ErrorResponse(request, safeServiceError(err))
		}
		return mustResponse(request, emptyBody{})
	case MethodCorrelate:
		var body CorrelateRequest
		if ipc.DecodeBody(request.Body, &body) != nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		correlation, err := service.config.Broker.Correlate(ctx, body.TicketID, body.Session, body.Task)
		if err != nil {
			return ipc.ErrorResponse(request, safeServiceError(err))
		}
		return mustResponse(request, CorrelateResponse{Correlation: correlation})
	case MethodDashboardStart:
		var body DashboardStartRequest
		if ipc.DecodeBody(request.Body, &body) != nil || service.config.StartDashboard == nil {
			return ipc.ErrorResponse(request, "invalid_request")
		}
		response, err := service.config.StartDashboard(ctx, body)
		if err != nil {
			return ipc.ErrorResponse(request, safeServiceError(err))
		}
		return mustResponse(request, response)
	case MethodShutdownTest:
		var body emptyBody
		if ipc.DecodeBody(request.Body, &body) != nil || !service.config.AllowTestShutdown || service.config.Shutdown == nil {
			return ipc.ErrorResponse(request, "unsupported")
		}
		response := mustResponse(request, emptyBody{})
		go service.config.Shutdown()
		return response
	default:
		return ipc.ErrorResponse(request, "unsupported")
	}
}

func mustResponse(request ipc.Request, body any) ipc.Response {
	response, err := ipc.NewResponse(request, body)
	if err != nil {
		return ipc.ErrorResponse(request, "internal")
	}
	return response
}
func safeServiceError(err error) string {
	var coreError *core.Error
	if errors.As(err, &coreError) {
		switch coreError.Code {
		case core.ErrInvalidPolicy, core.ErrPolicyUnavailable:
			return "policy_invalid"
		default:
			return "invalid_request"
		}
	}
	switch {
	case errors.Is(err, ErrEvidenceUnavailable):
		return "evidence_unavailable"
	case errors.Is(err, ErrDuplicateMismatch):
		return "duplicate_mismatch"
	case errors.Is(err, ErrTicketExpired):
		return "ticket_expired"
	case errors.Is(err, ErrTicketClaimed):
		return "ticket_claimed"
	case errors.Is(err, ErrTicketNotFound):
		return "ticket_not_found"
	case errors.Is(err, ErrRuntimeUnsafe):
		return "unsafe_state"
	case errors.Is(err, ErrDashboardConflict):
		return "dashboard_conflict"
	default:
		return "unavailable"
	}
}

func HealthProbe(ctx context.Context, client ipc.Client) error {
	request, err := ipc.NewRequest("startup-health", MethodHealth, emptyBody{})
	if err != nil {
		return err
	}
	var response HealthResponse
	if err := client.Call(ctx, request, &response); err != nil {
		return err
	}
	if response.Status != "live" || response.ProtocolVersion != ipc.ProtocolVersion {
		return ipc.ErrProtocol
	}
	return nil
}
