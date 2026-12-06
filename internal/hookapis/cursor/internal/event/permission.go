package event

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// PermissionDecision is a permission verdict label on permission-gating events.
type PermissionDecision string

const (
	// DecisionAllow permits the action.
	DecisionAllow PermissionDecision = "allow"
	// DecisionDeny blocks the action.
	DecisionDeny PermissionDecision = "deny"
	// DecisionAsk escalates to the user.
	DecisionAsk PermissionDecision = "ask"
)

// PermissionOutput is the response for permission-gating events.
// Construct via the permission builders and With* methods. A nil value is a no-op.
type PermissionOutput interface {
	common.Output
	isPermissionOutput()
	// WithUserMessage sets a user-facing message.
	WithUserMessage(msg string) PermissionOutput
	// WithAgentMessage sets an agent-facing message.
	WithAgentMessage(msg string) PermissionOutput
	// WithUpdatedInput replaces tool arguments on preToolUse when set.
	WithUpdatedInput(input map[string]any) PermissionOutput
}

type permissionOutput struct {
	common.ResponseState[permissionOutput, permissionOutputFields]
}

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

func (permissionOutput) isPermissionOutput() {}

// IsZero reports whether this hook response is empty.
func (o permissionOutput) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.userMessage == "" && o.Fields.agentMessage == "" && o.Fields.updatedInput == nil
}

// WithUserMessage sets a user-facing message.
func (o permissionOutput) WithUserMessage(msg string) PermissionOutput {
	o.Fields.userMessage = msg
	return o
}

// WithAgentMessage sets an agent-facing message.
func (o permissionOutput) WithAgentMessage(msg string) PermissionOutput {
	o.Fields.agentMessage = msg
	return o
}

// WithUpdatedInput replaces tool arguments on preToolUse when set.
func (o permissionOutput) WithUpdatedInput(input map[string]any) PermissionOutput {
	o.Fields.updatedInput = input
	return o
}

// AllowPermission returns an allow verdict.
func AllowPermission() PermissionOutput {
	return permissionOutputFields{decision: DecisionAllow}.response()
}

// DenyPermission returns a deny verdict with an agent-facing message and
// PermissionDenyExit.
func DenyPermission(agentMessage string) PermissionOutput {
	return permissionOutputFields{decision: DecisionDeny, agentMessage: agentMessage}.response()
}

// AskPermission returns an ask verdict with an agent-facing message. Cursor
// enforces ask on beforeShellExecution and beforeMCPExecution; see those
// events' godoc for contrast with preToolUse and subagentStart.
func AskPermission(agentMessage string) PermissionOutput {
	return permissionOutputFields{decision: DecisionAsk, agentMessage: agentMessage}.response()
}

// NoopPermission returns an empty response (silent stdout), the base for
// chaining With* methods without a verdict.
func NoopPermission() PermissionOutput {
	return permissionOutput{}
}

// DenyPermissionUserMessage returns a deny verdict with a user-facing message
// and process exit 0. Cursor's subagentStart and beforeReadFile schemas apply
// permission from JSON and do not use agent_message; exit 2 would re-wrap
// stdout as the user message. Encoding omits chained agent_message /
// updated_input.
func DenyPermissionUserMessage(userMessage string) PermissionOutput {
	return permissionOutputFields{
		decision:        DecisionDeny,
		userMessage:     userMessage,
		denyExitZero:    true,
		userMessageOnly: true,
	}.response()
}

// PermissionOnlyAllow returns an allow verdict that encodes only permission.
// Cursor's beforeTabFileRead schema accepts allow|deny and no message fields.
func PermissionOnlyAllow() PermissionOutput {
	return permissionOutputFields{decision: DecisionAllow, permissionOnly: true}.response()
}

// PermissionOnlyDeny returns a deny verdict that encodes only permission with
// process exit 0. Cursor's beforeTabFileRead schema is allow|deny only; exit 0
// lets the host apply the JSON permission field (exit 2 would treat stdout as a
// raw deny message rather than schema JSON).
func PermissionOnlyDeny() PermissionOutput {
	return permissionOutputFields{
		decision:       DecisionDeny,
		denyExitZero:   true,
		permissionOnly: true,
	}.response()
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

// Stop reports whether remaining handlers should be skipped.
func (o permissionOutput) Stop() bool {
	return o.Fields.decision == DecisionDeny
}
