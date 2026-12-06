// Package modules defines the modules compiled into wat, lists them with All,
// and resolves their portable hooks with Resolve.
//
// A module groups the checks (see internal/checksapi) and the hooks (see
// internal/hookapis/common) of one area of repository policy. A repository
// enables it by committing .wat/<Name>.toml. A hook has no name or
// configuration: it is active whenever the repository enables its module.
package modules
