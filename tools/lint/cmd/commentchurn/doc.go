// Command commentchurn warns about comments that changed where the code did
// not, between origin/main and the working tree.
//
// Usage:
//
//	go -C tools/lint run ./cmd/commentchurn [dir]
//
// The Go files of the repository at dir, "." by default, are compared with
// their text at the merge base of origin/main and HEAD. Untracked files and
// testdata are ignored.
//
// Each finding is a warning on stdout, as a GitHub annotation when
// GITHUB_ACTIONS is "true", and does not fail the command. It exits 2 when it
// cannot compare.
package main
