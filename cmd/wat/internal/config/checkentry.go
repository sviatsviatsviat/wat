package config

// checkEntry is one check that a module declared: its name, whether its
// object switches it on, and the settings it bound, which are nil for a check
// without settings.
type checkEntry struct {
	name     string
	enabled  bool
	settings any
}
