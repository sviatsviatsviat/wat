package shared

import (
	"fmt"
	"strings"
	"unicode"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
)

const claudeRootPrefix = `cd "$CLAUDE_PROJECT_DIR" && `

// WatHookCommand returns the command line that wat install writes for agent's
// event, running the wat executable at watAbs.
func WatHookCommand(watAbs, agent, event string) string {
	// The path is quoted so that host shells invoke the binary literally.
	command := fmt.Sprintf("%s %s --agent %s --event %s", quoteShellArg(watAbs), hookCommand, agent, event)
	if agent == sdkclaude.Dialect {
		// Claude Code runs a hook in the session's current directory, which
		// follows cd: https://code.claude.com/docs/en/hooks
		return claudeRootPrefix + command
	}
	return command
}

func quoteShellArg(s string) string {
	if s == "" {
		return `""`
	}
	if !needsShellQuotes(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '"', '$', '`':
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	b.WriteByte('"')
	return b.String()
}

func needsShellQuotes(s string) bool {
	for _, r := range s {
		if unicode.IsSpace(r) {
			return true
		}
		switch r {
		case '"', '\'', '$', '`', '\\', ';', '|', '&', '(', ')', '<', '>', '*', '?', '[', ']', '{', '}', '~', '#', '!':
			return true
		}
	}
	return false
}
