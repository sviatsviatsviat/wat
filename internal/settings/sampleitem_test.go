package settings_test

type sampleItem struct {
	Glob string `json:"glob"`
	Mode string `json:"mode,omitzero"`
}
