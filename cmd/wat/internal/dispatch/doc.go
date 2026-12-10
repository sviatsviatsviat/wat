// Package dispatch runs the enabled hooks of a repository for one native
// agent event: it selects the hooks that target the event, decodes the payload
// once, invokes each hook with the Env of the repository, folds their outputs and
// writes the response the agent reads.
package dispatch
