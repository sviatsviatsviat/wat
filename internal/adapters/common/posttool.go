package common

import (
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// PostToolEvent returns the portable event of an agent's PostTool event, from
// its envelope and tool call.
func PostToolEvent(env portable.Envelope, tool *portable.ToolCall) *portable.PostToolEvent {
	return &portable.PostToolEvent{Envelope: env, Tool: tool}
}

// NativePostTool binds the event mapping and the agent's native message
// builder for the native hook of target, which decodes into N. An empty message
// has no opinion: it builds nothing.
func NativePostTool[N, O any](target hooks.Target, toEvent func(N) *portable.PostToolEvent, build func(string) O) func(hooks.Hook) []hooks.Hook {
	return adapters.Emitting(target, toEvent, func(r *portable.PostToolResult) (O, error) {
		var zero O
		if r.Message == "" {
			return zero, nil
		}
		return build(r.Message), nil
	})
}
