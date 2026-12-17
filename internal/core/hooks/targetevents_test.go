package hooks

import (
	"slices"
	"testing"
)

func TestTargetEvents(t *testing.T) {
	stop := Hook{Target: Target{Event: "Stop"}}
	hs := []Hook{stop, {Target: Target{Event: "PreToolUse"}}, stop}

	if got := TargetEvents(hs); !slices.Equal(got, []string{"PreToolUse", "Stop"}) {
		t.Fatalf("TargetEvents = %q, want PreToolUse and Stop once each", got)
	}
}
