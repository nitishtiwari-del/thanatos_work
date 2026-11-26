package jsonata

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// formatNumberJS renders a number the way JavaScript renders it, which is the
// form numbers take in results, in JSON output and in error messages.
func formatNumberJS(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "Infinity"
	case math.IsInf(value, -1):
		return "-Infinity"
	case value == 0:
		return "0"
	}
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	// The shortest representation that round-trips, as digits and a decimal
	// exponent: value = 0.<digits> x 10^n.
	mantissa := strconv.FormatFloat(value, 'e', -1, 64)
	epos := strings.IndexByte(mantissa, 'e')
	exp, err := strconv.Atoi(mantissa[epos+1:])
	if err != nil {
		return sign + mantissa
	}
	digits := strings.Replace(mantissa[:epos], ".", "", 1)
	k := len(digits)
	n := exp + 1

	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	e := n - 1
	esign := "+"
	if e < 0 {
		esign = "-"
		e = -e
	}
	if k == 1 {
		return sign + digits + "e" + esign + strconv.Itoa(e)
	}
	return sign + digits[:1] + "." + digits[1:] + "e" + esign + strconv.Itoa(e)
}

// toPrecision15 rounds a number to 15 significant decimal digits, as the
// $string function does to hide floating point noise.
func toPrecision15(value float64) float64 {
	if value == 0 || math.IsInf(value, 0) || math.IsNaN(value) {
		return value
	}
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'e', 14, 64), 64)
	if err != nil {
		return value
	}
	return rounded
}

// jsonOptions controls how values are written as JSON.
type jsonOptions struct {
	// functionsAsEmpty writes function values as empty strings instead of
	// leaving them out.
	functionsAsEmpty bool
	// limitPrecision rounds non-integer numbers to 15 significant digits
	// and rejects numbers that JSON cannot represent.
	limitPrecision bool
	// indent, when set, pretty prints the output with this indentation.
	indent string
}

// jsonStringify returns the JSON form of a value, as JSON.stringify does
// without a replacer. The second result reports whether the value has a JSON
// form at all; undefined and function values do not.
func jsonStringify(value any) (string, bool) {
	text, defined, err := jsonEncode(value, jsonOptions{})
	if err != nil {
		return "", false
	}
	return text, defined
}

// jsonStringifyFunctionsAsEmpty returns the JSON form of a value, writing
// function values as empty strings.
func jsonStringifyFunctionsAsEmpty(value any) (string, bool, error) {
	return jsonEncode(value, jsonOptions{functionsAsEmpty: true})
}

// jsonEncode writes a value as JSON.
func jsonEncode(value any, opts jsonOptions) (string, bool, error) {
	var sb strings.Builder
	defined, err := encodeValue(&sb, value, opts, "")
	if err != nil {
		return "", false, err
	}
	if !defined {
		return "", false, nil
	}
	return sb.String(), true, nil
}

func encodeValue(sb *strings.Builder, value any, opts jsonOptions, prefix string) (bool, error) {
	if isFunction(value) {
		if !opts.functionsAsEmpty {
			return false, nil
		}
		sb.WriteString(`""`)
		return true, nil
	}
	switch v := value.(type) {
	case nil:
		return false, nil
	case nullValue:
		sb.WriteString("null")
	case bool:
		if v {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case string:
		sb.WriteString(encodeJSONString(v))
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			if opts.limitPrecision {
				return false, newError("D1001").withValue(v)
			}
			sb.WriteString("null")
			break
		}
		if opts.limitPrecision && v != math.Trunc(v) {
			v = toPrecision15(v)
		}
		sb.WriteString(formatNumberJS(v))
	case *Array:
		inner := prefix + opts.indent
		sb.WriteString("[")
		for i, item := range v.Items {
			if i > 0 {
				sb.WriteString(",")
			}
			if opts.indent != "" {
				sb.WriteString("\n" + inner)
			}
			defined, err := encodeValue(sb, item, opts, inner)
			if err != nil {
				return false, err
			}
			if !defined {
				sb.WriteString("null")
			}
		}
		if len(v.Items) > 0 && opts.indent != "" {
			sb.WriteString("\n" + prefix)
		}
		sb.WriteString("]")
	case *regexLiteral:
		// A regular expression has no members of its own.
		sb.WriteString("{}")
	case *Error:
		return encodeValue(sb, v.object(), opts, prefix)
	case *signature:
		// The parsed signature of a lambda, whose validation function is
		// written like any other function value.
		obj := NewObject()
		obj.Set("definition", v.definition)
		if opts.functionsAsEmpty {
			obj.Set("validate", "")
		}
		return encodeValue(sb, obj, opts, prefix)
	case *Object:
		inner := prefix + opts.indent
		sb.WriteString("{")
		first := true
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			var member strings.Builder
			defined, err := encodeValue(&member, item, opts, inner)
			if err != nil {
				return false, err
			}
			if !defined {
				continue
			}
			if !first {
				sb.WriteString(",")
			}
			first = false
			if opts.indent != "" {
				sb.WriteString("\n" + inner)
			}
			sb.WriteString(encodeJSONString(key))
			sb.WriteString(":")
			if opts.indent != "" {
				sb.WriteString(" ")
			}
			sb.WriteString(member.String())
		}
		if !first && opts.indent != "" {
			sb.WriteString("\n" + prefix)
		}
		sb.WriteString("}")
	default:
		return false, fmt.Errorf("jsonata: cannot convert %T to JSON", value)
	}
	return true, nil
}

