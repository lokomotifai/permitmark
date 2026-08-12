//go:build linux

package execbroker

import (
	"os"
	"os/exec"
	"syscall"
)

type platformChild struct {
	read  *os.File
	write *os.File
}

func configurePlatformChild(command *exec.Cmd) (platformChild, error) {
	read, write, err := os.Pipe()
	if err != nil {
		return platformChild{}, err
	}
	command.Args = unixWatchdogArgs(command.Path, command.Args[2])
	command.ExtraFiles = append(command.ExtraFiles, read)
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return platformChild{read: read, write: write}, nil
}
func configureDirectPlatformChild(command *exec.Cmd) (platformChild, error) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	return platformChild{}, nil
}
func (child platformChild) afterStart(*exec.Cmd) error {
	if child.read == nil {
		return nil
	}
	return child.read.Close()
}
func (platformChild) kill(command *exec.Cmd) {
	if command.Process != nil {
		_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
}
func (child platformChild) close() {
	if child.read != nil {
		_ = child.read.Close()
	}
	if child.write != nil {
		_ = child.write.Close()
	}
}
func platformExitCode(state *os.ProcessState) int {
	if state == nil {
		return -1
	}
	status, ok := state.Sys().(syscall.WaitStatus)
	if ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return state.ExitCode()
}
