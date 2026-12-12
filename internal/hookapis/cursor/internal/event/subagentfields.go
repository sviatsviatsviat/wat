package event

// SubagentFields holds Cursor subagent identity fields shared by subagent events.
type SubagentFields struct {
	// SubagentID is the subagent identifier when present.
	SubagentID string `json:"subagent_id"`
	// SubagentType is documented as camelCase (generalPurpose), but live
	// payloads may be kebab-case (general-purpose); normalize before
	// comparing.
	SubagentType string `json:"subagent_type"`
	// Task is the subagent task description.
	Task string `json:"task"`
}
