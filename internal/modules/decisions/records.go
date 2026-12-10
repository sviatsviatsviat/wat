package decisions

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// checks returns the checks of the decisions module, in the order they run,
// with their settings bound from src.
func checks(src setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.New(src, "records", "Decision records are numbered files in dir (default "+defaultDir+") that follow the MADR minimal template with pros and cons and name no source code.", checkRecords),
	}
}
