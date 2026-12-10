// Package modules defines the modules compiled into wat and the Registry the
// composition root collects them in.
//
// Each module package under internal/modules has a Register function that
// takes the Registry and the module's dependencies, such as the
// setting.Store its checks and hooks bind their settings from, and adds the
// module; the composition root calls them in the order wat runs the modules.
// The Registry resolves each module's portable hooks with the agents'
// common.Registry when the module is added.
//
// The Registry reads from the module's setting.Source whether the repository
// enabled the module and each of its checks, and guards them: a check that is
// not enabled does nothing when run, and a module that is not enabled has no
// hooks to call. A caller uses the
// module list as it is, and asks Module.Enabled and checksapi.Check.Enabled
// only to tell what the repository turned off.
//
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy. A repository
// enables it by committing .wat/<Name>.toml. A hook has no name or
// configuration: it is active whenever the repository enables its module.
package modules
