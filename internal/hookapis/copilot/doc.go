// Package copilot is the GitHub Copilot wire package: the identifiers shared by
// its native event packages and the agent's fail-closed exit code. Each native
// event that wat handles has its own package under hooks/, which defines the
// decoded Event with the fields wat reads and, for an event whose hooks answer,
// the builders and Output of the response. A hook returns a nil Output when it
// has no opinion, which writes nothing.
//
// The supported host wire is the Copilot hooks-reference PascalCase event
// names with snake_case JSON fields (flat stdout). Copilot CLI camelCase
// samples and VS Code agent-customization hookSpecificOutput are not this
// dialect.
//
// The events are SessionStart, SessionEnd, UserPromptSubmitted, PreToolUse,
// PostToolUse, PostToolUseFailure, SubagentStart, SubagentStop, AgentStop and
// PreCompact. Two Go names differ from the wire: UserPromptSubmitted is
// "UserPromptSubmit" and AgentStop is "Stop". Use a Target's Event, not the Go
// name, for config keys and --event values.
//
// A wire SubagentStop decodes as SubagentStop, with last_assistant_message. A
// wire Stop that names an agent (agent_name, agent_display_name) stays an
// AgentStop with IsSubagent true.
//
// Hook stdout JSON is encoded internally from Output as snake_case JSON with a
// process exit code. Payloads must include hook_event_name on the wire.
//
// Under Copilot cloud agent, PreToolUse "ask" is treated as deny and
// command-hook timeouts are fail-open.
// Host behavior: https://docs.github.com/en/copilot/reference/hooks-reference.
package copilot
