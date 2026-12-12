// Package portable adapts GitHub Copilot's native hook events and outputs to the
// portable model of internal/hookapis/portable/model. Register adds the hooks
// the agent adopts to the Registry with which the composition root resolves the
// portable hooks of modules. Nothing else in this agent's packages imports
// portable.
package portable
