// String formatting: the % operator, format(), str.format and f-strings,
// following CPython 3.12's semantics and messages.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- format spec

// formatValue implements format(value, spec) / f"{v:spec}".
func formatValue(v Value, spec string, conversion string) (string, error) {
	fs, err := parseFormatSpec(spec)
	if err != nil {
		return "", err
	}
	return fs.format(v, conversion)
}

type formatSpec struct {
	fill      rune
	align     byte // '<', '>', '^', '=', 0
	sign      byte // '+', '-', ' ', 0
	alt       bool
	zeroPad   bool
	width     int
	grouping  bool
	precision int
	hasPrec   bool
	typ       byte // the final type character, 0 if none
}

func parseFormatSpec(spec string) (*formatSpec, error) {
	rs := []rune(spec)
	fs := &formatSpec{fill: ' ', precision: -1}
	i := 0
	// fill and align
	if len(rs) >= 2 && isAlignChar(rune(rs[1])) {
		fs.fill = rs[0]
		fs.align = byte(rs[1])
		i = 2
	} else if len(rs) >= 1 && isAlignChar(rune(rs[0])) {
		fs.align = byte(rs[0])
		i = 1
	}
	// sign
	if i < len(rs) && (rs[i] == '+' || rs[i] == '-' || rs[i] == ' ') {
		fs.sign = byte(rs[i])
		i++
	}
	// #
	if i < len(rs) && rs[i] == '#' {
		fs.alt = true
		i++
	}
	// 0
	if i < len(rs) && rs[i] == '0' {
		fs.zeroPad = true
		if fs.align == 0 {
			fs.align = '='
		}
		i++
	}
	// width
	w := 0
	for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
		w = w*10 + int(rs[i]-'0')
		i++
	}
	fs.width = w
	// grouping
	if i < len(rs) {
		switch rs[i] {
		case ',':
			fs.grouping = true
			i++
		case '_':
			fs.grouping = true
			i++
		}
	}
	// .precision
	if i < len(rs) && rs[i] == '.' {
		i++
		p := 0
		if i >= len(rs) || rs[i] < '0' || rs[i] > '9' {
			return nil, raiseValueErr("Format specifier missing precision")
		}
		for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
			p = p*10 + int(rs[i]-'0')
			i++
		}
		fs.precision = p
		fs.hasPrec = true
	}
	if i < len(rs) {
		fs.typ = byte(rs[i])
		i++
	}
	if i != len(rs) {
		return nil, raiseValueErr("Invalid format specifier")
	}
	return fs, nil
}

func isAlignChar(r rune) bool {
	return r == '<' || r == '>' || r == '^' || r == '='
}

// format applies the spec to a value.
func (fs *formatSpec) format(v Value, conversion string) (string, error) {
	if fs.typ == 0 && !fs.grouping && !fs.hasPrec && !fs.alt && fs.sign == 0 &&
		fs.align == 0 && fs.width == 0 {
		s, err := strOf(v)
		if err != nil {
			return "", err
		}
		return s, nil
	}
	switch fs.typ {
	case 'b', 'c', 'd', 'o', 'x', 'X', 'n':
		return fs.formatInt(v)
	case 'e', 'E', 'f', 'F', 'g', 'G', '%':
		return fs.formatFloat(v)
	case 's':
		return fs.formatStr(v)
	case 'r':
		s, err := reprOf(v)
		if err != nil {
			return "", err
		}
		return fs.pad(s)
	case 'a':
		s, err := reprOf(v)
		if err != nil {
			return "", err
		}
		return fs.pad(s)
	case 0:
		// no type: general rules
		if i, ok := v.(*pyIntT); ok {
			return fs.formatIntValue(i.v, 'd')
		}
		if f, ok := v.(*pyFloatT); ok {
			return fs.formatFloatValue(f.v, 'g'|0x80) // treated below
		}
		if b, ok := v.(*pyBoolT); ok {
			// bool formats like int with 'd'
			iv := intFromInt64(0)
			if b.v {
				iv = intFromInt64(1)
			}
			return fs.formatIntValue(iv.v, 'd')
		}
		s, err := strOf(v)
		if err != nil {
			return "", err
		}
		return fs.pad(s)
	}
	return "", raiseValueErr("Unknown format code '%c' for object of type '%s'",
		rune(fs.typ), typeName(v))
}

