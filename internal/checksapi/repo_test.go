package checksapi

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	trackedName   = "tracked.md"
	untrackedName = "untracked.md"
	gitignoreName = ".gitignore"
)

func TestRepo_Fail(t *testing.T) {
	repo := NewRepo("/r", "gh", "pr-title")
	if repo.Root != "/r" {
		t.Fatalf("Root = %q", repo.Root)
	}
	if got := repo.Findings(); got != nil {
		t.Fatalf("Findings before Fail = %v, want nil", got)
	}

	repo.Fail("a.md:1", "first")
	repo.Fail("", "second")
	want := []Finding{
		{Module: "gh", Check: "pr-title", Where: "a.md:1", Message: "first"},
		{Module: "gh", Check: "pr-title", Message: "second"},
	}
	got := repo.Findings()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Findings = %v, want %v", got, want)
	}

	got[0].Message = "changed"
	if repo.Findings()[0].Message != "first" {
		t.Fatal("modifying the returned slice changed the repo's findings")
	}
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
}

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNewRepo_listsFilesWithGit(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "--quiet")
	writeFile(t, root, trackedName, "text")
	writeFile(t, root, untrackedName, "")
	if err := os.Mkdir(filepath.Join(root, "ignored"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "ignored/x.md", "")
	writeFile(t, root, gitignoreName, "ignored/\n")
	runGit(t, root, "add", trackedName, gitignoreName)

	repo := NewRepo(root, "m", "c")
	ctx := context.Background()

	tracked, err := repo.TrackedFiles(ctx)
	if want := []string{gitignoreName, trackedName}; err != nil || !reflect.DeepEqual(tracked, want) {
		t.Fatalf("TrackedFiles = %q, %v; want %q", tracked, err, want)
	}
	unignored, err := repo.UnignoredFiles(ctx)
	slices.Sort(unignored)
	if want := []string{gitignoreName, trackedName, untrackedName}; err != nil || !reflect.DeepEqual(unignored, want) {
		t.Fatalf("UnignoredFiles = %q, %v; want %q", unignored, err, want)
	}
	if data, err := fs.ReadFile(repo.FS, trackedName); err != nil || string(data) != "text" {
		t.Fatalf("FS read %s = %q, %v", trackedName, data, err)
	}
}

func TestNewRepo_listsTagsReachableFromHead(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "--quiet")
	commit := []string{"-c", "user.name=wat", "-c", "user.email=wat@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "--allow-empty", "-m", "x"}
	runGit(t, root, commit...)
	runGit(t, root, "tag", "v1.1.0-rc.1")
	runGit(t, root, "tag", "v1.0.0")
	runGit(t, root, "switch", "--quiet", "--create", "side")
	runGit(t, root, commit...)
	runGit(t, root, "tag", "v2.0.0")
	runGit(t, root, "switch", "--quiet", "-")

	tags, err := NewRepo(root, "m", "c").Tags(context.Background())
	if want := []string{"v1.0.0", "v1.1.0-rc.1"}; err != nil || !reflect.DeepEqual(tags, want) {
		t.Fatalf("Tags = %q, %v; want %q", tags, err, want)
	}
}

func TestNewRepo_gitErrorQuotesStderr(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	repo := NewRepo(root, "m", "c")

	_, errTracked := repo.TrackedFiles(context.Background())
	_, errUnignored := repo.UnignoredFiles(context.Background())
	for _, err := range []error{errTracked, errUnignored} {
		if err == nil || !strings.Contains(err.Error(), "git ls-files -z") || !strings.Contains(err.Error(), "not a git repository") {
			t.Fatalf("err = %v, want one naming the command and quoting git's stderr", err)
		}
	}
	if _, err := repo.Tags(context.Background()); err == nil || !strings.Contains(err.Error(), "git tag --merged HEAD") || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("Tags err = %v, want one naming the command and quoting git's stderr", err)
	}
}
