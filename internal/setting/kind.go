package setting

// kind is what one value type needs, besides its pointer, to be bound.
type kind[T any] struct {
	// want names the type in an error, as "an integer".
	want string
	// conv returns the value of a parsed raw value, or false when raw has the
	// wrong type.
	conv func(raw any) (T, bool)
	// same reports whether two values are equal.
	same func(a, b T) bool
	// copy returns a value that shares no memory with v.
	copy func(v T) T
	// value returns what a Doc entry holds for v.
	value func(v T) any
}
