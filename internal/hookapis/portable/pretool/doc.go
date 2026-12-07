// Package pretool is the portable PreTool hook: a module lists the hook that each agent's manifest builds and wat
// runs it before a tool call, for Claude Code PreToolUse, GitHub Copilot
// PreToolUse and Cursor preToolUse, beforeShellExecution, beforeMCPExecution
// and beforeReadFile.
//
// Run receives the normalized Event (Envelope and Tool) and may answer with
// Ask. A nil Result means no opinion.
//
// Agents do not all honor Ask. Cursor does not enforce it on preToolUse and has
// no ask on beforeReadFile, where it is encoded as a denial; Copilot cloud
// agent treats it as a denial.
package pretool
