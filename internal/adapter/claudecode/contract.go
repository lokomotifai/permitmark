// Package claudecode implements the version-pinned Claude Code hook wire contract.
package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
)

const MaxInputBytes = 1 << 20

type EventName string

const (
	PreToolUse         EventName = "PreToolUse"
	PostToolUse        EventName = "PostToolUse"
	PostToolUseFailure EventName = "PostToolUseFailure"
)

type Input struct {
	SessionID      string        `json:"session_id"`
	TranscriptPath string        `json:"transcript_path"`
	CWD            string        `json:"cwd"`
	PromptID       string        `json:"prompt_id"`
	PermissionMode string        `json:"permission_mode"`
	Effort         *Effort       `json:"effort,omitempty"`
	HookEventName  EventName     `json:"hook_event_name"`
	ToolName       string        `json:"tool_name"`
	ToolInput      BashInput     `json:"tool_input"`
	ToolResponse   *BashResponse `json:"tool_response,omitempty"`
	ToolUseID      string        `json:"tool_use_id"`
	DurationMS     *int64        `json:"duration_ms,omitempty"`
	Error          string        `json:"error,omitempty"`
	IsInterrupt    *bool         `json:"is_interrupt,omitempty"`
}

type Effort struct {
	Level string `json:"level"`
}

type BashInput struct {
	Command         string `json:"command"`
	Description     string `json:"description,omitempty"`
	Timeout         *int64 `json:"timeout,omitempty"`
	RunInBackground *bool  `json:"run_in_background,omitempty"`
}

type BashResponse struct {
	Stdout              string `json:"stdout"`
	Stderr              string `json:"stderr"`
	Interrupted         *bool  `json:"interrupted"`
	IsImage             *bool  `json:"isImage"`
	NoOutputExpected    *bool  `json:"noOutputExpected"`
	PersistedOutputPath string `json:"persistedOutputPath,omitempty"`
	PersistedOutputSize *int64 `json:"persistedOutputSize,omitempty"`
}

type Decision string

const (
	Allow Decision = "allow"
	Ask   Decision = "ask"
	Deny  Decision = "deny"
)

type preOutput struct {
	HookSpecificOutput preSpecific `json:"hookSpecificOutput"`
}

type preSpecific struct {
	HookEventName            EventName  `json:"hookEventName"`
	PermissionDecision       Decision   `json:"permissionDecision"`
	PermissionDecisionReason string     `json:"permissionDecisionReason"`
	UpdatedInput             *BashInput `json:"updatedInput,omitempty"`
}

type postOutput struct {
	HookSpecificOutput postSpecific `json:"hookSpecificOutput"`
}

type postSpecific struct {
	HookEventName     EventName    `json:"hookEventName"`
	UpdatedToolOutput BashResponse `json:"updatedToolOutput"`
}

func DecodeInput(raw []byte) (Input, error) {
	if len(raw) == 0 || len(raw) > MaxInputBytes {
		return Input{}, errors.New("unsupported Claude Code hook contract: input size")
	}
	if err := rejectDuplicateKeysAndExtraDocument(raw); err != nil {
		return Input{}, fmt.Errorf("unsupported Claude Code hook contract: %w", err)
	}

	var input Input
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return Input{}, fmt.Errorf("unsupported Claude Code hook contract: %w", err)
	}
	if err := validateInput(input); err != nil {
		return Input{}, fmt.Errorf("unsupported Claude Code hook contract: %w", err)
	}
	return input, nil
}

func EncodePreDecision(decision Decision, reason string, updated *BashInput) ([]byte, error) {
	if decision != Allow && decision != Ask && decision != Deny {
		return nil, errors.New("unsupported pre-tool decision")
	}
	if !validDisplayReason(reason) {
		return nil, errors.New("decision reason is required")
	}
	if decision == Deny && updated != nil {
		return nil, errors.New("deny must not contain updated input")
	}
	if decision != Deny && (updated == nil || updated.Command == "") {
		return nil, errors.New("allow and ask require updated input")
	}
	return encodeSingle(preOutput{HookSpecificOutput: preSpecific{
		HookEventName:            PreToolUse,
		PermissionDecision:       decision,
		PermissionDecisionReason: reason,
		UpdatedInput:             updated,
	}})
}

func TicketCommand(ticketID string) (string, error) {
	identifier, err := core.ParseExecutionID(ticketID)
	if err != nil {
		return "", err
	}
	return "permitmark __exec --ticket " + identifier.String(), nil
}

