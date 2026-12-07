package hooktest

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func checkHook(t *testing.T, spec hookSpec, manifest common.Manifest, rows []HookCase) {
	t.Helper()
	hook := func(see func(any) error) common.Hook { return resolve(spec.observe(see), manifest) }
	targets := hook(nil).Targets()
	if len(targets) == 0 {
		t.Fatal("the hook targets nothing")
	}
	var want []string
	for _, row := range rows {
		want = append(want, targets[0].Agent+"/"+row.Native)
	}
	requireTargets(t, hook(nil), want...)
	for _, row := range rows {
		t.Run(row.Native, func(t *testing.T) {
			c := nativeCase{Target: targetNamed(t, targets, row.Native), Payload: row.Payload}
			contract(t, c, hook)
			if row.Event != "" {
				var got any
				invoke(t, hook(func(event any) error { got = event; return nil }), c)
				requireEvent(t, got, row.Event)
			}
			checkResults(t, spec, manifest, c, row.Responses)
		})
	}
}

func checkResults(t *testing.T, spec hookSpec, manifest common.Manifest, c nativeCase, want map[string]Response) {
	t.Helper()
	if len(want) != len(spec.results) {
		t.Fatalf("%d expected responses for %d results", len(want), len(spec.results))
	}
	for name, build := range spec.results {
		expected, ok := want[name]
		if !ok {
			t.Fatalf("no expected response for result %q", name)
		}
		if got := invoke(t, resolve(build(), manifest), c); got != expected {
			t.Fatalf("response to %q = %+v, want %+v", name, got, expected)
		}
	}
	for _, build := range spec.invalid {
		out, err := resolve(build(), manifest).Invoke(context.Background(), emptyEnv{}, c.Target, decode(t, c))
		if err == nil || out != nil {
			t.Fatalf("invalid result: Invoke = (%v, %v), want an error", out, err)
		}
	}
}

func requireTargets(t *testing.T, h common.Hook, want ...string) {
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

// requireEvent requires that the JSON encoding of ev is want. It pins every
// exported field of a portable Event without a literal of the Go value.
func requireEvent(t *testing.T, ev any, want string) {
	t.Helper()
	got, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal %T: %v", ev, err)
	}
	if string(got) != want {
		t.Errorf("event = %s, want %s", got, want)
	}
}

// contract checks what every portable hook shares for the native event c: a
// nil Result gives a nil Output, Run's error is returned with a nil Output, a
// nil Run is an error, Run sees the Event of c's agent and native name, and an
// event of no route is an error.
func contract(t *testing.T, c nativeCase, hook func(see func(any) error) common.Hook) {
	t.Helper()
	boom := errors.New("boom")
	ev := decode(t, c)
	var seen []observed
	h := hook(func(event any) error { seen = append(seen, identify(t, event)); return nil })
	out, err := h.Invoke(context.Background(), emptyEnv{}, c.Target, ev)
	if err != nil || out != nil {
		t.Fatalf("nil Result: Invoke = (%v, %v), want (nil, nil)", out, err)
	}
	if want := (observed{Agent: c.Target.Agent, Name: c.Target.Event}); !slices.Equal(seen, []observed{want}) {
		t.Fatalf("Run saw %v, want %v once", seen, want)
	}

	out, err = hook(func(any) error { return boom }).Invoke(context.Background(), emptyEnv{}, c.Target, ev)
	if !errors.Is(err, boom) || out != nil {
		t.Fatalf("Run error: Invoke = (%v, %v), want (nil, boom)", out, err)
	}

	if out, err = hook(nil).Invoke(context.Background(), emptyEnv{}, c.Target, ev); err == nil || out != nil {
		t.Fatalf("nil Run: Invoke = (%v, %v), want an error", out, err)
	}

	if out, err = h.Invoke(context.Background(), emptyEnv{}, c.Target, foreignEvent{}); err == nil || out != nil {
		t.Fatalf("foreign event: Invoke = (%v, %v), want an error", out, err)
	}
}

// observed is what a portable hook's Run saw: the agent and native event name
// of the Event it received. Every portable Event embeds both from
// model.Envelope.
type observed struct{ Agent, Name string }

func identify(t *testing.T, event any) observed {
	t.Helper()
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal %T: %v", event, err)
	}
	var o observed
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatalf("unmarshal %T: %v", event, err)
	}
	return o
}
