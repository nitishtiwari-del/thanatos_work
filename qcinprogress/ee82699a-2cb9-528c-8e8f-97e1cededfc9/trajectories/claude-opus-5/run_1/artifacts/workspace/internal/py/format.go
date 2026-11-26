// String formatting: the % operator, format(), str.format and f-strings.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// %-formatting

func strFormatPercent(format string, right Value) (Value, error) {
	var args []Value
	var mapping Value
	switch t := right.(type) {
	case *Tuple:
		args = t.items
	case *Dict:
		mapping = t
		args = []Value{t}
	default:
		args = []Value{right}
	}
	argi := 0
	nextArg := func() (Value, error) {
		if argi >= len(args) {
			return nil, TypeErrorf("not enough arguments for format string")
		}
		v := args[argi]
		argi++
		return v, nil
	}
	var out strings.Builder
	rs := []rune(format)
	usedMapping := false
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c != '%' {
			out.WriteRune(c)
			continue
		}
		i++
		if i >= len(rs) {
			return nil, ValueErrorf("incomplete format")
		}
		// mapping key
		var key string
		haveKey := false
		if rs[i] == '(' {
			depth := 1
			j := i + 1
			for ; j < len(rs) && depth > 0; j++ {
				if rs[j] == '(' {
					depth++
				} else if rs[j] == ')' {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if j >= len(rs) {
				return nil, ValueErrorf("incomplete format key")
			}
			key = string(rs[i+1 : j])
			haveKey = true
			i = j + 1
		}
		// flags
		var flagMinus, flagPlus, flagSpace, flagHash, flagZero bool
		for i < len(rs) {
			switch rs[i] {
			case '-':
				flagMinus = true
			case '+':
				flagPlus = true
			case ' ':
				flagSpace = true
			case '#':
				flagHash = true
			case '0':
				flagZero = true
			default:
				goto flagsDone
			}
			i++
		}
	flagsDone:
		// width
		width := -1
		if i < len(rs) && rs[i] == '*' {
			v, err := nextArg()
			if err != nil {
				return nil, err
			}
			n, err := ToIndex(v)
			if err != nil {
				return nil, TypeErrorf("* wants int")
			}
			if n < 0 {
				flagMinus = true
				n = -n
			}
			width = n
			i++
		} else {
			start := i
			for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
				i++
			}
			if i > start {
				width, _ = strconv.Atoi(string(rs[start:i]))
			}
		}
		// precision
		prec := -1
		if i < len(rs) && rs[i] == '.' {
			i++
			if i < len(rs) && rs[i] == '*' {
				v, err := nextArg()
				if err != nil {
					return nil, err
				}
				n, err := ToIndex(v)
				if err != nil {
					return nil, TypeErrorf("* wants int")
				}
				prec = n
				i++
			} else {
				start := i
				for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
					i++
				}
				prec = 0
				if i > start {
					prec, _ = strconv.Atoi(string(rs[start:i]))
				}
			}
		}
		// length modifiers
		for i < len(rs) && (rs[i] == 'h' || rs[i] == 'l' || rs[i] == 'L') {
			i++
		}
		if i >= len(rs) {
			return nil, ValueErrorf("incomplete format")
		}
		conv := rs[i]
		if conv == '%' {
			out.WriteByte('%')
			continue
		}
		var arg Value
		if haveKey {
			if mapping == nil {
				return nil, TypeErrorf("format requires a mapping")
			}
			usedMapping = true
			v, err := GetItem(mapping, NewStr(key))
			if err != nil {
				return nil, err
			}
			arg = v
		} else {
			if mapping != nil && conv != '%' {
				// A dict right operand with no key is used as the single value.
				if argi == 0 {
					arg = mapping
					argi++
				} else {
					return nil, TypeErrorf("not enough arguments for format string")
				}
			} else {
				v, err := nextArg()
				if err != nil {
					return nil, err
				}
				arg = v
			}
		}
		s, err := percentConvert(conv, arg, flagHash, flagPlus, flagSpace, prec)
		if err != nil {
			return nil, err
		}
		// padding
		if width > len([]rune(s)) {
			pad := width - len([]rune(s))
			switch {
			case flagMinus:
				s = s + strings.Repeat(" ", pad)
			case flagZero && isNumericConv(conv):
				sign := ""
				if len(s) > 0 && (s[0] == '-' || s[0] == '+' || s[0] == ' ') {
					sign = s[:1]
					s = s[1:]
				}
				s = sign + strings.Repeat("0", pad) + s
			default:
				s = strings.Repeat(" ", pad) + s
			}
		}
		out.WriteString(s)
	}
	if mapping == nil && argi < len(args) {
		if _, isTuple := right.(*Tuple); isTuple || argi == 0 {
			return nil, TypeErrorf("not all arguments converted during string formatting")
		}
		return nil, TypeErrorf("not all arguments converted during string formatting")
	}
	_ = usedMapping
	return NewStr(out.String()), nil
}

