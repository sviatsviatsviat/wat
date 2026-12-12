package common

// ResponseState provides encoding and type-checked merge for a native response
// T. F implements the event's wire and merge rules.
type ResponseState[T interface{ responseFields() F }, F interface {
	EncodeFields() ([]byte, int, error)
	MergeFields(F) (Output, []string, error)
}] struct {
	// Fields holds the payload fields of this response.
	Fields F
}

func (s ResponseState[T, F]) responseFields() F { return s.Fields }

// Encode delegates to the event's field encoder.
func (s ResponseState[T, F]) Encode() ([]byte, int, error) { return s.Fields.EncodeFields() }

// Merge checks the concrete native response type before merging its fields.
func (s ResponseState[T, F]) Merge(other Output) (Output, []string, error) {
	peer, ok := other.(T)
	if !ok {
		return nil, nil, errMergeType(peer, other)
	}
	return s.Fields.MergeFields(peer.responseFields())
}
