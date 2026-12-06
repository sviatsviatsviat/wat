package event

import "github.com/sviatsviatsviat/wat/internal/hookkit"

// Common holds output fields shared across Claude Code hook responses.
type Common struct {
	Cont             *bool
	StopReason       string
	SuppressOutput   bool
	SystemMessage    string
	TerminalSequence string
}

// CommonSetters exposes fluent updates to Claude's shared response fields.
// Each method returns a copy of the complete response O.
type CommonSetters[F, O any] interface {
	commonResponse() (Common, F)
	// WithContinue controls whether Claude continues the session.
	WithContinue(bool) O
	// WithStopReason explains why the session stopped.
	WithStopReason(string) O
	// WithSuppressOutput suppresses the hook's stdout when true.
	WithSuppressOutput(bool) O
	// WithSystemMessage sets a user-visible message.
	WithSystemMessage(string) O
	// WithTerminalSequence sets Claude's allowlisted OSC terminal sequence.
	WithTerminalSequence(string) O
}

// CommonState implements shared setters, encoding, and merge dispatch for
// Claude responses. T is the concrete response type and F supplies the
// event-specific behavior.
type CommonState[T interface{ commonResponse() (Common, F) }, F interface {
	WithCommon(Common) O
	EncodeCommon(Common) ([]byte, int, error)
	MergeFields(F, Common, []string) (hookkit.Output, []string, error)
}, O hookkit.Output] struct {
	Common
	// Fields holds the original event-specific values during a common update.
	Fields F
}

// NewResponse builds the concrete response T with its common and event
// fields. T embeds the shared state used by its fluent methods.
func NewResponse[T interface {
	~struct{ CommonState[T, F, O] }
	commonResponse() (Common, F)
}, F interface {
	WithCommon(Common) O
	EncodeCommon(Common) ([]byte, int, error)
	MergeFields(F, Common, []string) (hookkit.Output, []string, error)
}, O hookkit.Output](common Common, fields F) T {
	return T{CommonState[T, F, O]{Common: common, Fields: fields}}
}

func (s CommonState[T, F, O]) commonResponse() (Common, F) { return s.Common, s.Fields }

// Encode delegates native rendering to the event fields.
func (s CommonState[T, F, O]) Encode() ([]byte, int, error) {
	return s.Fields.EncodeCommon(s.Common)
}

// Merge checks the response type, folds the Claude common fields, and then
// merges the event-specific fields. Different response types return an error.
func (s CommonState[T, F, O]) Merge(other hookkit.Output) (hookkit.Output, []string, error) {
	peer, ok := other.(T)
	if !ok {
		return nil, nil, hookkit.ErrMergeType(peer, other)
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

// IsZero reports whether this hook response is empty.
func (c Common) IsZero() bool {
	return c.Cont == nil && c.StopReason == "" && !c.SuppressOutput &&
		c.SystemMessage == "" && c.TerminalSequence == ""
}

// WithContinue sets whether Claude should continue the session.
// Pass false to stop Claude entirely.
func (c Common) WithContinue(v bool) Common {
	c.Cont = &v
	return c
}

// WithStopReason explains why the session was stopped.
func (c Common) WithStopReason(reason string) Common {
	c.StopReason = reason
	return c
}

// WithSuppressOutput suppresses hook stdout when true.
func (c Common) WithSuppressOutput(v bool) Common {
	c.SuppressOutput = v
	return c
}

// WithSystemMessage sets a user-visible system message.
func (c Common) WithSystemMessage(msg string) Common {
	c.SystemMessage = msg
	return c
}

// WithTerminalSequence sets an OSC terminal sequence (allowlisted).
func (c Common) WithTerminalSequence(seq string) Common {
	c.TerminalSequence = seq
	return c
}

// Merge combines other into this shared fields set.
func (c Common) Merge(other Common) (Common, []string) {
	var warnings []string
	out := c

	// continue:false is sticky; otherwise last non-nil wins.
	if c.Cont != nil && !*c.Cont {
		out.Cont = c.Cont
		if other.Cont != nil && !*other.Cont {
			sr, w := hookkit.TakeLastString("stopReason", c.StopReason, other.StopReason)
			out.StopReason = sr
			if w != "" {
				warnings = append(warnings, w)
			}
		} else {
			out.StopReason = c.StopReason
		}
	} else if other.Cont != nil {
		if c.Cont != nil {
			warnings = append(warnings, hookkit.OverwriteWarning("continue"))
		}
		out.Cont = other.Cont
		if !*other.Cont {
			out.StopReason = other.StopReason
		} else {
			sr, w := hookkit.TakeLastString("stopReason", c.StopReason, other.StopReason)
			out.StopReason = sr
			if w != "" {
				warnings = append(warnings, w)
			}
		}
	} else {
		sr, w := hookkit.TakeLastString("stopReason", c.StopReason, other.StopReason)
		out.StopReason = sr
		if w != "" {
			warnings = append(warnings, w)
		}
	}

	out.SuppressOutput = c.SuppressOutput || other.SuppressOutput

	sm, w := hookkit.TakeLastString("systemMessage", c.SystemMessage, other.SystemMessage)
	out.SystemMessage = sm
	if w != "" {
		warnings = append(warnings, w)
	}
	ts, w := hookkit.TakeLastString("terminalSequence", c.TerminalSequence, other.TerminalSequence)
	out.TerminalSequence = ts
	if w != "" {
		warnings = append(warnings, w)
	}
	return out, warnings
}

// Stop reports whether remaining handlers should be skipped.
func (c Common) Stop() bool {
	return c.Cont != nil && !*c.Cont
}

// ApplyCommon writes shared response fields into top.
func ApplyCommon(top map[string]any, c Common) {
	if c.Cont != nil {
		top["continue"] = *c.Cont
		if !*c.Cont && c.StopReason != "" {
			top["stopReason"] = c.StopReason
		}
	}
	if c.SystemMessage != "" {
		top["systemMessage"] = c.SystemMessage
	}
	if c.SuppressOutput {
		top["suppressOutput"] = true
	}
	if c.TerminalSequence != "" {
		top["terminalSequence"] = c.TerminalSequence
	}
}
