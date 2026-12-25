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
	testEvent = "preToolUse"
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
		Hooks:    []hooks.Hook{{Target: hooks.Target{Agent: testAgent, Event: testEvent}}},
		ReadFile: read,

		ParseHookCommand: parseTestCommand,
	})
}

func TestDoctorDiagnose(t *testing.T) {
	entry := func(event, flags string) string {
		return fmt.Sprintf(`{"hooks":{%q:[{"command":"/usr/bin/wat hook %s"}]}}`, event, flags)
	}
	good := `{"command":"/usr/bin/wat hook --agent alpha --event preToolUse"}`
	hooks := func(handlers ...string) string {
		return fmt.Sprintf(`{"hooks":{"preToolUse":[%s]}}`, strings.Join(handlers, ","))
	}
	missing := Diagnosis{Level: Warn, Message: "missing hook entry for preToolUse"}
	tests := []struct {
		name string
		file string
		want []Diagnosis
	}{
		{"installed", hooks(good, `{"command":"echo other"}`), []Diagnosis{{Level: Pass, Message: "1 hook entries present"}}},
		{"no entries", `{"hooks":{}}`, []Diagnosis{missing}},
		{"duplicate", hooks(good, good), []Diagnosis{{Level: Fail, Message: "duplicate wat-managed entries for preToolUse"}}},
		{"no event flag", entry(testEvent, "--agent alpha"), []Diagnosis{{Level: Fail, Message: "invalid wat hook command"}, missing}},
		{"other agent", entry(testEvent, "--agent beta --event preToolUse"), []Diagnosis{{Level: Fail, Message: `has --agent "beta"`}, missing}},
		{"other slot", entry("sessionStart", "--agent alpha --event preToolUse"), []Diagnosis{{Level: Warn, Message: `hooks["sessionStart"] has --event "preToolUse"`}}},
		{"stale", entry(testEvent, "--agent alpha --event gone"), []Diagnosis{
			{Level: Warn, Message: `has --event "gone"`},
			{Level: Fail, Message: `unregistered --event "gone"`},
			missing,
		}},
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

func TestDoctorDiagnose_settingsMatterOnlyToHooks(t *testing.T) {
	disabled := Diagnosis{Level: Warn, Message: "disabled"}
	doctor := Doctor{
		Agent:    testAgent,
		Config:   hooks.HookConfig{Commands: func(hooks.JSONObject) ([]hooks.InstalledCommand, error) { return nil, nil }},
		Settings: func(hooks.JSONObject) []Diagnosis { return []Diagnosis{disabled} },
	}
	in := Installation{ReadFile: func(string) ([]byte, error) { return []byte(`{}`), nil }}
	if got := doctor.Diagnose(in); len(got) != 0 {
		t.Errorf("diagnoses without a hook = %#v, want none", got)
	}
	in.Hooks = []hooks.Hook{{Target: hooks.Target{Agent: testAgent, Event: testEvent}}}
	if got := doctor.Diagnose(in); len(got) != 2 || got[1].Message != disabled.Message {
		t.Errorf("diagnoses with a hook = %#v, want the missing entry and the setting", got)
	}
}

func TestDoctorDiagnose_missingFile(t *testing.T) {
	got := diagnose(func(string) ([]byte, error) { return nil, os.ErrNotExist })
	if len(got) != 1 || got[0].Level != Warn {
		t.Fatalf("diagnoses = %#v, want one warning", got)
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
