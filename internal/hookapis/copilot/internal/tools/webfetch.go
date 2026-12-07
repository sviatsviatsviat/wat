package tools

// Canonical web_fetch tool names accepted by [Input.AsWebFetch].
const (
	ToolWebFetch       = "web_fetch"
	ToolWebFetchClaude = "WebFetch"
)

// WebFetchInput is the input schema for the web_fetch tool.
type WebFetchInput struct {
	URL string `json:"url"`
}
