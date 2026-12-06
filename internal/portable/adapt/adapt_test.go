package adapt_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
)

type native struct {
	hookkit.Event // The adapters only use Target on this fixture.
	skip          bool
}

func (native) Target() hookkit.Target {
	return hookkit.Target{Agent: "fake", Event: "Native"}
}

type portable struct{}

type result struct{}

// output is a pointer type, so its zero value means no opinion.
type output struct{}

func (*output) IsZero() bool                                           { return false }
func (*output) Stop() bool                                             { return false }
func (*output) Merge(hookkit.Output) (hookkit.Output, []string, error) { return nil, nil, nil }
func (*output) Encode() ([]byte, int, error)                           { return nil, 0, nil }

func toEvent(n native) *portable {
	if n.skip {
		return nil
	}
	return &portable{}
}

func toOutput(*result) (*output, error) { return &output{}, nil }

func TestEmit(t *testing.T) {
	boom := errors.New("boom")
	run := func(res *result, err error, called *bool) adapt.Run[portable, result] {
		return func(context.Context, module.Env, portable) (*result, error) {
			*called = true
			return res, err
		}
	}
	tests := []struct {
		name       string
		ev         native
		res        *result
		err        error
		nilRun     bool
		wantOut    bool
		wantErr    bool
		wantCalled bool
	}{
		{name: "a result is mapped", res: &result{}, wantOut: true, wantCalled: true},
		{name: "a nil result is no opinion", wantCalled: true},
		{name: "an event the portable one does not cover skips Run", ev: native{skip: true}},
		{name: "a Run error is returned", err: boom, wantErr: true, wantCalled: true},
		{name: "a nil Run is an error", nilRun: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var called bool
			var r adapt.Run[portable, result]
			if !tt.nilRun {
				r = run(tt.res, tt.err, &called)
			}
			out, err := adapt.Emit(toEvent, toOutput, r)(context.Background(), nil, tt.ev)
			if (err != nil) != tt.wantErr || (out != nil) != tt.wantOut || called != tt.wantCalled {
				t.Fatalf("out = %v, err = %v, called = %v", out, err, called)
			}
		})
	}
}

func TestSilentAndObserveDropTheResult(t *testing.T) {
	run := func(context.Context, module.Env, portable) (*result, error) { return &result{}, nil }

	out, err := adapt.Silent[*output](toEvent, run)(context.Background(), nil, native{})
	if err != nil || out != nil {
		t.Fatalf("Silent = (%v, %v), want (nil, nil)", out, err)
	}
	if err := adapt.Observe(toEvent, run)(context.Background(), nil, native{}); err != nil {
		t.Fatalf("Observe = %v", err)
	}
	if err := adapt.Observe[native, portable, result](toEvent, nil)(context.Background(), nil, native{}); err == nil {
		t.Fatal("Observe with a nil Run = nil error, want an error")
	}
	if adapt.Lift[portable](nil) != nil {
		t.Fatal("Lift(nil) is not nil")
	}
}
