package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// ToolWebSearch is the normalized name for web search tools.
const ToolWebSearch = common.ToolWebSearch

// WebSearchInput is the canonical web_search tool input.
type WebSearchInput struct {
	Query          string   `json:"query"`
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	BlockedDomains []string `json:"blocked_domains,omitempty"`
}