func ParseTicketCommand(command string) (string, error) {
	const prefix = "permitmark __exec --ticket "
	if !strings.HasPrefix(command, prefix) || strings.TrimSpace(command) != command || strings.ContainsAny(command, "\t\r\n") {
		return "", errors.New("unsupported PermitMark ticket command")
	}
	identifier, err := core.ParseExecutionID(strings.TrimPrefix(command, prefix))
	if err != nil {
		return "", errors.New("unsupported PermitMark ticket command")
	}
	return identifier.String(), nil
}

func WithCommand(input BashInput, command string) BashInput {
	input.Command = command
	return input
}

func EncodePostReplacement(replacement BashResponse) ([]byte, error) {
	if err := validateBashResponse(replacement); err != nil {
		return nil, err
	}
	return encodeSingle(postOutput{HookSpecificOutput: postSpecific{
		HookEventName:     PostToolUse,
		UpdatedToolOutput: replacement,
	}})
}

func validateInput(input Input) error {
	if !validMetadata(input.SessionID, 256) || !validLocalText(input.TranscriptPath, 4096) || !validLocalText(input.CWD, 4096) || !validMetadata(input.PromptID, 256) || !validMetadata(input.PermissionMode, 64) || !validMetadata(input.ToolUseID, 256) {
		return errors.New("required common field is absent")
	}
	if input.ToolName != "Bash" {
		return errors.New("unsupported tool")
	}
	if !validLocalText(input.ToolInput.Command, core.MaxCommandBytes) || len(input.ToolInput.Description) > 1024 || input.ToolInput.Description != "" && !validLocalText(input.ToolInput.Description, 1024) {
		return errors.New("bash command is absent")
	}
	if input.ToolInput.Timeout != nil && (*input.ToolInput.Timeout < 1 || *input.ToolInput.Timeout > 86_400_000) {
		return errors.New("bash timeout is invalid")
	}
	switch input.HookEventName {
	case PreToolUse:
		if input.ToolResponse != nil || input.DurationMS != nil || input.Error != "" || input.IsInterrupt != nil {
			return errors.New("unexpected PreToolUse completion field")
		}
	case PostToolUse:
		if input.ToolResponse == nil || input.DurationMS == nil || input.Error != "" || input.IsInterrupt != nil {
			return errors.New("invalid PostToolUse completion fields")
		}
		if err := validateBashResponse(*input.ToolResponse); err != nil {
			return err
		}
	case PostToolUseFailure:
		if input.ToolResponse != nil || input.DurationMS == nil || input.Error == "" || input.IsInterrupt == nil {
			return errors.New("invalid PostToolUseFailure completion fields")
		}
	default:
		return errors.New("unsupported hook event")
	}
	return nil
}

func validateBashResponse(response BashResponse) error {
	if response.Interrupted == nil || response.IsImage == nil || response.NoOutputExpected == nil {
		return errors.New("bash response booleans are required")
	}
	if (response.PersistedOutputPath == "") != (response.PersistedOutputSize == nil) {
		return errors.New("persisted output path and size must appear together")
	}
	if response.PersistedOutputPath != "" && (!validLocalText(response.PersistedOutputPath, 4096) || *response.PersistedOutputSize < 0) {
		return errors.New("persisted output metadata is invalid")
	}
	return nil
}

func validDisplayReason(value string) bool {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < 1 || utf8.RuneCountInString(value) > 256 {
		return false
	}
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return false
		}
	}
	return true
}

func validMetadata(value string, maximum int) bool {
	if len(value) < 1 || len(value) > maximum {
		return false
	}
	for index := range len(value) {
		if value[index] < 0x20 || value[index] > 0x7e {
			return false
		}
	}
	return true
}

func validLocalText(value string, maximum int) bool {
	if len(value) < 1 || len(value) > maximum || !utf8.ValidString(value) {
		return false
	}
	for _, character := range value {
		if character == 0 || character == '\r' || character == '\n' {
			return false
		}
	}
	return true
}

func encodeSingle(value any) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func rejectDuplicateKeysAndExtraDocument(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := scanJSONValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("extra JSON document")
		}
		return err
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("object key is not a string")
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate JSON key %q", key)
			}
			seen[key] = struct{}{}
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim('}') {
			return errors.New("unterminated JSON object")
		}
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim(']') {
			return errors.New("unterminated JSON array")
		}
	default:
		return errors.New("unexpected JSON delimiter")
	}
	return nil
}
