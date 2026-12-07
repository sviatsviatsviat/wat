// Package decisions provides the checks and hooks of the decisions module,
// which keeps a repository's architecture decision records in the minimal
// format of MADR 4.0.0 (https://adr.github.io/madr/), with the pros and cons of
// its full template, and asks the user before an agent changes a record that
// the base branch already holds; Cursor does not enforce an ask, so there the
// PreTool hook only informs and the Stop scan still reports the change. The
// hooks' settings are the [hooks] table of .wat/decisions.toml (NewSettings).
// modules.All lists the module with Checks, Hooks and NewSettings.
package decisions
