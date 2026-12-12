package shared

import (
	"encoding/json"
	"strings"
)

const flatCommandType = "command"

// FlatCommandHandler is the command field shape shared by copilot and cursor hooks.json handlers.
type FlatCommandHandler struct {
	// Type is the handler kind; empty or command for shell commands.
	Type string `json:"type,omitempty"`
	// Command is the shell command for command-type handlers.
	Command string `json:"command,omitempty"`
	// Cwd is the directory a Copilot command runs in, relative to the
	// repository root or absolute; Cursor handlers have none.
	// https://docs.github.com/en/copilot/reference/hooks-configuration
	Cwd string `json:"cwd,omitempty"`
}

// ParseHandler decodes native handler JSON into T.
func ParseHandler[T any](raw json.RawMessage) (T, error) {
	var h T
	if len(raw) == 0 {
		return h, nil
	}
	err := json.Unmarshal(raw, &h)
	return h, err
}

// ParseFlatCommand decodes copilot or cursor flat handler JSON and returns the command
// when type is empty or command.
func ParseFlatCommand(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return "", false
	}
	h, err := ParseHandler[FlatCommandHandler](raw)
	if err != nil {
		return "", false
	}
	if h.Type != "" && h.Type != flatCommandType {
		return "", false
	}
	return h.Command, true
}
