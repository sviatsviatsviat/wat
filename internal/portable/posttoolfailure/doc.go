// Package posttoolfailure is the portable PostToolFailure hook: a module lists
// a Hook and wat runs it for Claude Code PostToolUseFailure, GitHub Copilot
// PostToolUseFailure and Cursor postToolUseFailure.
//
// Run receives the normalized Event (Envelope, Tool and Result with the
// failure) and may inject recovery guidance with Context. A nil Result means no
// opinion. Cursor documents no output for postToolUseFailure, so a Result is
// discarded there and the hook only observes.
package posttoolfailure
