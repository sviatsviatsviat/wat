// Package exemptions provides the hooks of the exemptions module, which asks
// the user before an agent suppresses or weakens a check: an inline exemption
// in source code, a file added to an ignore list, a weakening value in a file
// that configures checks, or a configured value removed from one. wat ships
// the mechanism and no language patterns; a repository's .wat.json
// names them in the "hooks" object of the exemptions module, and the defaults
// protect wat's own configuration.
//
// Before an Edit or Write runs, the PreTool hook asks when the call would
// suppress or weaken a check; Cursor does not enforce an ask, so there it only
// informs. Shell writes show no change in their command
// line, so the Stop and SubagentStop hooks scan what the branch changed since
// it left its base branch before an agent finishes, and block once to have the
// agent report each finding to the user. Register adds the module to the
// composition root's modules.Registry.
package exemptions
