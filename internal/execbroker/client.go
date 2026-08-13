package execbroker

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/lokomotifai/permitmark/internal/ipc"
)

type Client struct{ ipc ipc.Client }

func NewClient(endpoint string) Client { return Client{ipc: ipc.NewClient(endpoint)} }

func (client Client) EvaluateAndIssue(ctx context.Context, body EvaluateRequest) (EvaluateResponse, error) {
	var response EvaluateResponse
	err := client.call(ctx, MethodEvaluateAndIssue, body, &response)
	return response, err
}

func (client Client) Claim(ctx context.Context, body ClaimRequest) (Ticket, error) {
	var response ClaimResponse
	err := client.call(ctx, MethodClaim, body, &response)
	return response.Ticket, err
}

func (client Client) Complete(ctx context.Context, ticketID string, success bool) error {
	return client.call(ctx, MethodComplete, CompleteRequest{TicketID: ticketID, Success: success}, &struct{}{})
}

func (client Client) Correlate(ctx context.Context, body CorrelateRequest) (Correlation, error) {
	var response CorrelateResponse
	err := client.call(ctx, MethodCorrelate, body, &response)
	return response.Correlation, err
}

func (client Client) Health(ctx context.Context) error {
	_, err := client.HealthStatus(ctx)
	return err
}

func (client Client) HealthStatus(ctx context.Context) (HealthResponse, error) {
	var response HealthResponse
	err := client.call(ctx, MethodHealth, emptyBody{}, &response)
	if err != nil {
		return HealthResponse{}, err
	}
	if response.Status != "live" || response.ProtocolVersion != ipc.ProtocolVersion {
		return HealthResponse{}, ipc.ErrProtocol
	}
	return response, nil
}

func (client Client) Ready(ctx context.Context, body ReadyRequest) (Readiness, error) {
	var response Readiness
	err := client.call(ctx, MethodReady, body, &response)
	return response, err
}

func (client Client) StartDashboard(ctx context.Context, body DashboardStartRequest) (DashboardStartResponse, error) {
	var response DashboardStartResponse
	err := client.call(ctx, MethodDashboardStart, body, &response)
	return response, err
}

func (client Client) call(ctx context.Context, method string, body, target any) error {
	requestID, err := randomRequestID()
	if err != nil {
		return ErrRuntimeUnavailable
	}
	request, err := ipc.NewRequest(requestID, method, body)
	if err != nil {
		return err
	}
	return client.ipc.Call(ctx, request, target)
}

func randomRequestID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
