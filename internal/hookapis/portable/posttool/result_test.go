package posttool_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
)

func TestResult_WithUpdatedOutputDoesNotMutate(t *testing.T) {
	base := posttool.Context("note")
	got := base.WithUpdatedOutput("new")
	if base.UpdatedOutput != "" {
		t.Fatalf("receiver mutated: %+v", base)
	}
	if got == base || got.Context != "note" || got.UpdatedOutput != "new" {
		t.Fatalf("copy = %+v", got)
	}
}
