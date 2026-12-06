// Package copilot is the GitHub Copilot wire package: the identifiers shared by
// its native event packages and the agent's fail-closed exit code. Each native
// event has its own package under hooks/, which defines the decoded Event, its
// Target (the agent, native event name and decoder wat dispatches with), the
// Hook type a module lists, and the builders and Output of the response. A hook
// returns a nil Output when it has no opinion, which writes nothing.
//
// The supported host wire is the Copilot hooks-reference PascalCase event
// names with snake_case JSON fields (flat stdout). Copilot CLI camelCase
// samples and VS Code agent-customization hookSpecificOutput are not this
// dialect.
//
// The events are SessionStart, SessionEnd, UserPromptSubmitted,
// UserPromptTransformed, PreToolUse, PostToolUse, PostToolUseFailure,
// PermissionRequest, SubagentStart, SubagentStop, AgentStop, PreCompact,
// Notification and ErrorOccurred. SessionEnd, UserPromptSubmitted, PreCompact
// and ErrorOccurred are observe-only: their hooks return only an error. Two Go
// names differ from the wire: UserPromptSubmitted is "UserPromptSubmit" and
// AgentStop is "Stop". Use a Target's Event, not the Go name, for config keys
// and --event values.
//
// A wire SubagentStop decodes as SubagentStop, with last_assistant_message,
// FollowUp and ModifiedResponse. A wire Stop that names an agent (agent_name,
// agent_display_name) stays an AgentStop with IsSubagent true, and offers only
// FollowUp.
//
// Hook stdout JSON is encoded internally from Output (sealed; only the event
// packages implement it) as snake_case JSON with a process exit code. Payloads must
// include hook_event_name on the wire.
//
// The permissionrequest SoftDeny builder is a soft deny (behavior "deny", exit 0), not a user
// confirmation prompt: Copilot's permissionRequest schema accepts only allow or
// deny. Prefer Deny to block, or Noop/nil to fall through to the host permission
// UI. Under Copilot cloud agent, permissionRequest is inert (use PreToolUse);
// PreToolUse "ask" is treated as deny; command-hook timeouts are fail-open.
// Host behavior: https://docs.github.com/en/copilot/reference/hooks-reference.
package copilot
