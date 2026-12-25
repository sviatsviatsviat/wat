package composition

import (
	"os"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/install"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

func TestRegistry_Installers(t *testing.T) {
	var r Registry
	if got, ok := r.Installers(""); !ok || len(got) != 0 {
		t.Fatalf("empty registry Installers = %v, %t, want no installers and success", got, ok)
	}
	const bPath = "b.json"
	r.Register("b", hooks.HookConfig{Path: bPath})
	r.Register("a", hooks.HookConfig{Path: "a.json"})
	all, ok := r.Installers("")
	if !ok || len(all) != 2 {
		t.Fatalf("lookup found %d installers, ok = %t", len(all), ok)
	}
	var paths []string
	call := install.Call{
		Stat: func(path string) (os.FileInfo, error) {
			paths = append(paths, path)
			return nil, os.ErrNotExist
		},
	}
	for _, install := range all {
		if err := install(call); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(paths, []string{"a.json", bPath}) {
		t.Fatalf("checked %v, want a.json then b.json, sorted by agent", paths)
	}
	selected, ok := r.Installers("B")
	if !ok || len(selected) != 1 {
		t.Fatalf("lookup B found %d installers, ok = %t", len(selected), ok)
	}
	paths = nil
	if err := selected[0](call); err != nil || !slices.Equal(paths, []string{bPath}) {
		t.Fatalf("installer B checked %v, err = %v", paths, err)
	}
	if got, ok := r.Installers("c"); ok || len(got) != 0 {
		t.Fatalf("Installers(c) = %v, %t, want no installers and failure", got, ok)
	}
}

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil)
	r.checks = append(r.checks, checks.New("gh", "x", "", nil))
	r.Checks()[0].Name = "changed"
	if r.Checks()[0].Name != "gh.x" {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}

func TestRegistry_Base(t *testing.T) {
	if got := NewRegistry(nil).Base(); got != "" {
		t.Errorf("Base without a config = %q, want empty", got)
	}
	for _, tt := range []struct{ content, want, wantErr string }{
		{content: `{}`, want: "main"},
		{content: `{"base": "origin/trunk"}`, want: "origin/trunk"},
		{content: `{"base": ""}`, wantErr: "c.json: base: must not be empty"},
	} {
		cfg, err := settings.Parse([]byte(tt.content))
		if err != nil {
			t.Fatal(err)
		}

		got := NewRegistry(cfg).Base()

		var gotErr string
		if err := cfg.Validate("c.json"); err != nil {
			gotErr = err.Error()
		}
		if got != tt.want || gotErr != tt.wantErr {
			t.Errorf("%s: Base = %q, Validate = %q, want %q, %q", tt.content, got, gotErr, tt.want, tt.wantErr)
		}
	}
}
