package installcfg

import (
	"fmt"
	"strings"
	"unicode"
)

// WatHookCommand builds the shell command wat install writes for an agent event.
// Paths that contain whitespace or shell metacharacters are double-quoted with
// escapes so host shells invoke the installed binary literally.
func WatHookCommand(watAbs, agent, event string) string {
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
