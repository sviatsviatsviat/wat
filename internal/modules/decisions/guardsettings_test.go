package decisions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const keyBase = "base"

func TestGuardSettings_defaults(t *testing.T) {
	s := settingtest.New[guardSettings]()
	if s.Base != mainBranch || s.Cite != "" || !reflect.DeepEqual(s.Records, []string{"docs/decisions/*.md"}) {
		t.Errorf("settings = %+v, want main, the docs/decisions records and no cite", s)
	}
	if err := settingtest.Read(settingtest.New[guardSettings](), "hooks", nil); err != nil {
		t.Errorf("Read of no table: %v", err)
	}
}

func TestGuardSettings_Read(t *testing.T) {
	tests := []struct {
		name    string
		table   setting.Table
		wantErr []string
	}{
		{name: "records of two kinds", table: setting.Table{keyBase: mainBranch, nameRecords: []any{"docs/decisions/*.md", "adr/**/*.md"}}},
		{name: "the guard switched off", table: setting.Table{nameRecords: []any{}}},
		{name: "an empty base", table: setting.Table{keyBase: ""}, wantErr: []string{"hooks.base: must not be empty"}},
		{name: "a bad glob", table: setting.Table{nameRecords: []any{"docs/[a"}}, wantErr: []string{`hooks.records: bad glob "docs/[a"`}},
		{name: "every problem is reported", table: setting.Table{keyBase: "", nameRecords: []any{"["}}, wantErr: []string{"hooks.base: must not be empty", `hooks.records: bad glob "["`}},
		{name: "a typo", table: setting.Table{"recods": []any{}}, wantErr: []string{"unknown key hooks.recods"}},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, settingtest.Read(settingtest.New[guardSettings](), "hooks", tt.table), tt.wantErr)
	}
}
