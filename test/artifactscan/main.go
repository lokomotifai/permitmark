// Command artifactscan derives unmistakably synthetic fixture forms in memory
// and scans verifier artifacts without placing managed values in argv or a
// pattern file.
package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/lokomotifai/permitmark/test/fixtures"
)

func main() {
	var seedFile string
	var roots stringList
	flag.StringVar(&seedFile, "seed-file", "", "newline-delimited synthetic seed names")
	flag.Var(&roots, "root", "artifact root to scan; repeatable")
	flag.Parse()
	if flag.NArg() != 0 || seedFile == "" || len(roots) == 0 {
		fatal(errors.New("artifactscan: seed file and roots are required"))
	}
	seeds, err := readSeeds(seedFile)
	if err != nil {
		fatal(err)
	}
	patterns := make([][]byte, 0, len(seeds)*5)
	for _, seed := range seeds {
		value := fixtures.SyntheticValue(seed)
		patterns = append(patterns,
			append([]byte(nil), value...),
			[]byte(base64.StdEncoding.EncodeToString(value)),
			[]byte(base64.RawStdEncoding.EncodeToString(value)),
			[]byte(base64.URLEncoding.EncodeToString(value)),
			[]byte(base64.RawURLEncoding.EncodeToString(value)),
		)
		clear(value)
	}
	defer func() {
		for _, pattern := range patterns {
			clear(pattern)
		}
	}()

	files, totalBytes := 0, int64(0)
	for _, root := range roots {
		rootInfo, statErr := os.Stat(root)
		if statErr != nil || !rootInfo.IsDir() {
			fatal(fmt.Errorf("artifactscan: unavailable root %q", root))
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !entry.Type().IsRegular() {
				return nil
			}
			file, openErr := os.Open(path)
			if openErr != nil {
				return openErr
			}
			data, readErr := io.ReadAll(file)
			closeErr := file.Close()
			if readErr != nil {
				return readErr
			}
			if closeErr != nil {
				return closeErr
			}
			files++
			totalBytes += int64(len(data))
			for _, pattern := range patterns {
				if bytes.Contains(data, pattern) {
					clear(data)
					return fmt.Errorf("artifactscan: synthetic managed-value representation in %s", path)
				}
			}
			clear(data)
			return nil
		})
		if err != nil {
			fatal(err)
		}
	}
	fmt.Printf("secret_artifact_scan=PASS seeds=%d patterns=%d files=%d bytes=%d leaks=0\n", len(seeds), len(patterns), files, totalBytes)
}

func readSeeds(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	seen := make(map[string]struct{})
	var seeds []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		seed := strings.TrimSpace(scanner.Text())
		if seed == "" || strings.ContainsAny(seed, " \\/:\x00") {
			return nil, errors.New("artifactscan: invalid seed")
		}
		if _, exists := seen[seed]; exists {
			continue
		}
		seen[seed] = struct{}{}
		seeds = append(seeds, seed)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(seeds) == 0 {
		return nil, errors.New("artifactscan: no seeds")
	}
	return seeds, nil
}

type stringList []string

func (values *stringList) String() string { return strings.Join(*values, ",") }
func (values *stringList) Set(value string) error {
	if value == "" {
		return errors.New("empty root")
	}
	*values = append(*values, value)
	return nil
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
