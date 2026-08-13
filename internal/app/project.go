package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lokomotifai/permitmark/internal/platform"
)

const (
	claudeBlockStart = "<!-- PERMITMARK:START -->"
	claudeBlockEnd   = "<!-- PERMITMARK:END -->"
	legacyBlockStart = "<!-- PROOFMARK:START -->"
	legacyBlockEnd   = "<!-- PROOFMARK:END -->"
	maxProjectFile   = 1 << 20
)

type projectInstall struct {
	SettingsPath string
	ClaudeMDPath string
}

type projectFilePlan struct {
	path     string
	before   []byte
	after    []byte
	existed  bool
	modified bool
}

type projectInstallPlan struct {
	settings projectFilePlan
	claudeMD projectFilePlan
}

func installProjectFiles(cwd, scope string, names []string) (projectInstall, error) {
	plan, err := prepareProjectFiles(cwd, scope, names)
	if err != nil {
		return projectInstall{}, err
	}
	if err := applyProjectFiles(&plan); err != nil {
		return projectInstall{}, err
	}
	return projectInstall{SettingsPath: plan.settings.path, ClaudeMDPath: plan.claudeMD.path}, nil
}

func prepareProjectFiles(cwd, scope string, names []string) (projectInstallPlan, error) {
	settingsPath, claudePath, err := projectPaths(cwd, scope)
	if err != nil {
		return projectInstallPlan{}, err
	}
	settingsBefore, err := readOptionalFile(settingsPath)
	if err != nil {
		return projectInstallPlan{}, err
	}
	settings, err := mergedSettings(settingsPath)
	if err != nil {
		return projectInstallPlan{}, err
	}
	claudeBefore, err := readOptionalFile(claudePath)
	if err != nil {
		return projectInstallPlan{}, err
	}
	claudeMD, err := mergedClaudeMD(claudePath, names)
	if err != nil {
		return projectInstallPlan{}, err
	}
	return projectInstallPlan{
		settings: projectFilePlan{path: settingsPath, before: settingsBefore, after: settings, existed: settingsBefore != nil},
		claudeMD: projectFilePlan{path: claudePath, before: claudeBefore, after: claudeMD, existed: claudeBefore != nil},
	}, nil
}

func applyProjectFiles(plan *projectInstallPlan) error {
	if plan == nil {
		return errors.New("invalid project plan")
	}
	if err := applyProjectFile(&plan.settings); err != nil {
		return err
	}
	if err := applyProjectFile(&plan.claudeMD); err != nil {
		_ = restoreProjectFile(plan.settings)
		return err
	}
	return nil
}

func restoreProjectFiles(plan projectInstallPlan) {
	_ = restoreProjectFile(plan.claudeMD)
	_ = restoreProjectFile(plan.settings)
}

func applyProjectFile(plan *projectFilePlan) error {
	if bytes.Equal(plan.before, plan.after) {
		return nil
	}
	if plan.existed {
		if err := platform.AtomicWriteMetadata(plan.path+".permitmark.bak", plan.before); err != nil {
			return err
		}
	}
	if err := platform.AtomicWriteMetadata(plan.path, plan.after); err != nil {
		return err
	}
	plan.modified = true
	return nil
}

func restoreProjectFile(plan projectFilePlan) error {
	if !plan.modified {
		return nil
	}
	if plan.existed {
		return platform.AtomicWriteMetadata(plan.path, plan.before)
	}
	return os.Remove(plan.path)
}

func projectPaths(cwd, scope string) (string, string, error) {
	absolute, err := filepath.Abs(cwd)
	if err != nil || absolute != filepath.Clean(absolute) {
		return "", "", errors.New("invalid project directory")
	}
	switch scope {
	case "project":
		return filepath.Join(absolute, ".claude", "settings.json"), filepath.Join(absolute, "CLAUDE.md"), nil
	case "local":
		return filepath.Join(absolute, ".claude", "settings.local.json"), filepath.Join(absolute, "CLAUDE.md"), nil
	case "user":
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", "", homeErr
		}
		return filepath.Join(home, ".claude", "settings.json"), filepath.Join(absolute, "CLAUDE.md"), nil
	default:
		return "", "", errors.New("invalid Claude scope")
	}
}

func mergedSettings(path string) ([]byte, error) {
	document := map[string]json.RawMessage{}
	data, err := readOptionalFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) != 0 {
		if rejectDuplicateJSONKeys(data) != nil {
			return nil, errors.New("duplicate settings key")
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if decodeErr := decoder.Decode(&document); decodeErr != nil || requireEOF(decoder) != nil {
			return nil, errors.New("invalid Claude settings")
		}
	}
	wanted := permitmarkHooks()
	existing, hasHooks := document["hooks"]
	if hasHooks {
		var hooks map[string][]json.RawMessage
		if decodeHooksErr := json.Unmarshal(existing, &hooks); decodeHooksErr != nil {
			return nil, errors.New("invalid hooks settings")
		}
		for event, registrations := range hooks {
			if _, managedEvent := wanted[event]; managedEvent {
				continue
			}
			for _, registration := range registrations {
				if containsPermitMarkCommand(registration) {
					return nil, errors.New("conflicting PermitMark hook")
				}
			}
		}
		for event, registrations := range wanted {
			encodedWanted, _ := json.Marshal(registrations[0])
			found := false
			for _, registration := range hooks[event] {
				if semanticJSONEqual(registration, encodedWanted) {
					found = true
					continue
				}
				if containsPermitMarkCommand(registration) {
					return nil, errors.New("conflicting PermitMark hook")
				}
			}
			if !found {
				hooks[event] = append(hooks[event], encodedWanted)
			}
		}
		encodedHooks, encodeErr := json.Marshal(hooks)
		if encodeErr != nil {
			return nil, encodeErr
		}
		document["hooks"] = encodedHooks
	} else {
		encodedHooks, _ := json.Marshal(wanted)
		document["hooks"] = encodedHooks
	}
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(encoded, '\n'), nil
}