func (fs *formatSpec) formatStr(v Value) (string, error) {
	s, err := strOf(v)
	if err != nil {
		return "", err
	}
	if fs.precision >= 0 && len(s) > fs.precision {
		s = s[:fs.precision]
	}
	return fs.pad(s)
}

// pad applies alignment and width to a string.
func (fs *formatSpec) pad(s string) (string, error) {
	if fs.width <= len(s) {
		return s, nil
	}
	n := fs.width - len(s)
	switch fs.align {
	case '<', 0:
		return s + strings.Repeat(string(fs.fill), n), nil
	case '>':
		return strings.Repeat(string(fs.fill), n) + s, nil
	case '^':
		left := n / 2
		right := n - left
		return strings.Repeat(string(fs.fill), left) + s + strings.Repeat(string(fs.fill), right), nil
	case '=':
		// for strings, '=' is invalid
		return "", raiseValueErr("'=' alignment not allowed in string format specifier")
	}
	return s, nil
}

func (fs *formatSpec) formatInt(v Value) (string, error) {
	iv, ok := v.(*pyIntT)
	if !ok {
		if f, isf := v.(*pyFloatT); isf {
			if fs.typ == 'c' {
				return "", raiseTypeErr("%%c requires int or char")
			}
			return fs.formatFloatValue(f.v, fs.typ)
		}
		if _, isb := v.(*pyBoolT); !isb {
			return "", raiseTypeErr("%%%c format: a real number is required, not %s",
				rune(fs.typ), typeName(v))
		}
		// bool is an int subclass
		iv = intFromInt64(0)
		if v.(*pyBoolT).v {
			iv = intFromInt64(1)
		}
	}
	if fs.typ == 'c' {
		return fs.formatChar(iv)
	}
	return fs.formatIntValue(iv.v, fs.typ)
}

func (fs *formatSpec) formatChar(iv *pyIntT) (string, error) {
	if !iv.v.IsInt64() {
		return "", raiseOverflowError("int too big to convert to a char")
	}
	n := iv.v.Int64()
	if n < 0 || n > 0x10FFFF {
		return "", raiseOverflowError("int too big to convert to a char")
	}
	r := rune(n)
	if r >= 0xD800 && r <= 0xDFFF {
		return "", raiseValueErr("arg not in range(0x110000)")
	}
	return fs.pad(string(r))
}

func (fs *formatSpec) formatIntValue(n *big.Int, typ byte) (string, error) {
	if !n.IsInt64() || n.Int64() > 1<<62 || n.Int64() < -(1<<62) {
		if fs.precision >= 0 {
			return "", raiseValueErr("Precision not allowed in integer format specifier")
		}
	}
	var body string
	neg := n.Sign() < 0
	abs := new(big.Int).Abs(n)
	negative := false
	_ = negative
	switch typ {
	case 'd', 'n':
		body = n.Text(10)
	case 'b':
		body = abs.Text(2)
		if fs.alt {
			body = "0b" + body
		}
	case 'o':
		body = abs.Text(8)
		if fs.alt {
			body = "0o" + body
		}
	case 'x':
		body = abs.Text(16)
		if fs.alt {
			body = "0x" + body
		}
	case 'X':
		body = strings.ToUpper(abs.Text(16))
		if fs.alt {
			body = "0X" + body
		}
	default:
		return "", raiseValueErr("Unknown format code '%c' for object of type 'int'", rune(typ))
	}
	if neg {
		body = "-" + body
	}
	if fs.grouping {
		body = groupDigits(body, typ)
	}
	return fs.padNumeric(body)
}

