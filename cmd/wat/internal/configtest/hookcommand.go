// Package configtest builds, for tests, the hook commands that wat install
// writes.
package configtest

import (
	"fmt"
	"strings"
)

// HookCommand returns the command a test expects wat install to write. watAbs
// must hold no quote, dollar sign or backtick.
func HookCommand(watAbs, agent, event string) string {
	if strings.ContainsAny(watAbs, " \t\n\\;|&()<>*?[]{}~#!") {
		watAbs = fmt.Sprintf(`"%s"`, strings.ReplaceAll(watAbs, `\`, `\\`))
	}
	command := fmt.Sprintf("%s hook --agent %s --event %s", watAbs, agent, event)
	if agent == "claude" {
		return `cd "$CLAUDE_PROJECT_DIR" && ` + command
	}
	return command
}
