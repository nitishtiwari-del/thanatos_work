package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

type fmtSpec struct {
	fill     rune
	align    byte
	sign     byte
	alt      bool
	zero     bool
	width    int
	hasWidth bool
	comma    bool
	under    bool
	prec     int
	hasPrec  bool
	typ      byte
}

func parseFormatSpec(spec string) (fmtSpec, error) {
	s := fmtSpec{fill: ' '}
	r := []rune(spec)
	i := 0
	if len(r) >= 2 && isAlignChar(r[1]) {
		s.fill = r[0]
		s.align = byte(r[1])
		i = 2
	} else if len(r) >= 1 && isAlignChar(r[0]) {
		s.align = byte(r[0])
		i = 1
	}
	if i < len(r) && (r[i] == '+' || r[i] == '-' || r[i] == ' ') {
		s.sign = byte(r[i])
		i++
	}
	if i < len(r) && r[i] == 'z' {
		i++
	}
	if i < len(r) && r[i] == '#' {
		s.alt = true
		i++
	}
	if i < len(r) && r[i] == '0' {
		s.zero = true
		if s.align == 0 {
			s.fill = '0'
			s.align = '='
		}
		i++
	}
	start := i
	for i < len(r) && r[i] >= '0' && r[i] <= '9' {
		i++
	}
	if i > start {
		n, _ := strconv.Atoi(string(r[start:i]))
		s.width, s.hasWidth = n, true
	}
	for i < len(r) && (r[i] == ',' || r[i] == '_') {
		if r[i] == ',' {
			s.comma = true
		} else {
			s.under = true
		}
		i++
	}
	if i < len(r) && r[i] == '.' {
		i++
		start = i
		for i < len(r) && r[i] >= '0' && r[i] <= '9' {
			i++
		}
		if i == start {
			return s, valueErrorf("Format specifier missing precision")
		}
		n, _ := strconv.Atoi(string(r[start:i]))
		s.prec, s.hasPrec = n, true
	}
	if i < len(r) {
		s.typ = byte(r[i])
		i++
	}
	if i != len(r) {
		return s, valueErrorf("Invalid format specifier '%s'", spec)
	}
	return s, nil
}

func isAlignChar(r rune) bool {
	return r == '<' || r == '>' || r == '^' || r == '='
}

func applyPad(body, sign string, s fmtSpec, numeric bool) string {
	text := sign + body
	if !s.hasWidth {
		return text
	}
	pad := s.width - len([]rune(text))
	if pad <= 0 {
		return text
	}
	fill := string(s.fill)
	align := s.align
	if align == 0 {
		if numeric {
			align = '>'
		} else {
			align = '<'
		}
	}
	switch align {
	case '<':
		return text + strings.Repeat(fill, pad)
	case '>':
		return strings.Repeat(fill, pad) + text
	case '^':
		left := pad / 2
		return strings.Repeat(fill, left) + text + strings.Repeat(fill, pad-left)
	case '=':
		return sign + strings.Repeat(fill, pad) + body
	}
	return text
}

func groupDigits(s string, sep string, size int) string {
	if sep == "" {
		return s
	}
	n := len(s)
	if n <= size {
		return s
	}
	var parts []string
	for n > size {
		parts = append([]string{s[n-size : n]}, parts...)
		n -= size
	}
	parts = append([]string{s[:n]}, parts...)
	return strings.Join(parts, sep)
}

// formatValue implements format(value, spec).
func formatValue(v Value, spec string) (string, error) {
	if u, ok := v.(*undefinedVal); ok {
		if spec == "" {
			return u.str()
		}
		return "", u.fail()
	}
	if spec == "" {
		return ToString(v)
	}
	s, err := parseFormatSpec(spec)
	if err != nil {
		return "", err
	}
	switch t := v.(type) {
	case strVal:
		if s.typ != 0 && s.typ != 's' {
			return "", valueErrorf("Unknown format code '%c' for object of type 'str'", s.typ)
		}
		body := t.s
		if s.hasPrec {
			body = truncateRunes(body, s.prec)
		}
		if s.align == '=' {
			return "", valueErrorf("'=' alignment not allowed in string format specifier")
		}
		return applyPad(body, "", s, false), nil
	case boolVal, intVal:
		_, i, _, _ := numOf(v)
		return formatInt(i, s)
	case floatVal:
		return formatFloatSpec(float64(t), s)
	case complexVal:
		return formatComplexRepr(complex128(t)), nil
	}
	return "", typeErrorf("unsupported format string passed to %s.__format__", TypeName(v))
}

