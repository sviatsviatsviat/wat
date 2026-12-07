package ok

// Names has methods but is not a struct, so it is not a class and lives anywhere.
type Names []string

// Len returns the number of names.
func (n Names) Len() int { return len(n) }

// Alias is an alias, not a class.
type Alias = Widget

type (
	pair struct{ a, b int }
	kind int
)

// Plain has no methods.
type Plain struct{}
