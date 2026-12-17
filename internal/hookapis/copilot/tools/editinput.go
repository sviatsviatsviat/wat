package tools

// EditInput is the input schema for the edit tool.
type EditInput struct {
	Path      string `json:"path"`
	Content   string `json:"content,omitempty"`
	OldString string `json:"old_string,omitempty"`
	NewString string `json:"new_string,omitempty"`
	Patch     string `json:"patch,omitempty"`
}
