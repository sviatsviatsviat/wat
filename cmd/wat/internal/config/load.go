package config

// The keys of a module's file that the loader owns: the table of the checks,
// the table of the hooks' settings, and the key of a check's table that
// switches it on or off, which is not one of the check's settings.
const (
	checksKey  = "checks"
	hooksKey   = "hooks"
	enabledKey = "enabled"
)

// tableOf returns the table that a TOML decoder yields for raw, and false when
// raw is not one. It is nil for a nil raw.
func tableOf(raw any) (map[string]any, bool) {
	t, ok := raw.(map[string]any)
	return t, ok
}

// file is one module file of .wat/: its name, its stem, which names the
// module, and why it could not be read or decoded.
type file struct {
	name, stem string
	err        error
}
