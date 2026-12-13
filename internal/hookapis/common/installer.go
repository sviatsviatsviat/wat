package common

// Installer replaces an agent's managed hook entries with the events targeted
// by the enabled hooks. It creates a missing config only when an event needs an
// entry.
type Installer func(InstallCall) error
