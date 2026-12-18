package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/core/doctor"
)

const (
	subjectConfig  = "config"
	subjectInstall = "install"
)

func runChecks(deps Deps) []doctor.Diagnosis {
	config := checkConfig(deps)
	// The installed hooks can only be compared with a project that loaded.
	if deps.LoadErr != nil {
		return []doctor.Diagnosis{config, {
			Subject: subjectInstall,
			Level:   doctor.Fail,
			Message: fmt.Sprintf("cannot verify install without a valid %s", deps.ConfigPath),
			Fix:     fmt.Sprintf("fix %s and re-run wat doctor", deps.ConfigPath),
		}}
	}
	watPath, onPath := checkWatOnPath(deps)
	results := []doctor.Diagnosis{config, onPath}
	for _, agent := range deps.Doctors {
		installation := doctor.Installation{Root: deps.Root, WatPath: watPath, Hooks: deps.GetHooks(agent.Agent), ReadFile: deps.ReadFile, ParseHookCommand: deps.ParseHookCommand}
		results = append(results, agent.Diagnose(installation)...)
	}
	if failCount(results) == 0 {
		results = append(results, doctor.Diagnosis{Subject: subjectInstall, Level: doctor.Pass, Message: "no install problems"})
	}
	return results
}

func checkConfig(deps Deps) doctor.Diagnosis {
	if deps.LoadErr != nil {
		return doctor.Diagnosis{
			Subject: subjectConfig,
			Level:   doctor.Fail,
			Message: deps.LoadErr.Error(),
			Fix:     fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", deps.ConfigPath),
		}
	}
	message := fmt.Sprintf("%s configuration is valid", deps.ConfigPath)
	if _, err := deps.Stat(filepath.Join(deps.Root, deps.ConfigPath)); errors.Is(err, os.ErrNotExist) {
		message = fmt.Sprintf("no %s in %s; the defaults apply", deps.ConfigPath, deps.Root)
	}
	return doctor.Diagnosis{Subject: subjectConfig, Level: doctor.Pass, Message: message}
}

func checkWatOnPath(deps Deps) (string, doctor.Diagnosis) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		// The bare name still recognizes the entries installed for it.
		return "wat", doctor.Diagnosis{
			Subject: subjectInstall,
			Level:   doctor.Warn,
			Message: "wat not found on PATH",
			Fix:     "put wat on PATH, or run wat install again to name this wat by its path",
		}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, doctor.Diagnosis{Subject: subjectInstall, Level: doctor.Pass, Message: "wat on PATH at " + watAbs}
}
