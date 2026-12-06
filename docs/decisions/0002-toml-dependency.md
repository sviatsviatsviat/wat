# Parse module configuration with BurntSushi/toml

Status: accepted, 2026-12-06.

## Context and Problem Statement

Under ADR-0001 a repository configures wat with one file per module in `.wat/`. The file must be easy to read and edit by hand, hold comments, and be validated strictly: an unknown module, check or key is an error, so the parser has to report which keys it did not use. The Go standard library has no TOML or YAML parser, and wat so far has no third-party runtime dependency. Adding one needs a record.

Which format and parser should read the configuration?

## Considered Options

* TOML with `github.com/BurntSushi/toml`.
* YAML with `go.yaml.in/yaml/v3`.
* JSON with the standard library.
* TOML, with a parser written for the small subset wat needs.

## Decision Outcome

Chosen option: "TOML with `github.com/BurntSushi/toml`", because TOML suits small hand-edited tables, the library reports undecoded keys that strict validation needs, and it is maintained and has no dependencies of its own.

The dependency is pinned to an exact released version. It is imported only by the CLI's configuration package; no SDK or module package imports it, and the rest of wat sees plain Go values.

### Consequences

* Good, because unknown keys are detected by the parser's metadata rather than by hand-written checks.
* Good, because the configuration can carry comments and nested tables for future per-check options.
* Bad, because wat now has one third-party runtime dependency to keep patched; `govulncheck` in CI covers it.

## Pros and Cons of the Options

### TOML with `github.com/BurntSushi/toml`

* Good, because it is the widely used Go TOML library and exposes which keys were not decoded.
* Good, because it has no transitive dependencies.
* Bad, because it is a new third-party dependency.

### YAML with `go.yaml.in/yaml/v3`

* Good, because YAML is familiar from CI configuration.
* Good, because the library can reject unknown fields while decoding.
* Bad, because YAML's implicit typing and indentation rules make small mistakes silently valid, which is at odds with strict configuration.
* Bad, because it is also a new third-party dependency.

### JSON with the standard library

* Good, because it needs no dependency and the standard decoder can reject unknown fields.
* Bad, because JSON has no comments, which a hand-edited policy file needs to explain why a check is off.
* Bad, because it is noisy to edit by hand and error messages do not say where a typo is.

### TOML, with a parser written for the small subset wat needs

* Good, because it adds no dependency.
* Bad, because wat would own a parser whose edge cases (quoting, escapes, dotted keys, errors) users would meet as bugs.
* Bad, because a subset rejects valid TOML that later options may need.
