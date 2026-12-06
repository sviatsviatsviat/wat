// Package cipins provides the checks of the ci-pins module, which keeps what
// CI runs exactly pinned: a GitHub Actions workflow references each action at
// an exact version tag, so that a moved tag or a new release cannot change a
// run. modules.All lists the module with Checks.
package cipins
