package sessionstart

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type sessionStartFields struct {
	env               map[string]string
	additionalContext string
}

func (f sessionStartFields) response() output {
	return output{common.ResponseState[output, sessionStartFields]{Fields: f}}
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f sessionStartFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if len(f.env) > 0 {
		out["env"] = f.env
	}
	if f.additionalContext != "" {
		out["additional_context"] = f.additionalContext
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f sessionStartFields) MergeFields(b sessionStartFields) (common.Output, []string, error) {
	var warnings []string
	env, w := common.TakeLastMap("env", f.env, b.env)
	if w != "" {
		warnings = append(warnings, w)
	}
	return sessionStartFields{
		env:               env,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), warnings, nil
}
