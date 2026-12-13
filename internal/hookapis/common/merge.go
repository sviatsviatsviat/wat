package common

import (
	"fmt"
	"strings"
)

// MergeRankedString keeps the stricter (higher rank) decision with its detail,
// even an empty one. Equal ranks join details in call order with
// [JoinReasons].
func MergeRankedString(dstDecision, dstDetail, srcDecision, srcDetail string, rank func(string) int) (decision, detail string) {
	oldRank := rank(dstDecision)
	newRank := rank(srcDecision)
	switch {
	case newRank < oldRank:
		return dstDecision, dstDetail
	case newRank > oldRank:
		return srcDecision, srcDetail
	default:
		return srcDecision, JoinReasons(dstDetail, srcDetail)
	}
}

// JoinReasons joins two reasons with a blank line, existing first, dropping an
// empty side and a repeat of existing.
func JoinReasons(existing, add string) string {
	if existing == add {
		return existing
	}
	return joinContextStrings(existing, add)
}

// PermissionRankString returns deny > defer > ask > allow > unknown for
// permission labels (Claude PreToolUse host mux order).
func PermissionRankString(s string) int {
	switch strings.ToLower(s) {
	case "deny":
		return 4
	case "defer":
		return 3
	case "ask":
		return 2
	case "allow":
		return 1
	default:
		return 0
	}
}

func joinContextStrings(existing, add string) string {
	switch {
	case existing == "":
		return add
	case add == "":
		return existing
	default:
		return fmt.Sprintf("%s\n\n%s", existing, add)
	}
}

func errMergeType(want, got any) error {
	return fmt.Errorf("merge type mismatch: want %T, got %T", want, got)
}
