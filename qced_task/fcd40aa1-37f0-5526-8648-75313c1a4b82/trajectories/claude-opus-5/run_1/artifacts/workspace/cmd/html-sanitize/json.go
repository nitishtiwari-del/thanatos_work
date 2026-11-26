// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package main

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf16"
)

// jsonKind is the kind of a JSON value.
type jsonKind int

const (
	jsonObject jsonKind = iota
	jsonArray
	jsonStringValue
	jsonNumber
	jsonBoolValue
	jsonNull
)

// jsonValue is a value read from a policy file.
type jsonValue struct {
	kind jsonKind
	obj  *jsonObjectValue
	arr  []*jsonValue
	str  string
	num  int64
	b    bool
}

// jsonObjectValue is a JSON object that keeps the order of its keys, so that
// a step reaches the builder in the order the file spells it out.  A repeated
// key keeps the last value.
type jsonObjectValue struct {
	keys   []string
	values map[string]*jsonValue
}

// get returns the value of the key, or nil where the object has none.
func (o *jsonObjectValue) get(key string) *jsonValue {
	return o.values[key]
}

// put adds or replaces a key.
func (o *jsonObjectValue) put(key string, value *jsonValue) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

// parseJSON reads one JSON document, which may hold only integer numbers.
func parseJSON(s string) (*jsonValue, error) {
	p := &jsonParser{s: s}
	value, err := p.value()
	if err != nil {
		return nil, err
	}
	p.ws()
	if p.i != len(p.s) {
		return nil, errors.New("trailing text")
	}
	return value, nil
}

// jsonParser is a strict JSON reader.
type jsonParser struct {
	s string
	i int
}

func (p *jsonParser) ws() {
	for p.i < len(p.s) && strings.IndexByte(" \t\n\r", p.s[p.i]) >= 0 {
		p.i++
	}
}

func (p *jsonParser) value() (*jsonValue, error) {
	p.ws()
	if p.i >= len(p.s) {
		return nil, errors.New("end of input")
	}
	switch c := p.s[p.i]; c {
	case '{':
		p.i++
		object := &jsonObjectValue{values: map[string]*jsonValue{}}
		p.ws()
		if p.peek('}') {
			return &jsonValue{kind: jsonObject, obj: object}, nil
		}
		for {
			p.ws()
			if p.i >= len(p.s) || p.s[p.i] != '"' {
				return nil, errors.New("key")
			}
			key, err := p.str()
			if err != nil {
				return nil, err
			}
			p.ws()
			if err := p.expect(':'); err != nil {
				return nil, err
			}
			value, err := p.value()
			if err != nil {
				return nil, err
			}
			object.put(key, value)
			p.ws()
			if !p.peek(',') {
				break
			}
		}
		if err := p.expect('}'); err != nil {
			return nil, err
		}
		return &jsonValue{kind: jsonObject, obj: object}, nil
	case '[':
		p.i++
		var elements []*jsonValue
		p.ws()
		if p.peek(']') {
			return &jsonValue{kind: jsonArray, arr: elements}, nil
		}
		for {
			element, err := p.value()
			if err != nil {
				return nil, err
			}
			elements = append(elements, element)
			p.ws()
			if !p.peek(',') {
				break
			}
		}
		if err := p.expect(']'); err != nil {
			return nil, err
		}
		return &jsonValue{kind: jsonArray, arr: elements}, nil
	case '"':
		str, err := p.str()
		if err != nil {
			return nil, err
		}
		return &jsonValue{kind: jsonStringValue, str: str}, nil
	default:
		if strings.HasPrefix(p.s[p.i:], "true") {
			p.i += 4
			return &jsonValue{kind: jsonBoolValue, b: true}, nil
		}
		if strings.HasPrefix(p.s[p.i:], "false") {
			p.i += 5
			return &jsonValue{kind: jsonBoolValue, b: false}, nil
		}
		if strings.HasPrefix(p.s[p.i:], "null") {
			p.i += 4
			return &jsonValue{kind: jsonNull}, nil
		}
		start := p.i
		p.peek('-')
		for p.i < len(p.s) && '0' <= p.s[p.i] && p.s[p.i] <= '9' {
			p.i++
		}
		num := p.s[start:p.i]
		digits := num
		if strings.HasPrefix(digits, "-") {
			digits = digits[1:]
		}
		if num == "" || num == "-" || (len(num) > 1 && len(digits) > 1 && digits[0] == '0') {
			return nil, errors.New("number")
		}
		parsed, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return nil, errors.New("number")
		}
		return &jsonValue{kind: jsonNumber, num: parsed}, nil
	}
}

func (p *jsonParser) peek(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *jsonParser) expect(c byte) error {
	if !p.peek(c) {
		return errors.New("expected " + string(rune(c)))
	}
	return nil
}

func (p *jsonParser) str() (string, error) {
	if err := p.expect('"'); err != nil {
		return "", err
	}
	var sb strings.Builder
	// pendingHigh holds a high surrogate from a "\u" escape until the escape
	// that completes the pair, since no Go string can hold one alone.
	pendingHigh := rune(0)
	flushPending := func() {
		if pendingHigh != 0 {
			sb.WriteRune(0xfffd)
			pendingHigh = 0
		}
	}
	for {
		if p.i >= len(p.s) {
			return "", errors.New("unterminated string")
		}
		c := p.s[p.i]
		p.i++
		if c == '"' {
			flushPending()
			return sb.String(), nil
		}
		if c < 0x20 {
			return "", errors.New("control character")
		}
		if c != '\\' {
			flushPending()
			sb.WriteByte(c)
			continue
		}
		if p.i >= len(p.s) {
			return "", errors.New("escape")
		}
		e := p.s[p.i]
		p.i++
		switch e {
		case '"', '\\', '/':
			flushPending()
			sb.WriteByte(e)
		case 'b':
			flushPending()
			sb.WriteByte('\b')
		case 'f':
			flushPending()
			sb.WriteByte('\f')
		case 'n':
			flushPending()
			sb.WriteByte('\n')
		case 'r':
			flushPending()
			sb.WriteByte('\r')
		case 't':
			flushPending()
			sb.WriteByte('\t')
		case 'u':
			if p.i+4 > len(p.s) {
				return "", errors.New("escape")
			}
			value, err := strconv.ParseUint(p.s[p.i:p.i+4], 16, 32)
			if err != nil {
				return "", errors.New("escape")
			}
			p.i += 4
			unit := rune(value)
			switch {
			case utf16.IsSurrogate(unit) && pendingHigh != 0:
				if decoded := utf16.DecodeRune(pendingHigh, unit); decoded != 0xfffd {
					sb.WriteRune(decoded)
					pendingHigh = 0
				} else {
					flushPending()
					pendingHigh = unit
				}
			case utf16.IsSurrogate(unit):
				pendingHigh = unit
			default:
				flushPending()
				sb.WriteRune(unit)
			}
		default:
			return "", errors.New("escape")
		}
	}
}
