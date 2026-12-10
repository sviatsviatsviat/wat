package agentcontext

import (
	"context"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	moduleName  = "agent-context"
	importCheck = "agents-import"
)

// runCheck runs the named check of the module on tree and returns its
// findings.
func runCheck(t *testing.T, checkName string, run func(context.Context, *checksapi.Repo) error, tree fstest.MapFS) []checksapi.Finding {
	t.Helper()
	repo := checksapi.NewRepo("/r", moduleName, checkName)
	repo.FS = tree
	if err := run(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	return repo.Findings()
}

func TestRegister(t *testing.T) {
	m := hooktest.Registered(t, Register, settingtest.Store{})
	if m.Name != moduleName || len(m.Hooks) != 0 {
		t.Fatalf("module = %+v, want the agent-context module without hooks", m)
	}
	var names []string
	for _, c := range m.Checks {
		names = append(names, c.Name)
		if !c.Valid() || c.Summary == "" {
			t.Errorf("check %q: valid = %t, Summary = %q, want a summary", c.Name, c.Valid(), c.Summary)
		}
	}
	if want := []string{importCheck, "skills"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("checks = %v, want %v", names, want)
	}
}

func TestCheckAgentsImport(t *testing.T) {
	missing := []checksapi.Finding{{Module: moduleName, Check: importCheck, Where: claudeMD, Message: "must import @AGENTS.md"}}
	tests := []struct {
		name string
		tree fstest.MapFS
		want []checksapi.Finding
	}{
		{name: "the import on its own", tree: fstest.MapFS{claudeMD: {Data: []byte("@AGENTS.md\n")}}},
		{name: "the import among other lines", tree: fstest.MapFS{claudeMD: {Data: []byte("# Notes\n\n@AGENTS.md\n\nMore.\n")}}},
		{name: "surrounding blank lines are trimmed", tree: fstest.MapFS{claudeMD: {Data: []byte("\n\n  @AGENTS.md\n\n")}}},
		{name: "no import", tree: fstest.MapFS{claudeMD: {Data: []byte("# notes\n")}}, want: missing},
		{name: "an empty file", tree: fstest.MapFS{claudeMD: {}}, want: missing},
		{name: "the import inside a longer line", tree: fstest.MapFS{claudeMD: {Data: []byte("see @AGENTS.md for more\n")}}, want: missing},
		{name: "a different file", tree: fstest.MapFS{claudeMD: {Data: []byte("@AGENTS.md.bak\n")}}, want: missing},
		{
			name: "no CLAUDE.md",
			tree: fstest.MapFS{"AGENTS.md": {Data: []byte("x")}},
			want: []checksapi.Finding{{Module: moduleName, Check: importCheck, Where: claudeMD, Message: "is missing"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runCheck(t, importCheck, checkAgentsImport, tt.tree); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckAgentsImport_unreadable(t *testing.T) {
	repo := checksapi.NewRepo("/r", moduleName, importCheck)
	repo.FS = fstest.MapFS{claudeMD: {Mode: fs.ModeDir}}
	if err := checkAgentsImport(context.Background(), repo); err == nil {
		t.Fatal("err = nil, want the read error")
	}
	if got := repo.Findings(); got != nil {
		t.Fatalf("findings = %v, want none", got)
	}
}
