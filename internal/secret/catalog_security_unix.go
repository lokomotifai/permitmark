//go:build !windows

package secret

import (
	"os"
	"syscall"
)

func secureCatalogDirectory(path string) error { return os.Chmod(path, 0o700) }
func secureCatalogFile(path string) error      { return os.Chmod(path, 0o600) }

func verifyCatalogFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 || !ok || stat.Uid != uint32(os.Geteuid()) {
		return newError(CodePermission, "catalog-mode", "")
	}
	return nil
}

func syncCatalogDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = directory.Close() }()
	return directory.Sync()
}
