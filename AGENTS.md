# Repository instructions

wat is a Go 1.27.5 module (`github.com/sviatsviatsviat/wat`) and CLI that ships repository checks as built-in modules, which a repository configures with one `.wat.json` file at its root, and removes the old hook entries of Claude Code, GitHub Copilot and Cursor. Its Go packages are all internal: nothing outside the repository imports them. Its users are the people who run the CLI on a repository, and in its CI; they see the CLI and the output of its checks.

Read these committed references before changing behavior:

- The `depguard` rules in [.golangci.yml](.golangci.yml): which package may import which.
- The code of the package you touch: its godoc and comments describe its behavior and contracts. Packages have no separate specifications; do not add one.
- The public contract is the CLI: `wat --help` and `wat <command> --help`. The Go packages are internal; their godoc (`go doc ./internal/core/checks`) is the contract between wat's own packages.
- [CHANGELOG](CHANGELOG.md): what each release changed for users.

## Commands

- `./scripts/check.sh` is the full check. Run it after the final change; coding agents must get a passing run before reporting completion. It prints nothing on success, except warnings that do not fail it: act on each before reporting completion, as its text says. It needs `origin/main` and, outside the Dev Container, the tools that `./scripts/doctor.sh` checks for. CI also runs `govulncheck` and checks Windows. [Dev Container](.devcontainer/README.md)
- `./scripts/doctor.sh` tells whether the tools that the check and the contribution workflow need are installed; it installs none.
- `./scripts/build.sh` builds the CLI in the repository root, to try it by hand.
- `go test` runs some of the tests while you work. One package: `go test ./cmd/wat/internal/checkcmd`. By name: `go test ./internal/agents/claude/... -run TestReconcile`. End to end, through the built CLI: `go test ./e2e`.
- `bin/custom-gcl run ./...` runs golangci-lint with the `gopinionated-lint` plugins. Build it with `golangci-lint custom` using the pinned [.custom-gcl.yml](.custom-gcl.yml). Outside the Dev Container, install the builder with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`.
- `go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/<rule>@v0.1.0 .` runs a standalone analyzer, with `-fix` before `.` for commands that support fixes. [Available commands](https://github.com/sviatsviatsviat/opinionated/blob/gopinionated-lint/v0.1.0/gopinionated-lint/README.md)
- `changelog` reads, checks and edits `CHANGELOG.md`, and `adr` writes, reads and checks the decision records in `docs/decisions`. Outside the Dev Container, install them with `go install github.com/sviatsviatsviat/opinionated/changelog@v0.4.0` and `go install github.com/sviatsviatsviat/opinionated/adr@v0.1.0`. For Claude Code, run `changelog install claude` and then `adr install claude` once per clone, in that order, and commit `.claude/settings.json`: both pin one marketplace, and `changelog` 0.3.0 and earlier would overwrite the pin of `adr`. [changelog](https://github.com/sviatsviatsviat/opinionated/blob/changelog/v0.4.0/changelog/README.md), [adr](https://github.com/sviatsviatsviat/opinionated/blob/adr/v0.1.0/adr/README.md). `./scripts/check.sh` runs `adr check git origin/main`, which warns of an accepted record that the branch changed.
- `go doc ./internal/core/checks` shows a package's contract; name the package you need.

## How we build things (copy these, not nearby code)

- **Module:** copy [files](internal/modules/files/register.go). Its page copies [files.md](docs/modules/files.md), with the same sections, and the README table links it. Nothing registers itself: `cmd/wat` calls each `Register` in run order.
- **Check with settings:** copy [files](internal/modules/files/), and test its settings as [sizesettings_test.go](internal/modules/files/sizesettings_test.go) does. A default returns fresh slices on every call. A glob or pattern rule stays in the module and is passed to the check as a function.
- **CLI command:** copy [checkcmd](cmd/wat/internal/checkcmd/), a package per command, and add it to the `command-imports-internal-and-kong` rule in `.golangci.yml`. Shared command contracts live in [internal/core/cli](internal/core/cli/), which imports only the standard library. A command's name and summary are a field of `cli` in [main.go](cmd/wat/main.go), which only wires. `New` takes only the command's `Deps`, which `cmd/wat` fills and `Cmd` embeds, tagged `kong:"-"`: inject I/O, environment, file system and process functions. A command names no agent: test it with stubs of its own package, and what one agent does in that agent's package. Cover the public flow in `e2e/`. Help goes to stdout with exit 0, invalid usage to stderr with exit 1.
- **Unit tests:** a test file tests its own source file: expected values are literals, stubs and fixtures stay in its package, and what another package owns is tested there. A function that only composes others, such as a module's `Register`, has no unit test. Copy [cmd_test.go](cmd/wat/internal/checkcmd/cmd_test.go), or [versioncmd](cmd/wat/internal/versioncmd/cmd_test.go) for a command. Never run `wat init` or the built CLI. A merge that takes a map or slice asserts the caller's is unchanged.
- **End-to-end tests:** copy [check_test.go](e2e/check_test.go). They also run on Windows: no hard-coded `/` paths, shells or executable names.
- **Package overviews:** one or two sentences that say what the package is for, as [checkcmd](cmd/wat/internal/checkcmd/doc.go) does. Never narrate its steps, call order or fields: each contract goes on the declaration that owns it, and adding a declaration never means adding to the overview.
- **Comments:** document exported contracts: defaults, units, ownership, failure modes or protocol sources, where they affect a caller's decision. A body comment explains a reason the code cannot express. Copy `HookConfig` in [hookconfig.go](internal/core/hooks/hookconfig.go). A comment that has to change where its code does not likely describes implementation rather than the contract: revert it if the old wording is still true, and otherwise state only the contract and report what made the old wording wrong.

## Starting a change

- One branch per change, `<type>/<slug>`, from `main` updated from `origin` (`git pull --ff-only`). When the change is done, push the branch and open a pull request against `main`. The user reviews and merges; never merge a pull request or push to `main`.
- Inspect the execution path you change, its callers and its tests. For a bug, reproduce it, or state what prevents reproduction.
- A native protocol fact comes from the host's documentation or a captured payload, not from another agent's protocol or memory. Record it, with its link, in the godoc of the exported declaration that relies on it, or in the body of the function that does.
- Stop and ask when the request is ambiguous about anything a user can see: a CLI flag, output or exit code, or the native config `wat install` writes. Also before a change to a `depguard` rule in `.golangci.yml`.
- Ask each decision as a poll question: the options concrete and exclusive, your recommendation first.
- Use the gitignored `plan/` for scratch notes. Durable decisions go into an ADR (the `adr` command and its skill).

## Writing the change

- **Scope:** implement the requested behavior and the supporting changes it needs. No drive-by refactors, renames or reformatting, and do not "fix" another package's design in passing; note it for the user.
- **Simplicity:** the simplest implementation that satisfies the current requirements, reusing the existing packages and helpers. No speculative events, options or compatibility behavior. A new abstraction (interface, generic parameter, option, helper package) needs a concrete responsibility or boundary, or two real call sites today; say which in the plan. Remove what your change made dead.
- **Dependencies:** the only third-party runtime dependency is Kong, imported only by the command package. Another `require` in `go.mod` needs an ADR and the user's consent. Tool and GitHub Action versions are exact (the [ci-pins skill](.agents/skills/ci-pins/SKILL.md)).
- **Failures:** return errors and handle them at the boundaries: the command's exit-code mapping and `wat doctor`'s report. Never hide a failure behind a successful-looking default, such as a skipped config entry reported as installed.
- **Side effects:** registration and package initialization have none, and result and merge operations never mutate caller-owned maps or slices.
- **Checks:** never suppress, skip or loosen a check (vet, lint, tests, govulncheck) to get green. If you think a check is wrong, stop and ask, quoting the exact error.
- **Exemptions need the user's consent.** Never add or widen an exemption without the user saying yes to that specific exemption: a `//nolint`, `//lint:ignore` or `#nosec` directive; an `exclusions` rule, path or preset, a disabled linter or check in `.golangci.yml`; a `t.Skip`, or a build constraint or `testing.Short` guard that keeps a test from running in CI; a narrowed CI command; or a loosened threshold. Listing an exception in a proposal is not consent. If you believe a suppression is needed, say why; the user decides.
- **Decision records need the user's consent to change:** editing, deleting or renaming an ADR in `docs/decisions/` that is on `main`.

