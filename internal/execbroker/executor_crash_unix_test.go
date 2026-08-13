//go:build !windows

package execbroker

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/test/fixtures"
)

func TestINV010CrashMidInjection(t *testing.T) {
	root := t.TempDir()
	pidPath := filepath.Join(root, "child.pid")
	helper := exec.Command(os.Args[0], "-test.run=^TestExecutorCrashHelper$")
	helper.Env = append(os.Environ(), "PERMITMARK_WP07_CRASH_HELPER=1", "PERMITMARK_WP07_CHILD_PID="+pidPath)
	var helperOutput bytes.Buffer
	helper.Stdout = &helperOutput
	helper.Stderr = &helperOutput
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	var childPID int
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(pidPath)
		if err == nil {
			childPID, err = strconv.Atoi(strings.TrimSpace(string(data)))
			if err == nil && childPID > 0 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if childPID == 0 {
		_ = helper.Process.Kill()
		_ = helper.Wait()
		t.Fatalf("governed child did not start: %s", helperOutput.String())
	}
	if err := helper.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = helper.Wait()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		err := syscall.Kill(childPID, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	_ = syscall.Kill(-childPID, syscall.SIGKILL)
	t.Fatal("governed process survived executor crash")
}

func TestExecutorCrashHelper(t *testing.T) {
	if os.Getenv("PERMITMARK_WP07_CRASH_HELPER") != "1" {
		return
	}
	pidPath := os.Getenv("PERMITMARK_WP07_CHILD_PID")
	if pidPath == "" {
		t.Fatal("child pid path missing")
	}
	ticket := executionTicket(`printf '%s' "$$" > ` + strconv.Quote(pidPath) + `; sleep 30; printf '%s' "${PERMITMARK_SECRET_0}"`)
	value := fixtures.SyntheticValue("wp07-executor-crash")
	if _, err := ExecuteClaimed(context.Background(), ticket, executionValues{"ALPHA_SECRET": value}, func(context.Context) error { return nil }, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}
