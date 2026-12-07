package tools

// Canonical view/read tool names accepted by [Input.AsView].
const (
	ToolView = "view"
	ToolRead = "Read"
)

// ViewInput is the input schema for the view tool.
type ViewInput struct {
	Path   string `json:"path"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
