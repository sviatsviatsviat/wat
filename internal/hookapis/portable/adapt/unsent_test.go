package adapt_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
)

func TestUnsent(t *testing.T) {
	if (adapt.Unsent{}).IsZero() || (adapt.Unsent{}).Stop() {
		t.Error("IsZero or Stop = true, want false")
	}
	merged, mergeErr := adapt.Unsent{}.Merge(nil)
	body, exit, encodeErr := adapt.Unsent{}.Encode()
	if merged != nil || mergeErr == nil {
		t.Errorf("Merge = %v, %v, want only an error", merged, mergeErr)
	}
	if body != nil || exit != 0 || encodeErr == nil {
		t.Errorf("Encode = %q, %d, %v, want only an error", body, exit, encodeErr)
	}
}
