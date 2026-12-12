package cohesion

// Limits say which units need a file of their own.
type Limits struct {
	// MinHelpers is the number of helper funcs from which a unit qualifies
	// whatever its size; at least 1.
	MinHelpers int
	// MinLines is the line count of the head and helpers, without comments,
	// that qualifies a unit with fewer than MinHelpers helpers.
	MinLines int
}