// groupDigits inserts grouping separators into the digit part.
func groupDigits(body string, typ byte) string {
	sep := byte(',')
	switch typ {
	case 'b', 'o', 'x', 'X':
		sep = '_'
	case 'n':
		sep = ','
	}
	// find sign/prefix
	start := 0
	if len(body) > 0 && (body[0] == '-' || body[0] == '+') {
		start = 1
	}
	// alt prefixes
	if strings.HasPrefix(body[start:], "0b") || strings.HasPrefix(body[start:], "0o") ||
		strings.HasPrefix(body[start:], "0x") || strings.HasPrefix(body[start:], "0X") {
		start += 2
	}
	digits := body[start:]
	var out []byte
	count := 0
	for i := len(digits) - 1; i >= 0; i-- {
		out = append(out, digits[i])
		count++
		if count%3 == 0 && i > 0 {
			out = append(out, sep)
		}
	}
	// reverse
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return body[:start] + string(out)
}

func (fs *formatSpec) padNumeric(body string) (string, error) {
	if fs.width <= len(body) {
		return body, nil
	}
	n := fs.width - len(body)
	if !fs.zeroPad || fs.align == '<' || fs.align == '^' || fs.align == '>' {
		switch fs.align {
		case 0, '<':
			return body + strings.Repeat(string(fs.fill), n), nil
		case '>':
			return strings.Repeat(string(fs.fill), n) + body, nil
		case '^':
			left := n / 2
			right := n - left
			return strings.Repeat(string(fs.fill), left) + body + strings.Repeat(string(fs.fill), right), nil
		}
	}
	// zero padding with '=' alignment: zeros go after the sign
	if len(body) > 0 && (body[0] == '-' || body[0] == '+') {
		return body[:1] + strings.Repeat("0", n) + body[1:], nil
	}
	return strings.Repeat("0", n) + body, nil
}

func (fs *formatSpec) formatFloat(v Value) (string, error) {
	fv, err := toFloatValue(v)
	if err != nil {
		return "", raiseTypeErr("%%%c format: a real number is required, not %s",
			rune(fs.typ), typeName(v))
	}
	return fs.formatFloatValue(fv.v, fs.typ)
}

func (fs *formatSpec) formatFloatValue(f float64, typ byte) (string, error) {
	if math.IsInf(f, 1) {
		return fs.finishFloat("inf", typ)
	}
	if math.IsInf(f, -1) {
		return fs.finishFloat("-inf", typ)
	}
	if math.IsNaN(f) {
		return fs.finishFloat("nan", typ)
	}
	var body string
	switch typ {
	case 'f', 'F':
		prec := 6
		if fs.hasPrec {
			prec = fs.precision
		}
		body = strconvFormatFixed(f, prec)
	case 'e', 'E':
		prec := 6
		if fs.hasPrec {
			prec = fs.precision
		}
		s, err := formatFloatExp(f, prec, typ == 'E')
		if err != nil {
			return "", err
		}
		body = s
	case 'g', 'G':
		prec := 6
		if fs.hasPrec {
			prec = fs.precision
		}
		s, err := formatFloatGeneral(f, prec, typ == 'G', fs.alt)
		if err != nil {
			return "", err
		}
		body = s
	case 0:
		if !fs.hasPrec {
			body = floatRepr(f)
		} else {
			prec := fs.precision
			s, err := formatFloatGeneral(f, prec, false, fs.alt)
			if err != nil {
				return "", err
			}
			body = s
		}
	case '%':
		prec := 6
		if fs.hasPrec {
			prec = fs.precision
		}
		body = strconvFormatFixed(f*100, prec) + "%"
	default:
		return "", raiseValueErr("Unknown format code '%c' for object of type 'float'", rune(typ))
	}
	return fs.finishFloat(body, typ)
}

// finishFloat applies the sign and padding to a formatted float body.
func (fs *formatSpec) finishFloat(body string, typ byte) (string, error) {
	switch fs.sign {
	case '+':
		if len(body) > 0 && body[0] != '-' {
			body = "+" + body
		}
	case ' ':
		if len(body) > 0 && body[0] != '-' {
			body = " " + body
		}
	}
	return fs.padNumeric(body)
}

func raiseOverflowError(msg string) *pyError {
	return raiseErr(newExc("OverflowError", strVal(msg)))
}

// formatFloatFixed renders a float with a fixed number of decimals,
// matching CPython's repr of the decimal expansion.
func formatFloatFixed(f float64, prec int) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if math.IsNaN(f) {
		return "nan"
	}
	s := strconvFormatFixed(f, prec)
	return s
}