## Finishing

- **Tests:** behavior tests for the changed behavior and for credible regression risks, at the layers "How we build things" shows. For a bug fix, show that the regression test fails without the fix. Fixtures are small and synthetic, never captured sessions with real paths or prompts.
- **Docs:** docs hold only what code cannot say: the design and the contracts across packages. A native protocol fact belongs with the code that relies on it, in its exported godoc or function body. Never restate godoc, help text or file layouts in a document, and do not document planned behavior as shipped. A change to public behavior updates in the same change its godoc, command help, its module's page in `docs/modules` and the README where it summarizes it. Add no new Markdown files unless the user asks. Markdown is not hard-wrapped: each paragraph and list item is one line.
- **Changelog:** a change a user of the CLI can observe gets an entry under `[Unreleased]`, including one to the config `wat install` writes; the agent instructions and skills of this repository get none. Write it with the `changelog` command, as the [skill](https://github.com/sviatsviatsviat/opinionated/blob/changelog/v0.4.0/changelog/plugin/skills/changelog/SKILL.md) of its Claude Code plugin says. Releases follow the [release skill](.agents/skills/release/SKILL.md).
- **Review (Claude Code):** once the full check is green and you have inspected the diff, run the `reviewer` subagent ([.claude/agents/reviewer.md](.claude/agents/reviewer.md)) before committing. Give it the user's request, the plan in `plan/` and any decision the user made along the way, but not your reasoning, so it reads the change fresh.
  - Each finding is a claim to check, not an order. Fix it, or rebut it with the rule or user decision that allows the change.
  - After fixing, run the full check again and send the fixes and rebuttals to the same reviewer with SendMessage, so it judges them against its own findings. Commit when it replies `no findings`.
  - When you and the reviewer disagree, the user judges: a finding it keeps open after your rebuttal, or anything still open after three rounds. Ask with one poll question per finding, your position and the reviewer's as the options. A finding about an exemption or anything under "Stop and ask" goes to the user without a rebuttal round.
- **Commits:** conventional commits, as the [conventional-commits skill](.agents/skills/conventional-commits/SKILL.md) says. A pull request description covers the whole branch and lists the verification.
- **Done means** `./scripts/check.sh` passed locally after the last edit, the request is met, the complete diff (including new files) is inspected and limited to it, the docs and changelog are updated where needed, and in Claude Code the reviewer has no open findings or the user ruled on them. If the check fails or cannot run, report the failure or blocker and leave the change open.
- **Report** the behavior changed, the verification performed with results, in Claude Code the review findings you fixed, the ones the reviewer withdrew and the user's rulings, and what was not checked: Windows (CI only), govulncheck outside the Dev Container.
