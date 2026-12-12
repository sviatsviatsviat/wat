// Package modules holds the Registry that the composition root collects the
// checks and hooks of the modules compiled into wat in, in run order.
//
// # Writing a module
//
// A module is a package under internal/modules whose Register function takes
// a Registrar, the settings.Config and its other dependencies. It binds its
// object of .wat.json over its default settings, passes each check to AddCheck
// with whether it is enabled and, only when the module is enabled, adds its
// hooks. A hook has no configuration of its own.
package modules