func formatFloatExp(f float64, prec int, upper bool) (string, error) {
	if math.IsInf(f, 1) {
		return "inf", nil
	}
	if math.IsInf(f, -1) {
		return "-inf", nil
	}
	if math.IsNaN(f) {
		return "nan", nil
	}
	s := strconvFormatExp(f, prec)
	// normalize exponent to at least 2 digits
	if e := strings.IndexByte(s, 'e'); e >= 0 {
		mant := s[:e]
		exp := s[e+1:]
		sign := ""
		if exp[0] == '+' || exp[0] == '-' {
			sign = string(exp[0])
			exp = exp[1:]
		} else {
			sign = "+"
		}
		for len(exp) < 2 {
			exp = "0" + exp
		}
		if upper {
			s = mant + "E" + sign + exp
		} else {
			s = mant + "e" + sign + exp
		}
	}
	return s, nil
}

func formatFloatGeneral(f float64, prec int, upper bool, alt bool) (string, error) {
	if prec == 0 {
		prec = 1
	}
	// Determine the decimal exponent of the correctly rounded value.
	expStr := strconv.FormatFloat(f, 'e', prec-1, 64)
	eIdx := strings.IndexByte(expStr, 'e')
	exp := 0
	if eIdx >= 0 {
		exp, _ = strconv.Atoi(expStr[eIdx+1:])
	}
	if exp < -4 || exp >= prec {
		s, err := formatFloatExp(f, prec-1, upper)
		if err != nil {
			return "", err
		}
		if !alt {
			if i := strings.IndexAny(s, "eE"); i >= 0 {
				mant := s[:i]
				expPart := s[i:]
				if strings.Contains(mant, ".") {
					mant = strings.TrimRight(mant, "0")
					mant = strings.TrimSuffix(mant, ".")
				}
				s = mant + expPart
			}
		}
		return s, nil
	}
	// fixed notation with prec-1-exp digits after the point
	digits := prec - 1 - exp
	if digits < 0 {
		digits = 0
	}
	s := strconvFormatFixed(f, digits)
	if !alt {
		if strings.Contains(s, ".") {
			s = strings.TrimRight(s, "0")
			s = strings.TrimSuffix(s, ".")
		}
	}
	return s, nil
}

// floatExp10 computes the decimal exponent of a float (like %g's decision).
func floatExp10(f float64) int {
	if f == 0 {
		return 0
	}
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return 0
	}
	e := int(math.Floor(math.Log10(math.Abs(f))))
	if math.Abs(f)/math.Pow(10, float64(e)) >= 10 {
		e++
	}
	return e
}

// formatFloatRepr is repr(f): shortest round-trip representation.
func formatFloatRepr(f float64) string {
	return floatRepr(f)
}

// strconvFormatFixed renders a float with a fixed number of decimals,
// matching CPython's correctly rounded formatting.
func strconvFormatFixed(f float64, prec int) string {
	s := strconv.FormatFloat(f, 'f', prec, 64)
	return s
}

// strconvFormatExp renders a float in scientific notation with prec digits
// after the point (CPython's %e).
func strconvFormatExp(f float64, prec int) string {
	return strconv.FormatFloat(f, 'e', prec, 64)
}

// ---------------------------------------------------------------- % formatting

