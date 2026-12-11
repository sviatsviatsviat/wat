// Package modules holds the Registry that the composition root collects the
// checks and hooks of the modules compiled into wat in.
//
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy, in a package
// under internal/modules. The package's Register function takes the Registry,
// the settings.Config and the module's other dependencies. It merges the
// module's object of .wat.json over the module's settings with Config.BindSettings,
// adds each check, enabled or not, and adds each hook, which the Registry
// resolves with the agents' common.Registry, only when the module is enabled.
// The composition root calls the Register functions in the order wat runs the
// modules.
//
// The consumers of the Registry see only checks and hooks, never a module: a
// check names its module and reports whether it is enabled, and a hook names
// its module in its errors. A hook has no name or configuration of its own: it
// is active whenever its module is on.
package modules
