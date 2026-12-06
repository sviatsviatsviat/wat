package workspaceopen

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	pluginB = "/plugins/b"
)

const (
	mutatedPath = "/mutated"
	pluginA     = "/plugins/a"
	pluginC     = "/plugins/c"
)

func TestDecode_WorkspaceOpen(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{"hook_event_name":"workspaceOpen","cursor_version":"1.7.2","workspace_roots":["/w"],"user_email":null}`)
	if e.CursorVersion != "1.7.2" || len(e.WorkspaceRoots) != 1 || e.WorkspaceRoots[0] != "/w" {
		t.Fatalf("event=%+v", e)
	}
}

func TestEncode_WorkspaceOpen_pluginPaths(t *testing.T) {
	paths := []string{pluginA, pluginB}
	built := PluginPaths(paths)
	paths[0] = mutatedPath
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
	want := []string{pluginA, pluginB}
	if !reflect.DeepEqual(got.PluginPaths, want) {
		t.Fatalf("pluginPaths = %v, want %v", got.PluginPaths, want)
	}

	chainedPaths := []string{pluginC}
	chained := Noop().WithPluginPaths(chainedPaths)
	chainedPaths[0] = "/also-mutated"
	out, code, err = chained.Encode()
	if err != nil || code != 0 {
		t.Fatalf("WithPluginPaths encode: %v code=%d", err, code)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.PluginPaths, []string{pluginC}) {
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
	first := []string{pluginA}
	second := []string{pluginB, pluginC}
	a := PluginPaths(first)
	b := PluginPaths(second)

	merged := hooktest.Merge(t, a, b, common.OverwriteWarning("pluginPaths"))
	out := merged.(output)
	if !reflect.DeepEqual(out.Fields.pluginPaths, second) {
		t.Fatalf("pluginPaths = %v, want %v", out.Fields.pluginPaths, second)
	}
	if merged.Stop() {
		t.Fatal("pluginPaths should not stop")
	}

	// Merge must clone; mutating inputs or the merged slice must not cross-contaminate.
	second[0] = mutatedPath
	out.Fields.pluginPaths[1] = "/also-mutated"
	if !reflect.DeepEqual(first, []string{pluginA}) {
		t.Fatalf("first input mutated: %v", first)
	}
	if !reflect.DeepEqual(second, []string{mutatedPath, pluginC}) {
		t.Fatalf("second input unexpectedly reshaped: %v", second)
	}
	if reflect.DeepEqual(out.Fields.pluginPaths, second) {
		t.Fatal("merged slice shares backing with caller input")
	}
}

func TestMerge_WorkspaceOpen_emptyKeepsPrior(t *testing.T) {
	a := PluginPaths([]string{pluginA})
	b := Noop()
	merged := hooktest.Merge(t, a, b)
	out := merged.(output)
	if !reflect.DeepEqual(out.Fields.pluginPaths, []string{pluginA}) {
		t.Fatalf("pluginPaths = %v", out.Fields.pluginPaths)
	}
}
