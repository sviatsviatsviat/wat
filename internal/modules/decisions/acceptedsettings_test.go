package decisions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules/rulestest"
)

func TestAcceptedSettings_defaults(t *testing.T) {
	s := defaultAcceptedSettings()
	if !s.Enabled || s.Cite != "" || !reflect.DeepEqual(s.Records, []string{"docs/decisions/*.md"}) {
		t.Errorf("settings = %+v, want the check on, the docs/decisions records and no cite", s)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate of the defaults = %v, want nil", err)
	}
}

func TestAcceptedSettings_Validate(t *testing.T) {
	tests := []struct {
		name     string
		settings acceptedSettings
		wantErr  []string
	}{
		{name: "records of two kinds", settings: acceptedSettings{Records: []string{"docs/decisions/*.md", "adr/**/*.md"}}},
		{name: "no records", settings: acceptedSettings{}},
		{name: "a bad glob", settings: acceptedSettings{Records: []string{"docs/[a"}}, wantErr: []string{`records: bad glob "docs/[a"`}},
	}
	for _, tt := range tests {
		rulestest.AssertValidate(t, tt.name, tt.settings.Validate(), tt.wantErr)
	}
}
