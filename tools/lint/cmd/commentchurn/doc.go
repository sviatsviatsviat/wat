// Command commentchurn warns about the comment changes between origin/main and
// the working tree, as package commentchurn finds them.
//
// Usage:
//
//	go -C tools/lint run ./cmd/commentchurn [dir]
//
// Warnings are GitHub annotations when GITHUB_ACTIONS is "true". They do not
// fail the command; it exits 2 when it cannot compare.
package main
