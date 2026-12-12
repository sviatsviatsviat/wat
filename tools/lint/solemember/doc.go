// Package solemember reports a file with one member that is not named after it.
//
// Members are funcs, types with their methods, and exported consts and vars;
// init funcs are none. Such a file is named its member, lowercased, plus ".go",
// optionally with a _GOOS or _GOARCH suffix. Test and generated files pass.
//
// It registers the golangci-lint module plugin "solemember".
package solemember
