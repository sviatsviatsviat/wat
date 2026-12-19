package consent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReported(t *testing.T) {
	repo := &fakeRepo{state: t.TempDir()}
	ctx := context.Background()

	got, err := ReadReported(ctx, repo, moduleX)
	if err != nil || len(got) != 0 {
		t.Fatalf("ReadReported before a write = %v, %v, want none", got, err)
	}
	if err := WriteReported(ctx, repo, moduleX, []string{"a 1", "b"}); err != nil {
		t.Fatal(err)
	}
	state, err := os.ReadFile(filepath.Join(repo.state, "wat", moduleX+"-reported"))
	if err != nil || string(state) != "a 1\nb\n" {
		t.Fatalf("state file = %q, %v, want one key per line", state, err)
	}
	got, err = ReadReported(ctx, repo, moduleX)
	if want := map[string]bool{"a 1": true, "b": true}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadReported = %v, %v, want %v", got, err, want)
	}
	if err := WriteReported(ctx, repo, moduleX, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	got, _ = ReadReported(ctx, repo, moduleX)
	if want := map[string]bool{"c": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadReported after a second write = %v, want %v", got, want)
	}
}

func TestReported_errors(t *testing.T) {
	boom := errors.New("boom")
	ctx := context.Background()
	if _, err := ReadReported(ctx, &fakeRepo{stateErr: boom}, moduleX); !errors.Is(err, boom) {
		t.Errorf("ReadReported with an unknown state directory: error = %v, want %v", err, boom)
	}
	if err := WriteReported(ctx, &fakeRepo{stateErr: boom}, moduleX, nil); !errors.Is(err, boom) {
		t.Errorf("WriteReported with an unknown state directory: error = %v, want %v", err, boom)
	}
}
