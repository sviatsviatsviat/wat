package decisions

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestRegister(t *testing.T) {
	r := hooktest.Registered(t, Register, `{"records": {"dir": "adr/"}, "hooks": {"records": []}}`, moduleName)
	checks := r.Checks()
	if len(checks) != 1 || checks[0].Name != "decisions/records" {
		t.Fatalf("checks = %+v, want one valid check named records", checks)
	}
	consenttest.AssertHooks(t, r.Hooks())
	// The check runs with the dir its table set, so it judges a file in adr.
	misnamed := "adr/x.md"
	repo := checksapi.NewRepo("/r", moduleName+"/"+nameRecords)
	repo.FS = fstest.MapFS{misnamed: {Data: []byte(valid)}}
	repo.UnignoredFiles = func(context.Context) ([]string, error) { return []string{misnamed}, nil }
	if err := checks[0].Run(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if f := repo.Findings(); len(f) != 1 || f[0].Where != misnamed || f[0].Message != badFileName {
		t.Fatalf("findings = %+v, want the misnamed record in adr", f)
	}
}
