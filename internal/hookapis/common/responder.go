package common

// Responder merges and encodes the responses that the hooks of one native event
// return. AddEvent builds it.
type Responder struct {
	// Fold merges out, a hook's non-nil response, into acc, the response so
	// far (nil at first). It reports whether to skip the remaining hooks.
	Fold func(acc, out any) (merged any, stop bool, err error)
	// Encode returns the stdout and exit code of acc, a result of Fold.
	Encode func(acc any) (stdout []byte, exit int, err error)
}
