package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctorcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/versioncmd"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

func newCLI(agents *common.Registry, getwd func() (string, error), build func(*settings.Config, []hooks.Adapter) *modules.Registry, stdout, stderr io.Writer) *cli {
	const configPath = ".wat.json"
	root, registry, encode, loadErr := load(configPath, getwd, os.ReadFile, build, agents.Adapters())
	var checks []checks.Check
	getHooks := func(string) []hooks.Hook { return nil }
	if loadErr == nil {
		checks, getHooks = registry.Checks(), registry.Hooks
	}
	commands := &cli{loadErr: loadErr}
	setResult := func(code int) { commands.result = code }
	commands.Init = initcmd.New(initcmd.Deps{
		ConfigPath:   configPath,
		EncodeConfig: encode,
		Stdout:       stdout,
		Stat:         os.Stat,
		WriteFile:    os.WriteFile,
	})
	commands.Install = installcmd.New(installcmd.Deps{
		GetInstallers:    agents.Installers,
		Root:             root,
		GetHooks:         getHooks,
		Stat:             os.Stat,
		ReadFile:         os.ReadFile,
		MkdirAll:         os.MkdirAll,
		WriteFile:        os.WriteFile,
		LookPath:         exec.LookPath,
		ParseHookCommand: parseHookCommand,
	})
	commands.Hook = hookcmd.New(hookcmd.Deps{
		GetRunner: agents.Runner,
		SetResult: setResult,
		Root:      root,
		GetHooks:  getHooks,
		Stdin:     os.Stdin,
		Stdout:    stdout,
		Stderr:    stderr,
	})
	commands.Check = checkcmd.New(checkcmd.Deps{
		Root:      root,
		Checks:    checks,
		Stdout:    stdout,
		SetResult: setResult,
	})
	commands.Doctor = doctorcmd.New(doctorcmd.Deps{
		Doctors:          agents.Doctors(),
		Root:             root,
		ConfigPath:       configPath,
		GetHooks:         getHooks,
		LoadErr:          loadErr,
		Stdout:           stdout,
		SetResult:        setResult,
		Getenv:           os.Getenv,
		LookupEnv:        os.LookupEnv,
		Stat:             os.Stat,
		ReadFile:         os.ReadFile,
		LookPath:         exec.LookPath,
		IsTerminal:       isTerminal,
		ParseHookCommand: parseHookCommand,
	})
	commands.Version = versioncmd.New(versioncmd.Deps{Stdout: stdout})
	return commands
}

func load(configPath string, getwd func() (string, error), readFile func(string) ([]byte, error), build func(*settings.Config, []hooks.Adapter) *modules.Registry, adapters []hooks.Adapter) (root string, registry *modules.Registry, encode func() ([]byte, error), err error) {
	root, err = getwd()
	if err != nil {
		return "", nil, nil, fmt.Errorf("getwd: %w", err)
	}
	cfg, err := readConfig(root, configPath, readFile)
	if err != nil {
		return root, nil, nil, err
	}
	registry = build(cfg, adapters)
	if err := cfg.Validate(configPath); err != nil {
		return root, nil, nil, err
	}
	return root, registry, cfg.Encode, nil
}

func readConfig(root, configPath string, readFile func(string) ([]byte, error)) (*settings.Config, error) {
	// A missing file is an empty object: every module runs with its defaults.
	path := filepath.Join(root, configPath)
	data, err := readFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	cfg, err := settings.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configPath, err)
	}
	return cfg, nil
}
