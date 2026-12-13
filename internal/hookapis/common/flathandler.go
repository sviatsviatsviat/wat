package common

type flatHandler struct {
	Type    string `json:"type,omitempty"`
	Command string `json:"command,omitempty"`
	Cwd     string `json:"cwd,omitempty"`
}
