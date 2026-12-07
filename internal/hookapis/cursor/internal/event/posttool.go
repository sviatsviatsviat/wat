package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// PostToolOutput is the response for post-tool events that accept host JSON.
// Construct via PostToolContext and WithUpdatedMCPOutput. A nil value is a no-op.
//
// Cursor applies updated_mcp_tool_output and additional_context on generic
// postToolUse. Dedicated afterMCPExecution is observe-only and does not honor
// these fields.
type PostToolOutput interface {
	common.Output
	isPostToolOutput()
	// WithUpdatedMCPOutput replaces MCP tool output when set.
	// Cursor honors this on postToolUse for MCP tools only.
	WithUpdatedMCPOutput(output any) PostToolOutput
}

// PostToolContext returns a context-injection-only PostTool result.
func PostToolContext(text string) PostToolOutput {
	return postToolOutputFields{additionalContext: text}.response()
}
