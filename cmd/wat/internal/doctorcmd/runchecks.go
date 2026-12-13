package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	subjectConfig  = "config"
	subjectInstall = "install"
)

func runChecks(deps Deps, project shared.Project) []common.Finding {
	config := checkConfig(deps, project)
	// The installed hooks can only be compared with a project that loaded.
	if project.Err != nil {
		return []common.Finding{config, {
			Subject: subjectInstall,
			Level:   common.Fail,
			Message: fmt.Sprintf("cannot verify install without a valid %s", shared.WatFile),
			Fix:     fmt.Sprintf("fix %s and re-run wat doctor", shared.WatFile),
		}}
	}
	watPath, onPath := checkWatOnPath(deps)
	results := []common.Finding{config, onPath}
	install := common.Installation{Root: project.Root, WatPath: watPath, Hooks: project.Hooks, ReadFile: deps.ReadFile}
	for _, doctor := range deps.Doctors {
		results = append(results, doctor.Diagnose(install)...)
	}
	if len(project.Hooks) == 0 && failCount(results) == 0 {
		results = append(results, common.Finding{
			Subject: subjectInstall,
			Level:   common.Pass,
			Message: "no enabled hook; no install entries required",
		})
	}
	return results
}

func checkConfig(deps Deps, project shared.Project) common.Finding {
	if project.Err != nil {
		return common.Finding{
			Subject: subjectConfig,
			Level:   common.Fail,
			Message: project.Err.Error(),
			Fix:     fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", shared.WatFile),
		}
	}
	message := fmt.Sprintf("%s configuration is valid", shared.WatFile)
	if _, err := deps.Stat(filepath.Join(project.Root, shared.WatFile)); errors.Is(err, os.ErrNotExist) {
		message = fmt.Sprintf("no %s in %s; the defaults apply", shared.WatFile, project.Root)
	}
	return common.Finding{Subject: subjectConfig, Level: common.Pass, Message: message}
}

func checkWatOnPath(deps Deps) (string, common.Finding) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		// The bare name still recognizes the entries installed for it.
		return "wat", common.Finding{
			Subject: subjectInstall,
			Level:   common.Warn,
			Message: "wat not found on PATH",
			Fix:     "install wat and ensure it is on PATH (or use wat install --wat-path)",
		}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, common.Finding{Subject: subjectInstall, Level: common.Pass, Message: "wat on PATH at " + watAbs}
}
