package agentcontext

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	skillsDir       = ".agents/skills"
	claudeDir       = ".claude"
	claudeSkillsDir = ".claude/skills"
	skillFile       = "SKILL.md"
	linkWant        = "../.agents/skills"
	// maxDescription is the longest skill description, in characters, that
	// Codex, Cline and Claude Code share.
	maxDescription = 1024
)

var (
	// frontmatter is the leading "---" block of a skill file; its first group
	// is the block's text.
	frontmatter = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n`)
	// nameLine and descriptionLine are single-line YAML values; the first
	// group is the value.
	nameLine        = regexp.MustCompile(`(?m)^name:\s*(.+)$`)
	descriptionLine = regexp.MustCompile(`(?m)^description:\s*(.+)$`)
	kebabCase       = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// checkSkills judges the skills in .agents/skills and the link from
// .claude/skills to them. A repository without .agents/skills has no skills of
// its own and passes, unless a .claude/skills is left behind.
func checkSkills(_ context.Context, repo *checksapi.Repo) error {
	entries, err := fs.ReadDir(repo.FS, skillsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return checkNoStrayLink(repo)
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		// Files directly in the directory are not skills.
		if !entry.IsDir() {
			continue
		}
		if err := checkSkill(repo, entry.Name()); err != nil {
			return err
		}
	}
	return checkLink(repo)
}

// checkNoStrayLink reports a .claude/skills, even a broken link, when there is
// no .agents/skills for it to point to.
func checkNoStrayLink(repo *checksapi.Repo) error {
	_, err := fs.Lstat(repo.FS, claudeSkillsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	repo.Fail(claudeSkillsDir, "must not exist without "+skillsDir)
	return nil
}

// checkSkill reports what is wrong with the SKILL.md of the skill directory
// dir, at that file.
func checkSkill(repo *checksapi.Repo, dir string) error {
	where := path.Join(skillsDir, dir, skillFile)
	data, err := fs.ReadFile(repo.FS, where)
	if errors.Is(err, fs.ErrNotExist) {
		repo.Fail(where, "missing "+skillFile)
		return nil
	}
	if err != nil {
		return err
	}
	match := frontmatter.FindStringSubmatch(string(data))
	if match == nil {
		repo.Fail(where, "missing YAML frontmatter")
		return nil
	}
	if name := valueOf(nameLine, match[1]); name != dir {
		repo.Fail(where, fmt.Sprintf(`name "%s" must equal directory "%s"`, name, dir))
	}
	if !kebabCase.MatchString(dir) {
		repo.Fail(where, "name must be kebab-case")
	}
	switch description := valueOf(descriptionLine, match[1]); {
	case description == "":
		repo.Fail(where, "missing one-line description")
	case utf8.RuneCountInString(description) > maxDescription:
		repo.Fail(where, fmt.Sprintf("description exceeds %d characters", maxDescription))
	}
	return nil
}

// valueOf returns the trimmed first group of the first match of re in text, or
// "" when there is none.
func valueOf(re *regexp.Regexp, text string) string {
	if m := re.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// checkLink reports a .claude/skills that is not a symlink to .agents/skills.
// The target is resolved against .claude and compared by its cleaned path, so
// "../.agents/skills" and ".././.agents/skills/" both pass.
func checkLink(repo *checksapi.Repo) error {
	info, err := fs.Lstat(repo.FS, claudeSkillsDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		repo.Fail(claudeSkillsDir, "must be a symlink to "+linkWant)
		return nil
	}
	target, err := fs.ReadLink(repo.FS, claudeSkillsDir)
	if err != nil {
		return err
	}
	if path.Join(claudeDir, filepath.ToSlash(target)) != skillsDir {
		repo.Fail(claudeSkillsDir, fmt.Sprintf("points to %s, expected %s", target, linkWant))
	}
	return nil
}
