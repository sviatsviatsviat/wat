// Package modules holds the Registry that the composition root collects the
// checks and hooks of the modules compiled into wat in.
//
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy, in a package
// under internal/modules. A repository enables it by committing
// .wat/<module>.toml. The package's Register function takes the Registry and
// the module's dependencies, such as the setting.Store its checks and hooks
// bind their settings from. It asks the Store for its module's setting.Source
// and, when the Source does not enable the module, returns without adding
// anything. Otherwise it adds its config header, each check made from the
// Source, enabled or not, and each hook, which the Registry resolves with the
// agents' common.Registry. The composition root calls the Register functions
// in the order wat runs the modules.
//
// The consumers of the Registry see only checks and hooks, never a module: a
// check names its module and reports whether it is enabled, and a hook names
// its module in its errors. A hook has no name or configuration of its own: it
// is active whenever the repository enables its module.
package modules
