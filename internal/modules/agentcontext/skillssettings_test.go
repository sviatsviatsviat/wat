package agentcontext

import (
	"reflect"
	"testing"
)

const messyDir = "./plugin//skills/"

func TestSkillsSettings_Validate(t *testing.T) {
	tests := []struct {
		name string
		dirs []string
		err  string
	}{
		{name: "defaults", dirs: defaultSkillsSettings().Dirs},
		{name: "several directories", dirs: []string{defaultSkillsDir, "plugin/skills/"}},
		{name: "none", dirs: []string{}},
		{name: "empty", dirs: []string{"a", ""}, err: "dirs: must not be empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if err := (skillsSettings{Dirs: tt.dirs}).Validate(); err != nil {
				got = err.Error()
			}
			if got != tt.err {
				t.Errorf("Validate = %q, want %q", got, tt.err)
			}
		})
	}
}

func TestSkillsSettings_dirs(t *testing.T) {
	in := []string{messyDir, defaultSkillsDir}
	s := skillsSettings{Dirs: in}
	want := []string{pluginDir, defaultSkillsDir}
	if got := s.dirs(); !reflect.DeepEqual(got, want) {
		t.Errorf("dirs() = %v, want %v", got, want)
	}
	if !reflect.DeepEqual(in, []string{messyDir, defaultSkillsDir}) {
		t.Errorf("Dirs = %v, want it unchanged", in)
	}
}

func TestDefaultSkillsSettings_freshSlice(t *testing.T) {
	first := defaultSkillsSettings()
	first.Dirs[0] = "changed"
	if got := defaultSkillsSettings().Dirs[0]; got != defaultSkillsDir {
		t.Errorf("default dir = %q, want .agents/skills", got)
	}
}
