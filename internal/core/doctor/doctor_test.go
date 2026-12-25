package doctor

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const (
	testWat   = "/usr/bin/wat"
	testAgent = "alpha"
)

func parseTestCommand(command string) (hooks.HookCommand, bool) {
	f := strings.Fields(command)
	if len(f) != 6 || f[1] != "hook" || f[2] != "--agent" || f[4] != "--event" {
		return hooks.HookCommand{}, false
	}
	return hooks.HookCommand{Program: strings.Trim(f[0], `"`), Agent: f[3], Event: f[5]}, true
}

func testConfigCommands(file hooks.JSONObject) ([]hooks.InstalledCommand, error) {
	var byEvent map[string][]struct {
		Command string `json:"command"`
	}
	if err := file.Get("hooks", &byEvent); err != nil {
		return nil, err
	}
	var out []hooks.InstalledCommand
	for event, handlers := range byEvent {
		for _, h := range handlers {
			out = append(out, hooks.InstalledCommand{Event: event, Command: h.Command})
		}
	}
	return out, nil
}

func diagnose(read func(string) ([]byte, error)) []Diagnosis {
	doctor := Doctor{Agent: testAgent, Config: hooks.HookConfig{Path: "alpha/hooks.json", Commands: testConfigCommands}}
	return doctor.Diagnose(Installation{
		Root:     "/project",
		WatPath:  testWat,
		ReadFile: read,

		ParseHookCommand: parseTestCommand,
	})
}

const unregisteredPreToolUse = `unregistered --event "preToolUse"`

func TestDoctorDiagnose(t *testing.T) {
	entry := func(event, flags string) string {
		return fmt.Sprintf(`{"hooks":{%q:[{"command":"/usr/bin/wat hook %s"}]}}`, event, flags)
	}
	good := `{"command":"/usr/bin/wat hook --agent alpha --event preToolUse"}`
	hooks := func(handlers ...string) string {
		return fmt.Sprintf(`{"hooks":{"preToolUse":[%s]}}`, strings.Join(handlers, ","))
	}
	tests := []struct {
		name string
		file string
		want []Diagnosis
	}{
		{"no wat entries", hooks(`{"command":"echo other"}`), nil},
		{"no entries", `{"hooks":{}}`, nil},
		{"leftover", hooks(good, `{"command":"echo other"}`), []Diagnosis{{Level: Fail, Message: unregisteredPreToolUse}}},
		{"duplicate", hooks(good, good), []Diagnosis{
			{Level: Fail, Message: unregisteredPreToolUse},
			{Level: Fail, Message: unregisteredPreToolUse},
		}},
		{"no event flag", entry("preToolUse", "--agent alpha"), []Diagnosis{{Level: Fail, Message: "invalid wat hook command"}}},
		{"other agent", entry("preToolUse", "--agent beta --event preToolUse"), []Diagnosis{{Level: Fail, Message: `has --agent "beta"`}}},
		{"other slot", entry("sessionStart", "--agent alpha --event preToolUse"), []Diagnosis{
			{Level: Warn, Message: `hooks["sessionStart"] has --event "preToolUse"`},
			{Level: Fail, Message: unregisteredPreToolUse},
		}},
		{"other program", `{"hooks":{"preToolUse":[{"command":"/opt/other hook --agent alpha --event preToolUse"}]}}`, nil},
		{"not JSON", `{`, []Diagnosis{{Level: Fail, Message: "cannot read alpha/hooks.json"}}},
		{"wrong shape", `{"hooks":[]}`, []Diagnosis{{Level: Fail, Message: "cannot read alpha/hooks.json"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := diagnose(func(string) ([]byte, error) { return []byte(tt.file), nil })
			same := func(g, w Diagnosis) bool {
				return g.Subject == testAgent && g.Level == w.Level && strings.Contains(g.Message, w.Message)
			}
			if !slices.EqualFunc(got, tt.want, same) {
				t.Fatalf("diagnoses = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDoctorDiagnose_missingFile(t *testing.T) {
	if got := diagnose(func(string) ([]byte, error) { return nil, os.ErrNotExist }); len(got) != 0 {
		t.Fatalf("diagnoses = %#v, want none", got)
	}
}

func TestDoctorDiagnose_unreadableFile(t *testing.T) {
	got := diagnose(func(path string) ([]byte, error) {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrPermission}
	})

	if len(got) != 1 || got[0].Level != Fail {
		t.Fatalf("diagnoses = %#v, want one failure", got)
	}
	if n := strings.Count(got[0].Message, "hooks.json"); n != 1 {
		t.Errorf("message %q names the file %d times, want once", got[0].Message, n)
	}
	if strings.Contains(got[0].Fix, "wat install") {
		t.Errorf("fix = %q, wat install cannot repair an unreadable file", got[0].Fix)
	}
}

func TestMentionsWatCommand(t *testing.T) {
	for command, want := range map[string]bool{
		"/usr/bin/wat hook --agent claude --event Stop": true,
		"echo unrelated":     false,
		"/usr/bin/wat check": false,
	} {
		if got := mentionsWatCommand(command); got != want {
			t.Fatalf("mentionsWatCommand(%q) = %v, want %v", command, got, want)
		}
	}
}

func TestDoctorDiagnose_unparsableEntriesAreNotFixedByInstall(t *testing.T) {
	for _, file := range []string{
		`{"hooks":{"preToolUse":[{"command":"wat hook --agent alpha"}]}}`,
		`{"hooks":{"preToolUse":[{"command":"wat hook --agent beta --event preToolUse"}]}}`,
	} {
		got := diagnose(func(string) ([]byte, error) { return []byte(file), nil })
		if len(got) != 1 || got[0].Fix != "fix or remove the command in the config file" {
			t.Fatalf("diagnoses = %#v, want one with the fix to edit the file", got)
		}
	}
}
