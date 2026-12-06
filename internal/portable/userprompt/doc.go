// Package userprompt is the portable UserPrompt hook: a module lists the hook that each agent's manifest builds and wat runs
// it for Claude Code UserPromptSubmit, GitHub Copilot UserPromptSubmit and Cursor beforeSubmitPrompt.
//
// The hook observes only. Run receives the normalized Event (Envelope and Prompt)
// and returns an error when it failed; the agents read no response to
// the user submitting a prompt, so there is no Result.
package userprompt