// encodeJSONString quotes a string the way JSON.stringify does: the mandatory
// escapes, control characters as \u00xx and unpaired surrogates as \udxxx.
func encodeJSONString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	units := toUTF16(s)
	for i := 0; i < len(units); i++ {
		unit := units[i]
		switch unit {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			switch {
			case unit < 0x20:
				fmt.Fprintf(&sb, `\u%04x`, unit)
			case unit >= 0xd800 && unit <= 0xdbff:
				if i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
					sb.WriteRune(utf16.DecodeRune(rune(unit), rune(units[i+1])))
					i++
				} else {
					fmt.Fprintf(&sb, `\u%04x`, unit)
				}
			case unit >= 0xdc00 && unit <= 0xdfff:
				fmt.Fprintf(&sb, `\u%04x`, unit)
			default:
				sb.WriteRune(rune(unit))
			}
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// jsonParse parses JSON text into the value model of the language. It accepts
// exactly what JSON.parse accepts.
func jsonParse(text string) (any, error) {
	p := &jsonParser{src: text}
	p.skipSpace()
	value, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos != len(p.src) {
		return nil, p.errorf("Unexpected non-whitespace character after JSON")
	}
	return value, nil
}

type jsonParser struct {
	src string
	pos int
}

func (p *jsonParser) errorf(format string, args ...any) error {
	return fmt.Errorf("%s at position %d", fmt.Sprintf(format, args...), p.pos)
}

func (p *jsonParser) skipSpace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *jsonParser) parseValue() (any, error) {
	if p.pos >= len(p.src) {
		return nil, p.errorf("Unexpected end of JSON input")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		return p.parseString()
	case c == 't':
		return true, p.expect("true")
	case c == 'f':
		return false, p.expect("false")
	case c == 'n':
		return Null, p.expect("null")
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	default:
		return nil, p.errorf("Unexpected token %c in JSON", c)
	}
}

func (p *jsonParser) expect(word string) error {
	if !strings.HasPrefix(p.src[p.pos:], word) {
		return p.errorf("Unexpected token in JSON")
	}
	p.pos += len(word)
	return nil
}

func (p *jsonParser) parseObject() (any, error) {
	obj := NewObject()
	p.pos++ // {
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return obj, nil
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return nil, p.errorf("Expected property name in JSON")
		}
		key, err := p.parseString()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, p.errorf("Expected ':' in JSON")
		}
		p.pos++
		p.skipSpace()
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		obj.Set(key, value)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, p.errorf("Unexpected end of JSON input")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return obj, nil
		default:
			return nil, p.errorf("Expected ',' or '}' in JSON")
		}
	}
}

func (p *jsonParser) parseArray() (any, error) {
	arr := NewArray()
	p.pos++ // [
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return arr, nil
	}
	for {
		p.skipSpace()
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		arr.Items = append(arr.Items, value)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, p.errorf("Unexpected end of JSON input")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return arr, nil
		default:
			return nil, p.errorf("Expected ',' or ']' in JSON")
		}
	}
}

func (p *jsonParser) parseString() (string, error) {
	p.pos++ // opening quote
	var units []uint16
	for {
		if p.pos >= len(p.src) {
			return "", p.errorf("Unterminated string in JSON")
		}
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return fromUTF16(units), nil
		case c == '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return "", p.errorf("Unterminated string in JSON")
			}
			switch p.src[p.pos] {
			case '"':
				units = append(units, '"')
			case '\\':
				units = append(units, '\\')
			case '/':
				units = append(units, '/')
			case 'b':
				units = append(units, '\b')
			case 'f':
				units = append(units, '\f')
			case 'n':
				units = append(units, '\n')
			case 'r':
				units = append(units, '\r')
			case 't':
				units = append(units, '\t')
			case 'u':
				if p.pos+4 >= len(p.src) {
					return "", p.errorf("Bad Unicode escape in JSON")
				}
				code, err := strconv.ParseUint(p.src[p.pos+1:p.pos+5], 16, 32)
				if err != nil {
					return "", p.errorf("Bad Unicode escape in JSON")
				}
				units = append(units, uint16(code))
				p.pos += 4
			default:
				return "", p.errorf("Bad escaped character in JSON")
			}
			p.pos++
		case c < 0x20:
			return "", p.errorf("Bad control character in JSON")
		case c < utf8.RuneSelf:
			units = append(units, uint16(c))
			p.pos++
		default:
			r, size := utf8.DecodeRuneInString(p.src[p.pos:])
			units = append(units, utf16.Encode([]rune{r})...)
			p.pos += size
		}
	}
}

func (p *jsonParser) parseNumber() (any, error) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	text := p.src[start:p.pos]
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			// Out of range literals become infinity, as in JavaScript.
			return value, nil
		}
		return nil, p.errorf("Unexpected number in JSON")
	}
	return value, nil
}
