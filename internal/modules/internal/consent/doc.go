// Package consent is what the guard modules share: the hooks that make an agent
// ask the user before it suppresses a check, adds a dependency or changes an
// accepted record. A guard judges each Call before it runs and, with a Scan,
// the branch's changes before the agent finishes, which also catches shell
// writes and generated files.
package consent
