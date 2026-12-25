package hooks

import "fmt"

// Responder merges and encodes the responses that the hooks of one native event
// return.
type Responder struct {
	// Fold merges out, a hook's non-nil response, into acc, the response so
	// far (nil at first).
	Fold func(acc, out any) (merged any, err error)
	// Encode returns the stdout and exit code of acc, a result of Fold.
	Encode func(acc any) (stdout []byte, exit int, err error)
}

// NewResponder returns the Responder for hooks that all return O. merge
// follows acc with out without mutating either.
func NewResponder[O any](merge func(acc, out O) O, encode func(O) (stdout []byte, exit int, err error)) Responder {
	return Responder{
		Fold: func(acc, out any) (any, error) {
			next, ok := out.(O)
			if !ok {
				var want O
				return nil, errMergeType(want, out)
			}
			if acc != nil {
				next = merge(acc.(O), next)
			}
			return next, nil
		},
		Encode: func(acc any) ([]byte, int, error) { return encode(acc.(O)) },
	}
}

func errMergeType(want, got any) error {
	return fmt.Errorf("merge type mismatch: want %T, got %T", want, got)
}
