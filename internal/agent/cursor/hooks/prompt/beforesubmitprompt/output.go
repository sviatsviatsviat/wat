package beforesubmitprompt

import (
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Output is the response for beforeSubmitPrompt events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
// Blocking is expressed as continue:false (optionally with user_message) and
// process exit 0; Cursor does not use exit 2 as the control channel for this event.
type Output interface {
	hookkit.Output
	isOutput()
	// WithContinue sets whether prompt submission should continue.
	WithContinue(v bool) Output
	// WithUserMessage sets a user-facing message when blocking.
	WithUserMessage(msg string) Output
}

type output struct {
	hookkit.ResponseState[output, promptFields]
}

type promptFields struct {
	cont        *bool
	userMessage string
}

func (f promptFields) response() output {
	return output{hookkit.ResponseState[output, promptFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.cont == nil && o.Fields.userMessage == ""
}

// WithContinue sets whether prompt submission should continue.
func (o output) WithContinue(v bool) Output {
	o.Fields.cont = &v
	return o
}

// WithUserMessage sets a user-facing message when blocking.
func (o output) WithUserMessage(msg string) Output {
	o.Fields.userMessage = msg
	return o
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f promptFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.cont != nil {
		out["continue"] = *f.cont
	}
	if f.userMessage != "" {
		out["user_message"] = f.userMessage
	}
	return hookkit.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f promptFields) MergeFields(b promptFields) (hookkit.Output, []string, error) {
	var warnings []string
	cont := f.cont
	if cont != nil && !*cont {
		// continue:false is sticky
	} else if b.cont != nil {
		cont = b.cont
	}
	userMessage, w := hookkit.TakeLastString("userMessage", f.userMessage, b.userMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	return promptFields{cont: cont, userMessage: userMessage}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Fields.cont != nil && !*o.Fields.cont
}
