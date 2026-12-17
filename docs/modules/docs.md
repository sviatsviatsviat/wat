# `docs`

Keeps a repository's Markdown documentation consistent with its files.

## Checks

- `links`: reports each relative link in a Markdown file that git tracks, or would track, that points to no file of the repository, as `<file>:<line>: broken link <target>`. Links in code fences, web and `mailto:` links and `#anchors` are not checked. A target starting with `/` is relative to the repository root, and one that leaves the repository is reported.

## Hooks

None.

## Settings

None besides the `enabled` switches.
