package setting

// Table is a parsed configuration table: a TOML decoder's value for a table,
// whose values have the shapes that decoding into a map[string]any yields:
// int64, float64, string, bool, []any, []map[string]any and map[string]any. A
// nil Table has no keys.
type Table map[string]any

// Doc is what Write returns for a settings value: the keys of one table with
// their one-line descriptions, ready to render as a configuration file. The
// zero Doc has no keys.
type Doc struct {
	// Entries are the keys written as "key = value", in the order Bind
	// declared them. An array of tables with no element is an entry whose
	// Value is an empty []any.
	Entries []Entry
	// Arrays are the arrays of tables with at least one element, in the order
	// Bind declared them. They come after Entries because a renderer writes
	// each as a [[table.key]] block for every element, which would otherwise
	// capture the keys that follow it.
	Arrays []Array
}

// Entry is one key of a Doc.
type Entry struct {
	// Key is the name of the key.
	Key string
	// Doc is the one-line description of the key. It is empty when the key has
	// none, and then nothing is written for it.
	Doc string
	// Value is the key's value: an int64, bool, string, []string or, for an
	// array of tables with no element, an empty []any. A []string is never
	// nil.
	Value any
}

// Array is an array of tables of a Doc.
type Array struct {
	// Key is the name of the key of the array.
	Key string
	// Doc is the one-line description of the array, written before its first
	// element. It is empty when the array has none.
	Doc string
	// Elems holds the keys of each element, in order. A key that is at its
	// default is left out of the element. It is not empty.
	Elems []Doc
}