func isNumericConv(c rune) bool {
	switch c {
	case 'd', 'i', 'u', 'o', 'x', 'X', 'e', 'E', 'f', 'F', 'g', 'G':
		return true
	}
	return false
}

func percentConvert(conv rune, arg Value, hash, plus, space bool, prec int) (string, error) {
	switch conv {
	case 's':
		s, err := ToStr(arg)
		if err != nil {
			return "", err
		}
		if prec >= 0 {
			rs := []rune(s)
			if prec < len(rs) {
				s = string(rs[:prec])
			}
		}
		return s, nil
	case 'r':
		s, err := Repr(arg)
		if err != nil {
			return "", err
		}
		if prec >= 0 {
			rs := []rune(s)
			if prec < len(rs) {
				s = string(rs[:prec])
			}
		}
		return s, nil
	case 'a':
		s, err := Repr(arg)
		if err != nil {
			return "", err
		}
		return asciiEscape(s), nil
	case 'd', 'i', 'u':
		i, ok := asIntBig(arg)
		if !ok {
			if f, isf := arg.(*Float); isf {
				i, _ = new(big.Float).SetFloat64(math.Trunc(f.f)).Int(nil)
			} else {
				return "", TypeErrorf("%%%c format: a real number is required, not %s", conv, TypeName(arg))
			}
		}
		return signPrefix(i.Sign() < 0, plus, space) + absDigits(i, 10, false), nil
	case 'o', 'x', 'X':
		i, ok := asIntBig(arg)
		if !ok {
			return "", TypeErrorf("%%%c format: an integer is required, not %s", conv, TypeName(arg))
		}
		base := 8
		if conv != 'o' {
			base = 16
		}
		digits := absDigits(i, base, conv == 'X')
		pre := ""
		if hash {
			switch conv {
			case 'o':
				pre = "0o"
			case 'x':
				pre = "0x"
			case 'X':
				pre = "0X"
			}
		}
		return signPrefix(i.Sign() < 0, plus, space) + pre + digits, nil
	case 'e', 'E', 'f', 'F', 'g', 'G':
		f, ok := asFloat(arg)
		if !ok {
			return "", TypeErrorf("must be real number, not %s", TypeName(arg))
		}
		if prec < 0 {
			prec = 6
		}
		s := formatFloatMode(f, byte(conv), prec, hash)
		return signPrefix(false, plus, space) + s, nil
	case 'c':
		switch t := arg.(type) {
		case *Str:
			if t.Len() != 1 {
				return "", TypeErrorf("%%c requires int or char")
			}
			return t.s, nil
		default:
			i, ok := asIntBig(arg)
			if !ok {
				return "", TypeErrorf("%%c requires int or char")
			}
			if !i.IsInt64() || i.Int64() < 0 || i.Int64() > 0x10FFFF {
				return "", OverflowErrorf("%%c arg not in range(0x110000)")
			}
			return string(rune(i.Int64())), nil
		}
	}
	return "", ValueErrorf("unsupported format character '%c' (0x%x) at index %d", conv, conv, 0)
}

