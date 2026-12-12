package settings

// Switch is the settings of a check that has none but whether it runs, and the
// switch of a module.
type Switch struct {
	// Enabled is whether the check or module is on; a check also needs its
	// module to be.
	Enabled bool `json:"enabled"`
}

// On reports Enabled. The settings of a module embed Switch to have it.
func (s Switch) On() bool { return s.Enabled }
