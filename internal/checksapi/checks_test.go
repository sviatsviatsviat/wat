package checksapi

import (
	"reflect"
	"testing"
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