// pyFormatPercent implements str % args with CPython's semantics.
func pyFormatPercent(fmtStr *pyStrT, arg Value) (Value, error) {
	s := fmtStr.v
	// A single non-tuple argument is used for all conversions; a mapping
	// allows %(name)s.
	isTuple := false
	var items []Value
	var mapping Value
	if t, ok := arg.(*pyTupleT); ok {
		isTuple = true
		items = t.items
	} else if _, isDict := arg.(*pyDictT); isDict && !isTuple {
		if strings.Contains(s, "%(") {
			mapping = arg
		} else {
			// a lone dict without %( is used as a single value
		}
	}
	var out strings.Builder
	argIdx := 0
	i := 0
	rs := []rune(s)
	for i < len(rs) {
		c := rs[i]
		if c != '%' {
			out.WriteRune(c)
			i++
			continue
		}
		i++
		if i >= len(rs) {
			return nil, raiseValueErr("incomplete format")
		}
		if rs[i] == '%' {
			out.WriteRune('%')
			i++
			continue
		}
		// mapping key
		var key string
		if rs[i] == '(' {
			j := i + 1
			depth := 1
			for j < len(rs) && depth > 0 {
				if rs[j] == '(' {
					depth++
				} else if rs[j] == ')' {
					depth--
					if depth == 0 {
						break
					}
				}
				j++
			}
			if depth != 0 {
				return nil, raiseValueErr("incomplete format key")
			}
			key = string(rs[i+1 : j])
			i = j + 1
			if mapping == nil {
				return nil, raiseTypeErr("format requires a mapping")
			}
		}
		// flags
		var flags int
		for i < len(rs) {
			switch rs[i] {
			case '#':
				flags |= flagAlt
			case '-':
				flags |= flagLeft
			case '0':
				flags |= flagZero
			case '+':
				flags |= flagPlus
			case ' ':
				flags |= flagSpace
			case ',':
				flags |= flagComma
			default:
				goto flagsDone
			}
			i++
		}
	flagsDone:
		// width
		width := 0
		if i < len(rs) && rs[i] == '*' {
			i++
			v, err := nextArg(&items, &argIdx, &mapping, key, isTuple)
			if err != nil {
				return nil, err
			}
			iv, ok := v.(*pyIntT)
			if !ok {
				return nil, raiseTypeErr("* wants int")
			}
			width = int(clampInt(iv))
			if width < 0 {
				flags |= flagLeft
				width = -width
			}
		} else {
			for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
				width = width*10 + int(rs[i]-'0')
				i++
			}
		}
		// precision
		prec := -1
		if i < len(rs) && rs[i] == '.' {
			i++
			prec = 0
			if i < len(rs) && rs[i] == '*' {
				i++
				v, err := nextArg(&items, &argIdx, &mapping, key, isTuple)
				if err != nil {
					return nil, err
				}
				iv, ok := v.(*pyIntT)
				if !ok {
					return nil, raiseTypeErr("* wants int")
				}
				prec = int(clampInt(iv))
				if prec < 0 {
					prec = 0
				}
			} else {
				for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
					prec = prec*10 + int(rs[i]-'0')
					i++
				}
			}
		}
		if i >= len(rs) {
			return nil, raiseValueErr("incomplete format")
		}
		conv := rs[i]
		i++
		var value Value
		if conv != '%' {
			v, err := nextArg(&items, &argIdx, &mapping, key, isTuple)
			if err != nil {
				return nil, err
			}
			value = v
		}
		piece, err := percentConvert(conv, value, flags, width, prec)
		if err != nil {
			return nil, err
		}
		out.WriteString(piece)
	}
	// check for unused arguments
	if !isTuple && argIdx == 0 && mapping == nil {
		// single-value format: if the format had no conversions, error
		if strings.Contains(s, "%") {
			return nil, raiseTypeErr("not all arguments converted during string formatting")
		}
	}
	if isTuple && argIdx < len(items) {
		return nil, raiseTypeErr("not all arguments converted during string formatting")
	}
	return strVal(out.String()), nil
}

const (
	flagAlt   = 1
	flagLeft  = 2
	flagZero  = 4
	flagPlus  = 8
	flagSpace = 16
	flagComma = 32
)

func nextArg(items *[]Value, idx *int, mapping *Value, key string, isTuple bool) (Value, error) {
	if mapping != nil {
		d, ok := (*mapping).(*pyDictT)
		if !ok {
			return nil, raiseTypeErr("format requires a mapping")
		}
		v, found := d.get(strVal(key))
		if !found {
			return nil, raiseKeyErr(strVal(key))
		}
		return v, nil
	}
	if isTuple {
		if *idx >= len(*items) {
			return nil, raiseTypeErr("not enough arguments for format string")
		}
		v := (*items)[*idx]
		*idx++
		return v, nil
	}
	return nil, raiseTypeErr("not enough arguments for format string")
}

