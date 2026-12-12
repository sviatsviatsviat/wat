package dialect

import (
	"fmt"
	"strings"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

// Parse parses a dialect name from a CLI flag or config value.
// It accepts "claude", "claude-code", "claudecode", "copilot", "github-copilot",
// "gh", and "cursor". Unknown or empty strings return "".
func Parse(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "claude", "claude-code", "claudecode":
		return sdkclaude.Dialect
	case "copilot", "github-copilot", "gh":
		return sdkcopilot.Dialect
	case "cursor":
		return sdkcursor.Dialect
	default:
		return ""
	}
}

// Validate reports whether agent is empty or a known dialect name.
func Validate(agent string) error {
	if agent == "" {
		return nil
	}
	if Parse(agent) == "" {
		return fmt.Errorf("unknown agent dialect %q (want claude, copilot, or cursor)", agent)
	}
	return nil
}

// FailClosedExit returns the exit code that makes agent deny when wat fails,
// or 1 for an unknown agent. It needs no registered hook.
func FailClosedExit(agent string) int {
	switch agent {
	case sdkclaude.Dialect:
		return sdkclaude.FailClosedExit
	case sdkcopilot.Dialect:
		return sdkcopilot.FailClosedExit
	case sdkcursor.Dialect:
		return sdkcursor.FailClosedExit
	default:
		return 1
	}
}
