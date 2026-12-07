package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/tools"
)

// ToolInvocation contains the native envelope and input fields shared by
// Copilot tool hooks.
type ToolInvocation struct {
	Envelope
	ToolFields
}

// ShellCommand returns the command when the native tool is a shell tool.
func (t ToolInvocation) ShellCommand() string {
	if !tools.IsShellToolName(t.NativeToolName()) {
		return ""
	}
	return common.ExtractShellCommand(t.Input().Raw())
}
