package config

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// encodeCheck writes the object of a check: its enabled key, and then the keys
// of its settings, which are spliced into the object from the settings' own
// encoding.
func encodeCheck(enc *jsontext.Encoder, c checkEntry) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	if err := writeMember(enc, enabledKey, c.enabled); err != nil {
		return err
	}
	if c.settings != nil {
		raw, err := json.Marshal(c.settings)
		if err != nil {
			return err
		}
		if err := spliceMembers(enc, raw); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

// spliceMembers writes each member of the JSON object raw into the object that
// enc is writing, in the order of raw.
func spliceMembers(enc *jsontext.Encoder, raw []byte) error {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.ReadToken(); err != nil {
		return err
	}
	for dec.PeekKind() != '}' {
		name, err := dec.ReadToken()
		if err != nil {
			return err
		}
		// A token is void once the decoder reads again.
		key := name.String()
		value, err := dec.ReadValue()
		if err != nil {
			return err
		}
		if err := enc.WriteToken(jsontext.String(key)); err != nil {
			return err
		}
		if err := enc.WriteValue(value); err != nil {
			return err
		}
	}
	return nil
}
