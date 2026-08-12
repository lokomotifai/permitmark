//go:build windows

package execbroker

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type platformChild struct{ job windows.Handle }

func configurePlatformChild(command *exec.Cmd) (platformChild, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return platformChild{}, err
	}
	information := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	information.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&information)), uint32(unsafe.Sizeof(information))); err != nil {
		windows.CloseHandle(job)
		return platformChild{}, err
	}
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP, HideWindow: true}
	return platformChild{job: job}, nil
}
func configureDirectPlatformChild(command *exec.Cmd) (platformChild, error) {
	return configurePlatformChild(command)
}
func (child platformChild) afterStart(command *exec.Cmd) error {
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(command.Process.Pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	return windows.AssignProcessToJobObject(child.job, process)
}
func (child platformChild) kill(*exec.Cmd) {
	if child.job != 0 {
		_ = windows.TerminateJobObject(child.job, 1)
	}
}
func (child platformChild) close() {
	if child.job != 0 {
		_ = windows.CloseHandle(child.job)
	}
}
func platformExitCode(state *os.ProcessState) int {
	if state == nil {
		return -1
	}
	return state.ExitCode()
}
