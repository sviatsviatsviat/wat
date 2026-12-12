package common

import (
	"testing"
)

func TestNewInput_panicsWhenEmpty(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	_ = newInput("", nil)
}

// A rejected payload must leave an existing input usable.
func TestInputBindPayloadMissingName(t *testing.T) {
	input := newInput("Bash", []byte(`{"command":"ls"}`))
	err := input.BindPayload(" ", []byte(`{"tool_input":{"command":"echo hi"}}`), "tool_input", "tool_name is required")
	if err == nil || err.Error() != "tool_name is required" {
		t.Fatalf("BindPayload() = %v, want tool_name is required", err)
	}
	if input.Name() != "Bash" || string(input.Raw()) != `{"command":"ls"}` {
		t.Fatalf("input changed after error: %q %s", input.Name(), input.Raw())
	}
}
