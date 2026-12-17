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
	events.Add(StopTarget(), hooks.NewDecoder[StopEvent](Dialect, nil), stopResponder())
	events.Add(SubagentStopTarget(), hooks.NewDecoder[SubagentStopEvent](Dialect, nil), stopResponder())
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

func stopResponder() hooks.Responder {
	// Messages are joined, as a follow-up keeps the agent working: the remaining
	// hooks still run. It serves stop and subagentStop.
	return hooks.NewResponder(mergeFollowUpMessages, nil, encodeFollowUpMessage)
}
