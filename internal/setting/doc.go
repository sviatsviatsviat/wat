// Package setting is the contract between the modules and the configuration
// file: how a module asks for the settings of its checks and hooks, and the
// rules that a settings value shares with every other.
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
//			setting.Field("max-kib", setting.AtLeast(o.MaxKiB, 1)),
//			setting.Field("exempt", setting.Each(o.Exempt, globCheck)),
//		)
//	}
//
// A default function returns new slices on every call, so decoding a file
// never writes into an array that another value shares.
//
// A module receives the Source of its module from the Config and passes it a
// pointer to a value holding the defaults, through Source.Check for a check and
// Source.Hooks for its hooks. The Source merges the file over that value with
// Decode, which is also what a test of a settings struct calls through the
// settingtest package.
package setting
