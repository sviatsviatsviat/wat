package commentchurn

// Finding is one comment change to justify. Path and Line are zero for the
// finding that lists package overviews.
type Finding struct {
	Path    string
	Line    int
	Message string
}
