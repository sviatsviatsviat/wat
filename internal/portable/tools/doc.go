// Package tools provides canonical tool input schemas bound on normalized ToolCall values.
//
// Event fields of type [Input] expose typed access via AsBash, AsWrite, and related methods.
//
// A ToolCall's Name is one of the Tool* constants when the agent's tool name
// is a known alias of it (Bash, Shell and powershell are ToolBash, for
// example), and the agent's own name unchanged otherwise; Native always keeps
// the agent's name. MCP tools named mcp__<server>__<tool> (Claude, Copilot) or
// MCP:<tool> (Cursor), or reported by a dedicated MCP event, have MCP set.
// Cursor's dedicated shell, read and edit events carry no tool name, so wat
// names those calls ToolBash, ToolRead and ToolEdit, and its MCP events use the
// MCP tool's name; Native may then be the event name. Use Native and the event
// envelope's Name when the exact host identity matters.
package tools
