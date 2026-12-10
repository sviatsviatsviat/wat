// Package config loads the repository's module configuration: one TOML file
// per module in .wat/, named <module>.toml.
//
// Load is where the modules get their settings: it decodes the files and
// hands the composition root's build function a setting.Store of them. Each
// module asks the Store for the Source of its own file, registers nothing when
// it has no file, and otherwise binds the tables of its file while it makes
// its checks and hooks; each check captures from the Source whether the
// repository enabled it, and does nothing when it did not. Load then validates
// each file against what its module asked for and bound, and the Config holds
// the checks and hooks that were registered: a command uses them as they are.
//
// The file's presence enables the module and all of its hooks. Each check is
// configured by a [checks.<name>] table whose required boolean key enabled
// switches it on or off, and whose other keys are the settings the check
// binds (checksapi.New, setting.Source.Check); a key the table omits keeps its
// default. A check the file does not list is disabled, so the file states
// exactly which checks run. The hooks share one [hooks] table whose keys are
// the settings the module binds for them (setting.Source.Hooks), read the same
// way; a file without the table gets the defaults. Unknown modules, checks and
// keys, at any depth, and values of the wrong type or that a setting rejects,
// are errors rather than being ignored, so a typo cannot silently disable a
// check or change its limit. A [hooks] table in a module that binds no hook
// settings is an unknown key, and so is every key but enabled of the table of
// a check that binds none. Keys are matched by their exact spelling. Every table is validated,
// enabled or not. Files without the .toml suffix and subdirectories of .wat/
// are not configuration and are ignored.
//
// Render writes the table that wat init creates from a setting.Doc.
//
// This is the only package that imports the TOML parser.
package config
