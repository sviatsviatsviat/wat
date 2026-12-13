package common

import (
	"fmt"
	"strings"
	"unicode"
)

// WatHookCommand returns the wat hook command line for agent's event, running
// the executable at watAbs. The agent's HookConfig writes it, and may wrap it.
func WatHookCommand(watAbs, agent, event string) string {
	// The path is quoted so that host shells invoke the binary literally.
	return fmt.Sprintf("%s %s --agent %s --event %s", quoteShellArg(watAbs), hookCommand, agent, event)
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
