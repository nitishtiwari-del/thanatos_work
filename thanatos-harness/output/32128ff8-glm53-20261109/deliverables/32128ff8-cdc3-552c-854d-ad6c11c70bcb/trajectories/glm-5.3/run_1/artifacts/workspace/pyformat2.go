package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// strFormat implements str.format and Markup.format.
func strFormat(s string, esc bool, args []Value, kwargs *Dict, env *Environment) (string, *Error) {
	return vformat(s, esc, args, kwargs, nil, env)
}

// strFormatMap implements str.format_map.
func strFormatMap(s string, mapping Value, env *Environment) (string, *Error) {
	return vformat(s, false, nil, nil, mapping, env)
}

// vformat implements string.Formatter.vformat.
func vformat(s string, esc bool, args []Value, kwargs *Dict, mapping Value, env *Environment) (string, *Error) {
	auto := 0
	autoUsed := false
	manualUsed := false
	var b strings.Builder
	i := 0
	for i < len(s) {
		c := s[i]
		if c == '{' {
			if i+1 < len(s) && s[i+1] == '{' {
				b.WriteByte('{')
				i += 2
				continue
			}
			field, ni, err := parseField(s, i+1)
			if err != nil {
				return "", err
			}
			i = ni
			// resolve the argument
			var value Value
			if field.hasName {
				if field.name == "" {
					if manualUsed {
						return "", valueError("cannot switch from manual field specification to automatic field numbering")
					}
					autoUsed = true
					if auto >= len(args) {
						return "", indexError("Replacement index %d out of range for positional args tuple", auto)
					}
					value = args[auto]
					auto++
				} else {
					var ok bool
					if mapping != nil {
						value, ok = mapLookup(mapping, field.name)
					} else {
						if kwargs == nil {
							value, ok = nil, false
						} else {
							value, ok = kwargs.Get(mkStr(field.name))
						}
					}
					if !ok {
						return "", keyErr(mkStr(field.name))
					}
				}
			} else {
				if autoUsed {
					return "", valueError("cannot switch from automatic field numbering to manual field specification")
				}
				manualUsed = true
				if field.index < 0 || field.index >= len(args) {
					return "", indexError("Replacement index %s out of range for positional args tuple",
						field.indexName)
				}
				value = args[field.index]
			}
			// attribute and index access
			nv, aerr := accessFieldParts(value, field.parts, env)
			if aerr != nil {
				return "", aerr
			}
			value = nv
			// conversion
			switch field.conv {
			case 's':
				value = softStr(value)
			case 'r':
				value = mkStr(reprOf(value))
			case 'a':
				value = mkStr(asciiOf(value))
			case 0:
			default:
				return "", valueError("Invalid conversion character")
			}
			spec, err := renderSpec(field.spec, esc, args, kwargs, mapping, env)
			if err != nil {
				return "", err
			}
			out, err := formatField(value, spec, esc)
			if err != nil {
				return "", err
			}
			b.WriteString(out)
			continue
		}
		if c == '}' {
			if i+1 < len(s) && s[i+1] == '}' {
				b.WriteByte('}')
				i += 2
				continue
			}
			return "", valueError("Single '%c' encountered in format string", c)
		}
		b.WriteByte(c)
		i++
	}
	return b.String(), nil
}

// mapLookup looks up a mapping key for format_map.
func mapLookup(mapping Value, name string) (Value, bool) {
	if isUndefined(mapping) {
		return mapping, false
	}
	if d, ok := mapping.(*Dict); ok {
		return d.Get(mkStr(name))
	}
	return nil, false
}

type fieldSpec struct {
	hasName   bool
	name      string
	index     int
	indexName string // the digits as written, for error messages
	parts     []fieldPart
	conv      byte
	spec      string
}

type fieldPart struct {
	isAttr  bool
	name    string
	isIndex bool
	index   string
}

