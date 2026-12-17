package adapters_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func TestNativeFollowUp(t *testing.T) {
	build := func(text string) *stop.Result { return stop.FollowUp("native " + text) }
	convert := adapters.NativeFollowUp(build)

	got, err := convert(stop.FollowUp("go on"))
	if err != nil || got == nil || got.FollowUp != "native go on" {
		t.Fatalf("NativeFollowUp = %+v, %v, want the built result", got, err)
	}
	if got, err := convert(stop.FollowUp("")); err != nil || got != nil {
		t.Fatalf("NativeFollowUp(empty) = %+v, %v, want nil", got, err)
	}
}
