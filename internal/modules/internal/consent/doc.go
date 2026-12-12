// Package consent is what the guard modules share: the hooks that stop an agent
// from suppressing a check, adding a dependency or changing an accepted record
// before the user agrees. A guard answers in two places.
//
// Before a tool call, CallOf reads what an Edit, Write or Bash call would do
// as a Call, which the guard judges, and Reason words the question to the
// user.
//
// Before an agent finishes, StopRun scans what the branch changed since it
// left its base branch, which sees what no tool call shows (shell writes,
// scripts, generated files). A Scan holds one guard's side of that: its
// findings for the changes. The scan blocks the stop once per finding, tells
// the agent to list the findings for the user, and remembers what it reported
// in a file of the working tree's git directory.
//
// GlobCheck validates and GlobMatch matches the path globs of every guard's
// settings.
//
// Git, the file system and the state file are injected (Repo, ReadFunc), so a
// guard's tests need no git process.
package consent
