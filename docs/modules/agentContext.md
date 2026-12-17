# `agentContext`

Wires a repository's agent instructions the same way for every agent: one `AGENTS.md`, and one set of skills that Claude Code also sees.

## Checks

- `agentsImport`: reports a `CLAUDE.md` at the repository root that is missing or has no line that is exactly `@AGENTS.md`.
- `skills`: reads each directory of `.agents/skills`. Its `SKILL.md` must exist and start with `---` frontmatter whose `name` equals the directory name (kebab-case) and whose one-line `description` is at most 1024 characters. `.claude/skills` must be a symlink to `../.agents/skills`, and must not exist without `.agents/skills`. A folded `description: >` is read as `>`, and a checkout without symlink support reports the link as missing.

## Hooks

None.

## Settings

None besides the `enabled` switches.
