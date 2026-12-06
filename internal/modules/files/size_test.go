package files

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	limit   = maxKiB * 1024
	overBin = "over.bin"
)

func TestCheckSize(t *testing.T) {
	tree := fstest.MapFS{
		"small.txt":     {Data: make([]byte, 10)},
		"at-limit.bin":  {Data: make([]byte, limit)},
		overBin:         {Data: make([]byte, limit+1)},
		"big/link":      {Data: []byte(overBin), Mode: fs.ModeSymlink},
		"vendor/sub":    {Mode: fs.ModeDir},
		"untracked.bin": {Data: make([]byte, 2*limit)},
	}
	tracked := []string{"small.txt", "at-limit.bin", overBin, "big/link", "vendor/sub", "deleted.bin", "small.txt/x"}

	repo := checksapi.NewRepo("/r", "files", "size")
	repo.FS = tree
	repo.TrackedFiles = func(context.Context) ([]string, error) { return tracked, nil }
	if err := checkSize(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	want := []checksapi.Finding{{Module: "files", Check: "size", Where: overBin, Message: "513 KiB is over the 512 KiB limit"}}
	if got := repo.Findings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestCheckSize_gitFails(t *testing.T) {
	errGit := errors.New("not a git repository")
	repo := checksapi.NewRepo("/r", "files", "size")
	repo.TrackedFiles = func(context.Context) ([]string, error) { return nil, errGit }
	if err := checkSize(context.Background(), repo); !errors.Is(err, errGit) {
		t.Fatalf("err = %v, want %v", err, errGit)
	}
}
