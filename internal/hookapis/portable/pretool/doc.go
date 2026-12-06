// Package pretool is the portable PreTool hook: a module lists the hook that each agent's manifest builds and wat
// runs it before a tool call, for Claude Code PreToolUse, GitHub Copilot
// PreToolUse and Cursor preToolUse, beforeShellExecution, beforeMCPExecution
// and beforeReadFile.
//
// Run receives the normalized Event (Envelope and Tool) and may answer with
// Allow, Deny or Ask, and replace the tool's arguments with
// Result.WithUpdatedInput. A nil Result means no opinion.
//
// Agents do not all honor every part of a Result. Cursor does not enforce Ask
// on preToolUse and has no ask on beforeReadFile, where Ask is encoded as a
// denial; Cursor documents updated input for preToolUse only, so beforeReadFile
// drops it; Copilot cloud agent treats Ask as Deny. Prefer Deny when blocking
// must hold.
package pretool
