package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ResponseFields is the event-specific half of a Claude response that
// CommonState delegates to. F is the implementing type itself and O the
// response a fluent update returns.
type ResponseFields[F, O any] interface {
	// WithCommon returns the complete response with its common fields replaced.
	WithCommon(Common) O
	// EncodeCommon renders the response with the given common fields.
	EncodeCommon(Common) ([]byte, int, error)
	// MergeFields folds the fields of another response of the same type, with
	// the already merged common fields and their warnings.
	MergeFields(F, Common, []string) (common.Output, []string, error)
}
