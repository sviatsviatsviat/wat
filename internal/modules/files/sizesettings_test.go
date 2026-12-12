package files

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

func TestSizeSettings_Validate(t *testing.T) {
	tests := []struct {
		name  string
		table string
		want  sizeSettings
		errs  []string
	}{
		{name: "defaults", want: sizeSettings{Enabled: true, MaxKiB: defaultMaxKiB, Exempt: []string{}}},
		{
			name:  "valid globs",
			table: `{"max-kib": 1, "exempt": ["a/**/b", "*.lock", "[a-c]?.txt"]}`,
			want:  sizeSettings{Enabled: true, MaxKiB: 1, Exempt: []string{"a/**/b", lockGlob, "[a-c]?.txt"}},
		},
		{name: "zero limit", table: `{"max-kib": 0}`, errs: []string{"files.size.max-kib: must be at least 1"}},
		{name: "negative limit", table: `{"max-kib": -4}`, errs: []string{"files.size.max-kib: must be at least 1"}},
		{name: "bad glob", table: `{"exempt": ["ok", "a/[b"]}`, errs: []string{`files.size.exempt: bad glob "a/[b"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := settingstest.Read("files.size", defaultSizeSettings(), tt.table)
			if len(tt.errs) == 0 {
				if err != nil || !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("Read = %+v, %v, want %+v", got, err, tt.want)
				}
				return
			}
			for _, want := range tt.errs {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("Read error = %v, want it to contain %q", err, want)
				}
			}
		})
	}
}
