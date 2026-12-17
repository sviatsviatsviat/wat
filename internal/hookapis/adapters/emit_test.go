package adapters_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Emit does not care which agent's event it maps from and to: a Stop event
// stands for the native one and a Stop result for the native output.
func TestEmit(t *testing.T) {
	toEvent := func(n stop.Event) *pretool.Event {
		if n.Turn == nil {
			return nil
		}
		return &pretool.Event{}
	}
	toOutput := func(*pretool.Result) (*stop.Result, error) { return stop.FollowUp("mapped"), nil }
	boom := errors.New("boom")
	answering := func(res *pretool.Result, err error) common.Hook {
		return pretool.NewHook(func(context.Context, common.Env, pretool.Event) (*pretool.Result, error) {
			return res, err
		})
	}
	tests := []struct {
		name    string
		hook    common.Hook
		event   stop.Event
		wantOut string
		wantErr bool
	}{
		{name: "a result is mapped", hook: answering(pretool.Ask("sure?"), nil), event: *stop.FromTurn(model.Envelope{}, model.TurnEnd{}), wantOut: "mapped"},
		{name: "a nil result is no opinion", hook: answering(nil, nil), event: *stop.FromTurn(model.Envelope{}, model.TurnEnd{})},
		{name: "an event the portable one does not cover skips the hook", hook: answering(nil, boom)},
		{name: "a hook error is returned", hook: answering(nil, boom), event: *stop.FromTurn(model.Envelope{}, model.TurnEnd{}), wantErr: true},
		{name: "a nil run is an error", hook: pretool.NewHook(nil), event: *stop.FromTurn(model.Envelope{}, model.TurnEnd{}), wantErr: true},
		{
			name: "a result of another type is an error",
			hook: common.NewHook(pretool.Target(), func(context.Context, common.Env, pretool.Event) (*stop.Result, error) {
				return stop.FollowUp("other"), nil
			}),
			event:   *stop.FromTurn(model.Envelope{}, model.TurnEnd{}),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := adapters.Emit(toEvent, toOutput, tt.hook)(context.Background(), common.Env{}, tt.event)
			gotOut := ""
			if out != nil {
				gotOut = out.FollowUp
			}
			if (err != nil) != tt.wantErr || gotOut != tt.wantOut {
				t.Fatalf("out = %q, err = %v, want out %q and error %t", gotOut, err, tt.wantOut, tt.wantErr)
			}
		})
	}
}
