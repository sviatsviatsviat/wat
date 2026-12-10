package files

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	keyMaxKiB = "max-kib"
	limit     = defaultMaxKiB * 1024
	overBin   = "over.bin"

	lockFile     = "pnpm-lock.yaml"
	subLockFile  = "sub/" + lockFile
	testdataGlob = "testdata/**"
	lockGlob     = "*.lock"
)

func sizeRepo(tree fstest.MapFS, tracked []string) *checksapi.Repo {
	repo := checksapi.NewRepo("/r", "files/size")
	repo.FS = tree
	repo.TrackedFiles = func(context.Context) ([]string, error) { return tracked, nil }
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

	wantFindings(t, sizeRepo(tree, tracked), settingtest.New[sizeSettings](), []checksapi.Finding{finding(overBin, "513 KiB is over the 512 KiB limit")})
}

func TestCheckSize_settings(t *testing.T) {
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
		opts sizeSettings
		want []checksapi.Finding
	}{
		{
			name: "the limit follows max-kib",
			opts: sizeSettings{MaxKiB: 2},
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
			opts: sizeSettings{MaxKiB: 2, Exempt: []string{lockFile, testdataGlob}},
			want: []checksapi.Finding{
				finding("a.bin", "3 KiB is over the 2 KiB limit"),
				finding("other/testdata/c.json", "7 KiB is over the 2 KiB limit"),
			},
		},
		{
			name: "a pattern with a slash anchors at the root",
			opts: sizeSettings{MaxKiB: 4, Exempt: []string{subLockFile}},
			want: []checksapi.Finding{
				finding(lockFile, "5 KiB is over the 4 KiB limit"),
				finding("testdata/x/big.bin", "9 KiB is over the 4 KiB limit"),
				finding("other/testdata/c.json", "7 KiB is over the 4 KiB limit"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantFindings(t, sizeRepo(tree, tracked), &tt.opts, tt.want)
		})
	}
}

// wantFindings runs checkSize with s on repo and fails the test unless it
// reports exactly want.
func wantFindings(t *testing.T, repo *checksapi.Repo, s *sizeSettings, want []checksapi.Finding) {
	t.Helper()
	if err := checkSize(context.Background(), repo, s); err != nil {
		t.Fatal(err)
	}
	if got := repo.Findings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func finding(where, message string) checksapi.Finding {
	return checksapi.Finding{Check: "files/size", Where: where, Message: message}
}

func TestSizeSettings_Read(t *testing.T) {
	tests := []struct {
		name  string
		table setting.Table
		want  sizeSettings
		errs  []string
	}{
		{name: "defaults", want: sizeSettings{MaxKiB: defaultMaxKiB, Exempt: []string{}}},
		{
			name:  "valid globs",
			table: setting.Table{keyMaxKiB: int64(1), "exempt": []any{"a/**/b", lockGlob, "[a-c]?.txt"}},
			want:  sizeSettings{MaxKiB: 1, Exempt: []string{"a/**/b", lockGlob, "[a-c]?.txt"}},
		},
		{name: "zero limit", table: setting.Table{keyMaxKiB: int64(0)}, errs: []string{"checks.size.max-kib: must be at least 1"}},
		{name: "negative limit", table: setting.Table{keyMaxKiB: int64(-4)}, errs: []string{"checks.size.max-kib: must be at least 1"}},
		{name: "bad glob", table: setting.Table{"exempt": []any{"ok", "a/[b"}}, errs: []string{`checks.size.exempt: bad glob "a/[b"`}},
		{name: "a typo", table: setting.Table{"max_kib": int64(1)}, errs: []string{"unknown key checks.size.max_kib"}},
		{name: "a wrong type", table: setting.Table{keyMaxKiB: "1"}, errs: []string{"checks.size.max-kib: want an integer, got a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got sizeSettings
			err := settingtest.Read(&got, "checks.size", tt.table)
			if len(tt.errs) == 0 {
				if err != nil || !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("Read = %+v, %v, want %+v", got, err, tt.want)
				}
				return
			}
			for _, want := range tt.errs {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("Read error = %v, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestCheckSize_gitFails(t *testing.T) {
	errGit := errors.New("not a git repository")
	repo := checksapi.NewRepo("/r", "files/size")
	repo.TrackedFiles = func(context.Context) ([]string, error) { return nil, errGit }
	if err := checkSize(context.Background(), repo, settingtest.New[sizeSettings]()); !errors.Is(err, errGit) {
		t.Fatalf("err = %v, want %v", err, errGit)
	}
}

func TestRegister(t *testing.T) {
	src := &settingtest.Source{Tables: map[string]setting.Table{"checks.size": {keyMaxKiB: int64(1)}}}
	r := hooktest.Registered(t, Register, settingtest.Store{moduleName: src}, moduleName)
	checks := r.Checks()
	if len(checks) != 1 || checks[0].Name != "files/size" || len(r.Hooks()) != 0 || len(src.Errs) != 0 {
		t.Fatalf("checks = %+v, hooks = %v with errors %v, want the size check alone", checks, r.Hooks(), src.Errs)
	}
	// The size check runs with the limit its table set.
	big := "big.bin"
	tree := fstest.MapFS{big: {Data: make([]byte, 2*1024)}}
	repo := sizeRepo(tree, []string{big})
	if err := checks[0].Run(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if got, want := repo.Findings(), []checksapi.Finding{finding(big, "2 KiB is over the 1 KiB limit")}; !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
}
