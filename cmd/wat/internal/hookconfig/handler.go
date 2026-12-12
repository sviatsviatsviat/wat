package hookconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ReadFile decodes a native hook config file into dest. An absent file leaves
// dest unchanged. Read and parse errors include the config path.
func ReadFile(path string, dest any, read func(string) ([]byte, error)) error {
	data, err := read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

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

// MarshalHandler encodes h as native handler JSON.
func MarshalHandler[T any](h T) (json.RawMessage, error) {
	return json.Marshal(h)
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

// MarshalFlatCommand encodes a command-type flat handler as native JSON; an
// empty cwd is left out.
func MarshalFlatCommand(command, cwd string) (json.RawMessage, error) {
	return MarshalHandler(FlatCommandHandler{Type: flatCommandType, Command: command, Cwd: cwd})
}
