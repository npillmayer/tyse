package publication

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// decodeDescriptor checks the wire syntax before decoding typed fields. It is
// stricter than encoding/json alone; Descriptor.validate checks semantic bounds.
func decodeDescriptor(data []byte, dst *Descriptor) error {
	if !utf8.Valid(data) {
		return fmt.Errorf("project descriptor must be UTF-8")
	}
	// Reject duplicate keys before decoding into structs; encoding/json otherwise
	// silently takes the last value. This contract uses exact lowercase keys.
	d := json.NewDecoder(bytes.NewReader(data))
	if err := uniqueValue(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON document")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	// All inventory fields, including size zero, must be present. The descriptor
	// has no extension map: new fields require a versioned contract change.
	var wire struct {
		Files []map[string]json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	for i, entry := range wire.Files {
		if len(entry) != 3 {
			return fmt.Errorf("inventory entry %d requires path, size and sha256", i+1)
		}
	}
	return nil
}

// uniqueValue consumes one JSON value, rejecting duplicate/noncanonical keys,
// nulls and excessive nesting before struct decoding can hide them.
func uniqueValue(d *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("project descriptor nesting exceeds 64 levels")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	if token == nil {
		return fmt.Errorf("null is not supported in the project descriptor")
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			token, err := d.Token()
			if err != nil {
				return err
			}
			key, ok := token.(string)
			if !ok || seen[key] || key != strings.ToLower(key) {
				return fmt.Errorf("duplicate or noncanonical JSON key %q", token)
			}
			seen[key] = true
			if err := uniqueValue(d, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for d.More() {
			if err := uniqueValue(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unexpected JSON delimiter")
	}
	_, err = d.Token()
	return err
}
