package decisions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

// newGuardSettings returns the defaults of the hooks as the pointer the hooks run with.
func newGuardSettings() *guardSettings {
	s := defaultGuardSettings()
	return &s
}

func TestGuardSettings_defaults(t *testing.T) {
	s := defaultGuardSettings()
	if s.Base != mainBranch || s.Cite != "" || !reflect.DeepEqual(s.Records, []string{"docs/decisions/*.md"}) {
		t.Errorf("settings = %+v, want main, the docs/decisions records and no cite", s)
	}
	if _, err := settingtest.Read("decisions.hooks", defaultGuardSettings(), ""); err != nil {
		t.Errorf("Read of no table: %v", err)
	}
}

func TestGuardSettings_Validate(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		wantErr []string
	}{
		{name: "records of two kinds", table: `{"base": "main", "records": ["docs/decisions/*.md", "adr/**/*.md"]}`},
		{name: "the guard switched off", table: `{"records": []}`},
		{name: "an empty base", table: `{"base": ""}`, wantErr: []string{"decisions.hooks.base: must not be empty"}},
		{name: "a bad glob", table: `{"records": ["docs/[a"]}`, wantErr: []string{`decisions.hooks.records: bad glob "docs/[a"`}},
		{name: "every problem is reported", table: `{"base": "", "records": ["["]}`, wantErr: []string{"decisions.hooks.base: must not be empty", `decisions.hooks.records: bad glob "["`}},
		{name: "a typo", table: `{"recods": []}`, wantErr: []string{"unknown key decisions.hooks.recods"}},
	}
	for _, tt := range tests {
		_, err := settingtest.Read("decisions.hooks", defaultGuardSettings(), tt.table)
		consenttest.AssertValidate(t, tt.name, err, tt.wantErr)
	}
}
