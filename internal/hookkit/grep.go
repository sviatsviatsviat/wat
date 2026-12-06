package hookkit

// GrepInput holds the input fields of the Grep-compatible tools supported by
// Claude, Copilot, and portable hooks. Optional fields retain their zero value
// when absent from raw JSON.
type GrepInput struct {
	// Pattern is the regular expression to match.
	Pattern string `json:"pattern"`
	// Path limits the search to a file or directory.
	Path string `json:"path,omitempty"`
	// Glob filters paths by glob expression.
	Glob string `json:"glob,omitempty"`
	// OutputMode selects the form of the results.
	OutputMode string `json:"output_mode,omitempty"`
	// CaseInsensitive ignores case when matching.
	CaseInsensitive bool `json:"-i,omitempty"`
	// Multiline enables matches that span multiple lines.
	Multiline bool `json:"multiline,omitempty"`
}
