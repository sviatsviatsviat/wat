package model_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func TestUnsent(t *testing.T) {
	if (model.Unsent{}).IsZero() || (model.Unsent{}).Stop() {
		t.Error("IsZero or Stop = true, want false")
	}
	merged, mergeErr := model.Unsent{}.Merge(nil)
	body, exit, encodeErr := model.Unsent{}.Encode()
	if merged != nil || mergeErr == nil {
		t.Errorf("Merge = %v, %v, want only an error", merged, mergeErr)
	}
	if body != nil || exit != 0 || encodeErr == nil {
		t.Errorf("Encode = %q, %d, %v, want only an error", body, exit, encodeErr)
	}
}
