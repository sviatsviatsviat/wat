package consent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

const (
	aFile    = "src/a.ts"
	oldText  = "old\n"
	newText  = "new\n"
	editTool = "edit"
	content  = "content"
	filePath = "file_path"
	oldKey   = "old_string"
	newKey   = "new_string"
)

// callRoot is the repository root of the tests and abFile the absolute path of
// aFile below it, both absolute on every platform: a Unix-style /repo has no
// volume on Windows. consenttest.Abs would do the same, but consenttest imports
// this package.
var (
	callRoot = abs("/repo")
	abFile   = filepath.Join(callRoot, aFile)
)

// abs returns the absolute path of the slash-separated path p, which on Windows
// takes the volume of the working directory.
func abs(p string) string {
	a, err := filepath.Abs(filepath.FromSlash(p))
	if err != nil {
		panic(err)
	}
	return a
}

// toolEvent returns a PreTool event for the native tool with the JSON input.
func toolEvent(cwd, native string, input any) pretool.Event {
	raw, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	return pretool.Event{
		Envelope: model.Envelope{Cwd: cwd},
		Tool:     model.NewToolCall(native, raw, ""),
	}
}

// files returns the ReadFunc over a map of root-relative paths to text.
func files(m map[string]string) ReadFunc {
	return func(root, rel string) (string, error) {
		if root != callRoot {
			return "", errors.New("wrong root " + root)
		}
		return m[rel], nil
	}
}

func TestCallOf(t *testing.T) {
	current := files(map[string]string{aFile: oldText})
	tests := []struct {
		name  string
		event pretool.Event
		want  *Call
	}{
		{
			name:  "an Edit is its old and new strings",
			event: toolEvent("", "Edit", map[string]any{filePath: abFile, oldKey: "a", newKey: "b"}),
			want:  &Call{Tool: editTool, Path: aFile, Removed: "a", Added: "b"},
		},
		{
			name:  "a relative path is resolved against the working directory",
			event: toolEvent(filepath.Join(callRoot, "src"), "Edit", map[string]any{filePath: "a.ts", oldKey: "a", newKey: "b"}),
			want:  &Call{Tool: editTool, Path: aFile, Removed: "a", Added: "b"},
		},
		{
			name:  "a relative path without a working directory is resolved against the root",
			event: toolEvent("", "Edit", map[string]any{filePath: aFile, oldKey: "a", newKey: "b"}),
			want:  &Call{Tool: editTool, Path: aFile, Removed: "a", Added: "b"},
		},
		{
			name:  "an Edit with the content of the whole file is judged against the file",
			event: toolEvent("", editTool, map[string]any{"path": abFile, content: newText}),
			want:  &Call{Tool: editTool, Path: aFile, Removed: oldText, Added: newText},
		},
		{
			name:  "a Write replaces the current file",
			event: toolEvent("", "Write", map[string]any{filePath: abFile, content: newText}),
			want:  &Call{Tool: "write", Path: aFile, Removed: oldText, Added: newText},
		},
		{
			name:  "a Write of a new file removes nothing",
			event: toolEvent("", "Write", map[string]any{filePath: filepath.Join(callRoot, "b.ts"), content: newText}),
			want:  &Call{Tool: "write", Path: "b.ts", Added: newText},
		},
		{
			name:  "a Bash call is its command",
			event: toolEvent("", "Bash", map[string]any{"command": "go get x"}),
			want:  &Call{Tool: "bash", Command: "go get x"},
		},
		{name: "a path outside the root", event: toolEvent("", "Write", map[string]any{filePath: abs("/other/a.ts"), content: "x"})},
		{name: "a path that climbs out of the root", event: toolEvent(callRoot, "Write", map[string]any{filePath: "../a.ts", content: "x"})},
		{name: "the root itself", event: toolEvent("", "Write", map[string]any{filePath: callRoot, content: "x"})},
		{name: "an edit without a path", event: toolEvent("", "Edit", map[string]any{oldKey: "a", newKey: "b"})},
		{name: "another tool", event: toolEvent("", "Read", map[string]any{filePath: abFile})},
		{name: "a bash call without a command", event: toolEvent("", "Bash", map[string]any{})},
		{name: "an event without a tool", event: pretool.Event{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CallOf(current, callRoot, tt.event)
			if err != nil {
				t.Fatalf("CallOf: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("CallOf = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCallOf_readError(t *testing.T) {
	fail := func(string, string) (string, error) { return "", errors.New("denied") }
	_, err := CallOf(fail, callRoot, toolEvent("", "Write", map[string]any{filePath: filepath.Join(callRoot, "a.ts"), content: "x"}))
	if err == nil {
		t.Fatal("CallOf = nil error, want the read error")
	}
	// An Edit with strings reads nothing, so a failing read does not matter.
	if _, err := CallOf(fail, callRoot, toolEvent("", "Edit", map[string]any{filePath: filepath.Join(callRoot, "a.ts"), oldKey: "a"})); err != nil {
		t.Fatalf("CallOf for an Edit with strings: %v", err)
	}
}

func TestReadFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(oldText), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, rel, want string
		wantErr         bool
	}{
		{name: "an existing file", rel: "a.txt", want: oldText},
		{name: "a missing file", rel: "b.txt"},
		{name: "a missing directory", rel: "d/b.txt"},
		{name: "below a file", rel: "a.txt/b"},
		{name: "outside the root", rel: "../a.txt", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadFile(root, tt.rel)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("ReadFile = %q, %v, want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReason(t *testing.T) {
	if got := Reason("Ask.", ""); got != "Ask." {
		t.Errorf("Reason without a cite = %q", got)
	}
	if got := Reason("Ask.", "(rule)"); got != "Ask. (rule)" {
		t.Errorf("Reason with a cite = %q", got)
	}
}
