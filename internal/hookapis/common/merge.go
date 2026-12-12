package common

import (
	"fmt"
	"strings"
)

// OverwriteWarning returns a last-wins overwrite warning for field.
func OverwriteWarning(field string) string {
	return field + ": overwritten by later handler"
}

// Warnings returns the non-empty warnings of ws in order, or nil when there are
// none, so a merge can pass the warning of each TakeLast call as it is.
func Warnings(ws ...string) []string {
	var out []string
	for _, w := range ws {
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// TakeLastString keeps src when non-empty, else dst. When both are non-empty,
// returns src and an overwrite warning for field.
func TakeLastString(field, dst, src string) (val, warning string) {
	if src == "" {
		return dst, ""
	}
	if dst != "" {
		return src, OverwriteWarning(field)
	}
	return src, ""
}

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
	return JoinContextStrings(existing, add)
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

// JoinContextStrings concatenates additional-context strings with a blank line separator.
func JoinContextStrings(existing, add string) string {
	switch {
	case existing == "":
		return add
	case add == "":
		return existing
	default:
		return fmt.Sprintf("%s\n\n%s", existing, add)
	}
}

// ErrMergeType returns an error when Merge receives a mismatched concrete type.
func ErrMergeType(want, got any) error {
	return fmt.Errorf("merge type mismatch: want %T, got %T", want, got)
}
