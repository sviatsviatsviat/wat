package config

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// encode returns the JSON object of the effective configuration of sources, in
// order: each module as its enabled key, then its checks, each as its enabled
// key followed by the check's settings, then its hooks. The result ends with a
// newline.
func encode(sources []*fileSource) ([]byte, error) {
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsontext.WithIndent("  "))
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return nil, err
	}
	for _, src := range sources {
		if err := enc.WriteToken(jsontext.String(src.name)); err != nil {
			return nil, err
		}
		if err := encodeModule(enc, src); err != nil {
			return nil, fmt.Errorf("%s: %w", src.name, err)
		}
	}
	if err := enc.WriteToken(jsontext.EndObject); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeModule(enc *jsontext.Encoder, src *fileSource) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	if err := writeMember(enc, enabledKey, src.enabled); err != nil {
		return err
	}
	for _, c := range src.checks {
		if err := enc.WriteToken(jsontext.String(c.name)); err != nil {
			return err
		}
		if err := encodeCheck(enc, c); err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
	}
	if src.hooks != nil {
		if err := enc.WriteToken(jsontext.String(hooksKey)); err != nil {
			return err
		}
		if err := json.MarshalEncode(enc, src.hooks); err != nil {
			return fmt.Errorf("%s: %w", hooksKey, err)
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

func writeMember(enc *jsontext.Encoder, key string, value bool) error {
	if err := enc.WriteToken(jsontext.String(key)); err != nil {
		return err
	}
	return enc.WriteToken(jsontext.Bool(value))
}
