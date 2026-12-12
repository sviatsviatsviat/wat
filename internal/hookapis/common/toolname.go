package common

import "strings"

// Canonical tool names used by [NormalizeToolName] and hook.ToolCall.Name.
const (
	// ToolBash is the normalized name for shell execution tools.
	ToolBash = "bash"
	// ToolEdit is the normalized name for file edit tools.
	ToolEdit = "edit"
	// ToolWrite is the normalized name for file write tools.
	ToolWrite = "write"
	// ToolRead is the normalized name for file read tools.
	ToolRead      = "read"
	toolGlob      = "glob"
	toolGrep      = "grep"
	toolTask      = "task"
	toolWebFetch  = "web_fetch"
	toolWebSearch = "web_search"
	toolDelete    = "delete"
)

var toolAliases = map[string]string{
	// Claude Code
	"bash": ToolBash, "edit": ToolEdit, "write": ToolWrite, "read": ToolRead,
	"glob": toolGlob, "grep": toolGrep, "agent": toolTask, "task": toolTask,
	"webfetch": toolWebFetch, "websearch": toolWebSearch, "notebookedit": ToolEdit,
	// Copilot
	"powershell": ToolBash, "view": ToolRead, "create": ToolWrite, "web_fetch": toolWebFetch,
	// Cursor
	"shell": ToolBash, "delete": toolDelete,
}

// NormalizeToolName maps a native tool name to the canonical one. Only
// "mcp__server__tool" and "MCP:tool" count as MCP, not Copilot's camelCase
// names.
func NormalizeToolName(native string) (name string, mcp bool) {
	if server, tool, ok := splitMCPUnderscore(native); ok && server != "" && tool != "" {
		return native, true
	}
	if strings.HasPrefix(native, "MCP:") {
		if tool := strings.TrimPrefix(native, "MCP:"); tool != "" {
			return native, true
		}
	}
	if n, ok := toolAliases[strings.ToLower(native)]; ok {
		return n, false
	}
	return native, false
}

func splitMCPUnderscore(native string) (server, tool string, ok bool) {
	const prefix = "mcp__"
	if !strings.HasPrefix(native, prefix) {
		return "", "", false
	}
	rest := native[len(prefix):]
	server, tool, found := strings.Cut(rest, "__")
	if !found {
		return "", "", false
	}
	return server, tool, true
}
