package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *composition.Registry) {
	// Cursor runs project hooks from the project root:
	// https://cursor.com/docs/hooks
	config := common.FlatHookConfig{File: ".cursor/hooks.json"}.HookConfig()
	var events hooks.Events
	events.Add(PreToolUseTarget(), hooks.NewDecoder(Dialect, (*PreToolUseEvent).BindToolInput), permissionResponder())
	events.Add(BeforeShellExecutionTarget(), hooks.NewDecoder[BeforeShellExecutionEvent](Dialect, nil), permissionResponder())
	events.Add(BeforeMCPExecutionTarget(), hooks.NewDecoder(Dialect, (*BeforeMCPExecutionEvent).BindToolInput), permissionResponder())
	events.Add(BeforeReadFileTarget(), hooks.NewDecoder[BeforeReadFileEvent](Dialect, nil), permissionResponder())
	events.Add(PostToolUse.Target(), hooks.NewDecoder(Dialect, (*PostToolUseEvent).BindToolInput), common.ReasonResponder(encodeAdditionalContext))
	events.Add(Stop.Target(), hooks.NewDecoder[StopEvent](Dialect, nil), common.ReasonResponder[StopEvent](encodeFollowUpMessage))
	events.Add(SubagentStop.Target(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), common.ReasonResponder[SubagentStopEvent](encodeFollowUpMessage))
	// A runner failure exits 2, which makes Cursor deny: exit 2 blocks
	// permission-gating events, whereas exit 1 is fail-open. See
	// https://cursor.com/docs/hooks.
	const failClosedExit = 2
	r.Register(Dialect, config, failClosedExit, nil, events.Decoders, events.Responders)
}

func permissionResponder() hooks.Responder {
	// The strictest decision wins, and the run ends at a denial.
	return hooks.NewResponder(mergePermissionOutputs, stopsAtDenial, encodePermissionOutput)
}
