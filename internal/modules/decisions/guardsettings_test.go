package decisions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestNewSettings_defaultsAreValid(t *testing.T) {
	s, ok := NewSettings().(*guardSettings)
	if !ok {
		t.Fatalf("NewSettings returned %T, want *guardSettings", NewSettings())
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate on the defaults: %v", err)
	}
	if s.Base != mainBranch || s.Cite != "" || !reflect.DeepEqual(s.Records, []string{"docs/decisions/*.md"}) {
		t.Errorf("settings = %+v, want main, the docs/decisions records and no cite", s)
	}
	if NewSettings().(*guardSettings) == s {
		t.Error("NewSettings returned a shared value")
	}
}

func TestGuardSettings_Validate(t *testing.T) {
	tests := []struct {
		name    string
		s       *guardSettings
		wantErr []string
	}{
		{name: "records of two kinds", s: &guardSettings{Base: mainBranch, Records: []string{"docs/decisions/*.md", "adr/**/*.md"}}},
		{name: "the guard switched off", s: &guardSettings{Base: mainBranch}},
		{name: "an empty base", s: &guardSettings{Records: []string{"*.md"}}, wantErr: []string{"base must not be empty"}},
		{name: "a bad glob", s: &guardSettings{Base: mainBranch, Records: []string{"docs/[a"}}, wantErr: []string{`records: bad glob "docs/[a"`}},
		{name: "every problem is reported", s: &guardSettings{Records: []string{"["}}, wantErr: []string{"base must not be empty", `records: bad glob "["`}},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, tt.s.Validate(), tt.wantErr)
	}
}
