// Package config loads the repository's module configuration: one TOML file
// per module in .wat/, named <module>.toml.
//
// The file's presence enables the module and all of its hooks. Each check is
// configured by a [checks.<name>] table whose required boolean key enabled
// switches it on or off, and whose other keys are the settings the check
// binds (checksapi.New, setting.Settings); a key the table omits keeps its
// default. A check the file does not list is disabled, so the file states
// exactly which checks run. The hooks share one [hooks] table whose keys are
// the settings the module binds (modules.Module.Settings), read the same way
// and handed to the hooks as Enabled.Settings; a file without the table gets
// the defaults. Unknown modules, checks and keys, at any depth, and values of
// the wrong type or that a setting rejects, are errors rather than being
// ignored, so a typo cannot silently disable a check or change its limit. A
// [hooks] table in a module without Settings is an unknown key. Keys are
// matched by their exact spelling. Every table is validated, enabled or not.
// Files without the .toml suffix and subdirectories of .wat/ are not
// configuration and are ignored.
//
// Render writes the table that wat init creates from a setting.Doc.
//
// This is the only package that imports the TOML parser.
package config
