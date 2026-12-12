package changelog

import (
	"testing"
)

func TestCompareVersions(t *testing.T) {
	// Each row is older than the next, by the SemVer 2.0.0 precedence rules.
	ascending := []string{
		"0.9.0", "0.10.0", "1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0", "99999999999999999999.0.0",
	}
	for i, a := range ascending {
		for j, b := range ascending {
			if got, want := compareVersions(a, b), i-j; (got < 0) != (want < 0) || (got > 0) != (want > 0) {
				t.Errorf("compareVersions(%q, %q) = %d, want the sign of %d", a, b, got, want)
			}
		}
	}
	if got := compareVersions("1.0.0-01", "1.0.0-1"); got != 0 {
		t.Errorf("leading zeros: got %d, want 0", got)
	}
}
