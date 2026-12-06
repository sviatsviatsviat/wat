package pretool_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

func TestResult_WithUpdatedInputDoesNotMutate(t *testing.T) {
	base := pretool.Deny("no")
	input := map[string]any{"a": 1}
	got := base.WithUpdatedInput(input)
	if base.UpdatedInput != nil {
		t.Fatalf("receiver mutated: %+v", base)
	}
	if got == base || got.Decision != pretool.DecisionDeny || got.Reason != "no" || got.UpdatedInput["a"] != 1 {
		t.Fatalf("copy = %+v", got)
	}
	if len(input) != 1 {
		t.Fatalf("input mutated: %v", input)
	}
}
