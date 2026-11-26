/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
)

// replacer is called for every value before it is encoded, mirroring the
// replacer function of ECMAScript's JSON.stringify. If it returns Undefined,
// the value is omitted from an object, encoded as null in an array, and
// produces no output at the root.
type replacer func(key string, value Value) Value

// stringify encodes a value the way JSON.stringify does. It returns the empty
// string when the value is undefined, as JSON.stringify produces no output
// for an undefined value.
func stringify(v Value, repl replacer, indent string) string {
	s := encodeValue("", v, repl, indent, 0)
	return s
}

// encodeValue encodes a value in its context: an object member, an array
// element, or the root.
func encodeValue(key string, v Value, repl replacer, indent string, depth int) string {
	if repl != nil {
		v = repl(key, v)
	}
	switch t := v.(type) {
	case Undefined:
		return ""
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return encodeNumber(t)
	case string:
		return encodeString(t)
	case *Node:
		return encodeValue(key, t.nodeObject(), repl, indent, depth)
	case *Error:
		return encodeValue(key, errorObject(t), repl, indent, depth)
	case []*Error:
		// the errors the parser records when it recovers from a syntax error
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = encodeValue(key, errorObject(e), repl, indent, depth)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *Signature:
		return encodeValue(key, signatureObject(t), repl, indent, depth)
	case *Regex:
		// A regular expression has no enumerable members.
		return "{}"
	case *Array:
		var sb strings.Builder
		sb.WriteByte('[')
		if len(t.Items) > 0 && indent != "" {
			sb.WriteByte('\n')
		}
		for i, item := range t.Items {
			if i > 0 {
				sb.WriteByte(',')
				if indent != "" {
					sb.WriteByte('\n')
				}
			}
			if indent != "" {
				sb.WriteString(strings.Repeat(indent, depth+1))
			}
			// An undefined array element is encoded as null.
			if s := encodeValue(strconv.Itoa(i), item, repl, indent, depth+1); s == "" {
				sb.WriteString("null")
			} else {
				sb.WriteString(s)
			}
		}
		if len(t.Items) > 0 && indent != "" {
			sb.WriteByte('\n')
			sb.WriteString(strings.Repeat(indent, depth))
		}
		sb.WriteByte(']')
		return sb.String()
	case *Object:
		sep := ":"
		if indent != "" {
			sep = ": "
		}
		var members []string
		for _, k := range t.Keys() {
			if s := encodeValue(k, t.vals[k], repl, indent, depth+1); s != "" {
				members = append(members, encodeString(k)+sep+s)
			}
		}
		if len(members) == 0 {
			return "{}"
		}
		var sb strings.Builder
		sb.WriteByte('{')
		if indent == "" {
			sb.WriteString(strings.Join(members, ","))
		} else {
			for i, m := range members {
				if i > 0 {
					sb.WriteByte(',')
				}
				sb.WriteByte('\n')
				sb.WriteString(strings.Repeat(indent, depth+1))
				sb.WriteString(m)
			}
			sb.WriteByte('\n')
			sb.WriteString(strings.Repeat(indent, depth))
		}
		sb.WriteByte('}')
		return sb.String()
	case *Function:
		// Function values are encoded as empty strings.
		return "\"\""
	}
	return "null"
}

// encodeNumber encodes a number as JSON.stringify does: non-finite numbers
// become null, and other numbers use the shortest round-trip representation.
func encodeNumber(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "null"
	}
	return jsNumberToString(f)
}

// encodeString encodes a string as JSON.stringify does. Control characters,
// the double quote and the backslash are escaped; lone surrogates are escaped
// as required by well-formed JSON.stringify.
func encodeString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			sb.WriteString("\\\"")
		case c == '\\':
			sb.WriteString("\\\\")
		case c == '\n':
			sb.WriteString("\\n")
		case c == '\r':
			sb.WriteString("\\r")
		case c == '\t':
			sb.WriteString("\\t")
		case c == '\b':
			sb.WriteString("\\b")
		case c == '\f':
			sb.WriteString("\\f")
		case c < 0x20:
			sb.WriteString("\\u00")
			sb.WriteByte(hexDigit(c>>4))
			sb.WriteByte(hexDigit(c & 0xf))
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// hexDigit returns the lowercase hexadecimal digit of the low nibble.
func hexDigit(b byte) byte {
	const hex = "0123456789abcdef"
	return hex[b&0xf]
}

// jsonToValue parses a JSON document into JSONata values. It mirrors
// JSON.parse: keys keep the order in which they appear, numeric keys are
// reordered the way ECMAScript orders them, and numbers that overflow become
// infinities.
func jsonToValue(data []byte) (Value, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	v, err := parseJSONValue(dec)
	if err != nil {
		return nil, err
	}
	// Reject trailing content after the document.
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, errors.New("unexpected trailing data")
		}
		return nil, err
	}
	return v, nil
}

func parseJSONValue(dec *json.Decoder) (Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return jsonToken(dec, tok)
}

func jsonToken(dec *json.Decoder, tok json.Token) (Value, error) {
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := NewObject()
			for {
				key, err := dec.Token()
				if err != nil {
					return nil, err
				}
				if d, ok := key.(json.Delim); ok && d == '}' {
					return obj, nil
				}
				name, ok := key.(string)
				if !ok {
					return nil, errors.New("invalid object key")
				}
				val, err := parseJSONValue(dec)
				if err != nil {
					return nil, err
				}
				obj.Set(name, val)
			}
		case '[':
			arr := &Array{}
			for {
				itemTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				if d, ok := itemTok.(json.Delim); ok && d == ']' {
					return arr, nil
				}
				val, err := jsonToken(dec, itemTok)
				if err != nil {
					return nil, err
				}
				arr.Items = append(arr.Items, val)
			}
		default:
			return nil, errors.New("unexpected delimiter")
		}
	case string:
		return t, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			// Out of range numbers parse to infinity, as they do in JavaScript.
			if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
				return f, nil
			}
			return nil, err
		}
		return f, nil
	case bool:
		return t, nil
	case nil:
		return nil, nil
	}
	return nil, errors.New("unexpected token")
}

// valueToGo converts a JSONata value tree into ordinary Go values (nil, bool,
// float64, string, []any and map[string]any) so that it can be compared with
// expected results in tests.
func valueToGo(v Value) any {
	switch t := v.(type) {
	case Undefined:
		return nil
	case *Array:
		out := make([]any, len(t.Items))
		for i, item := range t.Items {
			out[i] = valueToGo(item)
		}
		return out
	case *Object:
		out := map[string]any{}
		for _, k := range t.Keys() {
			out[k] = valueToGo(t.vals[k])
		}
		return out
	}
	return v
}

// goToValue converts a value produced by encoding/json into a JSONata value.
func goToValue(v any) Value {
	switch t := v.(type) {
	case nil:
		return nil
	case bool:
		return t
	case float64:
		return t
	case string:
		return t
	case []any:
		arr := &Array{}
		for _, item := range t {
			arr.Items = append(arr.Items, goToValue(item))
		}
		return arr
	case map[string]any:
		obj := NewObject()
		// encoding/json sorts keys; that is irrelevant here because the
		// resulting object reorders its keys the way ECMAScript does.
		for k, val := range t {
			obj.Set(k, goToValue(val))
		}
		return obj
	}
	return v
}
