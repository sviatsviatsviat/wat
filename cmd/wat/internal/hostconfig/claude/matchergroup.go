package claude

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
)

// MatcherGroup is a Claude Code hook matcher group.
type MatcherGroup struct {
	// Matcher is the tool or event matcher string.
	Matcher string `json:"matcher,omitempty"`
	// If is a Claude-only group-level permission rule when present.
	If json.RawMessage `json:"if,omitempty"`
	// Hooks holds native handler JSON blobs.
	Hooks []json.RawMessage `json:"hooks"`
	// read is the group as decoded, which holds the keys wat does not model.
	read hookconfig.Object
}

// UnmarshalJSON decodes a group and keeps the keys that have no field.
func (g *MatcherGroup) UnmarshalJSON(data []byte) error {
	type fields MatcherGroup
	var decoded fields
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := json.Unmarshal(data, &decoded.read); err != nil {
		return err
	}
	*g = MatcherGroup(decoded)
	return nil
}

// MarshalJSON encodes the group over what it was decoded from: other keys and
// the key order stay, and an empty Matcher or If adds no key.
func (g MatcherGroup) MarshalJSON() ([]byte, error) {
	out := g.read.Clone()
	if g.Matcher != "" {
		if err := out.Set("matcher", g.Matcher); err != nil {
			return nil, err
		}
	}
	if len(g.If) > 0 {
		if err := out.Set("if", g.If); err != nil {
			return nil, err
		}
	}
	if err := out.Set("hooks", g.Hooks); err != nil {
		return nil, err
	}
	return out.MarshalJSON()
}
