package permissionrequest

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

type permissionRequestFields struct {
	behavior         string
	message          string
	interrupt        bool
	suppressWarnExit bool
}

func (f permissionRequestFields) response() output {
	return output{common.ResponseState[output, permissionRequestFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f permissionRequestFields) EncodeFields() ([]byte, int, error) {
	if f.behavior == "" && f.message == "" && !f.interrupt {
		return nil, 0, nil
	}
	out := map[string]any{}
	if f.behavior != "" {
		out["behavior"] = f.behavior
	}
	if f.message != "" {
		out["message"] = f.message
	}
	if f.interrupt {
		out["interrupt"] = true
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil, 0, err
	}
	exitCode := 0
	if f.behavior == behaviorDeny && !f.suppressWarnExit {
		exitCode = event.WarnExit
	}
	return b, exitCode, err
}

// MergeFields folds the response fields for this event.
func (f permissionRequestFields) MergeFields(b permissionRequestFields) (common.Output, []string, error) {
	behavior, message := common.MergeRankedString(
		f.behavior, f.message,
		b.behavior, b.message,
		common.PermissionRankString,
	)
	oHardDeny := f.behavior == behaviorDeny && !f.suppressWarnExit
	bHardDeny := b.behavior == behaviorDeny && !b.suppressWarnExit
	suppressWarnExit := false
	if behavior == behaviorDeny && !oHardDeny && !bHardDeny {
		suppressWarnExit = f.suppressWarnExit || b.suppressWarnExit
	}
	return permissionRequestFields{
		behavior:         behavior,
		message:          message,
		interrupt:        f.interrupt || b.interrupt,
		suppressWarnExit: suppressWarnExit,
	}.response(), nil, nil
}
