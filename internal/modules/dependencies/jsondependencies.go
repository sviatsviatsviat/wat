package dependencies

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

func jsonDependencies(text string, keys []string) ([]dependency, error) {
	dec := jsontext.NewDecoder(strings.NewReader(text), jsontext.AllowDuplicateNames(true))
	var found []dependency
	err := eachMember(dec, func(key string) error {
		// A field that is not an object declares nothing.
		if !slices.Contains(keys, key) || dec.PeekKind() != '{' {
			return dec.SkipValue()
		}
		return eachMember(dec, func(name string) error {
			line := 1 + strings.Count(text[:dec.InputOffset()], "\n")
			found = append(found, dependency{name: name, line: line})
			return dec.SkipValue()
		})
	})
	if err != nil {
		return nil, fmt.Errorf("read the JSON manifest: %w", err)
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return nil, errors.New("read the JSON manifest: text after the object")
	}
	return found, nil
}

func eachMember(dec *jsontext.Decoder, visit func(name string) error) error {
	open, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if open.Kind() != '{' {
		return errors.New("not an object")
	}
	for dec.PeekKind() == '"' {
		name, err := dec.ReadToken()
		if err != nil {
			return err
		}
		if err := visit(name.String()); err != nil {
			return err
		}
	}
	_, err = dec.ReadToken()
	return err
}
