// Package portable adapts GitHub Copilot's native hook events and outputs to the
// portable model of internal/hookapis/portable/model: Map functions turn a native event
// into the normalized event, and the Output functions turn a portable result into
// the native output of an event, and one constructor per portable event builds
// the native hook with internal/hookapis/portable/adapt. Manifest says which portable
// hooks the agent adopts, for modules.Resolve. Nothing else in this agent's packages imports
// portable.
package portable
