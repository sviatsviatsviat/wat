package common_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const flatStop = "stop"

func isWat(command string) bool { return strings.HasPrefix(command, "wat ") }

func TestFlatHookConfig_Reconcile(t *testing.T) {
	tests := []struct {
		name    string
		cwd     string
		file    string
		want    string
		wantErr bool
	}{
		{name: "empty file", file: `{}`, want: `{"version":1,"hooks":{"stop":[{"type":"command","command":"wat new && x"}]}}`},
		{
			name: "cwd, version and other keys and handlers",
			cwd:  ".",
			file: `{"version":2,"x":true,"hooks":{"old":[{"command":"wat a"}],"stop":[{"command":"echo"},{"type":"command","command":"wat b"},{"type":"prompt","command":"wat c"},null]}}`,
			want: `{"version":2,"x":true,"hooks":{"stop":[{"command":"echo"},{"type":"prompt","command":"wat c"},null,{"type":"command","command":"wat new && x","cwd":"."}]}}`,
		},
		{name: "hooks that are not an object", file: `{"hooks":[]}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var file hooks.JSONObject
			if err := file.UnmarshalJSON([]byte(tt.file)); err != nil {
				t.Fatal(err)
			}
			err := common.FlatHookConfig{Cwd: tt.cwd}.Reconcile(&file, isWat, map[string]string{flatStop: "wat new && x"})
			if (err != nil) != tt.wantErr {
				t.Fatalf("Reconcile = %v, want an error: %t", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			got, err := file.MarshalJSON()
			if err != nil || string(got) != tt.want {
				t.Fatalf("Reconcile wrote %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestFlatHookConfig_Commands(t *testing.T) {
	var file, malformed hooks.JSONObject
	if err := errors.Join(
		file.UnmarshalJSON([]byte(`{"hooks":{"stop":[{"type":"command","command":"a"},{"command":"b"},{"type":"prompt","command":"c"},1]}}`)),
		malformed.UnmarshalJSON([]byte(`{"hooks":[]}`)),
	); err != nil {
		t.Fatal(err)
	}
	got, err := common.FlatHookConfig{}.Commands(file)
	want := []hooks.InstalledCommand{{Event: flatStop, Command: "a"}, {Event: flatStop, Command: "b"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Commands = %v, %v, want %v", got, err, want)
	}
	if _, err := (common.FlatHookConfig{}).Commands(malformed); err == nil {
		t.Error("Commands read hooks that are not an object")
	}
}
