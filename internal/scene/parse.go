package scene

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
)

// Parse reads a description and its parts. A field that does not exist is an
// error: a typo must not vanish in silence.
func Parse(data []byte) (Scene, []Part, error) {
	var s Scene
	if len(data) > maxBytes {
		return s, nil, fmt.Errorf("the file is over %d bytes", maxBytes)
	}
	if err := strict(data, &s); err != nil {
		return s, nil, err
	}
	if len(s.Parts) == 0 || len(s.Parts) > maxParts {
		return s, nil, fmt.Errorf("need 1 to %d parts, got %d", maxParts, len(s.Parts))
	}
	parts := make([]Part, len(s.Parts))
	seen := map[string]bool{}
	for i, raw := range s.Parts {
		p := &parts[i]
		if err := strict(raw, p); err != nil {
			return s, nil, fmt.Errorf("part %d (%q): %w", i+1, p.ID, err)
		}
		if !idPattern.MatchString(p.ID) {
			return s, nil, fmt.Errorf("part %d: id %q must be lowercase letters, digits and -, starting with a letter", i+1, p.ID)
		}
		if seen[p.ID] {
			return s, nil, fmt.Errorf("part %d: id %q is used twice", i+1, p.ID)
		}
		seen[p.ID] = true
	}
	return s, parts, nil
}

func strict(data []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		var wrong *json.UnmarshalTypeError
		if errors.As(err, &wrong) {
			return fmt.Errorf("%q cannot be a %s here: it must be %s", wrong.Field, wrong.Value, kindName(wrong.Type))
		}
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("there is text after the end of the JSON")
	}
	return nil
}

// kindName says in plain words what a field takes.
func kindName(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Float64, reflect.Int:
		return "a number, without quotes"
	case reflect.String:
		return "a text in quotes"
	case reflect.Bool:
		return "true or false"
	case reflect.Slice, reflect.Array:
		return "a list in [ ]"
	}
	return "an object in { }"
}
