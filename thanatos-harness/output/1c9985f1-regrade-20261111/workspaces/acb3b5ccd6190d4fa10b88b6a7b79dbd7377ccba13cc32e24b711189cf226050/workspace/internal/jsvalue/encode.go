// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package jsvalue

import (
	"math"
	"strings"

	"github.com/validatorjs/validator/internal/jsdate"
	"github.com/validatorjs/validator/internal/jsnum"
)

// Encode renders v in the command line's one-line encoding:
//
//	undefined    undefined
//	null         null
//	true/false   the boolean
//	#number      String(n), with -0, NaN and Infinity spelled out
//	"string"     JSON.stringify of the string
//	@date        toISOString(), or @Invalid Date
//	/regexp/     source and flags
//	[array]      the encoded elements joined with ,
//	{object}     JSON key : encoded value, joined with ,
//	<function>   the function's name
func Encode(v Value) string {
	var b strings.Builder
	encodeInto(&b, v)
	return b.String()
}

func encodeInto(b *strings.Builder, v Value) {
	switch v.Kind {
	case Undefined:
		b.WriteString("undefined")
	case Null:
		b.WriteString("null")
	case Boolean:
		if v.Bool {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case Number:
		b.WriteByte('#')
		if v.Num == 0 && math.Signbit(v.Num) {
			b.WriteString("-0")
			break
		}
		b.WriteString(jsnum.ToString(v.Num))
	case String:
		b.WriteString(JSONStringify(v.Str))
	case BigInt:
		b.WriteByte('#')
		b.WriteString(v.Big.String())
		b.WriteByte('n')
	case Symbol:
		b.WriteString("<symbol ")
		b.WriteString(ToString(v.Str))
		b.WriteString(">")
	case RegExp:
		b.WriteByte('/')
		b.WriteString(v.Re.Source)
		b.WriteByte('/')
		b.WriteString(v.Re.Flags)
	case Date:
		if math.IsNaN(v.Time) {
			b.WriteString("@Invalid Date")
		} else {
			b.WriteByte('@')
			b.WriteString(jsdate.ISOString(v.Time))
		}
	case Array:
		b.WriteByte('[')
		for i, e := range v.Arr {
			if i > 0 {
				b.WriteByte(',')
			}
			encodeInto(b, e)
		}
		b.WriteByte(']')
	case PlainObject:
		b.WriteByte('{')
		for i, k := range v.Obj.Keys() {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(JSONStringify(k))
			b.WriteByte(':')
			val, _ := v.Obj.Get(k)
			encodeInto(b, val)
		}
		b.WriteByte('}')
	case Function:
		b.WriteString("<function ")
		b.WriteString(ToString(v.Fn.Name))
		b.WriteString(">")
	case Err:
		b.WriteByte('!')
		b.WriteString(ToString(v.Thrown.Name))
		b.WriteString(": ")
		b.WriteString(ToString(v.Thrown.Message))
	}
}

// EncodeThrown renders a value the library raised, in the command line's
// encoding of a thrown value.
func EncodeThrown(t *Thrown) string {
	if !t.IsValue {
		return "!" + ToString(t.Name) + ": " + ToString(t.Message)
	}
	return "!throw " + Encode(t.Value)
}

// JSONStringify quotes code units as JSON does: the two quotes, the backslash
// and the control characters are escaped, an unpaired surrogate is escaped as
// its own \u sequence, and everything else stands for itself.
// JSONStringify writes a string as the JSON the reference command writes,
// which writes a surrogate pair as the code point it stands for and escapes a
// lone surrogate on its own.
func JSONStringify(us []uint16) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(us); i++ {
		c := us[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c < 0x20:
			writeUnitEscape(&b, c)
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(us) && us[i+1] >= 0xDC00 && us[i+1] <= 0xDFFF:
			b.WriteRune(rune(0x10000 + (uint32(c)-0xD800)<<10 + (uint32(us[i+1]) - 0xDC00)))
			i++
		case c >= 0xD800 && c <= 0xDFFF:
			writeUnitEscape(&b, c)
		default:
			b.WriteRune(rune(c))
		}
	}
	b.WriteByte('"')
	return b.String()
}

// writeUnitEscape writes one code unit as a \u escape, the way JSON does.
func writeUnitEscape(b *strings.Builder, c uint16) {
	b.WriteString(`\u`)
	const hex = "0123456789abcdef"
	b.WriteByte(hex[(c>>12)&0xF])
	b.WriteByte(hex[(c>>8)&0xF])
	b.WriteByte(hex[(c>>4)&0xF])
	b.WriteByte(hex[c&0xF])
}
