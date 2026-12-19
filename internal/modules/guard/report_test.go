package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestFollowUp_withoutFindingsWritesNoState(t *testing.T) {
	repo := &consenttest.Repo{State: t.TempDir(), Result: []branch.Change{{Path: readme, New: plainText, NewExists: true}}}
	if got, err := followUp(context.Background(), repo, mustRule(t, newSettings()), "", moduleName); got != "" || err != nil {
		t.Fatalf("followUp = %q, %v, want nothing", got, err)
	}
	if _, err := os.Stat(filepath.Join(repo.State, "wat")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a state directory was written: %v", err)
	}
}

func TestFollowUp_gitFails(t *testing.T) {
	boom := errors.New("boom")
	r := mustRule(t, newSettings())
	if got, err := followUp(context.Background(), &consenttest.Repo{Err: boom}, r, "", moduleName); got != "" || !errors.Is(err, boom) {
		t.Fatalf("followUp = %q, %v, want %v", got, err, boom)
	}
}

func TestFollowUp_missingHeadIsAnError(t *testing.T) {
	r := mustRule(t, newSettings())
	got, err := followUp(context.Background(), &consenttest.Repo{Err: branch.ErrNoBase}, r, "", moduleName)
	if got != "" || !errors.Is(err, branch.ErrNoBase) || !strings.Contains(err.Error(), "the guard module compares with HEAD, but the repository has no commit") {
		t.Fatalf("followUp = %q, %v, want the missing HEAD error", got, err)
	}
}
