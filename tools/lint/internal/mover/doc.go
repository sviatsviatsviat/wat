// Package mover moves package-level declarations between the files of a package,
// for the fixes of the lint commands.
//
// A move copies the source text of the declaration, with its doc comment, so
// comments and formatting survive; the touched files then go through goimports
// to drop unused imports. A file left without declarations or comments is
// deleted. Files with a build constraint, by comment or by a GOOS or GOARCH
// suffix in the name, are never changed.
//
// Load the directories to change, Offer the moves of each finding to one Plan
// and Apply it.
package mover