func signPrefix(neg, plus, space bool) string {
	if neg {
		return "-"
	}
	if plus {
		return "+"
	}
	if space {
		return " "
	}
	return ""
}

func absDigits(i *big.Int, base int, upper bool) string {
	a := new(big.Int).Abs(i)
	s := a.Text(base)
	if upper {
		s = strings.ToUpper(s)
	}
	return s
}

func asciiEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x80 {
			b.WriteRune(r)
			continue
		}
		switch {
		case r < 0x100:
			b.WriteString("\\x" + hex2(int(r)))
		case r < 0x10000:
			b.WriteString("\\u" + hexN(int(r), 4))
		default:
			b.WriteString("\\U" + hexN(int(r), 8))
		}
	}
	return b.String()
}

func hex2(n int) string { return hexN(n, 2) }

func hexN(n, w int) string {
	s := strconv.FormatInt(int64(n), 16)
	for len(s) < w {
		s = "0" + s
	}
	return s
}

// formatFloatMode formats a float with an explicit conversion code.
func formatFloatMode(f float64, mode byte, prec int, alt bool) string {
	if math.IsNaN(f) {
		if mode == 'E' || mode == 'F' || mode == 'G' {
			return "NAN"
		}
		return "nan"
	}
	if math.IsInf(f, 0) {
		s := "inf"
		if mode == 'E' || mode == 'F' || mode == 'G' {
			s = "INF"
		}
		if f < 0 {
			return "-" + s
		}
		return s
	}
	switch mode {
	case 'f', 'F':
		s := strconv.FormatFloat(f, 'f', prec, 64)
		if alt && prec == 0 {
			s += "."
		}
		return s
	case 'e', 'E':
		s := strconv.FormatFloat(f, 'e', prec, 64)
		s = fixExponent(s)
		if mode == 'E' {
			s = strings.ToUpper(s)
		}
		return s
	case 'g', 'G':
		if prec == 0 {
			prec = 1
		}
		s := strconv.FormatFloat(f, 'g', prec, 64)
		s = fixExponent(s)
		if mode == 'G' {
			s = strings.ToUpper(s)
		}
		return s
	case '%':
		return strconv.FormatFloat(f*100, 'f', prec, 64) + "%"
	}
	return FloatRepr(f)
}

// fixExponent ensures the exponent has at least two digits.
func fixExponent(s string) string {
	i := strings.IndexAny(s, "eE")
	if i < 0 {
		return s
	}
	mant := s[:i]
	e := s[i : i+1]
	rest := s[i+1:]
	sign := ""
	if len(rest) > 0 && (rest[0] == '+' || rest[0] == '-') {
		sign = rest[:1]
		rest = rest[1:]
	}
	for len(rest) < 2 {
		rest = "0" + rest
	}
	return mant + e + sign + rest
}

// ---------------------------------------------------------------------------
// format spec mini-language

type formatSpec struct {
	fill       rune
	align      byte
	sign       byte
	altForm    bool
	zeroPad    bool
	width      int
	hasWidth   bool
	grouping   byte
	precision  int
	hasPrec    bool
	typ        byte
	coerceNeg0 bool
}

