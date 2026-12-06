---
name: ci-pins
description: Keep GitHub Actions, Go tools and Dev Container features exactly pinned and in step across wat. Use when editing .github/workflows or .devcontainer, bumping a tool or an action, or reviewing CI config.
---

# CI and tool pins

Every version is exact: an action's `uses:` is an `@vN.N.N` tag, and a tool in a workflow command, a Dev Container feature or install instructions names its full version. Never `@latest`, a branch, or a floating `@vN` or `@vN.N` tag.

To bump one dependency:

1. Find every reference with `rg`. golangci-lint, for example, is pinned in `.github/workflows/ci.yml`, `.devcontainer/devcontainer.json`, `AGENTS.md` and `CONTRIBUTING.md`; govulncheck in every workflow command that runs it; an action in each `uses:` of it.
2. Update all of them in the same change, and leave unrelated pins alone unless compatibility needs another bump.
3. Audit the workflows; both commands must print nothing:

   ```bash
   rg 'uses:\s*[\w./-]+@v\d+(\.\d+)?$' .github/workflows
   rg '@(latest|main|master)\b' .github .devcontainer
   ```

4. Run the full check from AGENTS.md when the bump affects the build.
