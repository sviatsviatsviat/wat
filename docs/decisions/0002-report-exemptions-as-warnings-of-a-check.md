# Report exemptions as warnings of a check

## Context and Problem Statement

wat asked the user, through hooks of the coding agents, before an agent suppressed a check, added a dependency or changed an accepted decision record. In a session that nobody watches, the agent waits until the user returns: one night session waited 6 hours for an answer. Cursor does not enforce an ask on `preToolUse` at all. Where every change reaches the user as a pull request, the user can give or refuse consent there, with the whole change in view. How should wat bring such a change to the user? The problem is described in [issue 225](https://github.com/sviatsviatsviat/wat/issues/225).

## Considered Options

* Warnings of checks that judge the branch against its base
* Hooks that ask, block and inform

## Decision Outcome

Chosen option: "Warnings of checks that judge the branch against its base", because they reach the user on the pull request, where the change is reviewed, and never stop the agent.

A check reports a warning beside its findings, and a warning does not change the exit code of `wat check`. The rules come from the `.wat.json` of the base. The hooks are removed, together with the `--fail-closed` flag of `wat hook`, which only they used, and the portable hook model and the adapters that made native hooks of Claude Code, Copilot and Cursor from it; `wat install` still reconciles the configs of the three agents, which removes the old entries.

### Consequences

* Good, because an agent works on without an answer, and the same command reports the same changes locally and in CI.
* Good, because a branch cannot remove a rule to hide its own warning, as long as CI passes the base.
* Bad, because a change is reported after it is made, and a warning can be ignored.
* Bad, because a run needs the history of the base, which a shallow checkout in CI lacks.
* Bad, because a new hook for a coding agent has to define its events again.

## Pros and Cons of the Options

### Warnings of checks that judge the branch against its base

* Good, because they work the same for every agent and for a person.
* Good, because they keep no state between runs.
* Bad, because nothing prevents a change that a pull request cannot undo; the agent's own permission settings have to refuse it.

### Hooks that ask, block and inform

* Good, because the user decides before the change is made.
* Bad, because the ask blocks a session that nobody watches.
* Bad, because each agent enforces an ask differently, and a change made through a shell command can pass unasked.
