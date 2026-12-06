// Package config loads the repository's module configuration: one TOML file
// per module in .wat/, named <module>.toml.
//
// The file's presence enables the module and all of its hooks, which have no
// configuration. Each check is configured by a [checks.<name>] table whose
// only key is the required boolean enabled. A check the file does not list is
// disabled, so the file states exactly which checks run. Unknown modules,
// checks and keys are errors rather than being ignored, so a typo cannot
// silently disable a check. Files without the .toml suffix and subdirectories
// of .wat/ are not configuration and are ignored.
//
// This is the only package that imports the TOML parser.
package config
