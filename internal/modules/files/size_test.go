package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	limit   = defaultMaxKiB * 1024
	overBin = "over.bin"

	lockFile     = "pnpm-lock.yaml"
	subLockFile  = "sub/" + lockFile
	testdataGlob = "testdata/**"
	lockGlob     = "*.lock"
)

func sizeRepo(t *testing.T, tree fstest.MapFS, tracked []string, options any) *checksapi.Repo {
	t.Helper()
	repo := checksapi.NewRepo("/r", "files", "size")
	repo.FS = tree
	repo.TrackedFiles = func(context.Context) ([]string, error) { return tracked, nil }
	repo.Options = options
	return repo
}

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

	wantFindings(t, sizeRepo(t, tree, tracked, newSizeOptions()), []checksapi.Finding{finding(overBin, "513 KiB is over the 512 KiB limit")})
}

func TestCheckSize_options(t *testing.T) {
	kib := func(n int) *fstest.MapFile { return &fstest.MapFile{Data: make([]byte, n*1024)} }
	tree := fstest.MapFS{
		"a.bin":                 kib(3),
		lockFile:                kib(5),
		subLockFile:             kib(5),
		"testdata/x/big.bin":    kib(9),
		"testdata/small.bin":    kib(1),
		"docs/at-limit.bin":     kib(2),
		"other/testdata/c.json": kib(7),
	}
	tracked := []string{"a.bin", lockFile, subLockFile, "testdata/x/big.bin", "testdata/small.bin", "docs/at-limit.bin", "other/testdata/c.json"}
	tests := []struct {
		name string
		opts sizeOptions
		want []checksapi.Finding
	}{
		{
			name: "the limit follows max-kib",
			opts: sizeOptions{MaxKiB: 2},
			want: []checksapi.Finding{
				finding("a.bin", "3 KiB is over the 2 KiB limit"),
				finding(lockFile, "5 KiB is over the 2 KiB limit"),
				finding(subLockFile, "5 KiB is over the 2 KiB limit"),
				finding("testdata/x/big.bin", "9 KiB is over the 2 KiB limit"),
				finding("other/testdata/c.json", "7 KiB is over the 2 KiB limit"),
			},
		},
		{
			name: "exempt globs skip files",
			opts: sizeOptions{MaxKiB: 2, Exempt: []string{lockFile, testdataGlob}},
			want: []checksapi.Finding{
				finding("a.bin", "3 KiB is over the 2 KiB limit"),
				finding("other/testdata/c.json", "7 KiB is over the 2 KiB limit"),
			},
		},
		{
			name: "a pattern with a slash anchors at the root",
			opts: sizeOptions{MaxKiB: 4, Exempt: []string{subLockFile}},
			want: []checksapi.Finding{
				finding(lockFile, "5 KiB is over the 4 KiB limit"),
				finding("testdata/x/big.bin", "9 KiB is over the 4 KiB limit"),
				finding("other/testdata/c.json", "7 KiB is over the 4 KiB limit"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantFindings(t, sizeRepo(t, tree, tracked, &tt.opts), tt.want)
		})
	}
}

// wantFindings runs checkSize on repo and fails the test unless it reports
// exactly want.
func wantFindings(t *testing.T, repo *checksapi.Repo, want []checksapi.Finding) {
	t.Helper()
	if err := checkSize(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if got := repo.Findings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func finding(where, message string) checksapi.Finding {
	return checksapi.Finding{Module: "files", Check: "size", Where: where, Message: message}
}

func TestCheckSize_wrongOptionsType(t *testing.T) {
	for _, opts := range []any{nil, &struct{}{}, sizeOptions{}} {
		err := checkSize(context.Background(), sizeRepo(t, nil, nil, opts))
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("options are %T", opts)) {
			t.Fatalf("options %T: err = %v, want the type named", opts, err)
		}
	}
}

func TestSizeOptions_Validate(t *testing.T) {
	tests := []struct {
		name string
		opts sizeOptions
		want string
	}{
		{name: "defaults", opts: *newSizeOptions().(*sizeOptions)},
		{name: "valid globs", opts: sizeOptions{MaxKiB: 1, Exempt: []string{"a/**/b", lockGlob, "[a-c]?.txt"}}},
		{name: "zero limit", opts: sizeOptions{}, want: "max-kib must be at least 1"},
		{name: "negative limit", opts: sizeOptions{MaxKiB: -4}, want: "max-kib must be at least 1"},
		{name: "bad glob", opts: sizeOptions{MaxKiB: 1, Exempt: []string{"ok", "a/[b"}}, want: `exempt: bad pattern "a/[b"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()
			switch {
			case tt.want == "" && err != nil:
				t.Fatalf("Validate = %v, want nil", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Fatalf("Validate = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestCheckSize_gitFails(t *testing.T) {
	errGit := errors.New("not a git repository")
	repo := checksapi.NewRepo("/r", "files", "size")
	repo.Options = newSizeOptions()
	repo.TrackedFiles = func(context.Context) ([]string, error) { return nil, errGit }
	if err := checkSize(context.Background(), repo); !errors.Is(err, errGit) {
		t.Fatalf("err = %v, want %v", err, errGit)
	}
}
