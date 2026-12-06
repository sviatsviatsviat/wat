package exemptions

import (
	"reflect"
	"strings"
	"testing"
)

func TestNewSettings_defaultsAreValidAndProtectWat(t *testing.T) {
	s, ok := NewSettings().(*settings)
	if !ok {
		t.Fatalf("NewSettings returned %T, want *settings", NewSettings())
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate on the defaults: %v", err)
	}
	if s.Base != mainBranch || s.Cite != "" {
		t.Errorf("base = %q, cite = %q, want main and empty", s.Base, s.Cite)
	}
	wantGlobs := []string{".wat/*.toml", claudeSettings, ".github/hooks/wat.json", ".cursor/hooks.json"}
	var globs []string
	for _, c := range s.Config {
		globs = append(globs, c.Glob)
	}
	if !reflect.DeepEqual(globs, wantGlobs) {
		t.Errorf("config globs = %q, want %q", globs, wantGlobs)
	}
	if NewSettings().(*settings) == s {
		t.Error("NewSettings returned a shared value")
	}
}

func TestSettings_Validate(t *testing.T) {
	with := func(edit func(*settings)) *settings {
		s := NewSettings().(*settings)
		edit(s)
		return s
	}
	tests := []struct {
		name    string
		s       *settings
		wantErr []string
	}{
		{name: "a JavaScript repository", s: jsSettings()},
		{name: "an empty base", s: with(func(s *settings) { s.Base = "" }), wantErr: []string{"base must not be empty"}},
		{name: "a lookahead is not RE2", s: with(func(s *settings) { s.Inline = []string{`a(?=b)`} }), wantErr: []string{`inline: bad pattern "a(?=b)"`}},
		{name: "a backreference is not RE2", s: with(func(s *settings) { s.Weakening = []string{`(a)\1`} }), wantErr: []string{"weakening: bad pattern"}},
		{name: "a bad skip list pattern", s: with(func(s *settings) { s.SkipLists = []string{`(`} }), wantErr: []string{"skip-lists: bad pattern"}},
		{name: "a bad code glob", s: with(func(s *settings) { s.Code = []string{"a/[b"} }), wantErr: []string{`code: bad glob "a/[b"`}},
		{name: "a bad ignore glob", s: with(func(s *settings) { s.IgnoreFiles = []string{"["} }), wantErr: []string{`ignore-files: bad glob "["`}},
		{name: "a config entry without a glob", s: with(func(s *settings) { s.Config = []configEntry{{}} }), wantErr: []string{"config[1]: glob must not be empty"}},
		{name: "a bad config glob", s: with(func(s *settings) { s.Config = []configEntry{{Glob: "["}} }), wantErr: []string{`config[1]: bad glob "["`}},
		{name: "an unknown compare", s: with(func(s *settings) { s.Config = []configEntry{{Glob: "a", Compare: "words"}} }), wantErr: []string{`config[1]: compare must be "quoted" or "lines", not "words"`}},
		{name: "both compare values", s: with(func(s *settings) {
			s.Config = []configEntry{{Glob: "a", Compare: "quoted"}, {Glob: "b", Compare: "lines"}}
		})},
		{name: "a bad protect pattern", s: with(func(s *settings) { s.Config = []configEntry{{Glob: "a"}, {Glob: "b", Protect: "["}} }), wantErr: []string{"config[2] protect: bad pattern"}},
		{
			name: "every problem is reported",
			s: with(func(s *settings) {
				s.Base, s.Inline = "", []string{"("}
			}),
			wantErr: []string{"base must not be empty", "inline: bad pattern"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.s.Validate()
			if len(tt.wantErr) == 0 {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate = nil, want %q", tt.wantErr)
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("Validate = %v, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestNewRule_rejectsWhatValidateWould(t *testing.T) {
	if _, err := newRule(&settings{Inline: []string{"("}}); err == nil {
		t.Error("newRule with a bad inline pattern = nil error")
	}
	if _, err := newRule(&settings{Config: []configEntry{{Glob: "a", Protect: "("}}}); err == nil {
		t.Error("newRule with a bad protect pattern = nil error")
	}
}
