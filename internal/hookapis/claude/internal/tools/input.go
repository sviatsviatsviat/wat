package tools

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a Claude Code hook event.
type Input struct {
	common.Input
}

// NewInput returns an Input bound to the native tool name and raw JSON.
// It panics if both tool and raw are empty.
func NewInput(tool string, raw json.RawMessage) Input {
	return Input{Input: common.NewInput(tool, raw)}
}

// AsAgent returns the Agent tool input when this payload is for Agent.
func (in Input) AsAgent() (AgentInput, bool) {
	return common.As[AgentInput](in.Input, ToolAgent)
}

// AsAskUserQuestion returns the AskUserQuestion tool input when this payload is for AskUserQuestion.
func (in Input) AsAskUserQuestion() (AskUserQuestionInput, bool) {
	return common.As[AskUserQuestionInput](in.Input, ToolAskUserQuestion)
}

// AsBash returns the Bash tool input when this payload is for Bash.
func (in Input) AsBash() (BashInput, bool) {
	return common.As[BashInput](in.Input, ToolBash)
}

// AsEdit returns the Edit tool input when this payload is for Edit.
func (in Input) AsEdit() (EditInput, bool) {
	return common.As[EditInput](in.Input, ToolEdit)
}

// AsExitPlanMode returns the ExitPlanMode tool input when this payload is for ExitPlanMode.
func (in Input) AsExitPlanMode() (ExitPlanModeInput, bool) {
	return common.As[ExitPlanModeInput](in.Input, ToolExitPlanMode)
}

// AsGlob returns the Glob tool input when this payload is for Glob.
func (in Input) AsGlob() (GlobInput, bool) {
	return common.As[GlobInput](in.Input, ToolGlob)
}

// AsGrep returns the Grep tool input when this payload is for Grep.
func (in Input) AsGrep() (GrepInput, bool) {
	return common.As[GrepInput](in.Input, ToolGrep)
}

// AsMCPTool returns the MCP server and tool parts when this payload is an MCP tool.
func (in Input) AsMCPTool() (MCPTool, bool) {
	server, tool, ok := parseMCPName(in.Name())
	if !ok {
		return MCPTool{}, false
	}
	return MCPTool{Server: server, Tool: tool}, true
}

// AsRead returns the Read tool input when this payload is for Read.
func (in Input) AsRead() (ReadInput, bool) {
	return common.As[ReadInput](in.Input, ToolRead)
}

// AsWebFetch returns the WebFetch tool input when this payload is for WebFetch.
func (in Input) AsWebFetch() (WebFetchInput, bool) {
	return common.As[WebFetchInput](in.Input, ToolWebFetch)
}

// AsWebSearch returns the WebSearch tool input when this payload is for WebSearch.
func (in Input) AsWebSearch() (WebSearchInput, bool) {
	return common.As[WebSearchInput](in.Input, ToolWebSearch)
}

// AsWrite returns the Write tool input when this payload is for Write.
func (in Input) AsWrite() (WriteInput, bool) {
	return common.As[WriteInput](in.Input, ToolWrite)
}
