package common

import (
	"fmt"
	"strings"
)

// MergeRankedString keeps the stricter (higher rank) decision with its detail,
// even an empty one. Equal ranks join the details in call order.
func MergeRankedString(dstDecision, dstDetail, srcDecision, srcDetail string, rank func(string) int) (decision, detail string) {
	oldRank := rank(dstDecision)
	newRank := rank(srcDecision)
	switch {
	case newRank < oldRank:
		return dstDecision, dstDetail
	case newRank > oldRank:
		return srcDecision, srcDetail
	default:
		return srcDecision, joinReasons(dstDetail, srcDetail)
	}
}

func joinReasons(existing, add string) string {
	// Joined with a blank line, existing first, dropping an empty side and a
	// repeat of existing.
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
