// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// encodeJSON serialises a value without escaping HTML characters, matching the
// JSON the original server produces.
func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// mustEncodeJSON serialises a value that cannot fail to encode.
func mustEncodeJSON(v any) []byte {
	data, err := encodeJSON(v)
	if err != nil {
		panic("unable to encode response: " + err.Error())
	}
	return data
}

// decodeJSON decodes exactly one JSON value into v, rejecting trailing data and
// repeated occurrences of the known fields.
func decodeJSON(data []byte, v any, known map[string]bool) error {
	if err := checkDuplicateKeys(data, known); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(v); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("trailing characters")
	}
	return nil
}

// checkDuplicateKeys reports a repeated key of a known field, which the
// original's deserializer rejects.
func checkDuplicateKeys(data []byte, known map[string]bool) error {
	if len(known) == 0 {
		return nil
	}
	return walkJSON(json.NewDecoder(bytes.NewReader(data)), known)
}

// walkJSON consumes one JSON value, looking for duplicate keys. Malformed input
// is ignored here; the decoding pass reports it.
func walkJSON(dec *json.Decoder, known map[string]bool) error {
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil
			}
			key, ok := keyTok.(string)
			if !ok {
				return nil
			}
			if seen[key] && known[key] {
				return fmt.Errorf("duplicate field `%s`", key)
			}
			seen[key] = true
			if err := walkJSON(dec, known); err != nil {
				return err
			}
		}
	case '[':
		for dec.More() {
			if err := walkJSON(dec, known); err != nil {
				return err
			}
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil
	}
	return nil
}
