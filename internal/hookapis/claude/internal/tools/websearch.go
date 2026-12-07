package tools

// ToolWebSearch is the web search tool.
const ToolWebSearch = "WebSearch"

// WebSearchInput is the input schema for the WebSearch tool.
type WebSearchInput struct {
	Query          string   `json:"query"`
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	BlockedDomains []string `json:"blocked_domains,omitempty"`
}
