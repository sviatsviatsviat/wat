package changelog

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Checks returns the checks of the changelog module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{
		checksapi.New("format", "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry.", checkFormat),
	}
}
