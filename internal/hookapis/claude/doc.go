// Package claude is the Claude Code wire package: what its native event
// packages under hooks/ share, and the fail-closed exit code. The events are
// PreToolUse, SubagentStop and Stop. A nil Output writes nothing. A response
// exits 0, as Claude applies JSON only then, and a hook error exits 1, which
// fails open.
//
// Host behavior: https://code.claude.com/docs/en/hooks.md and
// https://code.claude.com/docs/en/hooks-guide.
package claude
