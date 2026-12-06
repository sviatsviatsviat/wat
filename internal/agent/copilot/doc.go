// Package copilot is the GitHub Copilot hook SDK. wat's built-in modules
// register typed handlers with UseHooks and list the chain in their Hooks;
// wat hook passes the chains of the enabled modules to run.Dispatch from
// github.com/sviatsviatsviat/wat/internal/run.
//
// The supported host wire is the Copilot hooks-reference PascalCase event
// names with snake_case JSON fields (flat stdout). Copilot CLI camelCase
// samples and VS Code agent-customization hookSpecificOutput are not this
// dialect.
//
// # Registration
//
// UseHooks returns a registrar with the methods SessionStart, SessionEnd,
// UserPromptSubmitted, UserPromptTransformed, PreToolUse, PostToolUse,
// PostToolUseFailure, PermissionRequest, SubagentStart, SubagentStop,
// AgentStop, PreCompact, Notification and ErrorOccurred. SessionEnd,
// UserPromptSubmitted, PreCompact and ErrorOccurred are observe-only: their
// handlers return only an error. Two Go names differ from the wire:
// UserPromptSubmitted is "UserPromptSubmit" and AgentStop is "Stop". Use the
// Event* constant values, not the Go names, for config keys, --event hints and
// fixtures.
//
// A wire SubagentStop decodes as SubagentStop, with last_assistant_message,
// FollowUp and ModifiedResponse. A wire Stop that names an agent (agent_name,
// agent_display_name) stays an AgentStop with IsSubagent true, and offers only
// FollowUp.
//
// Hook stdout JSON is encoded internally from Output (sealed; only this package
// implements it) as snake_case JSON with a process exit code. Payloads must
// include hook_event_name on the wire.
//
// PermissionRequestResults.SoftDeny is a soft deny (behavior "deny", exit 0), not a user
// confirmation prompt: Copilot's permissionRequest schema accepts only allow or
// deny. Prefer Deny to block, or Noop/nil to fall through to the host permission
// UI. Under Copilot cloud agent, permissionRequest is inert (use PreToolUse);
// PreToolUse "ask" is treated as deny; command-hook timeouts are fail-open.
// Host behavior: https://docs.github.com/en/copilot/reference/hooks-reference.
//
// Tool input on PreToolUse and related events is typed as [Input] with AsBash,
// AsCreate, AsEdit, AsView, AsGlob, AsGrep, AsWebFetch, AsWebSearch, AsTask,
// AsAskUser, AsUpdateTodo, and related Tool* name constants in this package.
// Accessors accept runtime names and Claude-format names used on PascalCase
// PreToolUse payloads (for example Bash, Edit, Glob).
//
// Example:
//
//	run.Dispatch(ctx, copilot.Dialect, "PreToolUse", in, out, errw,
//	    copilot.UseHooks().PreToolUse(func(ctx context.Context, hook copilot.PreToolUse, r copilot.PreToolResults) (copilot.PreToolOutput, error) {
//	        if hook.NativeToolName() == "bash" {
//	            return r.Deny("blocked"), nil
//	        }
//	        return r.Noop(), nil
//	    }),
//	)
//
// See ExampleUseHooks in example_test.go for a runnable example.
package copilot
