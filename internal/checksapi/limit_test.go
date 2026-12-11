package checksapi

// limit is the settings of the checks of these tests.
type limit struct {
	KiB int64 `json:"kib"`
}

// defaultLimit returns the settings of a check that is not configured.
func defaultLimit() limit { return limit{KiB: 5} }
