// Package dependencies provides the hook of the dependencies module, which asks
// the user before an agent adds a dependency: a shell command that installs a
// package, or an edit that adds a name to a manifest file. wat ships the
// mechanism and no ecosystem patterns; a repository's .wat.json
// names its commands and manifests in the "hooks" object of the dependencies
// module, and until it does the guard has no opinion.
//
// Before a tool call runs, the PreTool hook judges a Bash command against the
// commands patterns, after it removes the redirections that create no file,
// and an Edit or Write of a manifest file by comparing the dependency names
// of the file before and after the change. Cursor does not enforce an ask, so
// there the hook only informs. There is no Stop scan. Register adds the module
// to the composition root's modules.Registry.
package dependencies
