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
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy. A repository
// enables it by committing .wat/<Name>.toml. A hook has no name or
// configuration: it is active whenever the repository enables its module.
package modules
