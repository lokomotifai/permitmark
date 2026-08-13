package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lokomotifai/permitmark/internal/core"
)

const MaxPolicyBytes = 1 << 20

type Source string

const (
	SourceExplicit Source = "explicit"
	SourceProject  Source = "project"
	SourceUser     Source = "user"
)

type OpenFile interface {
	io.Reader
	Stat() (fs.FileInfo, error)
	Close() error
}

type DiscoveryFS struct {
	EvalSymlinks  func(string) (string, error)
	Open          func(string) (OpenFile, error)
	UserConfigDir func() (string, error)
}

func OSDiscoveryFS() DiscoveryFS {
	return DiscoveryFS{
		EvalSymlinks: filepath.EvalSymlinks,
		Open: func(path string) (OpenFile, error) {
			return os.Open(path)
		},
		UserConfigDir: os.UserConfigDir,
	}
}

type Loaded struct {
	Path        string
	Source      Source
	Bytes       []byte
	Digest      core.PolicyDigest
	Permissions fs.FileMode
}

func Discover(filesystem DiscoveryFS, explicitPath, cwd string) (Loaded, error) {
	if filesystem.EvalSymlinks == nil || filesystem.Open == nil || filesystem.UserConfigDir == nil {
		return Loaded{}, errors.New("policy discovery dependencies are required")
	}
	if explicitPath != "" {
		if !filepath.IsAbs(explicitPath) {
			explicitPath = filepath.Join(cwd, explicitPath)
		}
		return loadCandidate(filesystem, explicitPath, SourceExplicit)
	}
	absoluteCWD, err := filepath.Abs(cwd)
	if err != nil {
		return Loaded{}, fmt.Errorf("policy discovery: %w", err)
	}
	for directory := filepath.Clean(absoluteCWD); ; directory = filepath.Dir(directory) {
		candidate := filepath.Join(directory, ".permitmark", "policy.yaml")
		loaded, candidateErr := loadCandidate(filesystem, candidate, SourceProject)
		if candidateErr == nil {
			return loaded, nil
		}
		if !errors.Is(candidateErr, fs.ErrNotExist) {
			return Loaded{}, candidateErr
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
	}
	configDirectory, err := filesystem.UserConfigDir()
	if err != nil {
		return Loaded{}, fmt.Errorf("policy discovery: %w", err)
	}
	return loadCandidate(filesystem, filepath.Join(configDirectory, "permitmark", "policy.yaml"), SourceUser)
}

func loadCandidate(filesystem DiscoveryFS, candidate string, source Source) (loaded Loaded, resultErr error) {
	resolved, err := filesystem.EvalSymlinks(candidate)
	if err != nil {
		return Loaded{}, err
	}
	file, err := filesystem.Open(resolved)
	if err != nil {
		return Loaded{}, err
	}
	defer func() {
		if closeErr := file.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	info, err := file.Stat()
	if err != nil {
		return Loaded{}, err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > MaxPolicyBytes {
		return Loaded{}, errors.New("invalid policy file")
	}
	content, err := io.ReadAll(io.LimitReader(file, MaxPolicyBytes+1))
	if err != nil {
		return Loaded{}, err
	}
	if len(content) < 1 || len(content) > MaxPolicyBytes {
		return Loaded{}, errors.New("invalid policy size")
	}
	digest := sha256.Sum256(content)
	parsedDigest, err := core.ParsePolicyDigest(hex.EncodeToString(digest[:]))
	if err != nil {
		return Loaded{}, err
	}
	return Loaded{
		Path:        resolved,
		Source:      source,
		Bytes:       content,
		Digest:      parsedDigest,
		Permissions: info.Mode().Perm(),
	}, nil
}
