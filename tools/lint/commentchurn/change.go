package commentchurn

// Change is one Go file before and after. Old is nil for an added file and New
// for a deleted one.
type Change struct {
	Path     string
	Old, New []byte
}
