// Package config loads the repository's module configuration: one TOML file
// per module in .wat/, named <module>.toml.
//
// The file's presence enables the module. Each check is configured by a
// [checks.<name>] table and each hook by a [hooks.<name>] table; the only key
// of a table is the required boolean enabled. A check or hook the file does
// not list is disabled, so the file states exactly what runs. Unknown
// modules, checks, hooks and keys are errors rather than being ignored, so a
// typo cannot silently disable a check or a hook. Files without the
// .toml suffix and subdirectories of .wat/ are not configuration and are
// ignored.
//
// This is the only package that imports the TOML parser.
package config