func clampInt(v *pyIntT) int64 {
	if v.v.IsInt64() {
		return v.v.Int64()
	}
	if v.v.Sign() > 0 {
		return 1 << 62
	}
	return -(1 << 62)
}

func percentConvert(conv rune, value Value, flags, width, prec int) (string, error) {
	switch conv {
	case 's':
		s, err := strOf(value)
		if err != nil {
			return "", err
		}
		if prec >= 0 && len(s) > prec {
			s = s[:prec]
		}
		return padPercent(s, flags, width), nil
	case 'r':
		s, err := reprOf(value)
		if err != nil {
			return "", err
		}
		if prec >= 0 && len(s) > prec {
			s = s[:prec]
		}
		return padPercent(s, flags, width), nil
	case 'a':
		s, err := reprOf(value)
		if err != nil {
			return "", err
		}
		return padPercent(s, flags, width), nil
	case 'd', 'i':
		iv, ok := value.(*pyIntT)
		if !ok {
			if f, isf := value.(*pyFloatT); isf {
				// int(x) truncation
				bi, err := floatToBigInt(f.v)
				if err != nil {
					return "", err
				}
				s := bi.Text(10)
				return padPercent(s, flags, width), nil
			}
			return "", raiseTypeErr("%%%c format: a real number is required, not %s", conv, typeName(value))
		}
		s := iv.v.Text(10)
		if flags&flagComma != 0 {
			s = groupDigits(s, 'd')
		}
		s = applySign(s, flags)
		return padPercent(s, flags, width), nil
	case 'u':
		iv, ok := value.(*pyIntT)
		if !ok {
			return "", raiseTypeErr("%%%c format: a real number is required, not %s", conv, typeName(value))
		}
		return padPercent(iv.v.Text(10), flags, width), nil
	case 'o', 'x', 'X':
		iv, ok := value.(*pyIntT)
		if !ok {
			return "", raiseTypeErr("%%%c format: an integer is required, not %s", conv, typeName(value))
		}
		neg := iv.v.Sign() < 0
		abs := new(big.Int).Abs(iv.v)
		var s string
		switch conv {
		case 'o':
			s = abs.Text(8)
			if flags&flagAlt != 0 {
				s = "0o" + s
			}
		case 'x':
			s = abs.Text(16)
			if flags&flagAlt != 0 {
				s = "0x" + s
			}
		case 'X':
			s = strings.ToUpper(abs.Text(16))
			if flags&flagAlt != 0 {
				s = "0X" + s
			}
		}
		if neg {
			s = "-" + s
		} else if flags&flagPlus != 0 {
			s = "+" + s
		} else if flags&flagSpace != 0 {
			s = " " + s
		}
		return padPercent(s, flags, width), nil
	case 'e', 'E', 'f', 'F', 'g', 'G':
		fv, err := toFloatValue(value)
		if err != nil {
			return "", raiseTypeErr("must be real number, not %s", typeName(value))
		}
		return percentFloat(conv, fv.v, flags, width, prec)
	case 'c':
		switch t := value.(type) {
		case *pyStrT:
			r := []rune(t.v)
			if len(r) != 1 {
				return "", raiseTypeErr("%%c requires an int or a unicode character, not %s", typeName(value))
			}
			return padPercent(string(r), flags, width), nil
		case *pyIntT:
			s, err := (&formatSpec{fill: ' ', width: width, align: '<'}).formatChar(t)
			if err != nil {
				return "", err
			}
			return s, nil
		}
		return "", raiseTypeErr("%%c requires an int or a unicode character, not %s", typeName(value))
	}
	return "", raiseValueErr("unsupported format character '%c' (%#x) at index no", conv, int(conv))
}

func floatToBigInt(f float64) (*big.Int, error) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return nil, raiseValueErr("cannot convert float NaN/inf to integer")
	}
	bf := new(big.Float).SetFloat64(f)
	i, _ := bf.Int(nil)
	return i, nil
}

func applySign(s string, flags int) string {
	if strings.HasPrefix(s, "-") {
		return s
	}
	if flags&flagPlus != 0 {
		return "+" + s
	}
	if flags&flagSpace != 0 {
		return " " + s
	}
	return s
}

