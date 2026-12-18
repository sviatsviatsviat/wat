package agentcontext

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const (
	claudeDir     = ".claude/skills"
	noDescription = "missing one-line description"
	adrSkill      = ".agents/skills/adr/SKILL.md"
)

func skillText(lines ...string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(fmt.Sprintf("---\n%s\n---\nBody.\n", strings.Join(lines, "\n")))}
}

func checkDir(dir string) func(context.Context, *checks.Repo) error {
	return func(_ context.Context, repo *checks.Repo) error { return checkSkillsDir(repo, dir) }
}

func skillFinding(where, message string) string {
	return fmt.Sprintf("%s: %s", where, message)
}

var skillFileCases = []struct {
	name  string
	dir   string
	files map[string]*fstest.MapFile
	want  []string
}{
	{name: "a valid skill", files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr", "description: Record a decision.")}},
	{
		name:  "a description at the limit",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr", "description: "+strings.Repeat("é", 1024))},
	},
	{name: "a missing SKILL.md", files: map[string]*fstest.MapFile{".agents/skills/adr/notes.md": {Data: []byte("x")}}, want: []string{"missing SKILL.md"}},
	{name: "no frontmatter", files: map[string]*fstest.MapFile{adrSkill: {Data: []byte("# adr\n")}}, want: []string{"missing YAML frontmatter"}},
	{
		name:  "a frontmatter that is never closed",
		files: map[string]*fstest.MapFile{adrSkill: {Data: []byte("---\nname: adr\ndescription: x\n")}},
		want:  []string{"missing YAML frontmatter"},
	},
	{
		name:  "a name that differs from the directory",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: other", "description: Records.")},
		want:  []string{`name "other" must equal directory "adr"`},
	},
	{
		name:  "no name",
		files: map[string]*fstest.MapFile{adrSkill: skillText("description: Records.")},
		want:  []string{`name "" must equal directory "adr"`},
	},
	{
		name:  "a name that is trimmed",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name:   adr  ", "description: Records.")},
	},
	{
		name:  "no description",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr")},
		want:  []string{noDescription},
	},
	{
		name:  "an empty description",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr", "description:")},
		want:  []string{noDescription},
	},
	{
		name:  "a description over the limit",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr", "description: "+strings.Repeat("x", 1025))},
		want:  []string{"description exceeds 1024 characters"},
	},
	{
		name:  "a folded description is read as its marker",
		files: map[string]*fstest.MapFile{adrSkill: skillText("name: adr", "description: >", "  Records.")},
	},
	{
		name:  "several problems in one file, in order",
		dir:   "New_Adr",
		files: map[string]*fstest.MapFile{".agents/skills/New_Adr/SKILL.md": skillText("name: x")},
		want: []string{
			`name "x" must equal directory "New_Adr"`,
			"name must be kebab-case",
			noDescription,
		},
	},
}

func TestCheckSkillsDir_skillFile(t *testing.T) {
	for _, tt := range skillFileCases {
		t.Run(tt.name, func(t *testing.T) {
			tree := fstest.MapFS{}
			for name, file := range tt.files {
				tree[name] = file
			}
			dir := cmp.Or(tt.dir, "adr")
			var want []string
			for _, msg := range tt.want {
				want = append(want, skillFinding(fmt.Sprintf("%s/%s/SKILL.md", defaultSkillsDir, dir), msg))
			}
			if got := runCheck(t, checkDir(defaultSkillsDir), tree); !reflect.DeepEqual(got, want) {
				t.Fatalf("findings = %v, want %v", got, want)
			}
		})
	}
}

func symlink(target string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink}
}

func TestCheckSkillsDir_entries(t *testing.T) {
	bad := skillText("name: other", "description: x")
	badFinding := skillFinding(claudeDir+"/adr/SKILL.md", `name "other" must equal directory "adr"`)
	tests := []struct {
		name string
		tree fstest.MapFS
		want []string
	}{
		{name: "a missing directory", tree: fstest.MapFS{"CLAUDE.md": {Data: []byte("x")}}},
		{name: "files directly in the directory are not skills", tree: fstest.MapFS{claudeDir + "/README.md": {Data: []byte("x")}}},
		{name: "a directory that is a symlink is read", tree: fstest.MapFS{adrSkill: bad, claudeDir: symlink("../.agents/skills")}, want: []string{badFinding}},
		{
			name: "a skill that is a symlink to a directory is read",
			tree: fstest.MapFS{adrSkill: bad, claudeDir + "/adr": symlink("../../.agents/skills/adr")},
			want: []string{badFinding},
		},
		{
			name: "a dangling symlink is a skill without SKILL.md",
			tree: fstest.MapFS{claudeDir + "/adr": symlink("../../gone")},
			want: []string{skillFinding(claudeDir+"/adr/SKILL.md", "missing SKILL.md")},
		},
		{name: "a symlink to a file is not a skill", tree: fstest.MapFS{claudeDir + "/notes.md": symlink("../../README.md"), "README.md": {Data: []byte("x")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runCheck(t, checkDir(claudeDir), tt.tree); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}
