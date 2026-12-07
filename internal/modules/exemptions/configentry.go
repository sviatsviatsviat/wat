package exemptions

// configEntry is one [[hooks.config]] table: a file that configures checks.
type configEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string
	// Compare is how the file's old and new text are compared for values that
	// went missing: compareQuoted compares quoted strings, compareLines
	// trimmed non-blank lines. Empty means compareQuoted.
	Compare string
	// Protect is an RE2 pattern that the removed values must match to count.
	// Empty counts every removed value, and the rule that flags an added
	// value near a skip list applies; a non-empty Protect switches that rule
	// off for the file.
	Protect string
}
