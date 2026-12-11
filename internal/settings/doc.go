// Package settings is the contract between the modules and the configuration
// file: how a module asks for its settings, and the rules that a settings
// value shares with every other.
//
// A settings struct is plain data. Each field carries a json tag with the key
// of the setting, a default…() function in its package returns a new value
// with every key at its default, and an optional Validate method holds the
// rules that the keys must satisfy once the file is merged over the defaults:
//
//	type options struct {
//		MaxKiB int64    `json:"max-kib"`
//		Exempt []string `json:"exempt"`
//	}
//
//	func defaultOptions() options { return options{MaxKiB: 512, Exempt: []string{}} }
//
//	func (o options) Validate() error {
//		return errors.Join(
//			settings.Field("max-kib", settings.AtLeast(o.MaxKiB, 1)),
//			settings.Field("exempt", settings.Each(o.Exempt, globCheck)),
//		)
//	}
//
// A default function returns new slices on every call, so decoding a file
// never writes into an array that another value shares.
//
// A module has one settings struct, whose json keys are the keys of the
// module's object in .wat.json: its enabled switch, then one field named after
// each check, which is a struct of its own with enabled as its first field
// and then the check's settings, or Switch for a check without settings, and
// last a hooks field when the module has hook settings. A module-level
// Validate calls the Validate of the nested structs with Field. The module
// passes a pointer to a value holding the defaults to Config.BindSettings, which
// merges the file over it with Decode, which is also what a test of a
// settings struct calls through the settingstest package.
package settings
