package shared

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// JSONObject is a native config's JSON object that keeps its key order, so
// rewriting changes only the keys wat sets. The zero value is empty.
type JSONObject struct {
	keys   []string
	values map[string]json.RawMessage
}

// UnmarshalJSON replaces o with the object in data; null leaves it empty. Of a
// repeated key the last value is kept, at the first one's position.
func (o *JSONObject) UnmarshalJSON(data []byte) error {
	*o = JSONObject{}
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil || open == nil {
		return err
	}
	if open != json.Delim('{') {
		return fmt.Errorf("want a JSON object, got %v", open)
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		o.setRaw(fmt.Sprint(key), value)
	}
	return nil
}

// MarshalJSON encodes the keys in order, without escaping HTML characters.
func (o JSONObject) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range o.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		name, err := encode(key)
		if err != nil {
			return nil, err
		}
		buf.Write(name)
		buf.WriteByte(':')
		buf.Write(o.values[key])
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Get decodes the value of key into dest. An absent key leaves dest unchanged.
func (o JSONObject) Get(key string, dest any) error {
	value, ok := o.values[key]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(value, dest); err != nil {
		return fmt.Errorf("%q: %w", key, err)
	}
	return nil
}

// Set encodes value under key, in the key's place or after the last key.
func (o *JSONObject) Set(key string, value any) error {
	data, err := encode(value)
	if err != nil {
		return fmt.Errorf("%q: %w", key, err)
	}
	o.setRaw(key, data)
	return nil
}

// Clone returns a copy that Set can change without changing o.
func (o JSONObject) Clone() JSONObject {
	return JSONObject{keys: slices.Clone(o.keys), values: maps.Clone(o.values)}
}

func (o *JSONObject) setRaw(key string, value json.RawMessage) {
	if o.values == nil {
		o.values = map[string]json.RawMessage{}
	}
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func encode(value any) ([]byte, error) {
	// json.Marshal would rewrite a user's "&&" as "\u0026\u0026".
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
