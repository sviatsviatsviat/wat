// Package config loads the repository's module configuration: one TOML file
// per module in .wat/, named <module>.toml.
//
// The file's presence enables the module and all of its hooks, which have no
// configuration. Each check is configured by a [checks.<name>] table whose
// required boolean key enabled switches it on or off, and whose other keys are
// the options the check declares with checksapi.Check.Options; a key the table
// omits keeps its default. A check the file does not list is disabled, so the
// file states exactly which checks run. Unknown modules, checks and keys, and
// option values of the wrong type or that the options reject, are errors
// rather than being ignored, so a typo cannot silently disable a check or
// change its limit. Every table is validated, enabled or not. Files without the
// .toml suffix and subdirectories of .wat/ are not configuration and are
// ignored.
//
// This is the only package that imports the TOML parser.
package config
