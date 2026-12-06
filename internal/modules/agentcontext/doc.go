// Package agentcontext provides the checks of the agent-context module, which
// wires a repository's agent instructions the same way for every agent:
// CLAUDE.md imports AGENTS.md, and the project's own skills live once in
// .agents/skills, which .claude/skills links to. modules.All lists the module
// with Checks.
package agentcontext
