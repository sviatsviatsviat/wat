// Package rulestest holds what the tests of the modules' settings share. Only
// tests import it.
package rulestest

import (
	"strings"
	"testing"
)

// AssertValidate checks, as the subtest name, that err is nil for an empty
// wantErr, and otherwise contains every text of wantErr.
func AssertValidate(t *testing.T, name string, err error, wantErr []string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if len(wantErr) == 0 {
			if err != nil {
				t.Fatalf("Validate = %v, want nil", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("Validate = nil, want %q", wantErr)
		}
		for _, want := range wantErr {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Validate = %v, want it to contain %q", err, want)
			}
		}
	})
}
