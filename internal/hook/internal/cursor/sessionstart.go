package cursor

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSessionStart registers fn on the Cursor SessionStart chain.
func RegisterSessionStart(fn model.SessionStartHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().SessionStart(func(ctx context.Context, hook sdkcursor.SessionStart, native sdkcursor.SessionStartResults) (sdkcursor.SessionStartOutput, error) {
		out, err := fn(ctx, *MapSessionStart(hook), newSessionStartResults(native))
		if err != nil || out == nil {
			return nil, err
		}
		nativeOut, ok := unwrapSessionStart(out)
		if !ok {
			return nil, fmt.Errorf("cursor: SessionStart result must come from the injected Results builder")
		}
		return nativeOut, nil
	})
}

// MapSessionStart returns the portable event for the native SessionStart event e, never nil.
func MapSessionStart(e sdkcursor.SessionStart) *model.SessionStartEvent {
	return &model.SessionStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Model: e.Model, Background: e.IsBackgroundAgent},
	}
}

func newSessionStartResults(native sdkcursor.SessionStartResults) model.SessionStartResults {
	return sessionStartResults{native: native}
}

func unwrapSessionStart(r model.SessionStartResult) (sdkcursor.SessionStartOutput, bool) {
	out, ok := r.(sessionStartResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type sessionStartResults struct {
	native sdkcursor.SessionStartResults
}

// Context returns a context-injection result.
func (w sessionStartResults) Context(text string) model.SessionStartResult {
	return sessionStartResult{native: w.native.Context(text)}
}

type sessionStartResult struct {
	native sdkcursor.SessionStartOutput
}

// IsZero reports whether the result carries no instruction.
func (r sessionStartResult) IsZero() bool { return r.native.IsZero() }