func parseFormatSpec(spec string) (*formatSpec, error) {
	s := &formatSpec{fill: ' ', precision: -1, width: -1}
	rs := []rune(spec)
	i := 0
	// fill and align
	if len(rs) >= 2 && isAlignChar(rs[1]) {
		s.fill = rs[0]
		s.align = byte(rs[1])
		i = 2
	} else if len(rs) >= 1 && isAlignChar(rs[0]) {
		s.align = byte(rs[0])
		i = 1
	}
	if i < len(rs) && (rs[i] == '+' || rs[i] == '-' || rs[i] == ' ') {
		s.sign = byte(rs[i])
		i++
	}
	if i < len(rs) && rs[i] == 'z' {
		s.coerceNeg0 = true
		i++
	}
	if i < len(rs) && rs[i] == '#' {
		s.altForm = true
		i++
	}
	if i < len(rs) && rs[i] == '0' {
		s.zeroPad = true
		if s.align == 0 {
			s.align = '='
			s.fill = '0'
		}
		i++
	}
	start := i
	for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
		i++
	}
	if i > start {
		w, err := strconv.Atoi(string(rs[start:i]))
		if err != nil {
			return nil, ValueErrorf("Invalid format specifier '%s'", spec)
		}
		s.width = w
		s.hasWidth = true
	}
	if i < len(rs) && (rs[i] == ',' || rs[i] == '_') {
		s.grouping = byte(rs[i])
		i++
	}
	if i < len(rs) && rs[i] == '.' {
		i++
		start = i
		for i < len(rs) && rs[i] >= '0' && rs[i] <= '9' {
			i++
		}
		if i == start {
			return nil, ValueErrorf("Format specifier missing precision")
		}
		p, _ := strconv.Atoi(string(rs[start:i]))
		s.precision = p
		s.hasPrec = true
	}
	if i < len(rs) && (rs[i] == ',' || rs[i] == '_') && s.grouping == 0 {
		s.grouping = byte(rs[i])
		i++
	}
	if i < len(rs) {
		s.typ = byte(rs[i])
		i++
	}
	if i != len(rs) {
		return nil, ValueErrorf("Invalid format specifier '%s'", spec)
	}
	return s, nil
}

func isAlignChar(r rune) bool {
	return r == '<' || r == '>' || r == '=' || r == '^'
}

// Format implements format(value, spec).
func Format(v Value, spec string) (string, error) {
	if obj, ok := v.(*Object); ok {
		if f, ok2 := obj.Attrs["__format__"]; ok2 {
			r, err := Call(f, []Value{NewStr(spec)}, nil)
			if err != nil {
				return "", err
			}
			s, ok3 := r.(*Str)
			if !ok3 {
				return "", TypeErrorf("__format__ must return a str, not %s", TypeName(r))
			}
			return s.s, nil
		}
	}
	sp, err := parseFormatSpec(spec)
	if err != nil {
		return "", err
	}
	switch t := v.(type) {
	case *Str:
		return formatStr(t.s, sp, spec)
	case *Int:
		return formatInt(t.i, sp, spec, false)
	case *boolVal:
		if sp.typ == 0 || sp.typ == 's' {
			s, _ := ToStr(v)
			return formatStr(s, sp, spec)
		}
		return formatInt(boolBig(t), sp, spec, false)
	case *Float:
		return formatFloat(t.f, sp, spec)
	}
	if sp.typ == 0 || sp.typ == 's' {
		s, err := ToStr(v)
		if err != nil {
			return "", err
		}
		if sp.typ == 's' {
			if _, ok := v.(*Str); !ok {
				return "", TypeErrorf("unsupported format string passed to %s.__format__", TypeName(v))
			}
		}
		if spec == "" {
			return s, nil
		}
		return formatStr(s, sp, spec)
	}
	return "", TypeErrorf("unsupported format string passed to %s.__format__", TypeName(v))
}

func pad(s string, sp *formatSpec, defaultAlign byte) string {
	if !sp.hasWidth {
		return s
	}
	n := len([]rune(s))
	if n >= sp.width {
		return s
	}
	align := sp.align
	if align == 0 {
		align = defaultAlign
	}
	fill := string(sp.fill)
	diff := sp.width - n
	switch align {
	case '<':
		return s + strings.Repeat(fill, diff)
	case '>':
		return strings.Repeat(fill, diff) + s
	case '^':
		left := diff / 2
		return strings.Repeat(fill, left) + s + strings.Repeat(fill, diff-left)
	case '=':
		sign := ""
		if len(s) > 0 && (s[0] == '-' || s[0] == '+' || s[0] == ' ') {
			sign = s[:1]
			s = s[1:]
		}
		return sign + strings.Repeat(fill, diff) + s
	}
	return s
}

