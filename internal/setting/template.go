package setting

// Template holds one module's declarations for wat init in registration order.
type Template struct {
	// Name is the config file stem.
	Name string
	// Header describes the module on the first comment line.
	Header string
	// Checks lists the check tables to enable.
	Checks []CheckTemplate
	// Hooks holds fresh settings for the hooks table. Nil omits that table.
	Hooks Settings
}

// Check appends a check table. Pass fresh settings for its defaults, or nil
// for a check with only the enabled key.
func (t *Template) Check(name, summary string, s Settings) {
	t.Checks = append(t.Checks, CheckTemplate{Name: name, Summary: summary, Settings: s})
}
