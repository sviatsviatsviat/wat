package adapters_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func toEvent(n native) *fakeEvent {
	if n.skip {
		return nil
	}
	return &fakeEvent{}
}

func toOutput(*result) (*output, error) { return &output{}, nil }

func TestEmit(t *testing.T) {
	boom := errors.New("boom")
	hook := func(res common.Output, err error, called *bool) common.Hook {
		return common.NewHook(func(context.Context, common.Env, fakeEvent) (common.Output, error) {
			*called = true
			return res, err
		})
	}
	tests := []struct {
		name       string
		ev         native
		res        common.Output
		err        error
		nilRun     bool
		wantOut    bool
		wantErr    bool
		wantCalled bool
	}{
		{name: "a result is mapped", res: &result{}, wantOut: true, wantCalled: true},
		{name: "a nil result is no opinion", wantCalled: true},
		{name: "an event the portable one does not cover skips the hook", ev: native{skip: true}},
		{name: "a hook error is returned", err: boom, wantErr: true, wantCalled: true},
		{name: "a nil run is an error", nilRun: true, wantErr: true},
		{name: "a result of another type is an error", res: &output{}, wantErr: true, wantCalled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var called bool
			h := hook(tt.res, tt.err, &called)
			if tt.nilRun {
				h = common.NewHook[fakeEvent, common.Output](nil)
			}
			out, err := adapters.Emit[native, fakeEvent, result](toEvent, toOutput, h)(context.Background(), nil, tt.ev)
			if (err != nil) != tt.wantErr || (out != nil) != tt.wantOut || called != tt.wantCalled {
				t.Fatalf("out = %v, err = %v, called = %v", out, err, called)
			}
		})
	}
}