func formatStr(s string, sp *formatSpec, spec string) (string, error) {
	if sp.typ != 0 && sp.typ != 's' {
		return "", ValueErrorf("Unknown format code '%c' for object of type 'str'", sp.typ)
	}
	if sp.sign != 0 {
		return "", ValueErrorf("Sign not allowed in string format specifier")
	}
	if sp.altForm {
		return "", ValueErrorf("Alternate form (#) not allowed in string format specifier")
	}
	if sp.grouping != 0 {
		return "", ValueErrorf("Cannot specify ',' with 's'.")
	}
	if sp.align == '=' {
		return "", ValueErrorf("'=' alignment not allowed in string format specifier")
	}
	if sp.hasPrec {
		rs := []rune(s)
		if sp.precision < len(rs) {
			s = string(rs[:sp.precision])
		}
	}
	return pad(s, sp, '<'), nil
}

func formatInt(i *big.Int, sp *formatSpec, spec string, fromFloat bool) (string, error) {
	typ := sp.typ
	if typ == 0 {
		typ = 'd'
	}
	switch typ {
	case 'b', 'o', 'x', 'X', 'd', 'n', 'c':
		if sp.hasPrec {
			return "", ValueErrorf("Precision not allowed in integer format specifier")
		}
	case 'e', 'E', 'f', 'F', 'g', 'G', '%':
		f, err := bigToFloat(i)
		if err != nil {
			return "", err
		}
		return formatFloat(f, sp, spec)
	default:
		return "", ValueErrorf("Unknown format code '%c' for object of type 'int'", typ)
	}
	if typ == 'c' {
		if sp.sign != 0 {
			return "", ValueErrorf("Sign not allowed with integer format specifier 'c'")
		}
		if !i.IsInt64() || i.Int64() < 0 || i.Int64() > 0x10FFFF {
			return "", OverflowErrorf("%%c arg not in range(0x110000)")
		}
		return pad(string(rune(i.Int64())), sp, '<'), nil
	}
	var digits string
	prefix := ""
	switch typ {
	case 'b':
		digits = absDigits(i, 2, false)
		if sp.altForm {
			prefix = "0b"
		}
	case 'o':
		digits = absDigits(i, 8, false)
		if sp.altForm {
			prefix = "0o"
		}
	case 'x':
		digits = absDigits(i, 16, false)
		if sp.altForm {
			prefix = "0x"
		}
	case 'X':
		digits = absDigits(i, 16, true)
		if sp.altForm {
			prefix = "0X"
		}
	default:
		var err error
		digits, err = intStr(new(big.Int).Abs(i))
		if err != nil {
			return "", err
		}
	}
	if sp.grouping != 0 {
		step := 3
		if typ != 'd' && typ != 'n' {
			step = 4
		}
		digits = groupDigits(digits, string(sp.grouping), step)
	}
	sign := ""
	switch {
	case i.Sign() < 0:
		sign = "-"
	case sp.sign == '+':
		sign = "+"
	case sp.sign == ' ':
		sign = " "
	}
	s := sign + prefix + digits
	if sp.align == '=' || (sp.zeroPad && sp.align == 0) {
		if sp.hasWidth && len([]rune(s)) < sp.width {
			fill := string(sp.fill)
			diff := sp.width - len([]rune(s))
			return sign + prefix + strings.Repeat(fill, diff) + digits, nil
		}
	}
	return pad(s, sp, '>'), nil
}

func groupDigits(digits, sep string, step int) string {
	n := len(digits)
	if n <= step {
		return digits
	}
	var parts []string
	for n > step {
		parts = append([]string{digits[n-step : n]}, parts...)
		n -= step
	}
	parts = append([]string{digits[:n]}, parts...)
	return strings.Join(parts, sep)
}

