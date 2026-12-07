package cohesion

// Limits say which units need a file of their own.
type Limits struct {
	// MinHelpers is the number of helper funcs from which a unit qualifies
	// whatever its size; at least 1.
	MinHelpers int
	// MinLines is the number of lines, of the head and its helper funcs
	// together and without doc comments, from which a unit with fewer helpers
	// than MinHelpers qualifies. A unit without a helper func never does.
	MinLines int
}
