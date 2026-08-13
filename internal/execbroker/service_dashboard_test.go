package execbroker

import (
	"context"
	"errors"
	"testing"

	"github.com/lokomotifai/permitmark/internal/ipc"
)

func TestDashboardStartServiceIsExplicitAndTyped(t *testing.T) {
	broker, _, _, evaluate := newTestBroker(t)
	called := 0
	service, err := NewService(ServiceConfig{
		Broker:     broker,
		StartNonce: "dashboard-test-nonce",
		StartDashboard: func(_ context.Context, request DashboardStartRequest) (DashboardStartResponse, error) {
			called++
			if request.Port != 4321 || request.WorkingDir != evaluate.WorkingDir {
				t.Fatalf("request=%+v", request)
			}
			return DashboardStartResponse{URL: "http://127.0.0.1:4321/", Ready: true}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	request, err := ipc.NewRequest("dashboard-test", MethodDashboardStart, DashboardStartRequest{Port: 4321, WorkingDir: evaluate.WorkingDir})
	if err != nil {
		t.Fatal(err)
	}
	response := service.Handle(context.Background(), request)
	if !response.OK || called != 1 {
		t.Fatalf("response=%+v called=%d", response, called)
	}
	var body DashboardStartResponse
	if err := ipc.DecodeBody(response.Body, &body); err != nil || body.URL != "http://127.0.0.1:4321/" || !body.Ready {
		t.Fatalf("body=%+v err=%v", body, err)
	}
}

func TestDashboardStartConflictHasStableRemoteCode(t *testing.T) {
	broker, _, _, _ := newTestBroker(t)
	service, err := NewService(ServiceConfig{Broker: broker, StartNonce: "dashboard-test-nonce", StartDashboard: func(context.Context, DashboardStartRequest) (DashboardStartResponse, error) {
		return DashboardStartResponse{}, ErrDashboardConflict
	}})
	if err != nil {
		t.Fatal(err)
	}
	request, err := ipc.NewRequest("dashboard-conflict", MethodDashboardStart, DashboardStartRequest{Port: 4321, WorkingDir: "/tmp"})
	if err != nil {
		t.Fatal(err)
	}
	response := service.Handle(context.Background(), request)
	if response.OK || response.ErrorCode != "dashboard_conflict" {
		t.Fatalf("response=%+v", response)
	}
	if !IsDashboardConflict(ErrDashboardConflict) || IsDashboardConflict(errors.New("other")) {
		t.Fatal("conflict classifier mismatch")
	}
}
