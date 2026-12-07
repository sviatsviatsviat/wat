package common

import (
	"maps"
	"slices"
	"testing"
)

const (
	denyDecision  = "deny"
	askDecision   = "ask"
	sameReason    = "same"
	firstReason   = "first"
	secondReason  = "second"
	joinedReasons = "first\n\nsecond"
)

func TestTakeLastPtr(t *testing.T) {
	a, b := 1, 2
	got, w := TakeLastPtr("x", &a, &b)
	if got == nil || *got != 2 || w == "" {
		t.Fatalf("got=%v warn=%q", got, w)
	}
	got, w = TakeLastPtr("x", &a, (*int)(nil))
	if got == nil || *got != 1 || w != "" {
		t.Fatalf("dst only: got=%v warn=%q", got, w)
	}
}

func TestTakeLastString(t *testing.T) {
	got, w := TakeLastString("field", "a", "b")
	if got != "b" || w != OverwriteWarning("field") {
		t.Fatalf("got=%q warn=%q", got, w)
	}
	got, w = TakeLastString("field", "a", "")
	if got != "a" || w != "" {
		t.Fatalf("empty src: got=%q warn=%q", got, w)
	}
}

func TestWarnings(t *testing.T) {
	if got := Warnings("", ""); got != nil {
		t.Fatalf("no warnings: got=%q, want nil", got)
	}
	got := Warnings("a", "", "b")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("got=%q, want [a b]", got)
	}
}

func TestTakeLastMap(t *testing.T) {
	dst := map[string]int{"a": 1}
	src := map[string]int{"b": 2}
	origDst := maps.Clone(dst)
	origSrc := maps.Clone(src)
	got, w := TakeLastMap("env", dst, src)
	if w == "" || got["b"] != 2 {
		t.Fatalf("got=%v warn=%q", got, w)
	}
	if !maps.Equal(dst, origDst) {
		t.Fatalf("caller dst mutated: %v", dst)
	}
	if !maps.Equal(src, origSrc) {
		t.Fatalf("caller src mutated: %v", src)
	}
	got["b"] = 99
	if src["b"] != 2 {
		t.Fatalf("src aliased")
	}
}

func TestTakeLastSlice(t *testing.T) {
	dst := []string{"a"}
	src := []string{"b", "c"}
	origDst := slices.Clone(dst)
	origSrc := slices.Clone(src)
	got, w := TakeLastSlice("watchPaths", dst, src)
	if w != OverwriteWarning("watchPaths") || len(got) != 2 || got[0] != "b" {
		t.Fatalf("got=%v warn=%q", got, w)
	}
	if !slices.Equal(dst, origDst) {
		t.Fatalf("caller dst mutated: %v", dst)
	}
	if !slices.Equal(src, origSrc) {
		t.Fatalf("caller src mutated: %v", src)
	}
	got[0] = "mutated"
	if src[0] != "b" {
		t.Fatalf("src aliased")
	}
	got, w = TakeLastSlice("watchPaths", dst, nil)
	if w != "" || !slices.Equal(got, dst) {
		t.Fatalf("nil src: got=%v warn=%q", got, w)
	}
}

func TestTakeLastAny(t *testing.T) {
	dst := map[string]any{"a": 1}
	src := map[string]any{"b": 2}
	got, w := TakeLastAny("updatedToolOutput", dst, src)
	if w == "" {
		t.Fatal("expected overwrite warning")
	}
	m, ok := got.(map[string]any)
	if !ok || m["b"] != 2 {
		t.Fatalf("got=%v", got)
	}
	m["b"] = 99
	if src["b"] != 2 {
		t.Fatal("src aliased")
	}
}

func TestMergeRankedString(t *testing.T) {
	d, r := MergeRankedString("allow", "ok", denyDecision, "blocked", PermissionRankString)
	if d != denyDecision || r != "blocked" {
		t.Fatalf("got %q %q", d, r)
	}
	d, r = MergeRankedString(denyDecision, "blocked", "allow", "ok", PermissionRankString)
	if d != denyDecision || r != "blocked" {
		t.Fatalf("weaker ignored: %q %q", d, r)
	}
	d, r = MergeRankedString("allow", "ok", denyDecision, "", PermissionRankString)
	if d != denyDecision || r != "" {
		t.Fatalf("clear reason: %q %q", d, r)
	}
	d, r = MergeRankedString("ask", "confirm", "defer", "", PermissionRankString)
	if d != "defer" || r != "" {
		t.Fatalf("defer beats ask: %q %q", d, r)
	}
	d, r = MergeRankedString("defer", "", "allow", "ok", PermissionRankString)
	if d != "defer" || r != "" {
		t.Fatalf("defer beats allow: %q %q", d, r)
	}
	d, r = MergeRankedString("defer", "", denyDecision, "no", PermissionRankString)
	if d != denyDecision || r != "no" {
		t.Fatalf("deny beats defer: %q %q", d, r)
	}
}

