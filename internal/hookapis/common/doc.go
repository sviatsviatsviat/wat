// Package common provides what every package under internal/hookapis shares:
// the Target of a native event, the Event and Output contracts that wat
// dispatches with, the Hook that a module lists and the Env it receives, the
// decode error wrapper of an agent, typed output merge helpers, tool input
// helpers, and JSON and shell utilities. Native hooks.json handler encoding
// lives in cmd/wat/internal/hookconfig and the dispatcher that folds hook
// outputs in cmd/wat/internal/dispatch.
//
// A Hook is an entrypoint of a module for native agent events. The Hook type
// of each native event package implements it, and Group joins the hooks of
// several events into one.
package common
