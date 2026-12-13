package common_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const flatStop = "stop"

func isWat(command string) bool { return strings.HasPrefix(command, "wat ") }

func TestFlatHookConfig_Reconcile(t *testing.T) {
	tests := []struct {
		name string
		cwd  string
		file string
		want string
	}{
		{name: "empty file", file: `{}`, want: `{"version":1,"hooks":{"stop":[{"type":"command","command":"wat new && x"}]}}`},
		{
			name: "cwd, version and other keys and handlers",
			cwd:  ".",
			file: `{"version":2,"x":true,"hooks":{"old":[{"command":"wat a"}],"stop":[{"command":"echo"},{"type":"command","command":"wat b"},{"type":"prompt","command":"wat c"},null]}}`,
			want: `{"version":2,"x":true,"hooks":{"stop":[{"command":"echo"},{"type":"prompt","command":"wat c"},null,{"type":"command","command":"wat new && x","cwd":"."}]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hooktest.CheckReconcile(t, common.FlatHookConfig{Cwd: tt.cwd}, isWat, map[string]string{flatStop: "wat new && x"}, tt.file, tt.want)
		})
	}
}

func TestFlatHookConfig_Commands(t *testing.T) {
	file := hooktest.ParseConfig(t, `{"hooks":{"stop":[{"type":"command","command":"a"},{"command":"b"},{"type":"prompt","command":"c"},1]}}`)
	got, err := common.FlatHookConfig{}.Commands(file)
	want := []common.InstalledCommand{{Event: flatStop, Command: "a"}, {Event: flatStop, Command: "b"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Commands = %v, %v, want %v", got, err, want)
	}
}

func TestFlatHookConfig_malformed(t *testing.T) {
	file := hooktest.ParseConfig(t, `{"hooks":[]}`)
	if _, err := (common.FlatHookConfig{}).Commands(file); err == nil {
		t.Error("Commands succeeded")
	}
	if err := (common.FlatHookConfig{}).Reconcile(&file, isWat, nil); err == nil {
		t.Error("Reconcile succeeded")
	}
}
