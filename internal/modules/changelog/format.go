package changelog

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// checks returns the checks of the changelog module, in the order they run, with
// their settings bound from src.
func checks(src setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.New(src, "format", "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry.", checkFormat),
	}
}
