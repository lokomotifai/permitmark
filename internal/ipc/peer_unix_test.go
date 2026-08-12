//go:build !windows

package ipc

import (
	"errors"
	"os"
	"testing"
)

func TestPeerIdentityRejectsWrongUser(t *testing.T) {
	if err := authorizeUnixPeer(uint32(os.Geteuid()+1), uint32(os.Geteuid())); !errors.Is(err, ErrPeerIdentity) {
		t.Fatalf("wrong peer accepted: %v", err)
	}
}
