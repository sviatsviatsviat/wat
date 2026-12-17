package common

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestEvents_Add(t *testing.T) {
	t.Parallel()
	var e Events
	first, second := hooks.Target{Agent: "a", Event: "First"}, hooks.Target{Agent: "a", Event: "Second"}
	e.Add(first, func([]byte) (any, error) { return 1, nil }, Responder{})
	e.Add(second, func([]byte) (any, error) { return 2, nil }, Responder{})

	got, _ := e.Decoders[second](nil)
	if len(e.Decoders) != 2 || len(e.Responders) != 2 || got != 2 {
		t.Fatalf("Decoders = %d, Responders = %d, second decodes to %v, want 2, 2 and 2", len(e.Decoders), len(e.Responders), got)
	}
}
