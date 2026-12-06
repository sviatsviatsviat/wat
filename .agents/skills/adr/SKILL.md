---
name: adr
description: Record an architectural decision for wat as a numbered ADR in docs/decisions/. Use when choosing between real alternatives (a dependency edge, package ownership, a public SDK or CLI contract, a portable mapping that downgrades an agent), when adding a third-party dependency, or when a change contradicts the architecture docs.
---

# Architecture decision records

ADRs follow the minimal template of [MADR](https://adr.github.io/madr/) 4.0.0, with the pros and cons of its full template. Each is one file, `docs/decisions/NNNN-title-with-dashes.md`; the numbers run from 0001 without a gap or a repeat. ADRs live nowhere else.

To write one, copy [template.md](template.md) to the next free number and fill in every placeholder. Consider at least two options and give each at least one "Good, because" and one "Bad, because", so the trade-off is explicit. `### Consequences` is optional.

## When an ADR is required

- Adding a third-party module to `go.mod`, or an external tool the CLI runs.
- Changing the dependency direction, or moving a responsibility between packages of the [architecture](../../../docs/architecture.md).
- Choosing or breaking a public contract: an SDK API shape, a CLI command's flags, output or exit codes, the native config `wat install` writes, or the `.wat/` project layout.
- A portable mapping that drops or approximates one agent's behavior.
- Deviating from the architecture docs or an earlier ADR.

Routine implementation choices inside one package do not need an ADR.

## Rules

- Record only a decision the user has made. While it is open, ask instead of writing one.
- Do not reference source code: no source files, line numbers or package-internal paths. Code moves on while the record stays; name the package or behavior.
- Write in plain declarative English. Link primary sources for agent protocol and tool claims.
- Do not rewrite an ADR on `main`: changing one needs the user's consent. To change a decision, write a new ADR that names the one it replaces, as in "Supersedes ADR-0002".
- Link the ADR from the affected architecture section, and from the README if it changes scope.
