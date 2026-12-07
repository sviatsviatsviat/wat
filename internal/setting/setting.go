package setting

import "errors"

// Settings is the settings struct of a check or of a module's hooks. A
// pointer to the struct implements it.
type Settings interface {
	// Bind declares each key of the struct on b, as the doc of the package
	// shows. It must declare the same keys, with the same defaults, in every
	// mode, and keep no state besides the pointers it binds.
	Bind(b *Binder)
}

// New returns a new S with every key at its default. It is how a check or a
// module creates its settings: New[options]() for a type whose pointer
// implements Settings.
func New[S any, P interface {
	*S
	Settings
}]() P {
	p := P(new(S))
	Defaults(p)
	return p
}

// Defaults sets every key that s binds to its default, replacing its current
// value.
func Defaults(s Settings) {
	s.Bind(&Binder{mode: modeDefaults})
}

// Read fills s from t, the table whose full path in the configuration file is
// path, such as "checks.size". A key that t omits gets its default, so a nil t
// yields the defaults. It returns an error for each key of t that s does not
// bind, at any depth, for each value of the wrong type and for each failed
// check, each naming the full path of its key, and returns none when t is
// valid. s holds a usable value even when it returns errors.
func Read(s Settings, path string, t Table) []error {
	var errs []error
	b := &Binder{mode: modeRead, path: path, table: t, seen: map[string]bool{}, errs: &errs}
	s.Bind(b)
	b.finish()
	return errs
}

// Write returns the Doc of the current values of s, which wat init renders as
// the table the settings belong to. Call Defaults first to write the defaults.
// The error is non-nil when s cannot be written, which is a bug of the
// settings: an array of tables inside an element of another.
func Write(s Settings) (Doc, error) {
	var errs []error
	d := &Doc{}
	s.Bind(&Binder{mode: modeWrite, doc: d, errs: &errs})
	return *d, errors.Join(errs...)
}
