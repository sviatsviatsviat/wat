package common

// ResponseState provides encoding and merge for a native response T. F
// implements the event's wire and merge rules.
type ResponseState[T interface{ responseFields() F }, F interface {
	EncodeFields() ([]byte, int, error)
	MergeFields(F) T
}] struct {
	// Fields holds the payload fields of this response.
	Fields F
}

func (s ResponseState[T, F]) responseFields() F { return s.Fields }

// Encode delegates to the event's field encoder.
func (s ResponseState[T, F]) Encode() ([]byte, int, error) { return s.Fields.EncodeFields() }

// Merge returns a new T that merges both, leaving the receiver and other
// unchanged.
func (s ResponseState[T, F]) Merge(other T) T {
	return s.Fields.MergeFields(other.responseFields())
}
