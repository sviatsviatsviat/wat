// Package modules holds the Registry that the composition root collects the
// checks and hooks of the modules compiled into wat in, in run order.
//
// # Writing a module
//
// A module is a package under internal/modules whose Register function takes
// a Registrar and its other dependencies. It passes its name and default
// settings, which embed settings.Switch, to Registrar.Module, and adds its checks
// and hooks to the returned Module, which applies the switch.
package modules