func formatInt(i *big.Int, s fmtSpec) (string, error) {
	switch s.typ {
	case 'e', 'E', 'f', 'F', 'g', 'G', '%':
		f, err := bigToFloat(i)
		if err != nil {
			return "", err
		}
		return formatFloatSpec(f, s)
	}
	sign := ""
	neg := i.Sign() < 0
	abs := new(big.Int).Abs(i)
	var body string
	switch s.typ {
	case 0, 'd', 'n':
		body = abs.String()
	case 'b':
		body = abs.Text(2)
		if s.alt {
			body = "0b" + body
		}
	case 'o':
		body = abs.Text(8)
		if s.alt {
			body = "0o" + body
		}
	case 'x':
		body = abs.Text(16)
		if s.alt {
			body = "0x" + body
		}
	case 'X':
		body = strings.ToUpper(abs.Text(16))
		if s.alt {
			body = "0X" + body
		}
	case 'c':
		if !abs.IsInt64() || abs.Int64() > 0x10FFFF {
			return "", overflowErrorf("%%c arg not in range(0x110000)")
		}
		return string(rune(abs.Int64())), nil
	default:
		return "", valueErrorf("Unknown format code '%c' for object of type 'int'", s.typ)
	}
	if s.comma || s.under {
		sep := ","
		size := 3
		if s.under {
			sep = "_"
			if s.typ == 'b' || s.typ == 'o' || s.typ == 'x' || s.typ == 'X' {
				size = 4
			}
		}
		prefix := ""
		if s.alt && (s.typ == 'b' || s.typ == 'o' || s.typ == 'x' || s.typ == 'X') {
			prefix, body = body[:2], body[2:]
		}
		body = prefix + groupDigits(body, sep, size)
	}
	if neg {
		sign = "-"
	} else if s.sign == '+' {
		sign = "+"
	} else if s.sign == ' ' {
		sign = " "
	}
	return applyPad(body, sign, s, true), nil
}

func formatFloatSpec(f float64, s fmtSpec) (string, error) {
	sign := ""
	if f < 0 || (f == 0 && math.Signbit(f)) {
		sign = "-"
		f = -f
	} else if s.sign == '+' {
		sign = "+"
	} else if s.sign == ' ' {
		sign = " "
	}
	var body string
	prec := 6
	if s.hasPrec {
		prec = s.prec
	}
	switch s.typ {
	case 'f', 'F':
		body = formatFloatVerb(f, s.typ, prec, s.alt)
	case 'e', 'E':
		body = formatFloatVerb(f, s.typ, prec, s.alt)
	case 'g', 'G':
		body = formatFloatVerb(f, s.typ, prec, s.alt)
	case '%':
		body = formatFloatVerb(f*100, 'f', prec, s.alt) + "%"
	case 0:
		if s.hasPrec {
			body = formatFloatVerb(f, 'g', prec, s.alt)
		} else {
			body = formatFloatRepr(f)
		}
	case 'n':
		body = formatFloatVerb(f, 'g', prec, s.alt)
	default:
		return "", valueErrorf("Unknown format code '%c' for object of type 'float'", s.typ)
	}
	if s.comma || s.under {
		sep := ","
		if s.under {
			sep = "_"
		}
		intPart, rest, found := strings.Cut(body, ".")
		grouped := groupDigits(intPart, sep, 3)
		if found {
			body = grouped + "." + rest
		} else {
			body = grouped
		}
	}
	return applyPad(body, sign, s, true), nil
}

