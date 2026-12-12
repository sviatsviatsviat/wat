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

const skillsDir = ".agents/skills"

const claudeSkillsDir = ".claude/skills"

const skillFile = "SKILL.md"

const maxDescription = 1024

const claudeDir = ".claude"

const linkWant = "../.agents/skills"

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
		// Codex, Cline and Claude Code all accept a description of this length.
		repo.Fail(where, fmt.Sprintf("description exceeds %d characters", maxDescription))
	}
	return nil
}

var frontmatter = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n`)

var nameLine = regexp.MustCompile(`(?m)^name:\s*(.+)$`)

var descriptionLine = regexp.MustCompile(`(?m)^description:\s*(.+)$`)

var kebabCase = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func valueOf(re *regexp.Regexp, text string) string {
	if m := re.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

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
