# Inject settings, agents and modules from the composition root

## Context and Problem Statement

A check held a settings value that the configuration loader read the repository's table into, and the hooks of a module received their settings as an untyped value in their environment, which each hook cast back to its type. The command line package listed the agents whose manifests resolve portable hooks, and a central list named every module with its summary and its settings constructor. How should checks, hooks, agents and modules get what they depend on?

## Considered Options

* The composition root injects a settings store and registries and calls each agent's and module's Register
* A central module list, with hook settings handed through the hook environment
* Agents and modules that register themselves when their package initializes

## Decision Outcome

Chosen option: "The composition root injects a settings store and registries and calls each agent's and module's Register", because it gives every check and hook its settings as a typed dependency when the module builds it, and keeps the knowledge of an agent or a module in its own package. The modules registry carries the settings store and collects checks and hooks, not modules: a module that the repository has not enabled registers nothing, and the commands see only the checks and hooks they run. A module contributes its config file, its header and each check's summary and defaults, to a separate template builder in internal/setting. The composition root passes the resulting templates to wat init.

### Consequences

* Good, because the command line routes commands and wires dependencies; it knows no module's settings and no agent's protocol.
* Good, because the configuration still reports every unknown key and invalid value when it loads, since a module binds its tables while it is built.
* Good, because writing the files of wat init and reading the repository's files go through the same bindings.
* Bad, because adding an agent or a module still adds one registration call to the composition root.

## Pros and Cons of the Options

### The composition root injects a settings store and registries and calls each agent's and module's Register

* Good, because a hook or a check never casts its settings.
* Good, because the shape every module shares, scoping the store to its file, skipping a module the repository has not enabled and adopting its portable hooks, lives once in the modules registry.
* Bad, because the modules are built anew for each load of the configuration.

### A central module list, with hook settings handed through the hook environment

* Good, because the modules are built once.
* Bad, because each hook casts an untyped value and fails at run time when the type is wrong.
* Bad, because the list and the command line know every module and agent.

### Agents and modules that register themselves when their package initializes

* Good, because no list names them.
* Bad, because a package that nothing imports is not built into the binary, so a list of imports remains.
* Bad, because package initialization gains a side effect that tests cannot replace.
