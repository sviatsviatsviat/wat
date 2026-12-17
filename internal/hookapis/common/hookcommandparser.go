package common

// HookCommandParser parses an installed command. It reports false when the
// command does not run wat hook with its flags.
type HookCommandParser func(command string) (HookCommand, bool)