// strFormat implements str.format / str.format_map.
func strFormat(template string, args []Value, kwargs *Dict, html bool, getItem func(Value, Value) (Value, error), getAttr func(Value, string) (Value, error)) (string, error) {
	var b strings.Builder
	autoIdx := 0
	manual := false
	auto := false
	i := 0
	for i < len(template) {
		c := template[i]
		if c == '}' {
			if i+1 < len(template) && template[i+1] == '}' {
				b.WriteByte('}')
				i += 2
				continue
			}
			return "", valueErrorf("Single '}' encountered in format string")
		}
		if c != '{' {
			b.WriteByte(c)
			i++
			continue
		}
		if i+1 < len(template) && template[i+1] == '{' {
			b.WriteByte('{')
			i += 2
			continue
		}
		// find matching close brace
		depth := 1
		j := i + 1
		for j < len(template) && depth > 0 {
			switch template[j] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					goto found
				}
			}
			j++
		}
		return "", valueErrorf("expected '}' before end of string")
	found:
		field := template[i+1 : j]
		i = j + 1

		namePart := field
		spec := ""
		conv := byte(0)
		if idx := strings.IndexByte(namePart, ':'); idx >= 0 {
			// Only split at a colon outside of brackets.
			depth := 0
			idx = -1
			for k := 0; k < len(namePart); k++ {
				switch namePart[k] {
				case '[':
					depth++
				case ']':
					depth--
				case ':':
					if depth == 0 {
						idx = k
					}
				}
				if idx >= 0 {
					break
				}
			}
			if idx >= 0 {
				spec = namePart[idx+1:]
				namePart = namePart[:idx]
			}
		}
		if idx := strings.LastIndexByte(namePart, '!'); idx >= 0 && idx == len(namePart)-2 {
			conv = namePart[idx+1]
			namePart = namePart[:idx]
		}
		if strings.Contains(spec, "{") {
			nested, err := strFormat(spec, args, kwargs, false, getItem, getAttr)
			if err != nil {
				return "", err
			}
			spec = nested
		}

		argName, accessors := splitFieldName(namePart)
		var val Value
		if argName == "" {
			if manual {
				return "", valueErrorf("cannot switch from manual field specification to automatic field numbering")
			}
			auto = true
			if autoIdx >= len(args) {
				return "", indexErrorf("Replacement index %d out of range for positional args tuple", autoIdx)
			}
			val = args[autoIdx]
			autoIdx++
		} else if n, err := strconv.Atoi(argName); err == nil {
			if auto {
				return "", valueErrorf("cannot switch from automatic field numbering to manual field specification")
			}
			manual = true
			if n < 0 || n >= len(args) {
				return "", indexErrorf("Replacement index %d out of range for positional args tuple", n)
			}
			val = args[n]
		} else {
			if kwargs == nil {
				return "", keyErrorf("%s", reprStr(argName))
			}
			v, ok := kwargs.getStr(argName)
			if !ok {
				return "", keyErrorf("%s", reprStr(argName))
			}
			val = v
		}
		for _, acc := range accessors {
			var err error
			if acc.isAttr {
				val, err = getAttr(val, acc.name)
			} else {
				if n, e := strconv.Atoi(acc.name); e == nil {
					val, err = getItem(val, Int(int64(n)))
				} else {
					val, err = getItem(val, Str(acc.name))
				}
			}
			if err != nil {
				return "", err
			}
		}
		switch conv {
		case 'r':
			val = Str(Repr(val))
		case 's':
			s, err := ToString(val)
			if err != nil {
				return "", err
			}
			val = Str(s)
		case 'a':
			val = Str(asciiRepr(Repr(val)))
		case 0:
		default:
			return "", valueErrorf("Unknown conversion specifier %c", conv)
		}
		if html {
			esc, err := escapeValue(val)
			if err != nil {
				return "", err
			}
			val = esc
		}
		out, err := formatValue(val, spec)
		if err != nil {
			return "", err
		}
		b.WriteString(out)
	}
	return b.String(), nil
}

type fieldAccessor struct {
	isAttr bool
	name   string
}

func splitFieldName(name string) (string, []fieldAccessor) {
	idx := strings.IndexAny(name, ".[")
	if idx < 0 {
		return name, nil
	}
	base := name[:idx]
	rest := name[idx:]
	var accs []fieldAccessor
	for len(rest) > 0 {
		if rest[0] == '.' {
			rest = rest[1:]
			next := strings.IndexAny(rest, ".[")
			if next < 0 {
				accs = append(accs, fieldAccessor{isAttr: true, name: rest})
				break
			}
			accs = append(accs, fieldAccessor{isAttr: true, name: rest[:next]})
			rest = rest[next:]
		} else if rest[0] == '[' {
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				accs = append(accs, fieldAccessor{name: rest[1:]})
				break
			}
			accs = append(accs, fieldAccessor{name: rest[1:end]})
			rest = rest[end+1:]
		} else {
			break
		}
	}
	return base, accs
}
