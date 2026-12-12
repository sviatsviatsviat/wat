// Package settings is how a module reads its object of .wat.json: it passes
// its default settings to modules.Registrar.Module, which has Config.BindSettings merge
// the file over them with Decode.
//
// A settings struct has a json tag per key, a default…() func that returns
// fresh slices on every call, and an optional Validate built from Field and
// the rules here:
//
//	func (o options) Validate() error {
//		return errors.Join(
//			settings.Field("maxKib", settings.AtLeast(o.MaxKiB, 1)),
//			settings.Field("exempt", settings.Each(o.Exempt, globCheck)),
//		)
//	}
package settings
