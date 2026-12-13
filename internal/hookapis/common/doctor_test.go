package common

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	testWat   = "/usr/bin/wat"
	testAgent = "alpha"
	testEvent = "preToolUse"
)

func diagnose(read func(string) ([]byte, error)) []Diagnosis {
	native := stubHook{targets: []Target{{Agent: testAgent, Event: testEvent}}}
	doctor := Doctor{Agent: testAgent, PortableAdapter: stubAdapter(native), Config: FlatHookConfig{File: "alpha/hooks.json"}.HookConfig()}
	return doctor.Diagnose(Installation{
		Root:     "/project",
		WatPath:  testWat,
		Hooks:    []Hook{stubHook{}},
		ReadFile: read,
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
