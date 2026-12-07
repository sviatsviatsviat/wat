package tools

// ToolAgent is the agent tool.
const ToolAgent = "Agent"

// AgentInput is the input schema for the Agent tool.
type AgentInput struct {
	Prompt       string `json:"prompt"`
	Description  string `json:"description,omitempty"`
	SubagentType string `json:"subagent_type,omitempty"`
	Model        string `json:"model,omitempty"`
}
