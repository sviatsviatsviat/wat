package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// CommonState implements shared setters, encoding, and merge dispatch for
// Claude responses. T is the concrete response type and F supplies the
// event-specific behavior.
type CommonState[T interface{ commonResponse() (Common, F) }, F ResponseFields[F, O], O common.Output] struct {
	Common
	// Fields holds the original event-specific values during a common update.
	Fields F
}

func (s CommonState[T, F, O]) commonResponse() (Common, F) { return s.Common, s.Fields }

// Encode delegates native rendering to the event fields.
func (s CommonState[T, F, O]) Encode() ([]byte, int, error) {
	return s.Fields.EncodeCommon(s.Common)
}

// Merge checks the response type, folds the Claude common fields, and then
// merges the event-specific fields. Different response types return an error.
func (s CommonState[T, F, O]) Merge(other common.Output) (common.Output, []string, error) {
	peer, ok := other.(T)
	if !ok {
		return nil, nil, common.ErrMergeType(peer, other)
	}
	right, fields := peer.commonResponse()
	common, warnings := s.Common.Merge(right)
	return s.Fields.MergeFields(fields, common, warnings)
}

// WithContinue returns a copy that controls whether Claude continues.
func (s CommonState[T, F, O]) WithContinue(v bool) O {
	return s.Fields.WithCommon(s.Common.WithContinue(v))
}

// WithStopReason returns a copy with the given reason for stopping.
func (s CommonState[T, F, O]) WithStopReason(reason string) O {
	return s.Fields.WithCommon(s.Common.WithStopReason(reason))
}

// WithSuppressOutput returns a copy that suppresses hook stdout when v is true.
func (s CommonState[T, F, O]) WithSuppressOutput(v bool) O {
	return s.Fields.WithCommon(s.Common.WithSuppressOutput(v))
}

// WithSystemMessage returns a copy with the given user-visible message.
func (s CommonState[T, F, O]) WithSystemMessage(msg string) O {
	return s.Fields.WithCommon(s.Common.WithSystemMessage(msg))
}

// WithTerminalSequence returns a copy with the given OSC terminal sequence.
func (s CommonState[T, F, O]) WithTerminalSequence(seq string) O {
	return s.Fields.WithCommon(s.Common.WithTerminalSequence(seq))
}
