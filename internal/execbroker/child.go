package execbroker

import (
	"io"
	"os/exec"
)

type governedChild struct {
	command  *exec.Cmd
	platform platformChild
}

func startGovernedChild(commandText, directory string, environment []string) (*governedChild, io.ReadCloser, io.ReadCloser, error) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		return nil, nil, nil, err
	}
	command := exec.Command(bash, "-c", commandText, "--")
	command.Dir = directory
	command.Env = environment
	platform, err := configurePlatformChild(command)
	if err != nil {
		return nil, nil, nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	if err := command.Start(); err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	if err := platform.afterStart(command); err != nil {
		_ = command.Process.Kill()
		_, _ = command.Process.Wait()
		platform.close()
		return nil, nil, nil, err
	}
	return &governedChild{command: command, platform: platform}, stdout, stderr, nil
}

func startGovernedDirectChild(arguments []string, directory string, environment []string) (*governedChild, io.ReadCloser, io.ReadCloser, error) {
	if len(arguments) == 0 {
		return nil, nil, nil, ErrExecutionUnsafe
	}
	path, err := exec.LookPath(arguments[0])
	if err != nil {
		return nil, nil, nil, err
	}
	command := exec.Command(path, arguments[1:]...)
	command.Dir = directory
	command.Env = environment
	platform, err := configureDirectPlatformChild(command)
	if err != nil {
		return nil, nil, nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	if err := command.Start(); err != nil {
		platform.close()
		return nil, nil, nil, err
	}
	if err := platform.afterStart(command); err != nil {
		_ = command.Process.Kill()
		_, _ = command.Process.Wait()
		platform.close()
		return nil, nil, nil, err
	}
	return &governedChild{command: command, platform: platform}, stdout, stderr, nil
}

func (child *governedChild) kill() { child.platform.kill(child.command) }

func (child *governedChild) wait() (int, error) {
	err := child.command.Wait()
	code := platformExitCode(child.command.ProcessState)
	child.platform.close()
	return code, err
}
