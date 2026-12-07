package beforesubmitprompt

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type promptFields struct {
	cont        *bool
	userMessage string
}

func (f promptFields) response() output {
	return output{common.ResponseState[output, promptFields]{Fields: f}}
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
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f promptFields) MergeFields(b promptFields) (common.Output, []string, error) {
	var warnings []string
	cont := f.cont
	if cont != nil && !*cont {
		// continue:false is sticky
	} else if b.cont != nil {
		cont = b.cont
	}
	userMessage, w := common.TakeLastString("userMessage", f.userMessage, b.userMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	return promptFields{cont: cont, userMessage: userMessage}.response(), warnings, nil
}
