package checkrun

// limit is the settings of the check that TestRun_passesSettingsToChecks runs.
type limit struct {
	KiB int64 `json:"kib"`
}

// defaultLimit returns the settings of a check that is not configured.
func defaultLimit() limit { return limit{KiB: 5} }
