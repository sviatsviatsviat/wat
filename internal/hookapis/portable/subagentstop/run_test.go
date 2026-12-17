package subagentstop_test

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func TestNewHook(t *testing.T) {
	var got stop.Event
	hook := subagentstop.NewHook(func(_ context.Context, _ common.Env, e stop.Event) (*stop.Result, error) {
		got = e
		return nil, nil
	})
	agent := &model.Subagent{ID: "a1"}

	out, err := hook.Run(context.Background(), common.Env{}, subagentstop.Event{Event: stop.Event{Subagent: agent}})

	if out != nil || err != nil || got.Subagent != agent {
		t.Fatalf("Run = %v, %v, run got %+v", out, err, got)
	}
}

func TestNewHook_nilRun(t *testing.T) {
	if _, err := subagentstop.NewHook(nil).Run(context.Background(), common.Env{}, subagentstop.Event{}); err == nil {
		t.Fatal("Run with a nil run = nil error, want an error")
	}
}
