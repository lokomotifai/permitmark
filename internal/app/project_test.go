package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProjectInstallIsIdempotentAndPreservesUnrelatedContent(t *testing.T) {
	root := t.TempDir()
	settingsPath := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	settingsBefore := []byte("{\n  \"model\": \"sonnet\",\n  \"permissions\": {\"allow\": [\"Read\"]}\n}\n")
	claudeBefore := []byte("# Existing instructions\n\nKeep this paragraph byte-for-byte.\n")
	if err := os.WriteFile(settingsPath, settingsBefore, 0o600); err != nil {
		t.Fatal(err)
	}
	claudePath := filepath.Join(root, "CLAUDE.md")
	if err := os.WriteFile(claudePath, claudeBefore, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := installProjectFiles(root, "project", []string{"ZETA_SECRET", "ALPHA_SECRET"}); err != nil {
		t.Fatal(err)
	}
	firstSettings, _ := os.ReadFile(settingsPath)
	firstClaude, _ := os.ReadFile(claudePath)
	if _, err := installProjectFiles(root, "project", []string{"ZETA_SECRET", "ALPHA_SECRET"}); err != nil {
		t.Fatal(err)
	}
	secondSettings, _ := os.ReadFile(settingsPath)
	secondClaude, _ := os.ReadFile(claudePath)
	if !bytes.Equal(firstSettings, secondSettings) || !bytes.Equal(firstClaude, secondClaude) {
		t.Fatal("repeated installation was not byte-identical")
	}
	if !bytes.HasPrefix(firstClaude, claudeBefore) || bytes.Index(firstClaude, []byte("ALPHA_SECRET")) > bytes.Index(firstClaude, []byte("ZETA_SECRET")) {
		t.Fatalf("CLAUDE.md was not preserved and sorted: %q", firstClaude)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(firstSettings, &document); err != nil {
		t.Fatal(err)
	}
	if string(document["model"]) != `"sonnet"` || document["permissions"] == nil || document["hooks"] == nil {
		t.Fatalf("settings merge lost unrelated content: %s", firstSettings)
	}
	backup, err := os.ReadFile(settingsPath + ".permitmark.bak")
	if err != nil || !bytes.Equal(backup, settingsBefore) {
		t.Fatalf("settings backup mismatch: err=%v", err)
	}
}

func TestProjectInstallRejectsDuplicateAndConflictingHooks(t *testing.T) {
	for name, settings := range map[string]string{
		"duplicate": `{"model":"a","model":"b"}`,
		"conflict":  `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"permitmark","args":["other"]}]}]}}`,
		"legacy":    `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"proofmark","args":["hook","pre-tool-use"]}]}]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, ".claude", "settings.json")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(path)
			if _, err := installProjectFiles(root, "project", nil); err == nil {
				t.Fatal("unsafe settings unexpectedly accepted")
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(before, after) {
				t.Fatal("conflicting settings were modified")
			}
		})
	}
}

func TestProjectInstallRejectsLegacyClaudeBlock(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "CLAUDE.md")
	legacy := []byte("<!-- PROOFMARK:START -->\nlegacy\n<!-- PROOFMARK:END -->\n")
	if err := os.WriteFile(path, legacy, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := installProjectFiles(root, "project", nil); err == nil {
		t.Fatal("legacy Proofmark block unexpectedly accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, legacy) {
		t.Fatalf("legacy CLAUDE.md was modified: err=%v", err)
	}
}

func TestProjectInstallRollsBackFirstWriteWhenSecondFails(t *testing.T) {
	root := t.TempDir()
	plan, err := prepareProjectFiles(root, "project", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "CLAUDE.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := applyProjectFiles(&plan); err == nil {
		t.Fatal("expected CLAUDE.md replacement failure")
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", "settings.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("first project write was not rolled back: %v", err)
	}
}

func TestPermitMarkHookShapeMatchesContract(t *testing.T) {
	hooks := permitmarkHooks()
	if got := len(hooks); got != 3 {
		t.Fatalf("hook events=%d", got)
	}
	pre := hooks["PreToolUse"][0]
	commands, ok := pre["hooks"].([]map[string]any)
	if !ok || len(commands) != 1 {
		t.Fatalf("pre hook shape=%#v", pre)
	}
	if commands[0]["command"] != "permitmark" || !reflect.DeepEqual(commands[0]["args"], []string{"hook", "pre-tool-use"}) {
		t.Fatalf("pre hook is not exec-form: %#v", commands[0])
	}
}
