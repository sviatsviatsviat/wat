// Package hookkit provides the helpers shared by the per-agent event packages
// under internal/agent: the Target of a native event, the Event and Output
// contracts that wat dispatches with, the decode error wrapper of an agent,
// typed output merge helpers, tool input helpers, and JSON and shell utilities.
// Native hooks.json handler encoding lives in cmd/wat/internal/hookconfig and
// the dispatcher that folds hook outputs in cmd/wat/internal/dispatch.
package hookkit
