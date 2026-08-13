package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

type Roots struct {
	Home         string
	State        string
	Config       string
	LocalAppData string
	UserIdentity string
}

type Paths struct {
	StateRoot   string
	ConfigRoot  string
	RuntimeRoot string
	Catalog     string
	RuntimeDB   string
	EvidenceDB  string
	Socket      string
}

// ProductionPaths honors only OS-standard roots. There is no PermitMark
// environment override or backend-selection switch.
func ProductionPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, errors.New("permitmark platform: home unavailable")
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, errors.New("permitmark platform: config unavailable")
	}
	roots := Roots{Home: home, Config: config}
	switch runtime.GOOS {
	case "linux":
		roots.State = os.Getenv("XDG_STATE_HOME")
	case "windows":
		roots.LocalAppData = os.Getenv("LOCALAPPDATA")
		roots.UserIdentity, err = productionUserIdentity()
		if err != nil {
			return Paths{}, errors.New("permitmark platform: user identity unavailable")
		}
	}
	return PathsFor(runtime.GOOS, roots)
}

// PathsFor is deterministic and lets tests inject roots without mutating the
// process environment or introducing a production override.
func PathsFor(goos string, roots Roots) (Paths, error) {
	var stateRoot, configRoot string
	switch goos {
	case "darwin":
		if !validRoot(roots.Home) {
			return Paths{}, errors.New("permitmark platform: invalid home")
		}
		stateRoot = filepath.Join(roots.Home, "Library", "Application Support", "PermitMark")
		configRoot = stateRoot
	case "linux":
		if !validRoot(roots.Home) {
			return Paths{}, errors.New("permitmark platform: invalid home")
		}
		if roots.State == "" {
			stateRoot = filepath.Join(roots.Home, ".local", "state", "permitmark")
		} else if validRoot(roots.State) {
			stateRoot = filepath.Join(roots.State, "permitmark")
		} else {
			return Paths{}, errors.New("permitmark platform: invalid state root")
		}
		if roots.Config == "" {
			configRoot = filepath.Join(roots.Home, ".config", "permitmark")
		} else if validRoot(roots.Config) {
			configRoot = filepath.Join(roots.Config, "permitmark")
		} else {
			return Paths{}, errors.New("permitmark platform: invalid config root")
		}
	case "windows":
		if !validWindowsRoot(roots.LocalAppData) {
			return Paths{}, errors.New("permitmark platform: invalid local app data")
		}
		stateRoot = filepath.Join(roots.LocalAppData, "PermitMark")
		configRoot = stateRoot
	default:
		return Paths{}, errors.New("permitmark platform: unsupported platform")
	}
	runtimeRoot := filepath.Join(stateRoot, "run")
	socket := filepath.Join(runtimeRoot, "broker.sock")
	if goos == "windows" {
		identity := roots.UserIdentity
		if identity == "" {
			identity = roots.LocalAppData
		}
		digest := sha256.Sum256([]byte("permitmark-pipe-v1\x00" + identity))
		socket = `\\.\pipe\permitmark-` + hex.EncodeToString(digest[:16])
	}
	return Paths{
		StateRoot:   stateRoot,
		ConfigRoot:  configRoot,
		RuntimeRoot: runtimeRoot,
		Catalog:     filepath.Join(stateRoot, "catalog.json"),
		RuntimeDB:   filepath.Join(stateRoot, "runtime.db"),
		EvidenceDB:  filepath.Join(stateRoot, "evidence.db"),
		Socket:      socket,
	}, nil
}

func validRoot(path string) bool {
	return path != "" && filepath.IsAbs(path) && filepath.Clean(path) == path
}

func validWindowsRoot(path string) bool {
	if runtime.GOOS == "windows" {
		return validRoot(path)
	}
	return len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}
