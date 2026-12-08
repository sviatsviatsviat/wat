# Parse the command line with Kong

## Context and Problem Statement

wat parsed its command line with the standard library's `flag` package, which has no subcommands, so wat carried its own command table, dispatch and help rendering. What should parse the command line: [Kong](https://github.com/alecthomas/kong), [Cobra](https://github.com/spf13/cobra) or the standard library alone?

## Considered Options

* Kong
* Cobra
* The standard library

## Decision Outcome

Chosen option: "Kong", because it declares commands, flags and arguments as struct fields and renders help from them, which removes the most code of the three.

### Consequences

* Good, because a command's flags, arguments and help are declared in one place.
* Bad, because wat has a second third-party runtime dependency and a larger binary.
* Bad, because long flags need two dashes, which breaks command lines that used one.
* Bad, because there is no `wat help` command; `--help` replaces it.

## Pros and Cons of the Options

### Kong

* Good, because its module requires nothing beyond what its tests use.
* Bad, because it works by reflection, which the compiler and the repository checks cannot follow, so each command is registered by name instead of through Kong's `Run` methods.

### Cobra

* Good, because it has a `help` command and generates shell completion.
* Bad, because flags are registered one call at a time, much as with `flag`.
* Bad, because it adds [pflag](https://github.com/spf13/pflag) and a Windows-only module.

### The standard library

* Good, because it adds no dependency.
* Bad, because subcommands, dispatch and help stay wat's own code.
