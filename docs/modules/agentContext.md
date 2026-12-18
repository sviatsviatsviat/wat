# `agentContext`

Keeps a repository's agent instructions in one `AGENTS.md` that Claude Code imports, and its skills in one valid format.

## Checks

- `agentsImport`: reports a `CLAUDE.md` at the repository root that is missing or has no line that is exactly `@AGENTS.md`.
- `skills`: reads each directory of each path in `dirs`; a path that does not exist is skipped. Each skill's `SKILL.md` must exist and start with `---` frontmatter whose `name` equals the directory name (kebab-case) and whose one-line `description` is at most 1024 characters. A folded `description: >` is read as `>`. A symlink, whether the directory itself or a skill in it, is followed, and one that leads nowhere is a skill without `SKILL.md`; none is required.

## Hooks

None.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `skills.dirs` | `[".agents/skills"]` | Directories of skills to check, such as `.claude/skills` or `plugin/skills`; each is relative and inside the repository. |