// parseField parses one replacement field starting after '{'.
func parseField(s string, i int) (fieldSpec, int, *Error) {
	var f fieldSpec
	start := i
	// the first name ends at a part separator or the field end
	for i < len(s) && s[i] != '!' && s[i] != ':' && s[i] != '}' &&
		s[i] != '.' && s[i] != '[' {
		i++
	}
	name := s[start:i]
	if allDigitsStr(name) {
		f.indexName = name
		n, aerr := strconv.Atoi(name)
		if aerr != nil {
			// out of int range: larger than any argument list
			n = -1
		}
		f.index = n
	} else {
		f.hasName = true
		f.name = name
	}
	// parse .attr and [index] parts in order
	for i < len(s) && (s[i] == '.' || s[i] == '[') {
		if s[i] == '.' {
			i++
			ps := i
			for i < len(s) && s[i] != '.' && s[i] != '[' && s[i] != '!' &&
				s[i] != ':' && s[i] != '}' {
				i++
			}
			f.parts = append(f.parts, fieldPart{isAttr: true, name: s[ps:i]})
			continue
		}
		end := strings.IndexByte(s[i:], ']')
		if end < 0 {
			return f, 0, valueError("Missing ']' in format string")
		}
		f.parts = append(f.parts, fieldPart{index: s[i+1 : i+end]})
		i += end + 1
	}
	if i < len(s) && s[i] == '!' {
		i++
		if i >= len(s) {
			return f, 0, valueError("end of string while looking for conversion specifier")
		}
		f.conv = s[i]
		i++
	}
	if i < len(s) && s[i] == ':' {
		i++
		specStart := i
		depth := 0
		for i < len(s) {
			if s[i] == '{' {
				depth++
			} else if s[i] == '}' {
				if depth == 0 {
					break
				}
				depth--
			}
			i++
		}
		f.spec = s[specStart:i]
	}
	if i >= len(s) || s[i] != '}' {
		return f, 0, valueError("expected '}' before end of string")
	}
	return f, i + 1, nil
}

func allDigitsStr(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// accessFieldParts resolves attribute and index parts of a field.
func accessFieldParts(base Value, parts []fieldPart, env *Environment) (Value, *Error) {
	v := base
	for _, p := range parts {
		if p.isAttr {
			if env != nil {
				nv, err := env.getattrValue(v, p.name)
				if err != nil {
					return nil, err
				}
				v = nv
				continue
			}
			if m, ok, err := builtinGetattr(v, p.name); err != nil {
				return nil, err
			} else if ok {
				v = m
				continue
			}
			return nil, attrErr(v, p.name)
		}
		idx := mkStr(p.index)
		if allDigitsStr(p.index) {
			idx = newInt(int64(mustAtoi(p.index)))
		}
		if env != nil {
			nv, err := env.getItemValue(v, idx)
			if err != nil {
				return nil, err
			}
			v = nv
			continue
		}
		nv, err := builtinGetitem(v, idx)
		if err != nil {
			return nil, err
		}
		v = nv
	}
	return v, nil
}

// renderSpec resolves nested replacement fields inside a format spec.
func renderSpec(spec string, esc bool, args []Value, kwargs *Dict, mapping Value, env *Environment) (string, *Error) {
	if !strings.Contains(spec, "{") {
		return spec, nil
	}
	var b strings.Builder
	i := 0
	for i < len(spec) {
		if spec[i] == '{' {
			field, ni, err := parseField(spec, i+1)
			if err != nil {
				return "", err
			}
			i = ni
			var value Value
			if field.hasName {
				if field.name == "" {
					if field.index >= 0 && field.index < len(args) {
						value = args[field.index]
					}
				} else if kwargs != nil {
					value, _ = kwargs.Get(mkStr(field.name))
				}
			}
			nv, aerr := accessFieldParts(value, field.parts, env)
			if aerr != nil {
				return "", aerr
			}
			value = nv
			switch field.conv {
			case 's':
				value = softStr(value)
			case 'r':
				value = mkStr(reprOf(value))
			case 'a':
				value = mkStr(asciiOf(value))
			}
			out, err := formatField(value, field.spec, esc)
			if err != nil {
				return "", err
			}
			b.WriteString(out)
			continue
		}
		b.WriteByte(spec[i])
		i++
	}
	return b.String(), nil
}

// formatField implements format(value, spec) with Markup escaping.
func formatField(value Value, spec string, esc bool) (string, *Error) {
	// Markup values follow __html_format__.
	if m, ok := value.(strT); ok && m.esc {
		if spec != "" {
			return "", valueError("Unsupported format specification for Markup.")
		}
		if esc {
			return m.s, nil
		}
		return m.s, nil
	}
	out, err := formatValue(value, spec)
	if err != nil {
		return "", err
	}
	if esc {
		return escapeHTML(out), nil
	}
	return out, nil
}

// formatValue implements Python's format(value, format_spec).
func formatValue(value Value, spec string) (string, *Error) {
	if spec == "" {
		return strOf(value), nil
	}
	fs, err := parseFormatSpec(spec)
	if err != nil {
		return "", err
	}
	switch x := value.(type) {
	case boolT:
		n := newInt(b2i(bool(x)))
		s, err := formatIntSpec(n.(intT), fs)
		if err != nil {
			return formatUnsupported(value, fs)
		}
		return s, nil
	case intT:
		return formatIntSpec(x, fs)
	case floatT:
		return formatFloatSpec(float64(x), fs)
	case strT:
		if fs.type_ != 0 && fs.type_ != 's' {
			return "", valueError("Unknown format code '%c' for object of type 'str'", fs.type_)
		}
		// the 0 flag means an "=" alignment, which strings reject
		if fs.zero || fs.align == '=' {
			return "", valueError("'=' alignment not allowed in string format specifier")
		}
		if fs.sign != 0 {
			return "", valueError("Sign not allowed in string format specifier")
		}
		if fs.alt {
			return "", valueError("Alternate form (#) not allowed with string type")
		}
		s := x.s
		if fs.prec >= 0 {
			r := []rune(s)
			if fs.prec < len(r) {
				s = string(r[:fs.prec])
			}
		}
		return padSpec(s, fs, false), nil
	}
	return formatUnsupported(value, fs)
}

// formatUnsupported handles values without a useful __format__.
func formatUnsupported(value Value, fs formatSpecInfo) (string, *Error) {
	if fs.isEmpty() {
		return strOf(value), nil
	}
	return "", typeError("Unsupported format string passed to %s.__format__", TypeName(value))
}

type formatSpecInfo struct {
	fill  byte
	align byte
	sign  byte
	alt   bool
	zero  bool
	width int
	prec  int
	comma byte
	type_ byte
}

func (f formatSpecInfo) isEmpty() bool {
	return f.fill == 0 && f.align == 0 && f.sign == 0 && !f.alt && !f.zero &&
		f.width < 0 && f.prec < 0 && f.comma == 0 && f.type_ == 0
}

// parseFormatSpec parses [[fill]align][sign][#][0][width][,][.prec][type].
func parseFormatSpec(spec string) (formatSpecInfo, *Error) {
	var f formatSpecInfo
	f.width = -1
	f.prec = -1
	i := 0
	s := spec
	if len(s) >= 2 && strings.IndexByte("<>=^", s[1]) >= 0 {
		f.fill = s[0]
		f.align = s[1]
		i = 2
	} else if len(s) >= 1 && strings.IndexByte("<>=^", s[0]) >= 0 {
		f.align = s[0]
		i = 1
	}
	if i < len(s) && strings.IndexByte("+- ", s[i]) >= 0 {
		f.sign = s[i]
		i++
	}
	if i < len(s) && s[i] == '#' {
		f.alt = true
		i++
	}
	if i < len(s) && s[i] == '0' {
		f.zero = true
		if f.align == 0 {
			f.align = '='
		}
		i++
	}
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i > start {
		f.width, _ = strconv.Atoi(s[start:i])
	} else {
		f.width = -1
	}
	if i < len(s) && (s[i] == ',' || s[i] == '_') {
		f.comma = s[i]
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		start = i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return f, valueErrorErr("Invalid format specifier")
		}
		f.prec, _ = strconv.Atoi(s[start:i])
	}
	if i < len(s) {
		f.type_ = s[i]
		i++
	}
	if i < len(s) {
		return f, valueErrorErr("Invalid format specifier '" + spec + "'")
	}
	return f, nil
}

