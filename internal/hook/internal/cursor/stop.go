package cursor

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterStop registers fn on the Cursor Stop chain.
func RegisterStop(fn model.StopHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().Stop(func(ctx context.Context, hook sdkcursor.Stop, native sdkcursor.StopResults) (sdkcursor.StopOutput, error) {
		return callStop(ctx, MapStop(hook), native, fn)
	})
}

// RegisterSubagentStop registers fn on the Cursor SubagentStop chain.
func RegisterSubagentStop(fn model.StopHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().SubagentStop(func(ctx context.Context, hook sdkcursor.SubagentStop, native sdkcursor.StopResults) (sdkcursor.StopOutput, error) {
		return callStop(ctx, MapSubagentStop(hook), native, fn)
	})
}

func callStop(ctx context.Context, ev *model.StopEvent, native sdkcursor.StopResults, fn model.StopHandler) (sdkcursor.StopOutput, error) {
	out, err := fn(ctx, *ev, newStopResults(native))
	if err != nil || out == nil {
		return nil, err
	}
	nativeOut, ok := unwrapStop(out)
	if !ok {
		return nil, fmt.Errorf("cursor: Stop result must come from the injected Results builder")
	}
	return nativeOut, nil
}

// MapStop returns the portable event for the native Stop event e, never nil.
func MapStop(e sdkcursor.Stop) *model.StopEvent {
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn:     &model.TurnEnd{Status: e.Status, LoopCount: e.LoopCount},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e sdkcursor.SubagentStop) *model.StopEvent {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			ID:             e.SubagentID,
			Type:           e.SubagentType,
			Task:           e.Task,
			Summary:        e.Summary,
			Status:         e.Status,
			TranscriptPath: tp,
			LoopCount:      e.LoopCount,
		},
	}
}

func newStopResults(native sdkcursor.StopResults) model.StopResults {
	return stopResults{native: native}
}

func unwrapStop(r model.StopResult) (sdkcursor.StopOutput, bool) {
	out, ok := r.(stopResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type stopResults struct {
	native sdkcursor.StopResults
}

// FollowUp returns a stop follow-up result.
func (w stopResults) FollowUp(text string) model.StopResult {
	return stopResult{native: w.native.FollowUp(text)}
}

type stopResult struct {
	native sdkcursor.StopOutput
}

// IsZero reports whether the result carries no instruction.
func (r stopResult) IsZero() bool { return r.native.IsZero() }
