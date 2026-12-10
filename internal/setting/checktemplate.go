package setting

// CheckTemplate declares a check table for wat init.
type CheckTemplate struct {
	// Name is the unqualified check key.
	Name string
	// Summary describes the check above its table.
	Summary string
	// Settings receives the defaults for this table. Nil emits only enabled.
	Settings Settings
}
