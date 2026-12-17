package installcmd

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const betaAgent = "beta"

func TestRun_namedInstallerReceivesDependencies(t *testing.T) {
	root := t.TempDir()
	watPath := filepath.Join(root, "bin", "wat")
	stopHooks := []hooks.Hook{{Target: hooks.Target{Event: "Stop"}}}
	var operations []string
	var calls int
	deps := Deps{
		GetInstallers: func(name string) ([]common.Installer, bool) {
			if name != betaAgent {
				t.Fatalf("lookup = %q, want beta", name)
			}
			return []common.Installer{func(call common.InstallCall) error {
				calls++
				if call.Root != root || call.WatPath != watPath || !reflect.DeepEqual(call.GetHooks(betaAgent), stopHooks) {
					t.Fatalf("installer received root %q, executable %q, hooks %v", call.Root, call.WatPath, call.GetHooks(betaAgent))
				}
				_, _ = call.Stat(root)
				_, _ = call.ReadFile(root)
				_ = call.MkdirAll(root, 0o755)
				_ = call.WriteFile(root, nil, 0o644)
				return nil
			}}, true
		},
		Root: root,
		GetHooks: func(agent string) []hooks.Hook {
			if agent != betaAgent {
				return nil
			}
			return stopHooks
		},
		Stat: func(string) (os.FileInfo, error) {
			operations = append(operations, "stat")
			return nil, nil
		},
		ReadFile: func(string) ([]byte, error) {
			operations = append(operations, "read")
			return nil, nil
		},
		MkdirAll: func(string, os.FileMode) error {
			operations = append(operations, "mkdir")
			return nil
		},
		WriteFile: func(string, []byte, os.FileMode) error {
			operations = append(operations, "write")
			return nil
		},
	}
	cmd := New(deps)
	cmd.Agent, cmd.WatPath = " BeTa ", watPath
	if err := cmd.Run(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if calls != 1 || !slices.Equal(operations, []string{"stat", "read", "mkdir", "write"}) {
		t.Fatalf("installer ran %d times, file operations = %v", calls, operations)
	}
}

func TestRun_allInstallersUsePathAndRunInOrder(t *testing.T) {
	watPath := filepath.Join(t.TempDir(), "wat")
	var ran []string
	installer := func(agent string) common.Installer {
		return func(call common.InstallCall) error {
			if call.WatPath != watPath {
				t.Fatalf("WatPath = %q, want %q", call.WatPath, watPath)
			}
			ran = append(ran, agent)
			return nil
		}
	}
	cmd := New(Deps{
		GetInstallers: func(name string) ([]common.Installer, bool) {
			if name != "" {
				t.Fatalf("lookup = %q, want all installers", name)
			}
			return []common.Installer{installer(betaAgent), installer("alpha")}, true
		},
		LookPath: func(name string) (string, error) {
			if name != "wat" {
				t.Fatalf("LookPath(%q), want wat", name)
			}
			return watPath, nil
		},
	})
	cmd.Agent = " ALL "
	if err := cmd.Run(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if !slices.Equal(ran, []string{betaAgent, "alpha"}) {
		t.Fatalf("ran %v, want beta then alpha", ran)
	}
}

func TestRun_failures(t *testing.T) {
	tests := []struct {
		name          string
		known         bool
		pathErr       error
		want          string
		wantInstaller bool
	}{
		{name: "unknown agent", want: "wat install: unknown agent \"beta\""},
		{name: "wat missing", known: true, pathErr: errors.New("not found"), want: "wat install: resolve wat executable: not found"},
		{name: "installer fails", known: true, want: "wat install: cannot write config", wantInstaller: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran bool
			cmd := New(Deps{
				GetInstallers: func(string) ([]common.Installer, bool) {
					if !tt.known {
						return nil, false
					}
					return []common.Installer{
						func(common.InstallCall) error {
							ran = true
							return errors.New("cannot write config")
						},
						func(common.InstallCall) error {
							t.Fatal("ran another installer after a failure")
							return nil
						},
					}, true
				},
				LookPath: func(string) (string, error) {
					if !tt.known {
						t.Fatal("resolved wat for an unknown agent")
					}
					return filepath.Join(t.TempDir(), "wat"), tt.pathErr
				},
			})
			cmd.Agent = betaAgent
			if err := cmd.Run(); err == nil || err.Error() != tt.want || ran != tt.wantInstaller {
				t.Fatalf("Run = %v, installer ran = %t, want %q and installer ran = %t", err, ran, tt.want, tt.wantInstaller)
			}
		})
	}
}
