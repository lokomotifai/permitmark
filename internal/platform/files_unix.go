//go:build !windows

package platform

import (
	"errors"
	"os"
	"syscall"
)

func hardenPath(path string, directory bool) error {
	mode := os.FileMode(0o600)
	if directory {
		mode = 0o700
	}
	if err := os.Chmod(path, mode); err != nil {
		return errors.New("proofmark platform: permissions failed")
	}
	return nil
}

func VerifyPrivateDirectory(path string) error { return verifyUnixPath(path, true) }
func VerifyPrivateFile(path string) error      { return verifyUnixPath(path, false) }

func VerifyPrivateSocket(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return errors.New("proofmark platform: inspect socket failed")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0o600 || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("proofmark platform: unsafe socket ownership")
	}
	return nil
}

func VerifyNamedPipeACL(string) error {
	return errors.New("proofmark platform: named pipes are unsupported on this platform")
}

func verifyUnixPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return errors.New("proofmark platform: inspect path failed")
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != directory {
		return errors.New("proofmark platform: unsafe path type")
	}
	want := os.FileMode(0o600)
	if directory {
		want = 0o700
	}
	if info.Mode().Perm() != want {
		return errors.New("proofmark platform: broader permissions")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("proofmark platform: unexpected owner")
	}
	return nil
}

func atomicReplace(source, destination string) error {
	if err := os.Rename(source, destination); err != nil {
		return errors.New("proofmark platform: atomic replace failed")
	}
	return nil
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return errors.New("proofmark platform: open directory failed")
	}
	defer func() { _ = directory.Close() }()
	if err := directory.Sync(); err != nil {
		return errors.New("proofmark platform: sync directory failed")
	}
	return nil
}
