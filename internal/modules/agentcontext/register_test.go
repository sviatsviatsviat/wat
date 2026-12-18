package agentcontext

import (
	"context"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const (
	pluginDir   = "plugin/skills"
	pluginSkill = pluginDir + "/adr/SKILL.md"
)

func TestCheckSkills(t *testing.T) {
	bad := skillText("name: other", "description: x")
	unmatched := func(where string) string {
		return skillFinding(where, `name "other" must equal directory "adr"`)
	}
	tests := []struct {
		name string
		dirs []string
		tree fstest.MapFS
		want []string
	}{
		{name: "a directory that is not listed is not read", dirs: []string{defaultSkillsDir}, tree: fstest.MapFS{pluginSkill: bad}},
		{
			name: "each listed directory is read, in order",
			dirs: []string{pluginDir, defaultSkillsDir},
			tree: fstest.MapFS{pluginSkill: bad, adrSkill: bad},
			want: []string{unmatched(pluginSkill), unmatched(adrSkill)},
		},
		{name: "a directory is cleaned", dirs: []string{"./plugin//skills/"}, tree: fstest.MapFS{pluginSkill: bad}, want: []string{unmatched(pluginSkill)}},
		{name: "no directories", tree: fstest.MapFS{adrSkill: bad}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := func(ctx context.Context, repo *checks.Repo) error {
				return checkSkills(ctx, repo, skillsSettings{Dirs: tt.dirs})
			}
			if got := runCheck(t, run, tt.tree); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}
