// Package module defines the modules compiled into wat and the checks they
// provide.
//
// A check receives a Repo, reports each violation with Repo.Fail and returns
// an error only when it could not look. Checks run the same in CI and
// locally, so they import nothing from the agent or hook packages.
package module
