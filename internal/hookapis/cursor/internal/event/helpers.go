package event

// Attachment is a file or rule attachment on prompt and read-file events.
type Attachment struct {
}

// Edit is a single file edit on afterFileEdit events.
type Edit struct {
	// OldString is the text replaced.
	OldString string `json:"old_string"`
	// NewString is the replacement text.
	NewString string `json:"new_string"`
}
