// Package branch reads what a git branch changed since it left a base branch,
// through the git on PATH.
//
// A Git is bound to one working tree. Changes lists the files the branch
// changed, with their text at the merge base and in the checkout now;
// ExistsOnBase tells whether the base has a path; StateDir names a directory
// that belongs to the working tree, for files a hook keeps between runs.
//
// The base comes from repository configuration, so it is never an argument of
// a git process, where git could read it as an option. Every git command line
// is a fixed string and everything variable (the base, commit ids, paths) is
// written to git's standard input, one per line. A base that is empty, starts
// with "-" or holds white space or control characters is refused before git
// runs, and a path that holds a newline cannot be written on a line and is
// reported as an error.
package branch
