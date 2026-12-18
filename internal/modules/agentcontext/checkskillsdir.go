package agentcontext

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

func checkSkillsDir(repo *checks.Repo, dir string) error {
	entries, err := fs.ReadDir(repo.FS, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		// Files directly in the directory are not skills. A symlink counts when
		// it leads to a directory, or to nothing: a skill that cannot be loaded.
		info, err := fs.Stat(repo.FS, path.Join(dir, entry.Name()))
		if err == nil && !info.IsDir() {
			continue
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := checkSkill(repo, dir, entry.Name()); err != nil {
			return err
		}
	}
	return nil
}

func checkSkill(repo *checks.Repo, parent, dir string) error {
	where := path.Join(parent, dir, skillFile)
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

const skillFile = "SKILL.md"

const maxDescription = 1024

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
