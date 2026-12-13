package files

import (
	"strings"
	"testing"
)

func TestSizeSettings_Validate(t *testing.T) {
	tests := []struct {
		name     string
		settings sizeSettings
		err      string
	}{
		{name: "defaults", settings: defaultSizeSettings()},
		{name: "valid globs", settings: sizeSettings{MaxKiB: 1, Exempt: []string{"a/**/b", lockGlob, "[a-c]?.txt"}}},
		{name: "zero limit", settings: sizeSettings{}, err: "maxKib: must be at least 1"},
		{name: "negative limit", settings: sizeSettings{MaxKiB: -4}, err: "maxKib: must be at least 1"},
		{name: "bad glob", settings: sizeSettings{MaxKiB: 1, Exempt: []string{"ok", "a/[b"}}, err: `exempt: bad glob "a/[b"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.settings.Validate()
			switch {
			case tt.err == "" && err != nil:
				t.Fatalf("Validate = %v, want nil", err)
			case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
				t.Errorf("Validate = %v, want it to contain %q", err, tt.err)
			}
		})
	}
}
