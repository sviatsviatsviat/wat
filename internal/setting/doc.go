// Package setting lets a check or a module describe its settings once, in the
// style of the standard flag package, and has wat use that one description to
// set defaults, to read a configuration table and to write the table that
// wat init creates.
//
// A settings struct implements Settings. Its Bind method names each key with
// the pointer it fills, its default, a one-line description and, when the
// value has rules, the checks that reject it:
//
//	type options struct {
//		MaxKiB int64
//		Exempt []string
//	}
//
//	func (o *options) Bind(b *setting.Binder) {
//		b.Int("max-kib", &o.MaxKiB, 512, "The largest size, in KiB.", setting.AtLeast(1))
//		b.Strings("exempt", &o.Exempt, []string{}, "Globs that may be larger.", globCheck)
//	}
//
// Bind runs in three modes that share its bindings, so reading and writing
// cannot drift apart. Defaults sets every key to its default. Read
// fills the struct from a Table and reports every key that Bind did not bind,
// every value of the wrong type and every failed check. Write returns the Doc
// of the struct's current values, which wat init renders as TOML.
//
// A rule that involves several keys goes in Bind after the bindings, as a
// Binder.Check. An array of tables binds with Tables, which runs the element's
// own bind function once for each element. The package uses only the standard
// library; a TOML parser turns file text into a Table and renders a Doc, and
// lives in the configuration loader.
//
// A module binds its settings through a Source, which the composition root
// supplies as a Store: the configuration reads the project's files through it,
// and wat init records the defaults it writes. The module hands the bound
// values to its checks and hooks when it builds them.
package setting
