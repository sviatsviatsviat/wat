package dependencies

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestRegister(t *testing.T) {
	r := hooktest.Registered(t, Register, `{"hooks": {"commands": ["^npm install"]}}`, moduleName)
	hooks := r.Hooks()
	if len(r.Checks()) != 0 || len(hooks) != 1 {
		t.Fatalf("checks = %+v, hooks = %v, want one hook", r.Checks(), hooks)
	}
	// The PreTool hook guards with the commands its table set.
	run := hooktest.Unwrapped(hooks[0]).(pretool.Hook).Run
	got, err := run(context.Background(), consenttest.Env{}, bash("npm install lodash"))
	if err != nil || askReason(got) == "" {
		t.Fatalf("Run = %+v, %v, want an ask for the configured command", got, err)
	}
}
