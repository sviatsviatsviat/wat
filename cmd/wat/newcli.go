package main

import (
	"context"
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
	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

func newCLI(getwd func() (string, error), build func(*settings.Config) *composition.Registry, stdout, stderr io.Writer) *cli {
	const configPath = ".wat.json"
	root, registry, encode, loadErr := load(configPath, getwd, os.ReadFile, build)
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
	commands.Install = newInstall(registry, root, getHooks)
	commands.Hook = hookcmd.New(hookcmd.Deps{
		GetRunner: registry.Runner,
		SetResult: setResult,
		GetHooks:  getHooks,
		Stdin:     os.Stdin,
		Stdout:    stdout,
		Stderr:    stderr,
	})
	commands.Check = checkcmd.New(checkcmd.Deps{
		Root:        root,
		ConfigPath:  configPath,
		Checks:      checks,
		DefaultBase: registry.Base(),
		BaseChecks:  newBaseChecks(root, configPath, build),
		Getenv:      os.Getenv,
		Stdout:      stdout,
		SetResult:   setResult,
	})
	commands.Doctor = doctorcmd.New(doctorcmd.Deps{
		Doctors:          registry.Doctors(),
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

func newInstall(registry *composition.Registry, root string, getHooks func(string) []hooks.Hook) installcmd.Cmd {
	return installcmd.New(installcmd.Deps{
		GetInstallers:    registry.Installers,
		Root:             root,
		GetHooks:         getHooks,
		Stat:             os.Stat,
		ReadFile:         os.ReadFile,
		MkdirAll:         os.MkdirAll,
		WriteFile:        os.WriteFile,
		LookPath:         exec.LookPath,
		Executable:       os.Executable,
		ParseHookCommand: parseHookCommand,
	})
}

func load(configPath string, getwd func() (string, error), readFile func(string) ([]byte, error), build func(*settings.Config) *composition.Registry) (root string, registry *composition.Registry, encode func() ([]byte, error), err error) {
	root, err = getwd()
	if err != nil {
		return "", build(nil), nil, fmt.Errorf("getwd: %w", err)
	}
	cfg, err := readConfig(root, configPath, readFile)
	if err != nil {
		return root, build(nil), nil, err
	}
	registry = build(cfg)
	if err := cfg.Validate(configPath); err != nil {
		// The modules that bound a config that does not validate must not run.
		return root, build(nil), nil, err
	}
	return root, registry, cfg.Encode, nil
}

const noConfig = "{}"

func readConfig(root, configPath string, readFile func(string) ([]byte, error)) (*settings.Config, error) {
	// A missing file is an empty object: every module runs with its defaults.
	path := filepath.Join(root, configPath)
	data, err := readFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte(noConfig)
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	cfg, err := settings.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configPath, err)
	}
	return cfg, nil
}

func newBaseChecks(root, configPath string, build func(*settings.Config) *composition.Registry) func(context.Context, string) ([]checks.Check, error) {
	return func(ctx context.Context, base string) ([]checks.Check, error) {
		text, exists, err := branch.Git{Root: root}.ReadFile(ctx, base, configPath)
		if err != nil {
			return nil, err
		}
		if !exists {
			text = noConfig
		}
		cfg, err := settings.Parse([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", checkcmd.ErrInvalidRules, configPath, err)
		}
		registry := build(cfg)
		if err := cfg.Validate(configPath); err != nil {
			return nil, fmt.Errorf("%w: %w", checkcmd.ErrInvalidRules, err)
		}
		return registry.Checks(), nil
	}
}
