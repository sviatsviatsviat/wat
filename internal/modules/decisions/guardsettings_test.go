package decisions

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func newGuardSettings() *guardSettings {
	s := defaultGuardSettings()
	return &s
}

func TestGuardSettings_defaults(t *testing.T) {
	s := defaultGuardSettings()
	if s.Base != mainBranch || s.Cite != "" || !reflect.DeepEqual(s.Records, []string{"docs/decisions/*.md"}) {
		t.Errorf("settings = %+v, want main, the docs/decisions records and no cite", s)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate of the defaults = %v, want nil", err)
	}
}

func TestGuardSettings_Validate(t *testing.T) {
	tests := []struct {
		name     string
		settings guardSettings
		wantErr  []string
	}{
		{name: "records of two kinds", settings: guardSettings{Base: mainBranch, Records: []string{"docs/decisions/*.md", "adr/**/*.md"}}},
		{name: "the guard switched off", settings: guardSettings{Base: mainBranch}},
		{name: "an empty base", settings: guardSettings{}, wantErr: []string{"base: must not be empty"}},
		{name: "a bad glob", settings: guardSettings{Base: mainBranch, Records: []string{"docs/[a"}}, wantErr: []string{`records: bad glob "docs/[a"`}},
		{name: "every problem is reported", settings: guardSettings{Records: []string{"["}}, wantErr: []string{"base: must not be empty", `records: bad glob "["`}},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, tt.settings.Validate(), tt.wantErr)
	}
}

func TestGuardSettings_scan_missingBaseIsAnError(t *testing.T) {
	got, err := newGuardSettings().scan().FollowUp(context.Background(), &consenttest.Repo{Err: branch.ErrNoBase})
	want := `the decisions guard compares with the branch "main", which does not exist; set hooks.base of the decisions module in .wat.json`
	if got != "" || !errors.Is(err, branch.ErrNoBase) || !strings.Contains(err.Error(), want) {
		t.Fatalf("FollowUp = %q, %v, want an error with %q", got, err, want)
	}
}
