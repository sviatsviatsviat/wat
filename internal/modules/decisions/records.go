package decisions

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Checks returns the checks of the decisions module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{
		checksapi.New("records", "Decision records are numbered files in dir (default "+defaultDir+") that follow the MADR minimal template with pros and cons and name no source code.", checkRecords),
	}
}