func padPercent(s string, flags, width int) string {
	if len(s) >= width {
		return s
	}
	n := width - len(s)
	if flags&flagLeft != 0 {
		return s + strings.Repeat(" ", n)
	}
	if flags&flagZero != 0 {
		if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
			return s[:1] + strings.Repeat("0", n) + s[1:]
		}
		return strings.Repeat("0", n) + s
	}
	return strings.Repeat(" ", n) + s
}

func percentFloat(conv rune, f float64, flags, width, prec int) (string, error) {
	var s string
	if prec < 0 {
		if conv == 'g' || conv == 'G' {
			prec = 6
		} else {
			prec = 6
		}
	}
	switch conv {
	case 'f', 'F':
		s = strconvFormatFixed(f, prec)
	case 'e', 'E':
		s2, err := formatFloatExp(f, prec, conv == 'E')
		if err != nil {
			return "", err
		}
		s = s2
	case 'g', 'G':
		s2, err := formatFloatGeneral(f, prec, conv == 'G', flags&flagAlt != 0)
		if err != nil {
			return "", err
		}
		s = s2
	}
	s = applySign(s, flags)
	if flags&flagAlt != 0 && !strings.Contains(s, ".") && !strings.ContainsAny(s, "eE") {
		s += "."
	}
	return padPercent(s, flags, width), nil
}

// errAtoi reports a failed integer parse.

// ---------------------------------------------------------------- str.format

// strFormat implements str.format(*args, **kwargs).
func strFormat(fmtStr *pyStrT, args []Value, kwargs []Keyword) (Value, error) {
	s := fmtStr.v
	var out strings.Builder
	rs := []rune(s)
	i := 0
	autoIdx := -1
	manual := false
	auto := false
	for i < len(rs) {
		c := rs[i]
		if c == '{' {
			if i+1 < len(rs) && rs[i+1] == '{' {
				out.WriteRune('{')
				i += 2
				continue
			}
			// parse the field
			j := i + 1
			depth := 0
			var field []rune
			for j < len(rs) {
				r := rs[j]
				if r == '{' {
					depth++
				} else if r == '}' {
					if depth == 0 {
						break
					}
					depth--
				}
				field = append(field, r)
				j++
			}
			if depth != 0 || j >= len(rs) {
				return nil, raiseValueErr("Single '}' encountered in format string")
			}
			fieldStr := string(field)
			body, conv, spec, hasConv, err := splitFormatField(fieldStr)
			if err != nil {
				return nil, err
			}
			v, err := resolveFormatField(body, args, kwargs, &autoIdx, &manual, &auto)
			if err != nil {
				return nil, err
			}
			convCh := ""
			if hasConv {
				convCh = conv
			}
			piece, err := formatValue(v, spec, convCh)
			if err != nil {
				return nil, err
			}
			out.WriteString(piece)
			i = j + 1
			continue
		}
		if c == '}' {
			if i+1 < len(rs) && rs[i+1] == '}' {
				out.WriteRune('}')
				i += 2
				continue
			}
			return nil, raiseValueErr("Single '}' encountered in format string")
		}
		out.WriteRune(c)
		i++
	}
	return strVal(out.String()), nil
}

func splitFormatField(field string) (body, conv, spec string, hasConv bool, err error) {
	depth := 0
	var quote rune
	for i := 0; i < len(field); i++ {
		c := field[i]
		if quote != 0 {
			if rune(c) == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '[', '{':
			depth++
		case ']':
			depth--
		case '\'', '"':
			quote = rune(c)
		case '!':
			if depth == 0 && i+1 < len(field) && field[i+1] != '=' {
				body = field[:i]
				rest := field[i+1:]
				if idx := strings.Index(rest, ":"); idx >= 0 {
					conv = rest[:idx]
					spec = rest[idx+1:]
				} else {
					conv = rest
				}
				return body, conv, spec, true, nil
			}
		case ':':
			if depth == 0 {
				return field[:i], "", field[i+1:], false, nil
			}
		}
	}
	return field, "", "", false, nil
}

