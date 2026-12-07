package cohesion

// Move names one declaration and the file it belongs in.
type Move struct {
	// Path is the file that declares it now, absolute.
	Path string
	// Offset is the byte offset of its name in that file.
	Offset int
	// Target is the base name of the file in the same directory it belongs in.
	Target string
	// WholeGroup moves the const or var group that holds it as one: a group
	// with a doc comment, or constants whose values come from their places.
	WholeGroup bool
}