func valueErrorErr(msg string) *Error { return valueError("%s", msg) }

// padSpec pads a string per the align and width.
func padSpec(s string, fs formatSpecInfo, numeric bool) string {
	if fs.align == 0 {
		if numeric {
			fs.align = '>'
		} else {
			fs.align = '<'
		}
	}
	fill := string(rune(fs.fill))
	if fs.fill == 0 {
		fill = " "
	}
	// The 0 flag pads with zeros after the sign for numeric values.
	if fs.zero && numeric {
		fill = "0"
	}
	if fs.width <= len([]rune(s)) {
		return s
	}
	pad := strings.Repeat(fill, fs.width-len([]rune(s)))
	switch fs.align {
	case '<':
		return s + pad
	case '^':
		total := fs.width - len([]rune(s))
		left := total / 2
		return pad[:left] + s + pad[left:]
	case '=':
		sign := ""
		if len(s) > 0 && (s[0] == '-' || s[0] == '+' || s[0] == ' ') {
			sign, s = s[:1], s[1:]
		}
		return sign + pad + s
	}
	return pad + s
}

// formatIntSpec renders an int with a format spec.
func formatIntSpec(n intT, fs formatSpecInfo) (string, *Error) {
	base := 10
	prefix := ""
	switch fs.type_ {
	case 0, 'd', 'n':
		base = 10
	case 'b':
		base = 2
		if fs.alt {
			prefix = "0b"
		}
	case 'o':
		base = 8
		if fs.alt {
			prefix = "0o"
		}
	case 'x':
		base = 16
		if fs.alt {
			prefix = "0x"
		}
	case 'X':
		base = 16
		if fs.alt {
			prefix = "0X"
		}
	case 'c':
		if !n.n.IsInt64() || n.n.Int64() < 0 || n.n.Int64() > 0x10ffff {
			return "", overflowError("%s", "%c arg not in range(0x110000)")
		}
		return padSpec(string(rune(n.n.Int64())), fs, false), nil
	default:
		return "", valueError("Unknown format code '%c' for object of type 'int'", fs.type_)
	}
	neg := n.n.Sign() < 0
	m := n.n
	if neg {
		m = new(big.Int).Neg(n.n)
	}
	digits := m.Text(base)
	if fs.type_ == 'X' {
		digits = strings.ToUpper(digits)
	}
	if fs.comma != 0 {
		digits = groupDigits(digits, fs.comma)
	}
	digits = prefix + digits
	if neg {
		digits = "-" + digits
	} else if fs.sign == '+' {
		digits = "+" + digits
	} else if fs.sign == ' ' {
		digits = " " + digits
	}
	if fs.zero && fs.comma == 0 && fs.align != '^' && fs.align != '<' {
		fs.align = '='
	} else if fs.zero && fs.comma != 0 {
		// zero padding applies after grouping
	}
	return padSpec(digits, fs, true), nil
}

