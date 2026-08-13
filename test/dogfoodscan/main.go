// Command dogfoodscan is a test-only final scanner. It retrieves each cataloged
// value through the native backend, derives the five contracted forms in
// memory, scans only explicit narrow roots, and zeroes all owned buffers.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lokomotifai/permitmark/internal/secret"
)

func main() {
	var catalog string
	flag.StringVar(&catalog, "catalog", "", "production catalog path")
	flag.Parse()
	roots := flag.Args()
	if catalog == "" || len(roots) == 0 {
		fatal(errors.New("dogfoodscan: catalog and absolute scan roots are required"))
	}
	if err := validateCatalog(catalog); err != nil {
		fatal(err)
	}
	for _, root := range roots {
		if err := validateRoot(root); err != nil {
			fatal(err)
		}
	}
	manager := secret.NewNative(catalog)
	entries, err := manager.Names()
	if err != nil || len(entries) == 0 {
		fatal(errors.New("dogfoodscan: managed catalog unavailable or empty"))
	}
	patterns := make([][]byte, 0, len(entries)*5)
	for _, entry := range entries {
		value, getErr := manager.Get(context.Background(), entry.Name)
		if getErr != nil || len(value) == 0 {
			secret.Zero(value)
			zero(patterns)
			fatal(errors.New("dogfoodscan: native managed value unavailable"))
		}
		patterns = append(patterns,
			append([]byte(nil), value...),
			[]byte(base64.StdEncoding.EncodeToString(value)),
			[]byte(base64.RawStdEncoding.EncodeToString(value)),
			[]byte(base64.URLEncoding.EncodeToString(value)),
			[]byte(base64.RawURLEncoding.EncodeToString(value)),
		)
		secret.Zero(value)
	}
	defer zero(patterns)
	files, totalBytes := 0, int64(0)
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !entry.Type().IsRegular() {
				return nil
			}
			info, infoErr := entry.Info()
			if infoErr != nil || !info.Mode().IsRegular() {
				return infoErr
			}
			files++
			readBytes, scanErr := scanFile(path, patterns)
			totalBytes += readBytes
			if scanErr != nil {
				return scanErr
			}
			return nil
		})
		if err != nil {
			fatal(err)
		}
	}
	fmt.Printf("managed_value_scan=PASS\nleaks=0\nnames=%d\npatterns=%d\nfiles=%d\nbytes=%d\n", len(entries), len(patterns), files, totalBytes)
}

func validateRoot(root string) error {
	if !filepath.IsAbs(root) {
		return errors.New("dogfoodscan: scan root must be absolute")
	}
	clean := filepath.Clean(root)
	home, _ := os.UserHomeDir()
	for _, broad := range []string{"/", "/Users", "/private", "/private/tmp", "/tmp", home} {
		if clean == broad {
			return errors.New("dogfoodscan: refusing broad scan root")
		}
	}
	info, err := os.Lstat(clean)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return errors.New("dogfoodscan: scan root unavailable")
	}
	return nil
}

func validateCatalog(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("dogfoodscan: catalog path must be absolute")
	}
	info, err := os.Lstat(filepath.Clean(path))
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return errors.New("dogfoodscan: catalog must be a private regular file")
	}
	parent, err := os.Stat(filepath.Dir(path))
	if err != nil || !parent.IsDir() || parent.Mode().Perm()&0o077 != 0 {
		return errors.New("dogfoodscan: catalog directory must be private")
	}
	return nil
}

func scanFile(path string, patterns [][]byte) (int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = file.Close() }()
	maximum := 0
	for _, pattern := range patterns {
		if len(pattern) > maximum {
			maximum = len(pattern)
		}
	}
	buffer := make([]byte, 64*1024+maximum-1)
	defer secret.Zero(buffer)
	carry, total := 0, int64(0)
	for {
		read, readErr := file.Read(buffer[carry:])
		total += int64(read)
		window := buffer[:carry+read]
		for _, pattern := range patterns {
			if bytes.Contains(window, pattern) {
				return total, fmt.Errorf("dogfoodscan: managed-value representation in %s", path)
			}
		}
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return total, readErr
		}
		if errors.Is(readErr, io.EOF) {
			return total, nil
		}
		carry = maximum - 1
		if carry > len(window) {
			carry = len(window)
		}
		copy(buffer[:carry], window[len(window)-carry:])
	}
}

func zero(values [][]byte) {
	for _, value := range values {
		secret.Zero(value)
	}
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
