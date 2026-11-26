// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"chhoto-url/internal/database"
)

// jsonOut is a JSON value being built for a response, in serialization
// order.
type jsonOut interface {
	write(b *strings.Builder)
}

// outNull is the JSON null.
type outNull struct{}

func (outNull) write(b *strings.Builder) { b.WriteString("null") }

// outBool is a boolean.
type outBool struct{ v bool }

func (o outBool) write(b *strings.Builder) {
	if o.v {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
}

// outInt is an integer.
type outInt struct{ v int64 }

func (o outInt) write(b *strings.Builder) { b.WriteString(strconv.FormatInt(o.v, 10)) }

// outStr is a string.
type outStr struct{ v string }

func (o outStr) write(b *strings.Builder) { writeJSONString(b, o.v) }

// outArray is a list of values.
type outArray struct{ items []jsonOut }

func (o outArray) write(b *strings.Builder) {
	b.WriteByte('[')
	for i, item := range o.items {
		if i > 0 {
			b.WriteByte(',')
		}
		item.write(b)
	}
	b.WriteByte(']')
}

// outObject is an object whose members keep their given order.
type outObject struct {
	names  []string
	values map[string]jsonOut
}

func (o outObject) write(b *strings.Builder) {
	b.WriteByte('{')
	for i, name := range o.names {
		if i > 0 {
			b.WriteByte(',')
		}
		writeJSONString(b, name)
		b.WriteByte(':')
		o.values[name].write(b)
	}
	b.WriteByte('}')
}

// objectOut builds an object with the given name/value pairs in order.
func objectOut(pairs ...any) outObject {
	obj := outObject{values: map[string]jsonOut{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := pairs[i].(string)
		obj.names = append(obj.names, name)
		obj.values[name] = pairs[i+1].(jsonOut)
	}
	return obj
}

// serializeJSON renders a value the way serde_json does, with no extra
// whitespace.
func serializeJSON(v jsonOut) []byte {
	var b strings.Builder
	v.write(&b)
	return []byte(b.String())
}

// writeJSONString escapes a string the way serde_json does: control
// characters become the short escapes where they exist and \uXXXX otherwise.
func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			i++
			switch c {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				if c < 0x20 {
					b.WriteString(`\u00`)
					const hexDigits = "0123456789abcdef"
					b.WriteByte(hexDigits[c>>4])
					b.WriteByte(hexDigits[c&0xf])
				} else {
					b.WriteByte(c)
				}
			}
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			// Invalid UTF-8 becomes U+FFFD, like serde_json.
			b.WriteRune(utf8.RuneError)
			i++
			continue
		}
		b.WriteString(s[i : i+size])
		i += size
	}
	b.WriteByte('"')
}

// jsonInt builds an integer value.
func jsonInt(v int64) jsonOut { return outInt{v: v} }

// jsonStr builds a string value.
func jsonStr(s string) jsonOut { return outStr{v: s} }

// jsonBoolv builds a boolean value.
func jsonBoolv(v bool) jsonOut { return outBool{v: v} }

// jsonNullValue is the null value.
var jsonNullValue jsonOut = outNull{}

// jsonArrayOf builds an array of values.
func jsonArrayOf(items ...jsonOut) jsonOut { return outArray{items: items} }

// jsonResult builds the {success, error, reason} object.
func jsonResult(success, err bool, reason string) jsonOut {
	return objectOut(
		"success", jsonBoolv(success),
		"error", jsonBoolv(err),
		"reason", jsonStr(reason),
	)
}

// linkObjectOut builds the JSON object of one database row, in the order
// the reference serializes it.
func linkObjectOut(row database.DBRow) jsonOut {
	return objectOut(
		"shortlink", jsonStr(row.Shortlink),
		"longlink", jsonStr(row.Longlink),
		"hits", jsonInt(row.Hits),
		"expiry_time", jsonInt(row.ExpiryTime),
		"notes", jsonStr(row.Notes),
	)
}
