package workspaceopen

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

func mustDecode[E any](t *testing.T, raw string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() == "" {
		t.Fatal("EventName empty")
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}

func TestDecode_WorkspaceOpen(t *testing.T) {
	e := mustDecode[Event](t, `{"hook_event_name":"workspaceOpen","cursor_version":"1.7.2","workspace_roots":["/w"],"user_email":null}`)
	if e.CursorVersion != "1.7.2" || len(e.WorkspaceRoots) != 1 || e.WorkspaceRoots[0] != "/w" {
		t.Fatalf("event=%+v", e)
	}
}

func TestEncode_WorkspaceOpen_pluginPaths(t *testing.T) {
	paths := []string{"/plugins/a", "/plugins/b"}
	built := PluginPaths(paths)
	paths[0] = "/mutated"
	out, code, err := built.Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	var got struct {
		PluginPaths []string `json:"pluginPaths"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	want := []string{"/plugins/a", "/plugins/b"}
	if !reflect.DeepEqual(got.PluginPaths, want) {
		t.Fatalf("pluginPaths = %v, want %v", got.PluginPaths, want)
	}

	chainedPaths := []string{"/plugins/c"}
	chained := Noop().WithPluginPaths(chainedPaths)
	chainedPaths[0] = "/also-mutated"
	out, code, err = chained.Encode()
	if err != nil || code != 0 {
		t.Fatalf("WithPluginPaths encode: %v code=%d", err, code)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.PluginPaths, []string{"/plugins/c"}) {
		t.Fatalf("WithPluginPaths pluginPaths = %v", got.PluginPaths)
	}
}

func TestEncode_WorkspaceOpen_noopIsSilent(t *testing.T) {
	out, code, err := Noop().Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	if out != nil {
		t.Fatalf("noop stdout = %s, want nil", out)
	}
}

func TestMerge_WorkspaceOpen_pluginPathsTakeLast(t *testing.T) {
	first := []string{"/plugins/a"}
	second := []string{"/plugins/b", "/plugins/c"}
	a := PluginPaths(first)
	b := PluginPaths(second)

	merged, warnings, err := a.Merge(b.(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0] == "" {
		t.Fatalf("warnings = %v", warnings)
	}
	out := merged.(output)
	if !reflect.DeepEqual(out.pluginPaths, second) {
		t.Fatalf("pluginPaths = %v, want %v", out.pluginPaths, second)
	}
	if merged.Stop() {
		t.Fatal("pluginPaths should not stop")
	}

	// Merge must clone; mutating inputs or the merged slice must not cross-contaminate.
	second[0] = "/mutated"
	out.pluginPaths[1] = "/also-mutated"
	if !reflect.DeepEqual(first, []string{"/plugins/a"}) {
		t.Fatalf("first input mutated: %v", first)
	}
	if !reflect.DeepEqual(second, []string{"/mutated", "/plugins/c"}) {
		t.Fatalf("second input unexpectedly reshaped: %v", second)
	}
	if reflect.DeepEqual(out.pluginPaths, second) {
		t.Fatal("merged slice shares backing with caller input")
	}
}

func TestMerge_WorkspaceOpen_emptyKeepsPrior(t *testing.T) {
	a := PluginPaths([]string{"/plugins/a"})
	b := Noop()
	merged, warnings, err := a.Merge(b.(hookkit.Output))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	out := merged.(output)
	if !reflect.DeepEqual(out.pluginPaths, []string{"/plugins/a"}) {
		t.Fatalf("pluginPaths = %v", out.pluginPaths)
	}
}