func formatFloat(f float64, sp *formatSpec, spec string) (string, error) {
	typ := sp.typ
	prec := sp.precision
	switch typ {
	case 'e', 'E', 'f', 'F', '%':
		if !sp.hasPrec {
			prec = 6
		}
	case 'g', 'G':
		if !sp.hasPrec {
			prec = 6
		}
		if prec == 0 {
			prec = 1
		}
	case 'n':
		typ = 'g'
		if !sp.hasPrec {
			prec = 6
		}
	case 0:
		// repr-like
	case 'd':
		return "", ValueErrorf("Unknown format code 'd' for object of type 'float'")
	default:
		return "", ValueErrorf("Unknown format code '%c' for object of type 'float'", typ)
	}
	var body string
	neg := f < 0 || (f == 0 && math.Signbit(f))
	af := math.Abs(f)
	if math.IsNaN(f) {
		neg = false
		af = f
	}
	switch typ {
	case 0:
		if sp.hasPrec {
			body = formatFloatMode(af, 'g', prec, sp.altForm)
		} else {
			body = FloatRepr(af)
			if math.IsInf(af, 0) || math.IsNaN(af) {
				body = formatFloatMode(af, 'f', 0, false)
			}
		}
	case '%':
		body = formatFloatMode(af, '%', prec, sp.altForm)
	default:
		body = formatFloatMode(af, typ, prec, sp.altForm)
	}
	if sp.grouping != 0 {
		body = groupFloat(body, string(sp.grouping))
	}
	sign := ""
	switch {
	case neg:
		sign = "-"
	case sp.sign == '+':
		sign = "+"
	case sp.sign == ' ':
		sign = " "
	}
	s := sign + body
	if sp.align == '=' || (sp.zeroPad && sp.align == 0) {
		if sp.hasWidth && len([]rune(s)) < sp.width {
			fill := string(sp.fill)
			diff := sp.width - len([]rune(s))
			return sign + strings.Repeat(fill, diff) + body, nil
		}
	}
	return pad(s, sp, '>'), nil
}

func groupFloat(s, sep string) string {
	intPart := s
	rest := ""
	if i := strings.IndexAny(s, ".eE%"); i >= 0 {
		intPart = s[:i]
		rest = s[i:]
	}
	return groupDigits(intPart, sep, 3) + rest
}

// ---------------------------------------------------------------------------
// str.format

func strDotFormat(format string, args []Value, kwargs []Keyword) (Value, error) {
	s, err := formatTemplate(format, args, kwargs, nil)
	if err != nil {
		return nil, err
	}
	return NewStr(s), nil
}

func strFormatMap(format string, mapping Value) (Value, error) {
	s, err := formatTemplate(format, nil, nil, mapping)
	if err != nil {
		return nil, err
	}
	return NewStr(s), nil
}

func formatTemplate(format string, args []Value, kwargs []Keyword, mapping Value) (string, error) {
	state := &formatState{}
	return formatTemplateState(format, args, kwargs, mapping, state)
}

// formatState carries the automatic field numbering across nested specs.
type formatState struct {
	auto       int
	autoUsed   bool
	manualUsed bool
}

