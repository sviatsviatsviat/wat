package common_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/adapters/common"
)

func TestNativeFollowUp(t *testing.T) {
	build := func(text string) *portable.StopResult { return portable.FollowUp("native " + text) }
	convert := common.NativeFollowUp(build)

	got, err := convert(portable.FollowUp("go on"))
	if err != nil || got == nil || got.FollowUp != "native go on" {
		t.Fatalf("NativeFollowUp = %+v, %v, want the built result", got, err)
	}
	if got, err := convert(portable.FollowUp("")); err != nil || got != nil {
		t.Fatalf("NativeFollowUp(empty) = %+v, %v, want nil", got, err)
	}
}
