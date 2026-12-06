package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// PostToolOutput is the response for post-tool events that accept host JSON.
// Construct via PostToolContext or NoopPostTool and With* methods. A nil value is a no-op.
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
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) PostToolOutput
}

type postToolOutput struct {
	common.ResponseState[postToolOutput, postToolOutputFields]
}

type postToolOutputFields struct {
	updatedMCPOutput  any
	additionalContext string
}

func (f postToolOutputFields) response() postToolOutput {
	return postToolOutput{common.ResponseState[postToolOutput, postToolOutputFields]{Fields: f}}
}

func (postToolOutput) isPostToolOutput() {}

// IsZero reports whether this hook response is empty.
func (o postToolOutput) IsZero() bool {
	return o.Fields.updatedMCPOutput == nil && o.Fields.additionalContext == ""
}

// WithUpdatedMCPOutput replaces MCP tool output when set.
// Cursor honors this on postToolUse for MCP tools only, not afterMCPExecution.
func (o postToolOutput) WithUpdatedMCPOutput(output any) PostToolOutput {
	o.Fields.updatedMCPOutput = output
	return o
}

// WithAdditionalContext injects model context.
func (o postToolOutput) WithAdditionalContext(text string) PostToolOutput {
	o.Fields.additionalContext = text
	return o
}

// PostToolContext returns a context-injection-only PostTool result.
func PostToolContext(text string) PostToolOutput {
	return postToolOutputFields{additionalContext: text}.response()
}

// NoopPostTool returns an empty response (silent stdout), the base for
// chaining With* methods without context.
func NoopPostTool() PostToolOutput {
	return postToolOutput{}
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f postToolOutputFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.updatedMCPOutput != nil {
		out["updated_mcp_tool_output"] = f.updatedMCPOutput
	}
	if f.additionalContext != "" {
		out["additional_context"] = f.additionalContext
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f postToolOutputFields) MergeFields(b postToolOutputFields) (common.Output, []string, error) {
	var warnings []string
	updatedMCPOutput := f.updatedMCPOutput
	if b.updatedMCPOutput != nil {
		if f.updatedMCPOutput != nil {
			warnings = append(warnings, common.OverwriteWarning("updatedMCPOutput"))
		}
		updatedMCPOutput = b.updatedMCPOutput
	}
	return postToolOutputFields{
		updatedMCPOutput:  updatedMCPOutput,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o postToolOutput) Stop() bool {
	return false
}
