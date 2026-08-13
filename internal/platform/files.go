package platform

import (
	"errors"
	"os"
	"path/filepath"
)

func EnsureLayout(paths Paths) error {
	for _, directory := range []string{paths.StateRoot, paths.ConfigRoot, paths.RuntimeRoot} {
		if err := ensurePrivateDirectory(directory); err != nil {
			return err
		}
	}
	return nil
}

func EnsurePrivateFile(path string) error {
	if err := ensurePrivateDirectory(filepath.Dir(path)); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return VerifyPrivateFile(path)
	}
	if err != nil {
		return errors.New("permitmark platform: create file failed")
	}
	if err := file.Close(); err != nil {
		return errors.New("permitmark platform: close file failed")
	}
	if err := hardenPath(path, false); err != nil {
		return err
	}
	return VerifyPrivateFile(path)
}

// AtomicWriteMetadata atomically replaces secret-free state such as the
// catalog. Managed values and signing seeds must never be passed here.
func AtomicWriteMetadata(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := ensurePrivateDirectory(directory); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, ".permitmark-atomic-")
	if err != nil {
		return errors.New("permitmark platform: create temporary failed")
	}
	temporaryPath := temporary.Name()
	complete := false
	defer func() {
		_ = temporary.Close()
		if !complete {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := hardenOpenFile(temporary); err != nil {
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		return errors.New("permitmark platform: write temporary failed")
	}
	if err := temporary.Sync(); err != nil {
		return errors.New("permitmark platform: sync temporary failed")
	}
	if err := temporary.Close(); err != nil {
		return errors.New("permitmark platform: close temporary failed")
	}
	if err := atomicReplace(temporaryPath, path); err != nil {
		return err
	}
	complete = true
	if err := hardenPath(path, false); err != nil {
		return err
	}
	if err := syncDirectory(directory); err != nil {
		return err
	}
	return VerifyPrivateFile(path)
}

func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return errors.New("permitmark platform: create directory failed")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("permitmark platform: unsafe directory")
	}
	if err := hardenPath(path, true); err != nil {
		return err
	}
	return VerifyPrivateDirectory(path)
}

func hardenOpenFile(file *os.File) error {
	if err := file.Chmod(0o600); err != nil {
		return errors.New("permitmark platform: file permissions failed")
	}
	return hardenPath(file.Name(), false)
}
