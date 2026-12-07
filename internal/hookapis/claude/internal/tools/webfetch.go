package tools

// ToolWebFetch is the web fetch tool.
const ToolWebFetch = "WebFetch"

// WebFetchInput is the input schema for the WebFetch tool.
type WebFetchInput struct {
	URL    string `json:"url"`
	Prompt string `json:"prompt,omitempty"`
}
