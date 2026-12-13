package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	subjectConfig  = "config"
	subjectInstall = "install"
)

func runChecks(deps Deps) []common.Diagnosis {
	config := checkConfig(deps)
	// The installed hooks can only be compared with a project that loaded.
	if deps.LoadErr != nil {
		return []common.Diagnosis{config, {
			Subject: subjectInstall,
			Level:   common.Fail,
			Message: fmt.Sprintf("cannot verify install without a valid %s", deps.ConfigPath),
			Fix:     fmt.Sprintf("fix %s and re-run wat doctor", deps.ConfigPath),
		}}
	}
	watPath, onPath := checkWatOnPath(deps)
	results := []common.Diagnosis{config, onPath}
	var hooked bool
	for _, doctor := range deps.Doctors {
		hooks := deps.GetHooks(doctor.Agent)
		hooked = hooked || len(hooks) > 0
		install := common.Installation{Root: deps.Root, WatPath: watPath, Hooks: hooks, ReadFile: deps.ReadFile}
		results = append(results, doctor.Diagnose(install)...)
	}
	if !hooked && failCount(results) == 0 {
		results = append(results, common.Diagnosis{
			Subject: subjectInstall,
			Level:   common.Pass,
			Message: "no enabled hook; no install entries required",
		})
	}
	return results
}

func checkConfig(deps Deps) common.Diagnosis {
	if deps.LoadErr != nil {
		return common.Diagnosis{
			Subject: subjectConfig,
			Level:   common.Fail,
			Message: deps.LoadErr.Error(),
			Fix:     fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", deps.ConfigPath),
		}
	}
	message := fmt.Sprintf("%s configuration is valid", deps.ConfigPath)
	if _, err := deps.Stat(filepath.Join(deps.Root, deps.ConfigPath)); errors.Is(err, os.ErrNotExist) {
		message = fmt.Sprintf("no %s in %s; the defaults apply", deps.ConfigPath, deps.Root)
	}
	return common.Diagnosis{Subject: subjectConfig, Level: common.Pass, Message: message}
}

func checkWatOnPath(deps Deps) (string, common.Diagnosis) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		// The bare name still recognizes the entries installed for it.
		return "wat", common.Diagnosis{
			Subject: subjectInstall,
			Level:   common.Warn,
			Message: "wat not found on PATH",
			Fix:     "install wat and ensure it is on PATH (or use wat install --wat-path)",
		}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, common.Diagnosis{Subject: subjectInstall, Level: common.Pass, Message: "wat on PATH at " + watAbs}
}
