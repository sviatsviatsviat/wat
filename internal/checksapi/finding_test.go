package checksapi

import "testing"

func TestFinding_String(t *testing.T) {
	for want, f := range map[string]Finding{
		"m.links: a.md:3: too big": {Check: "m.links", Where: "a.md:3", Message: "too big"},
		"m.links: too big":         {Check: "m.links", Message: "too big"},
	} {
		if got := f.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}
