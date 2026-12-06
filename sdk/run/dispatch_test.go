package run

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// dispatchHooks registers handlers for dialect agent and event "TestEvent".
type dispatchHooks struct {
	agent    string
	handlers []hookkit.HookHandler
}

func (h dispatchHooks) Contribute(r Registry) {
	c := hookkit.NewCodec(h.agent, fmt.Errorf("empty"), fmt.Errorf("decode"), fmt.Errorf("name required"))
	c.Register("TestEvent", func(raw []byte) (hookkit.Event, error) {
		return testEvent{raw: string(raw)}, nil
	})
	d := r.Ensure(h.agent, func([]byte) bool { return false }, c)
	for _, handler := range h.handlers {
		d.Register(handler)
	}
}

func foldHandler(body string, stop bool) hookkit.HookHandler {
	return hookkit.Handler(func(context.Context, testEvent) (foldOutput, error) {
		return foldOutput{body: body, stop: stop}, nil
	})
}

func TestDispatch(t *testing.T) {
	t.Parallel()

	t.Run("runs hooks in order and merges", func(t *testing.T) {
		t.Parallel()
		first := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("first", false)}}
		second := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("second", false)}}

		var stdout, stderr bytes.Buffer
		code := Dispatch(context.Background(), "fake", "TestEvent", strings.NewReader(`{"x":1}`), &stdout, &stderr, first, nil, second)
		if code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
		}
		if stdout.String() != "second" {
			t.Fatalf("stdout = %q, want the later value", stdout.String())
		}
		if !strings.Contains(stderr.String(), "body: overwritten by later handler") {
			t.Fatalf("stderr = %q, want overwrite warning", stderr.String())
		}
	})

	t.Run("stop skips later hooks", func(t *testing.T) {
		t.Parallel()
		var later atomic.Int32
		first := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("deny", true)}}
		second := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{
			hookkit.Handler(func(context.Context, testEvent) (foldOutput, error) {
				later.Add(1)
				return foldOutput{body: "later"}, nil
			}),
		}}

		var stdout bytes.Buffer
		code := Dispatch(context.Background(), "fake", "TestEvent", strings.NewReader(`{}`), &stdout, &bytes.Buffer{}, first, second)
		if code != 0 || stdout.String() != "deny" || later.Load() != 0 {
			t.Fatalf("exit = %d, stdout = %q, later calls = %d", code, stdout.String(), later.Load())
		}
	})

	t.Run("arguments select the dialect and event", func(t *testing.T) {
		t.Parallel()
		h := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("ok", false)}}

		var stdout, stderr bytes.Buffer
		code := Dispatch(context.Background(), "fake", "TestEvent", strings.NewReader(`{"other":true}`), &stdout, &stderr, h)
		if code != 0 || stdout.String() != "ok" || stderr.Len() != 0 {
			t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
		}
	})

	t.Run("agent without hooks exits 0", func(t *testing.T) {
		t.Parallel()
		h := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("ok", false)}}

		in := strings.NewReader(`{"x":1}`)
		var stdout, stderr bytes.Buffer
		code := Dispatch(context.Background(), "other", "TestEvent", in, &stdout, &stderr, h)
		if code != 0 || stdout.Len() != 0 {
			t.Fatalf("exit = %d, stdout = %q", code, stdout.String())
		}
		if in.Len() != 0 {
			t.Fatalf("stdin left %d bytes unread", in.Len())
		}
		if got, want := stderr.String(), "run: other: warning: no handlers for \"TestEvent\"\n"; got != want {
			t.Fatalf("stderr = %q, want %q", got, want)
		}
	})

	t.Run("no hooks at all exits 0", func(t *testing.T) {
		t.Parallel()
		var stdout bytes.Buffer
		code := Dispatch(context.Background(), "fake", "TestEvent", strings.NewReader(`{}`), &stdout, &bytes.Buffer{})
		if code != 0 || stdout.Len() != 0 {
			t.Fatalf("exit = %d, stdout = %q", code, stdout.String())
		}
	})

	t.Run("event without handlers exits 0 without decoding", func(t *testing.T) {
		t.Parallel()
		h := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{foldHandler("ok", false)}}

		var stdout, stderr bytes.Buffer
		code := Dispatch(context.Background(), "fake", "Unregistered", strings.NewReader(`{}`), &stdout, &stderr, h)
		if code != 0 || stdout.Len() != 0 {
			t.Fatalf("exit = %d, stdout = %q", code, stdout.String())
		}
		if !strings.Contains(stderr.String(), `no handlers for "Unregistered"`) {
			t.Fatalf("stderr = %q", stderr.String())
		}
	})

	t.Run("handler error exits 1", func(t *testing.T) {
		t.Parallel()
		h := dispatchHooks{agent: "fake", handlers: []hookkit.HookHandler{
			hookkit.Handler(func(context.Context, testEvent) (foldOutput, error) {
				return foldOutput{}, fmt.Errorf("boom")
			}),
		}}

		var stderr bytes.Buffer
		code := Dispatch(context.Background(), "fake", "TestEvent", strings.NewReader(`{}`), &bytes.Buffer{}, &stderr, h)
		if code != 1 || !strings.Contains(stderr.String(), "boom") {
			t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
		}
	})

	for _, tt := range []struct{ name, agent, event string }{
		{name: "missing agent", event: "TestEvent"},
		{name: "missing event", agent: "fake"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			code := Dispatch(context.Background(), tt.agent, tt.event, strings.NewReader(`{}`), &bytes.Buffer{}, &stderr)
			if code != 1 || !strings.Contains(stderr.String(), "agent and event are required") {
				t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
			}
		})
	}
}
