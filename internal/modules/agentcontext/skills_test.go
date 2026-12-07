package agentcontext

import (
	"cmp"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	noDescription = "missing one-line description"
	adrSkill      = ".agents/skills/adr/SKILL.md"
	linkSkill     = ".claude/skills"
)

// skillText is a SKILL.md with the given frontmatter lines.
func skillText(lines ...string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(fmt.Sprintf("---\n%s\n---\nBody.\n", strings.Join(lines, "\n")))}
}

// symlink is a MapFS symlink to target.
func symlink(target string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink}
}

// skillFinding is a finding of the skills check at where.
func skillFinding(where, message string) checksapi.Finding {
	return checksapi.Finding{Module: moduleName, Check: "skills", Where: where, Message: message}
}

var skillFileCases = []struct {
	name  string
	dir   string // the skill directory the findings are in; "adr" when empty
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

func TestCheckSkills_skillFile(t *testing.T) {
	for _, tt := range skillFileCases {
		t.Run(tt.name, func(t *testing.T) {
			tree := fstest.MapFS{linkSkill: symlink(linkWant)}
			for name, file := range tt.files {
				tree[name] = file
			}
			dir := cmp.Or(tt.dir, "adr")
			var want []checksapi.Finding
			for _, msg := range tt.want {
				want = append(want, skillFinding(fmt.Sprintf("%s/%s/SKILL.md", skillsDir, dir), msg))
			}
			if got := runCheck(t, "skills", checkSkills, tree); !reflect.DeepEqual(got, want) {
				t.Fatalf("findings = %v, want %v", got, want)
			}
		})
	}
}

func TestCheckSkills_link(t *testing.T) {
	skills := fstest.MapFile{Data: []byte("---\nname: adr\ndescription: x\n---\n")}
	tests := []struct {
		name string
		tree fstest.MapFS
		want []checksapi.Finding
	}{
		{name: "a project without skills", tree: fstest.MapFS{"CLAUDE.md": {Data: []byte("x")}}},
		{name: "skills that .claude/skills links to", tree: fstest.MapFS{adrSkill: &skills, linkSkill: symlink("../.agents/skills")}},
		{name: "a target that cleans to the skills", tree: fstest.MapFS{adrSkill: &skills, linkSkill: symlink("../.agents/./skills/")}},
		{
			name: "files directly in the skills directory are not skills",
			tree: fstest.MapFS{adrSkill: &skills, ".agents/skills/README.md": {Data: []byte("x")}, linkSkill: symlink("../.agents/skills")},
		},
		{
			name: "no link once the project has skills",
			tree: fstest.MapFS{adrSkill: &skills},
			want: []checksapi.Finding{skillFinding(linkSkill, "must be a symlink to ../.agents/skills")},
		},
		{
			name: "a directory in place of the link",
			tree: fstest.MapFS{adrSkill: &skills, ".claude/skills/adr/SKILL.md": &skills},
			want: []checksapi.Finding{skillFinding(linkSkill, "must be a symlink to ../.agents/skills")},
		},
		{
			name: "a link to another directory",
			tree: fstest.MapFS{adrSkill: &skills, linkSkill: symlink("../other")},
			want: []checksapi.Finding{skillFinding(linkSkill, "points to ../other, expected ../.agents/skills")},
		},
		{
			name: "a target resolved against the repository root, not .claude",
			tree: fstest.MapFS{adrSkill: &skills, linkSkill: symlink(".agents/skills")},
			want: []checksapi.Finding{skillFinding(linkSkill, "points to .agents/skills, expected ../.agents/skills")},
		},
		{
			name: "a link left behind without project skills",
			tree: fstest.MapFS{linkSkill: symlink("../.agents/skills")},
			want: []checksapi.Finding{skillFinding(linkSkill, "must not exist without .agents/skills")},
		},
		{
			name: "a directory left behind without project skills",
			tree: fstest.MapFS{".claude/skills/x/SKILL.md": &skills},
			want: []checksapi.Finding{skillFinding(linkSkill, "must not exist without .agents/skills")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runCheck(t, "skills", checkSkills, tt.tree); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckSkills_skillsAreJudgedWithTheLink(t *testing.T) {
	tree := fstest.MapFS{
		".agents/skills/other/SKILL.md": skillText("name: adr", "description: Record a decision."),
		".agents/skills/b/SKILL.md":     skillText("name: b", "description: x"),
		linkSkill:                       symlink("../.agents/skills"),
	}
	want := []checksapi.Finding{skillFinding(".agents/skills/other/SKILL.md", `name "adr" must equal directory "other"`)}
	if got := runCheck(t, "skills", checkSkills, tree); !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
