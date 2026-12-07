// Package cursor is the Cursor wire package: the identifiers shared by its
// native event packages and the agent's fail-closed exit code. Each native
// event that wat handles has its own package under hooks/, which defines the
// decoded Event with the fields wat reads and, for an event whose hooks answer,
// its Output. Shared permission builders live in this package. A hook returns a
// nil Output when it has no opinion, which writes nothing.
//
// The events are PreToolUse, BeforeShellExecution, BeforeMCPExecution,
// BeforeReadFile, SubagentStop and Stop.
//
// BeforeShellExecution and BeforeMCPExecution enforce permission ask (user
// approval); preToolUse accepts permission ask without enforcing it.
// BeforeReadFile has no ask or agent_message: use
// DenyPermissionWithUserMessage, which denies with permission JSON and exit 0
// so Cursor applies the schema field. Hook errors exit 1 under Cursor's default
// fail-open policy; for security-critical BeforeMCPExecution gates, set
// failClosed: true in hooks.json so crash/timeout/invalid JSON blocks the tool.
// BeforeMCPExecution is deferred / not available for cloud agents, which do not
// load MCP hooks. Hook stdout JSON is encoded internally from Output. Payloads
// must include hook_event_name on the wire.
//
// Host behavior: https://cursor.com/docs/hooks.
package cursor
