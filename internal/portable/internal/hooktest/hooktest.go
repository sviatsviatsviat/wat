// Package hooktest holds the test helpers shared by the portable hook
// packages: decoding a native payload with its Target, invoking a portable
// hook, rendering the response the way the hook dispatcher does, and pinning
// the targets, events and responses of a portable hook.
package hooktest

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Case is one native event a portable hook handles: its Target and a minimal
// synthetic payload that Target.Decode accepts.
type Case struct {
	Target  hookkit.Target
	Payload string
}

// Name returns "agent/event", the name of c's subtest.
func (c Case) Name() string { return c.Target.Agent + "/" + c.Target.Event }

// Response is what a hook command writes for one payload: the process's
// stdout and stderr and its exit code.
type Response struct {
	Stdout, Stderr string
	Exit           int
}

type fakeEnv struct{}

// Root returns a fixed repository root.
func (fakeEnv) Root() string { return "/repo" }

// Checks reports a clean repository.
func (fakeEnv) Checks(context.Context) ([]module.Finding, error) { return nil, nil }

// Decode decodes c.Payload with c.Target.
func Decode(t *testing.T, c Case) hookkit.Event {
	t.Helper()
	ev, err := c.Target.Decode([]byte(c.Payload))
	if err != nil {
		t.Fatalf("decode %s: %v", c.Name(), err)
	}
	return ev
}

// Invoke decodes c.Payload, invokes h and renders the Output it returns the
// way the hook dispatcher writes it. It fails the test when Invoke fails.
func Invoke(t *testing.T, h module.Hook, c Case) Response {
	t.Helper()
	out, err := h.Invoke(context.Background(), fakeEnv{}, c.Target, Decode(t, c))
	if err != nil {
		t.Fatalf("invoke %s: %v", c.Name(), err)
	}
	return Render(t, out)
}

// Render returns the Response for out as the hook dispatcher writes it: nothing for a
// nil or zero output, otherwise the encoded body on stdout, or on stderr when
// the output asks for that, and the output's exit code.
func Render(t *testing.T, out hookkit.Output) Response {
	t.Helper()
	if out == nil || out.IsZero() {
		return Response{}
	}
	body, exit, err := out.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if len(body) == 0 {
		return Response{Exit: exit}
	}
	if s, ok := out.(hookkit.BodyOnStderr); ok && s.BodyOnStderr() {
		return Response{Stderr: strings.TrimRight(string(body), "\r\n") + "\n", Exit: exit}
	}
	return Response{Stdout: string(body), Exit: exit}
}

// RequireTargets requires that h handles exactly the native events in want,
// each written "agent/event", in any order.
func RequireTargets(t *testing.T, h module.Hook, want ...string) {
	t.Helper()
	var got []string
	for _, target := range h.Targets() {
		got = append(got, target.Agent+"/"+target.Event)
	}
	slices.Sort(got)
	want = slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
}

// RequireEvent requires that the JSON encoding of ev is want. It pins every
// exported field of a portable Event without a literal of the Go value.
func RequireEvent(t *testing.T, ev any, want string) {
	t.Helper()
	got, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal %T: %v", ev, err)
	}
	if string(got) != want {
		t.Errorf("event = %s, want %s", got, want)
	}
}

// Observed is what a portable hook's Run saw: the agent and native event name
// of the Event it received.
type Observed struct{ Agent, Name string }

// Contract checks, for every case, what every portable hook shares. mk builds
// the hook with a Run that reports the Event it receives to see and then
// returns the given error and, for a hook that emits, a nil Result; mk(nil)
// builds the hook with a nil Run. Contract requires that a nil Result gives a
// nil Output, that Run's error is returned with a nil Output, that a nil Run is
// an error, that Run sees the Event of the case's agent and native name, and
// that an event of no route is an error.
func Contract(t *testing.T, cases []Case, mk func(run func(Observed) error) module.Hook) {
	t.Helper()
	boom := errors.New("boom")
	for _, c := range cases {
		t.Run(c.Name(), func(t *testing.T) {
			ev := Decode(t, c)
			var seen []Observed
			h := mk(func(o Observed) error { seen = append(seen, o); return nil })
			out, err := h.Invoke(context.Background(), fakeEnv{}, c.Target, ev)
			if err != nil || out != nil {
				t.Fatalf("nil Result: Invoke = (%v, %v), want (nil, nil)", out, err)
			}
			if want := (Observed{Agent: c.Target.Agent, Name: c.Target.Event}); !slices.Equal(seen, []Observed{want}) {
				t.Fatalf("Run saw %v, want %v once", seen, want)
			}

			out, err = mk(func(Observed) error { return boom }).Invoke(context.Background(), fakeEnv{}, c.Target, ev)
			if !errors.Is(err, boom) || out != nil {
				t.Fatalf("Run error: Invoke = (%v, %v), want (nil, boom)", out, err)
			}

			if out, err = mk(nil).Invoke(context.Background(), fakeEnv{}, c.Target, ev); err == nil || out != nil {
				t.Fatalf("nil Run: Invoke = (%v, %v), want an error", out, err)
			}

			if out, err = h.Invoke(context.Background(), fakeEnv{}, c.Target, foreignEvent{}); err == nil || out != nil {
				t.Fatalf("foreign event: Invoke = (%v, %v), want an error", out, err)
			}
		})
	}
}

type foreignEvent struct{}

// EventName returns a name no agent uses.
func (foreignEvent) EventName() string { return "Foreign" }
