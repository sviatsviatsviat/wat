// Package config loads the repository's configuration: the one JSON file
// .wat.json at the repository root.
//
// Read decodes the file once. The composition root registers the modules with
// the File, which is their setting.Config, and calls File.Validate before it
// supplies checks or hooks to a command; File.Encode writes the effective
// configuration of everything the modules bound, which wat init saves.
//
// The top-level keys of the file are module names. A module's object holds
// its optional boolean enabled, which defaults to the module's own default, its
// optional hooks object, whose keys are the settings the module binds for its
// hooks (setting.Source.Hooks), and one key for each check of the module whose
// object holds the check's optional boolean enabled, which defaults to true,
// and the settings the check binds (checksapi.New, setting.Source.Check). A
// key that an object omits keeps its default, and a module the file omits is
// read as an empty object, so a missing file yields the defaults of every
// module. A check runs when its module and the check are both enabled; a
// module that is not enabled has no hooks.
//
// Unknown modules, module keys that are neither enabled, hooks nor a check,
// unknown settings, values of the wrong type and values that a setting rejects
// are errors rather than being ignored, so a typo cannot silently disable a
// check or change its limit. A hooks object in a module that binds no hook
// settings is an unknown key, and so is every key but enabled of the object of
// a check that binds none. Keys are matched by their exact spelling, and
// the decoder rejects a key that an object repeats. Every table is validated,
// enabled or not. The decoder stops at the first unknown key or value of the
// wrong type of each table, so a table reports one such problem at a time.
//
// Encode writes the modules in registration order, indented, each with enabled,
// then its checks, then its hooks.
//
// This package imports no third-party package: the file is decoded with
// encoding/json/v2.
package config