// groupDigits inserts separators every three digits.
func groupDigits(digits string, sep byte) string {
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)
	return strings.Join(parts, string(sep))
}

// formatFloatSpec renders a float with a format spec.
func formatFloatSpec(f float64, fs formatSpecInfo) (string, *Error) {
	neg := math.Signbit(f)
	abs := math.Abs(f)
	prec := fs.prec
	var s string
	switch fs.type_ {
	case 0:
		if fs.prec >= 0 || fs.comma != 0 {
			// like 'g' but keeps the dot per repr rules
			p := prec
			if p < 0 {
				p = 6
			}
			s = pyGFormatSpec(abs, p, fs)
		} else {
			s = formatFloatRepr(abs)
		}
	case 'e', 'E':
		p := prec
		if p < 0 {
			p = 6
		}
		s = fixExpCase(strconv.FormatFloat(abs, 'e', p, 64), fs.type_ == 'E')
	case 'f', 'F':
		p := prec
		if p < 0 {
			p = 6
		}
		s = strconv.FormatFloat(abs, 'f', p, 64)
	case 'g', 'G':
		p := prec
		if p < 0 {
			p = 6
		}
		if p == 0 {
			p = 1
		}
		s = fixExpCase(pyGFormat(abs, p, fs.type_ == 'G'), fs.type_ == 'G')
	case '%':
		p := prec
		if p < 0 {
			p = 6
		}
		s = strconv.FormatFloat(abs*100, 'f', p, 64) + "%"
	case 'd', 'b', 'o', 'x', 'X', 'n':
		return "", valueError("Unknown format code '%c' for object of type 'float'", fs.type_)
	default:
		return "", valueError("Unknown format code '%c' for object of type 'float'", fs.type_)
	}
	if fs.type_ == 0 || fs.type_ == 'g' || fs.type_ == 'G' {
		if fs.prec >= 0 && !strings.ContainsAny(s, "eE") {
			s = ensureDot(s, fs.prec)
		}
	}
	if neg {
		s = "-" + s
	} else if fs.sign == '+' {
		s = "+" + s
	} else if fs.sign == ' ' {
		s = " " + s
	}
	if fs.zero && fs.align != '<' && fs.align != '^' {
		fs.align = '='
	}
	return padSpec(s, fs, true), nil
}

// pyGFormatSpec renders general format with a fixed precision.
func pyGFormatSpec(f float64, prec int, fs formatSpecInfo) string {
	es := strconv.FormatFloat(f, 'e', prec-1, 64)
	epos := strings.IndexByte(es, 'e')
	exp, _ := strconv.Atoi(es[epos+1:])
	if exp < -4 || exp >= prec {
		s := fixExpCase(strconv.FormatFloat(f, 'e', prec-1, 64), false)
		return stripTrailingZerosExp(s)
	}
	s := strconv.FormatFloat(f, 'f', prec-1-exp, 64)
	s = stripTrailingZeros(s)
	return s
}

// ensureDot keeps at least one decimal digit for general formats.
func ensureDot(s string, prec int) string {
	if strings.Contains(s, ".") {
		return s
	}
	if prec == 0 {
		return s + "."
	}
	return s + "." + strings.Repeat("0", prec)
}