func formatTemplateState(format string, args []Value, kwargs []Keyword,
	mapping Value, state *formatState) (string, error) {

	var out strings.Builder
	rs := []rune(format)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c == '}' {
			if i+1 < len(rs) && rs[i+1] == '}' {
				out.WriteByte('}')
				i++
				continue
			}
			return "", ValueErrorf("Single '}' encountered in format string")
		}
		if c != '{' {
			out.WriteRune(c)
			continue
		}
		if i+1 < len(rs) && rs[i+1] == '{' {
			out.WriteByte('{')
			i++
			continue
		}
		// find matching close brace
		depth := 1
		j := i + 1
		for ; j < len(rs); j++ {
			if rs[j] == '{' {
				depth++
			} else if rs[j] == '}' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(rs) {
			return "", ValueErrorf("Single '{' encountered in format string")
		}
		field := string(rs[i+1 : j])
		i = j
		name, conv, spec, err := splitField(field)
		if err != nil {
			return "", err
		}
		var v Value
		if name == "" {
			if state.manualUsed {
				return "", ValueErrorf("cannot switch from manual field specification to automatic field numbering")
			}
			state.autoUsed = true
			if state.auto >= len(args) {
				return "", IndexErrorf("Replacement index %d out of range for positional args tuple", state.auto)
			}
			v = args[state.auto]
			state.auto++
		} else {
			head, rest := splitFieldName(name)
			if isAllDigits(head) {
				if state.autoUsed {
					return "", ValueErrorf("cannot switch from automatic field numbering to manual field specification")
				}
				state.manualUsed = true
				idx, _ := strconv.Atoi(head)
				if idx >= len(args) {
					return "", IndexErrorf("Replacement index %d out of range for positional args tuple", idx)
				}
				v = args[idx]
			} else {
				found := false
				for _, kw := range kwargs {
					if kw.Name == head {
						v = kw.Value
						found = true
						break
					}
				}
				if !found && mapping != nil {
					mv, err := GetItem(mapping, NewStr(head))
					if err != nil {
						return "", err
					}
					v = mv
					found = true
				}
				if !found {
					return "", KeyErrorV(NewStr(head))
				}
			}
			v, err = resolveFieldPath(v, rest)
			if err != nil {
				return "", err
			}
		}
		// Nested replacements in the format spec are resolved after the
		// field itself, which matters for automatic numbering.
		if strings.ContainsRune(spec, '{') {
			spec, err = formatTemplateState(spec, args, kwargs, mapping, state)
			if err != nil {
				return "", err
			}
		}
		switch conv {
		case 0:
		case 's':
			str, err := ToStr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(str)
		case 'r':
			str, err := Repr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(str)
		case 'a':
			str, err := Repr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(asciiEscape(str))
		default:
			return "", ValueErrorf("Unknown conversion specifier %c", conv)
		}
		formatted, err := Format(v, spec)
		if err != nil {
			return "", err
		}
		out.WriteString(formatted)
	}
	return out.String(), nil
}

func splitField(field string) (name string, conv byte, spec string, err error) {
	// Scan for '!' or ':' outside of brackets.
	depth := 0
	rs := []rune(field)
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '[':
			depth++
		case ']':
			depth--
		case '!':
			if depth == 0 {
				if i+1 >= len(rs) {
					return "", 0, "", ValueErrorf("end of string while looking for conversion specifier")
				}
				conv = byte(rs[i+1])
				rest := string(rs[i+2:])
				if rest != "" {
					if !strings.HasPrefix(rest, ":") {
						return "", 0, "", ValueErrorf("expected ':' after conversion specifier")
					}
					spec = rest[1:]
				}
				return string(rs[:i]), conv, spec, nil
			}
		case ':':
			if depth == 0 {
				return string(rs[:i]), 0, string(rs[i+1:]), nil
			}
		}
	}
	return field, 0, "", nil
}

func splitFieldName(name string) (string, string) {
	for i := 0; i < len(name); i++ {
		if name[i] == '.' || name[i] == '[' {
			return name[:i], name[i:]
		}
	}
	return name, ""
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func resolveFieldPath(v Value, path string) (Value, error) {
	for path != "" {
		if path[0] == '.' {
			rest := path[1:]
			end := len(rest)
			for i := 0; i < len(rest); i++ {
				if rest[i] == '.' || rest[i] == '[' {
					end = i
					break
				}
			}
			attr := rest[:end]
			if attr == "" {
				return nil, ValueErrorf("Empty attribute in format string")
			}
			nv, err := GetAttr(v, attr)
			if err != nil {
				return nil, err
			}
			v = nv
			path = rest[end:]
			continue
		}
		if path[0] == '[' {
			end := strings.IndexByte(path, ']')
			if end < 0 {
				return nil, ValueErrorf("Missing ']' in format string")
			}
			key := path[1:end]
			var kv Value
			if isAllDigits(key) {
				n, _ := strconv.ParseInt(key, 10, 64)
				kv = NewInt(n)
			} else {
				kv = NewStr(key)
			}
			nv, err := GetItem(v, kv)
			if err != nil {
				return nil, err
			}
			v = nv
			path = path[end+1:]
			continue
		}
		return nil, ValueErrorf("Only '.' or '[' may follow ']' in format field specifier")
	}
	return v, nil
}
