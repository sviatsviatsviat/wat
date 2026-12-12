package changelog

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestRegister(t *testing.T) {
	r := hooktest.Registered(t, Register, `{"format": {"v-prefix": true}}`, moduleName)
	checks := r.Checks()
	if len(checks) != 1 || checks[0].Name != "changelog/format" || len(r.Hooks()) != 0 {
		t.Fatalf("checks = %+v, hooks = %v, want the format check alone", checks, r.Hooks())
	}
	// The format check runs with the v prefix its table set.
	repo := formatRepo(lines([]string{unreleasedHeading}, release("1.0.0")), "", nil)
	if err := checks[0].Run(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if got := findings(repo); len(got) != 1 || !strings.Contains(got[0], "[vX.Y.Z]") {
		t.Fatalf("findings = %q, want the release without the v prefix", got)
	}
}