func resolveFormatField(body string, args []Value, kwargs []Keyword, autoIdx *int, manual, auto *bool) (Value, error) {
	if body == "" {
		if *manual {
			return nil, raiseValueErr("cannot switch from manual field specification to automatic field numbering")
		}
		*auto = true
		*autoIdx++
		if *autoIdx >= len(args) {
			return nil, raiseIndexError(*autoIdx)
		}
		return args[*autoIdx], nil
	}
	// find the first . or [
	var name, rest string
	restStart := -1
	depth := 0
	for i := 0; i < len(body); i++ {
		c := body[i]
		if depth > 0 {
			if c == ']' {
				depth--
			}
			continue
		}
		if c == '[' {
			depth++
			restStart = i
			break
		}
		if c == '.' {
			restStart = i
			break
		}
	}
	if restStart >= 0 {
		name = body[:restStart]
		rest = body[restStart:]
	} else {
		name = body
		rest = ""
	}
	var v Value
	if name == "" {
		if *manual {
			return nil, raiseValueErr("cannot switch from automatic field numbering to manual field specification")
		}
		*auto = true
		*autoIdx++
		if *autoIdx >= len(args) {
			return nil, raiseIndexError(*autoIdx)
		}
		v = args[*autoIdx]
	} else if idx, err := strconvAtoi(name); err == nil {
		if *auto {
			return nil, raiseValueErr("cannot switch from automatic field numbering to manual field specification")
		}
		*manual = true
		if idx < 0 || idx >= len(args) {
			return nil, raiseIndexError(idx)
		}
		v = args[idx]
	} else {
		// keyword
		var found bool
		for _, kw := range kwargs {
			if kw.Name == name {
				v = kw.Value
				found = true
				break
			}
		}
		if !found {
			return nil, raiseKeyErrorStr(name)
		}
	}
	// traverse rest: .attr and [index]
	for k := 0; k < len(rest); {
		c := rest[k]
		if c == '.' {
			j := k + 1
			for j < len(rest) && rest[j] != '.' && rest[j] != '[' {
				j++
			}
			attr := rest[k+1 : j]
			nv, err := lookupAttr(v, attr)
			if err != nil {
				return nil, err
			}
			v = nv
			k = j
			continue
		}
		if c == '[' {
			depth := 1
			j := k + 1
			for j < len(rest) && depth > 0 {
				if rest[j] == '[' {
					depth++
				} else if rest[j] == ']' {
					depth--
					if depth == 0 {
						break
					}
				}
				j++
			}
			idxStr := rest[k+1 : j]
			iv, ierr := strconvAtoi(idxStr)
			var key Value
			if ierr == nil {
				key = intFromInt64(int64(iv))
			} else {
				key = strVal(idxStr)
			}
			nv, err := pyGetItem(v, key)
			if err != nil {
				return nil, err
			}
			v = nv
			k = j + 1
			continue
		}
		break
	}
	return v, nil
}

// errAtoi reports a failed integer parse.
var errAtoi = fmt.Errorf("not an integer")

func raiseIndexError(idx int) *pyError {
	return raiseErr(newExc("IndexError", strVal(goSprintf("Replacement index %d out of range", idx))))
}

func raiseKeyErrorStr(name string) *pyError {
	return raiseErr(newExc("KeyError", strVal(name)))
}

func strconvAtoi(s string) (int, error) {
	if s == "" {
		return 0, errAtoi
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errAtoi
		}
		n = n*10 + int(c-'0')
		if n > 1<<30 {
			return 0, errAtoi
		}
	}
	return n, nil
}

// strFormatMap implements str.format_map(mapping).
func strFormatMap(fmtStr *pyStrT, mapping Value) (Value, error) {
	d, ok := mapping.(*pyDictT)
	if !ok {
		return nil, raiseTypeErr("format_map() argument must be a mapping, not %s", typeName(mapping))
	}
	keys, values, _ := DictItems(d)
	return strFormat(fmtStr, nil, keysToKwargs(keys, values))
}

func keysToKwargs(keys, values []Value) []Keyword {
	out := make([]Keyword, 0, len(keys))
	for i, k := range keys {
		if s, ok := k.(*pyStrT); ok {
			out = append(out, Keyword{Name: s.v, Value: values[i]})
		}
	}
	return out
}
