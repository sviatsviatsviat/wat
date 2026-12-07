package event

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type permissionOutputFields struct {
	decision     PermissionDecision
	userMessage  string
	agentMessage string
	updatedInput map[string]any
	// denyExitZero, when true with DecisionDeny, encodes permission JSON with
	// process exit 0. Used for events such as subagentStart and beforeReadFile
	// where Cursor applies the JSON permission field and treats exit 2 as a
	// raw-stdout deny message.
	denyExitZero bool
	// permissionOnly, when true, encodes only the permission field. Used for
	// events such as beforeTabFileRead whose Cursor schema is allow|deny only.
	permissionOnly bool
	// userMessageOnly, when true, encodes permission and user_message only.
	// Used for events such as beforeReadFile and subagentStart whose Cursor
	// schemas reject agent_message / updated_input even if chained via With*.
	userMessageOnly bool
}

func (f permissionOutputFields) response() permissionOutput {
	return permissionOutput{common.ResponseState[permissionOutput, permissionOutputFields]{Fields: f}}
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f permissionOutputFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.decision != "" {
		out["permission"] = string(f.decision)
	}
	if !f.permissionOnly {
		f.encodeMessages(out)
	}
	if len(out) == 0 {
		return nil, 0, nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil, 0, err
	}
	exitCode := 0
	if f.decision == DecisionDeny && !f.denyExitZero {
		exitCode = PermissionDenyExit
	}
	return b, exitCode, nil
}

// encodeMessages adds the user and agent messages and the updated input to out;
// userMessageOnly keeps it to the user message.
func (f permissionOutputFields) encodeMessages(out map[string]any) {
	if f.userMessage != "" {
		out["user_message"] = f.userMessage
	}
	if f.userMessageOnly {
		return
	}
	if f.agentMessage != "" {
		out["agent_message"] = f.agentMessage
	}
	if f.updatedInput != nil {
		out["updated_input"] = f.updatedInput
	}
}

// MergeFields folds the response fields for this event.
func (f permissionOutputFields) MergeFields(b permissionOutputFields) (common.Output, []string, error) {
	var warnings []string
	decision, agentMessage := common.MergeRankedString(
		string(f.decision), f.agentMessage,
		string(b.decision), b.agentMessage,
		common.PermissionRankString,
	)
	userMessage, w := common.TakeLastString("userMessage", f.userMessage, b.userMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	updatedInput, w := common.TakeLastMap("updatedInput", f.updatedInput, b.updatedInput)
	if w != "" {
		warnings = append(warnings, w)
	}
	return permissionOutputFields{
		decision:        PermissionDecision(decision),
		userMessage:     userMessage,
		agentMessage:    agentMessage,
		updatedInput:    updatedInput,
		denyExitZero:    f.denyExitZero || b.denyExitZero,
		permissionOnly:  f.permissionOnly || b.permissionOnly,
		userMessageOnly: f.userMessageOnly || b.userMessageOnly,
	}.response(), warnings, nil
}
