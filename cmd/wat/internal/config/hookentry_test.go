package config

// hookEntry is one element of hookOptions.Entries.
type hookEntry struct {
	Glob string `json:"glob"`
	Mode string `json:"mode,omitzero"`
}
