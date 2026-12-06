package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Output is the response for preCompact events.
// Construct via the builders in this package. A nil value is a no-op.
type Output interface {
	hookkit.Output
	isOutput()
}

type output struct {
	hookkit.ResponseState[output, compactionFields]
}

type compactionFields struct {
	userMessage string
}

func (f compactionFields) response() output {
	return output{hookkit.ResponseState[output, compactionFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.userMessage == ""
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f compactionFields) EncodeFields() ([]byte, int, error) {
	if f.userMessage == "" {
		return nil, 0, nil
	}
	out := map[string]any{"user_message": f.userMessage}
	return hookkit.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f compactionFields) MergeFields(b compactionFields) (hookkit.Output, []string, error) {
	var warnings []string
	userMessage, w := hookkit.TakeLastString("userMessage", f.userMessage, b.userMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	return compactionFields{userMessage: userMessage}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}
