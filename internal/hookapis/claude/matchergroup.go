package claude

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type matcherGroup struct {
	Matcher string            `json:"matcher,omitempty"`
	If      json.RawMessage   `json:"if,omitempty"`
	Hooks   []json.RawMessage `json:"hooks"`
	read    common.JSONObject
}

func (g *matcherGroup) UnmarshalJSON(data []byte) error {
	// The keys that have no field are kept in read.
	type fields matcherGroup
	var decoded fields
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := json.Unmarshal(data, &decoded.read); err != nil {
		return err
	}
	*g = matcherGroup(decoded)
	return nil
}

func (g matcherGroup) MarshalJSON() ([]byte, error) {
	// Encoding over read keeps other keys and the key order; an empty Matcher or If
	// adds no key.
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
