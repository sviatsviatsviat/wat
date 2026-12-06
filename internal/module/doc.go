// Package module defines the modules compiled into wat and the checks they
// provide.
//
// A check receives a Repo, reports each violation with Repo.Fail and returns
// an error only when it could not look. Checks run the same in CI and
// locally, so they import nothing from the agent or hook packages.
//
// A hook is an entrypoint to a module's checks for native agent events. The
// Hook interface is implemented by the Hook type of each native event package
// and by Group, which joins the hooks of several events into one, and Env is
// what wat hands a hook while it runs. A hook has no name or configuration: it
// is active whenever the repository enables its module.
package module
