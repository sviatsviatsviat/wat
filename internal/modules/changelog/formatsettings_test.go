package changelog

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

func TestFormatSettings_Validate(t *testing.T) {
	tests := []struct {
		name  string
		table string
		want  formatSettings
		err   string
	}{
		{name: "defaults", want: formatSettings{Enabled: true, VersionSource: sourceNone}},
		{name: "package-json", table: `{"version-source": "package-json", "v-prefix": true}`, want: formatSettings{Enabled: true, VersionSource: sourcePackageJSON, VPrefix: true}},
		{name: "git-tags", table: `{"version-source": "git-tags"}`, want: formatSettings{Enabled: true, VersionSource: sourceGitTags}},
		{name: "empty", table: `{"version-source": ""}`, err: `changelog.format.version-source: must be "none", "package-json" or "git-tags", not ""`},
		{name: "unknown", table: `{"version-source": "npm"}`, err: `changelog.format.version-source: must be "none", "package-json" or "git-tags", not "npm"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := settingstest.Read("changelog.format", defaultFormatSettings(), tt.table)
			switch {
			case tt.err == "" && (err != nil || got != tt.want):
				t.Fatalf("Read = %+v, %v, want %+v", got, err, tt.want)
			case tt.err != "" && (err == nil || err.Error() != tt.err):
				t.Fatalf("Read error = %v, want %q", err, tt.err)
			}
		})
	}
}
