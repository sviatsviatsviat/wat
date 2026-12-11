// Package modules holds the Registry that the composition root collects the
// checks and hooks of the modules compiled into wat in.
//
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy, in a package
// under internal/modules. The package's Register function takes the Registry
// and the module's dependencies. It declares the module with Registry.Module,
// which hands it the setting.Source of the module's entry in .wat.json, and
// adds each check made from the Source, enabled or not, and each hook, which
// the Registry resolves with the agents' common.Registry. A module is on or
// off according to its own default unless the file's "enabled" key for it says
// otherwise, and the Registry drops
// the hooks of a module that is off. The composition root calls the Register
// functions in the order wat runs the modules.
//
// The consumers of the Registry see only checks and hooks, never a module: a
// check names its module and reports whether it is enabled, and a hook names
// its module in its errors. A hook has no name or configuration of its own: it
// is active whenever its module is on.
package modules