func TestMergeRankedString_EqualRank(t *testing.T) {
	tests := []struct {
		name         string
		dst          string
		dstDetail    string
		src          string
		srcDetail    string
		wantDecision string
		wantDetail   string
	}{
		{name: "asks join", dst: askDecision, dstDetail: firstReason, src: askDecision, srcDetail: secondReason, wantDecision: askDecision, wantDetail: joinedReasons},
		{name: "denies join", dst: denyDecision, dstDetail: firstReason, src: denyDecision, srcDetail: secondReason, wantDecision: denyDecision, wantDetail: joinedReasons},
		{name: "ask then deny keeps the deny reason", dst: askDecision, dstDetail: firstReason, src: denyDecision, srcDetail: secondReason, wantDecision: denyDecision, wantDetail: secondReason},
		{name: "deny then ask keeps the deny reason", dst: denyDecision, dstDetail: firstReason, src: askDecision, srcDetail: secondReason, wantDecision: denyDecision, wantDetail: firstReason},
		{name: "identical reasons are not repeated", dst: askDecision, dstDetail: sameReason, src: askDecision, srcDetail: sameReason, wantDecision: askDecision, wantDetail: sameReason},
		{name: "empty incoming reason keeps the earlier one", dst: askDecision, dstDetail: firstReason, src: askDecision, srcDetail: "", wantDecision: askDecision, wantDetail: firstReason},
		{name: "empty earlier reason takes the incoming one", dst: askDecision, dstDetail: "", src: askDecision, srcDetail: secondReason, wantDecision: askDecision, wantDetail: secondReason},
		{name: "three reasons join in order", dst: askDecision, dstDetail: joinedReasons, src: askDecision, srcDetail: "third", wantDecision: askDecision, wantDetail: "first\n\nsecond\n\nthird"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, r := MergeRankedString(tt.dst, tt.dstDetail, tt.src, tt.srcDetail, PermissionRankString)
			if d != tt.wantDecision || r != tt.wantDetail {
				t.Fatalf("got %q %q, want %q %q", d, r, tt.wantDecision, tt.wantDetail)
			}
		})
	}
}

func TestJoinReasons(t *testing.T) {
	tests := []struct{ name, existing, add, want string }{
		{"both", "a", "b", "a\n\nb"},
		{"identical", "a", "a", "a"},
		{"empty existing", "", "b", "b"},
		{"empty add", "a", "", "a"},
		{"both empty", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := JoinReasons(tt.existing, tt.add); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPermissionRankString(t *testing.T) {
	if PermissionRankString(denyDecision) <= PermissionRankString("defer") ||
		PermissionRankString("defer") <= PermissionRankString("ask") ||
		PermissionRankString("ask") <= PermissionRankString("allow") {
		t.Fatal("expected deny > defer > ask > allow")
	}
}

func TestBlockDecisionRankString(t *testing.T) {
	if BlockDecisionRankString("block") != 1 || BlockDecisionRankString("") != 0 {
		t.Fatal("expected block=1, other=0")
	}
}

func TestElicitationActionRankString(t *testing.T) {
	if ElicitationActionRankString("decline") <= ElicitationActionRankString("accept") ||
		ElicitationActionRankString("cancel") <= ElicitationActionRankString("accept") {
		t.Fatal("expected decline/cancel > accept")
	}
}

func TestJoinContextStrings(t *testing.T) {
	if got := JoinContextStrings("a", "b"); got != "a\n\nb" {
		t.Fatalf("got %q", got)
	}
	if got := JoinContextStrings("", "b"); got != "b" {
		t.Fatalf("empty existing: %q", got)
	}
	if got := JoinContextStrings("a", ""); got != "a" {
		t.Fatalf("empty add: %q", got)
	}
}
