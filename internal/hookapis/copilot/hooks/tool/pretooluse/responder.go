package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Responder joins the reasons of every hook's Output, as no verdict ends the
// run: the remaining hooks still run.
func Responder() hooks.Responder {
	return hooks.NewResponder(mergeToolPermissions, nil, encodeToolPermission)
}

func mergeToolPermissions(acc, out *Output) *Output {
	return &Output{reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeToolPermission(o *Output) ([]byte, int, error) {
	out := map[string]any{"permission_decision": "ask"}
	if o.reason != "" {
		out["permission_decision_reason"] = o.reason
	}
	return common.EncodeObject(out)
}
