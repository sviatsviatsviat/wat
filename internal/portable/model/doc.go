// Package model holds the normalized types that several portable events share
// (Envelope, ToolCall, ToolResult, Lifecycle, TurnEnd, Subagent and
// CompactInfo). Each event's own Event and Result live in its package under
// internal/portable, and the agents map to them in
// internal/agent/{claude,copilot,cursor}/portable.
package model
