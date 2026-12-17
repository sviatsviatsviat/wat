package common

import "fmt"

// Responder merges and encodes the responses that the hooks of one native event
// return. NewResponder builds it.
type Responder struct {
	// Fold merges out, a hook's non-nil response, into acc, the response so
	// far (nil at first). It reports whether to skip the remaining hooks.
	Fold func(acc, out any) (merged any, stop bool, err error)
	// Encode returns the stdout and exit code of acc, a result of Fold.
	Encode func(acc any) (stdout []byte, exit int, err error)
}

// NewResponder returns the Responder for hooks that all return O. merge
// follows acc with out without mutating either; a nil stop never ends the run.
func NewResponder[O any](merge func(acc, out O) O, stop func(O) bool, encode func(O) (stdout []byte, exit int, err error)) Responder {
	return Responder{
		Fold: func(acc, out any) (any, bool, error) {
			next, ok := out.(O)
			if !ok {
				var want O
				return nil, false, errMergeType(want, out)
			}
			if acc != nil {
				next = merge(acc.(O), next)
			}
			return next, stop != nil && stop(next), nil
		},
		Encode: func(acc any) ([]byte, int, error) { return encode(acc.(O)) },
	}
}

func errMergeType(want, got any) error {
	return fmt.Errorf("merge type mismatch: want %T, got %T", want, got)
}
