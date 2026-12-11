// Package config loads the repository's configuration: the one JSON file
// .wat.json at the repository root.
//
// Read decodes the file once. The composition root registers the modules with
// the File, which is their settings.Config, and calls File.Validate before it
// supplies checks or hooks to a command; File.Encode writes the effective
// configuration of everything the modules asked for, which wat init saves.
//
// The top-level keys of the file are module names, and each module's object is
// the JSON of the module's own settings struct, which the module passes to
// File.BindSettings with its defaults: a key that the object omits keeps its
// default, and a module the file omits is read as an empty object, so a
// missing file yields the defaults of every module. The File knows no key
// of a module, neither enabled, nor the checks, nor hooks.
//
// Unknown modules, unknown keys, values of the wrong type and values that a
// setting rejects are errors rather than being ignored, so a typo cannot
// silently disable a check or change its limit. Keys are matched by their
// exact spelling, and the decoder rejects a key that an object repeats. The
// decoder stops at the first unknown key or value of the wrong type of each
// module, so a module reports one such problem at a time.
//
// Encode writes the modules in the order they called BindSettings, each as the JSON
// of its settings struct, indented.
//
// This package imports no third-party package: the file is decoded with
// encoding/json/v2.
package config
