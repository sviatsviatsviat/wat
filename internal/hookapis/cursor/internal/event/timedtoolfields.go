package event

// TimedToolFields holds the tool and duration fields sent together after a
// Cursor tool finishes. Omitted duration remains distinguishable from zero.
type TimedToolFields struct {
	ToolFields
	DurationFields
}

// BindTimedTool binds the tool input and records whether duration is present.
// A missing tool name fails the decode.
func (t *TimedToolFields) BindTimedTool(raw []byte) error {
	if err := t.BindToolInput(raw); err != nil {
		return err
	}
	t.CaptureDurationPresent(raw)
	return nil
}
