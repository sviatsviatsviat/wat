package claude

type handler struct {
	Type    string `json:"type"`
	Command string `json:"command,omitempty"`
}