func permitmarkHooks() map[string][]map[string]any {
	handler := func(args []string, status string) map[string]any {
		command := map[string]any{"type": "command", "command": "permitmark", "args": args, "timeout": 10}
		if status != "" {
			command["statusMessage"] = status
		}
		return map[string]any{"matcher": "Bash", "hooks": []map[string]any{command}}
	}
	return map[string][]map[string]any{
		"PreToolUse":         {handler([]string{"hook", "pre-tool-use"}, "PermitMark is evaluating secret access")},
		"PostToolUse":        {handler([]string{"hook", "post-tool-use"}, "")},
		"PostToolUseFailure": {handler([]string{"hook", "post-tool-use-failure"}, "")},
	}
}

func mergedClaudeMD(path string, names []string) ([]byte, error) {
	data, err := readOptionalFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.Contains(data, []byte(legacyBlockStart)) || bytes.Contains(data, []byte(legacyBlockEnd)) {
		return nil, errors.New("legacy Proofmark markers require explicit removal")
	}
	if bytes.Count(data, []byte(claudeBlockStart)) > 1 || bytes.Count(data, []byte(claudeBlockEnd)) > 1 {
		return nil, errors.New("multiple PermitMark markers")
	}
	start := bytes.Index(data, []byte(claudeBlockStart))
	end := bytes.Index(data, []byte(claudeBlockEnd))
	if start >= 0 != (end >= 0) || start >= 0 && end < start {
		return nil, errors.New("unbalanced PermitMark markers")
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	var block strings.Builder
	block.WriteString(claudeBlockStart + "\n## PermitMark managed secret names\n\nUse `{{pm:NAME}}` only in governed Bash commands. Available names:\n")
	if len(sorted) == 0 {
		block.WriteString("\n- None configured\n")
	} else {
		for _, name := range sorted {
			_, _ = fmt.Fprintf(&block, "\n- `%s`\n", name)
		}
	}
	block.WriteString("\n" + claudeBlockEnd + "\n")
	if start >= 0 {
		end += len(claudeBlockEnd)
		if end < len(data) && data[end] == '\n' {
			end++
		}
		return append(append(append([]byte(nil), data[:start]...), block.String()...), data[end:]...), nil
	}
	if len(data) != 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	if len(data) != 0 {
		data = append(data, '\n')
	}
	return append(data, block.String()...), nil
}

func readOptionalFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() > maxProjectFile {
		return nil, errors.New("unsafe project file")
	}
	return os.ReadFile(path)
}

func rejectDuplicateJSONKeys(data []byte) error {
	type frame struct {
		object, expectKey bool
		keys              map[string]struct{}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var stack []frame
	consume := func() {
		if len(stack) > 0 && stack[len(stack)-1].object && !stack[len(stack)-1].expectKey {
			stack[len(stack)-1].expectKey = true
		}
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if delimiter, ok := token.(json.Delim); ok {
			switch delimiter {
			case '{':
				consume()
				stack = append(stack, frame{object: true, expectKey: true, keys: map[string]struct{}{}})
			case '[':
				consume()
				stack = append(stack, frame{})
			case '}', ']':
				if len(stack) == 0 {
					return errors.New("invalid JSON")
				}
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if len(stack) > 0 && stack[len(stack)-1].object && stack[len(stack)-1].expectKey {
			key, ok := token.(string)
			if !ok {
				return errors.New("invalid JSON key")
			}
			if _, found := stack[len(stack)-1].keys[key]; found {
				return errors.New("duplicate JSON key")
			}
			stack[len(stack)-1].keys[key] = struct{}{}
			stack[len(stack)-1].expectKey = false
			continue
		}
		consume()
	}
}

func requireEOF(decoder *json.Decoder) error {
	var value any
	if err := decoder.Decode(&value); err != io.EOF {
		return errors.New("trailing JSON")
	}
	return nil
}

func semanticJSONEqual(left, right []byte) bool {
	var leftValue, rightValue any
	if json.Unmarshal(left, &leftValue) != nil || json.Unmarshal(right, &rightValue) != nil {
		return false
	}
	leftEncoded, leftErr := json.Marshal(leftValue)
	rightEncoded, rightErr := json.Marshal(rightValue)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftEncoded, rightEncoded)
}

func containsPermitMarkCommand(value []byte) bool {
	var decoded any
	if json.Unmarshal(value, &decoded) != nil {
		return false
	}
	var visit func(any) bool
	visit = func(current any) bool {
		switch typed := current.(type) {
		case map[string]any:
			if command, ok := typed["command"].(string); ok {
				normalized := strings.TrimSuffix(strings.ReplaceAll(command, "\\", "/"), ".exe")
				if normalized == "permitmark" || strings.HasSuffix(normalized, "/permitmark") || normalized == "proofmark" || strings.HasSuffix(normalized, "/proofmark") {
					return true
				}
			}
			for _, child := range typed {
				if visit(child) {
					return true
				}
			}
		case []any:
			for _, child := range typed {
				if visit(child) {
					return true
				}
			}
		}
		return false
	}
	return visit(decoded)
}
