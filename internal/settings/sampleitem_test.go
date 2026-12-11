package settings_test

// sampleItem is an element of sample.Items whose zero values are its defaults.
type sampleItem struct {
	Glob string `json:"glob"`
	Mode string `json:"mode,omitzero"`
}
