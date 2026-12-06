package module

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

func noop(context.Context, *Repo) error { return nil }

// stubHook is a Hook with a fixed name and targets.
type stubHook struct {
	name    string
	targets []hookkit.Target
}

func (h stubHook) HookName() string          { return h.name }
func (stubHook) HookSummary() string         { return "" }
func (h stubHook) Targets() []hookkit.Target { return h.targets }
func (stubHook) Invoke(context.Context, Env, hookkit.Target, hookkit.Event) (hookkit.Output, error) {
	return nil, nil
}

func stub(name string) stubHook {
	return stubHook{name: name, targets: []hookkit.Target{{Agent: "claude", Event: "PreToolUse"}}}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mods    []Module
		wantErr string
	}{
		{name: "empty list", mods: nil},
		{name: "module without checks", mods: []Module{{Name: "gh"}}},
		{
			name: "valid",
			mods: []Module{
				{Name: "gh", Checks: []Check{{Name: "pr-title", Run: noop}, {Name: "labels", Run: noop}}},
				{Name: "docs", Checks: []Check{{Name: "pr-title", Run: noop}}},
			},
		},
		{name: "empty module name", mods: []Module{{Name: ""}}, wantErr: "module name"},
		{name: "uppercase module name", mods: []Module{{Name: "Gh"}}, wantErr: "module name"},
		{name: "slash in module name", mods: []Module{{Name: "a/b"}}, wantErr: "module name"},
		{name: "trailing hyphen", mods: []Module{{Name: "gh-"}}, wantErr: "module name"},
		{name: "duplicate module", mods: []Module{{Name: "gh"}, {Name: "gh"}}, wantErr: `module "gh" is defined more than once`},
		{
			name:    "empty check name",
			mods:    []Module{{Name: "gh", Checks: []Check{{Run: noop}}}},
			wantErr: "check name",
		},
		{
			name:    "dot in check name",
			mods:    []Module{{Name: "gh", Checks: []Check{{Name: "a.b", Run: noop}}}},
			wantErr: "check name",
		},
		{
			name:    "duplicate check",
			mods:    []Module{{Name: "gh", Checks: []Check{{Name: "x", Run: noop}, {Name: "x", Run: noop}}}},
			wantErr: `check "x" is defined more than once`,
		},
		{
			name:    "nil Run",
			mods:    []Module{{Name: "gh", Checks: []Check{{Name: "x"}}}},
			wantErr: "no Run function",
		},
		{name: "valid hooks", mods: []Module{{Name: "gh", Hooks: []Hook{stub("guard"), stub("notify")}}, {Name: "docs", Hooks: []Hook{stub("guard")}}}},
		{
			name:    "empty hook name",
			mods:    []Module{{Name: "gh", Hooks: []Hook{stub("")}}},
			wantErr: "hook name",
		},
		{
			name:    "uppercase hook name",
			mods:    []Module{{Name: "gh", Hooks: []Hook{stub("Guard")}}},
			wantErr: "hook name",
		},
		{
			name:    "duplicate hook",
			mods:    []Module{{Name: "gh", Hooks: []Hook{stub("guard"), stub("guard")}}},
			wantErr: `hook "guard" is defined more than once`,
		},
		{
			name:    "hook without targets",
			mods:    []Module{{Name: "gh", Hooks: []Hook{stubHook{name: "guard"}}}},
			wantErr: `hook "guard" targets no native event`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.mods)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestRepo_Fail(t *testing.T) {
	repo := NewRepo("/r", "gh", "pr-title")
	if repo.Root != "/r" {
		t.Fatalf("Root = %q", repo.Root)
	}
	if got := repo.Findings(); got != nil {
		t.Fatalf("Findings before Fail = %v, want nil", got)
	}

	repo.Fail("a.md:1", "first")
	repo.Fail("", "second")
	want := []Finding{
		{Module: "gh", Check: "pr-title", Where: "a.md:1", Message: "first"},
		{Module: "gh", Check: "pr-title", Message: "second"},
	}
	got := repo.Findings()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Findings = %v, want %v", got, want)
	}

	got[0].Message = "changed"
	if repo.Findings()[0].Message != "first" {
		t.Fatal("modifying the returned slice changed the repo's findings")
	}
}
