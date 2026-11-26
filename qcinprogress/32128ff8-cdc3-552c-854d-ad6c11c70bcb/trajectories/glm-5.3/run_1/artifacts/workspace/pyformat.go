package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// strMod implements the % operator on a str value.
func strMod(s strT, value Value) (Value, *Error) {
	return pyPercentFormat(s, value)
}

// pyPercentFormat implements str and Markup % value.
func pyPercentFormat(fmt strT, value Value) (Value, *Error) {
	esc := fmt.esc
	out, err := percentFormat(fmt.s, value, esc)
	if err != nil {
		return nil, err
	}
	return strWrap(esc, out), nil
}

// percentFormat renders a printf-style template.
func percentFormat(format string, value Value, esc bool) (string, *Error) {
	var args []Value
	var mapping *Dict
	switch x := value.(type) {
	case tupleT:
		args = x.items
	case *Dict:
		// A mapping backs %(key)s conversions; a bare conversion
		// uses the mapping itself as its single value.
		mapping = x
		args = []Value{x}
	default:
		args = []Value{value}
	}
	argi := 0
	nextArg := func() (Value, *Error) {
		if argi >= len(args) {
			return nil, typeError("not enough arguments for format string")
		}
		v := args[argi]
		argi++
		return v, nil
	}
	var b strings.Builder
	i := 0
	for i < len(format) {
		c := format[i]
		if c != '%' {
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(format) {
			return "", valueError("incomplete format")
		}
		if format[i] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		// mapping key
		var key Value
		if format[i] == '(' {
			end := strings.IndexByte(format[i:], ')')
			if end < 0 {
				return "", valueError("incomplete format key")
			}
			name := format[i+1 : i+end]
			if mapping == nil {
				return "", typeError("format requires a mapping")
			}
			key = mkStr(name)
			i += end + 1
		}
		// flags
		flags := ""
		for i < len(format) && strings.IndexByte("-+ #0", format[i]) >= 0 {
			flags += string(format[i])
			i++
		}
		// width
		width := -1
		if i < len(format) && format[i] == '*' {
			v, err := nextArg()
			if err != nil {
				return "", err
			}
			n, err := indexArg(v)
			if err != nil {
				return "", err
			}
			width = int(n)
			i++
		} else {
			start := i
			for i < len(format) && format[i] >= '0' && format[i] <= '9' {
				i++
			}
			if i > start {
				width, _ = strconv.Atoi(format[start:i])
			}
		}
		// precision
		prec := -1
		if i < len(format) && format[i] == '.' {
			i++
			if i < len(format) && format[i] == '*' {
				v, err := nextArg()
				if err != nil {
					return "", err
				}
				n, err := indexArg(v)
				if err != nil {
					return "", err
				}
				prec = int(n)
				i++
			} else {
				start := i
				for i < len(format) && format[i] >= '0' && format[i] <= '9' {
					i++
				}
				if i > start {
					prec, _ = strconv.Atoi(format[start:i])
				}
			}
		}
		if i >= len(format) {
			return "", valueError("incomplete format")
		}
		conv := format[i]
		i++
		var arg Value
		if key != nil {
			v, ok := mapping.Get(key)
			if !ok {
				return "", keyErr(key)
			}
			arg = v
		} else {
			v, err := nextArg()
			if err != nil {
				return "", err
			}
			arg = v
		}
		s, err := percentConv(conv, arg, flags, width, prec, esc)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	if _, isTuple := value.(tupleT); isTuple && argi < len(args) {
		return "", typeError("not all arguments converted during string formatting")
	}
	return b.String(), nil
}

// percentConv renders one conversion.
func percentConv(conv byte, arg Value, flags string, width, prec int, esc bool) (string, *Error) {
	left := strings.Contains(flags, "-")
	plus := strings.Contains(flags, "+")
	space := strings.Contains(flags, " ")
	zero := strings.Contains(flags, "0")
	alt := strings.Contains(flags, "#")

	padNum := func(s string, neg bool) string {
		if zero && width > len([]rune(s)) && !left {
			sign := ""
			if neg || plus || space {
				if neg {
					sign = "-"
				} else if plus {
					sign = "+"
				} else {
					sign = " "
				}
			}
			body := s
			if sign != "" && len(body) > 0 && (body[0] == '-' || body[0] == '+' || body[0] == ' ') {
				body = body[1:]
			}
			padded := sign + strings.Repeat("0", width-len([]rune(s))) + body
			return padded
		}
		if neg && !strings.HasPrefix(s, "-") {
			s = "-" + s
		}
		if plus && !neg && !strings.HasPrefix(s, "+") {
			s = "+" + s
		} else if space && !plus && !neg && !strings.HasPrefix(s, " ") {
			s = " " + s
		}
		if width > len([]rune(s)) {
			if left {
				return s + strings.Repeat(" ", width-len([]rune(s)))
			}
			return strings.Repeat(" ", width-len([]rune(s))) + s
		}
		return s
	}

	switch conv {
	case 's', 'r', 'a':
		var s string
		switch conv {
		case 's':
			if esc {
				s = escapeHTML(softStrOf(arg))
			} else {
				s = strOf(arg)
			}
		case 'r':
			s = reprOf(arg)
			if esc {
				s = escapeHTML(s)
			}
		case 'a':
			s = asciiOf(arg)
			if esc {
				s = escapeHTML(s)
			}
		}
		if prec >= 0 {
			r := []rune(s)
			if prec < len(r) {
				s = string(r[:prec])
			}
		}
		if width > len([]rune(s)) {
			if left {
				s += strings.Repeat(" ", width-len([]rune(s)))
			} else {
				s = strings.Repeat(" ", width-len([]rune(s))) + s
			}
		}
		return s, nil
	case 'd', 'i', 'u':
		n, ok := asIntBig(arg)
		if !ok && esc {
			// a Markup format string converts the value like the
			// _MarkupEscapeHelper does through __int__
			iv, ierr := toIntValue(arg)
			if ierr != nil {
				return "", ierr
			}
			n, ok = asIntBig(iv)
		}
		if !ok {
			if _, isFloat := arg.(floatT); isFloat {
				return "", typeError("%%%c format: a real number is required, not %s", conv, TypeName(arg))
			}
			return "", typeError("%%%c format: a number is required, not %s", conv, TypeName(arg))
		}
		return padNum(n.String(), n.Sign() < 0), nil
	case 'o', 'x', 'X':
		n, ok := asIntBig(arg)
		if !ok && esc {
			// a Markup format string converts the value like the
			// _MarkupEscapeHelper does through __int__
			iv, ierr := toIntValue(arg)
			if ierr != nil {
				return "", ierr
			}
			n, ok = asIntBig(iv)
		}
		if !ok {
			return "", typeError("%%%c format: an integer is required, not %s", conv, TypeName(arg))
		}
		var s string
		neg := false
		m := n
		if n.Sign() < 0 {
			neg = true
			m = new(big.Int).Neg(n)
		}
		switch conv {
		case 'o':
			s = m.Text(8)
			if alt {
				s = "0" + s
			}
		case 'x':
			s = m.Text(16)
			if alt {
				s = "0x" + s
			}
		case 'X':
			s = strings.ToUpper(m.Text(16))
			if alt {
				s = "0X" + s
			}
		}
		return padNum(s, neg), nil
	case 'e', 'E', 'f', 'F', 'g', 'G':
		f, ok := asFloat(arg)
		if !ok {
			if n, isInt := asBig(arg); isInt {
				f, _ = bigToFloat(n)
			} else if esc {
				// a Markup format string converts the value like
				// the _MarkupEscapeHelper does through __float__
				fv, ferr := toFloatValue(arg)
				if ferr != nil {
					return "", ferr
				}
				f, ok = asFloat(fv)
				if !ok {
					return "", typeError("must be real number, not %s", TypeName(arg))
				}
			} else {
				return "", typeError("must be real number, not %s", TypeName(arg))
			}
		}
		return floatConv(conv, f, flags, width, prec, padNum)
	case 'c':
		switch x := arg.(type) {
		case strT:
			if len([]rune(x.s)) != 1 {
				return "", overflowError("%s", "%c arg not in range(0x110000)")
			}
			return x.s, nil
		default:
			n, ok := asBig(x)
			if !ok {
				return "", typeError("%%c requires int or char")
			}
			if !n.IsInt64() || n.Int64() < 0 || n.Int64() > 0x10ffff {
				return "", overflowError("%s", "%c arg not in range(0x110000)")
			}
			return string(rune(n.Int64())), nil
		}
	}
	return "", valueError("unsupported format character '%c'", conv)
}

// floatConv renders a float conversion of % formatting.
func floatConv(conv byte, f float64, flags string, width, prec int, padNum func(string, bool) string) (string, *Error) {
	alt := strings.Contains(flags, "#")
	if math.IsNaN(f) {
		return padNum("nan", false), nil
	}
	if math.IsInf(f, 1) {
		return padNum("inf", false), nil
	}
	if math.IsInf(f, -1) {
		return padNum("inf", true), nil
	}
	neg := math.Signbit(f)
	abs := math.Abs(f)
	var s string
	switch conv {
	case 'f', 'F':
		p := prec
		if p < 0 {
			p = 6
		}
		s = strconv.FormatFloat(abs, 'f', p, 64)
		if alt && p == 0 {
			s += "."
		}
	case 'e', 'E':
		p := prec
		if p < 0 {
			p = 6
		}
		s = fixExpCase(strconv.FormatFloat(abs, 'e', p, 64), conv == 'E')
	case 'g', 'G':
		p := prec
		if p < 0 {
			p = 6
		}
		if p == 0 {
			p = 1
		}
		s = pyGFormat(abs, p, conv == 'G')
	}
	if alt && (conv == 'g' || conv == 'G') {
		if !strings.ContainsAny(s, "eE.") {
			s += "."
		}
	}
	return padNum(s, neg), nil
}

// fixExpCase adjusts the exponent marker of Go's e format.
func fixExpCase(s string, upper bool) string {
	if upper {
		return strings.Replace(s, "e", "E", 1)
	}
	return s
}

// pyGFormat implements Python's %g conversion.
func pyGFormat(f float64, prec int, upper bool) string {
	// determine the exponent from the e-format representation
	es := strconv.FormatFloat(f, 'e', prec-1, 64)
	epos := strings.IndexByte(es, 'e')
	exp, _ := strconv.Atoi(es[epos+1:])
	if exp < -4 || exp >= prec {
		s := fixExpCase(strconv.FormatFloat(f, 'e', prec-1, 64), upper)
		return stripTrailingZerosExp(s)
	}
	s := strconv.FormatFloat(f, 'f', prec-1-exp, 64)
	s = stripTrailingZeros(s)
	return s
}

func stripTrailingZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func stripTrailingZerosExp(s string) string {
	i := strings.IndexAny(s, "eE")
	if i < 0 {
		return stripTrailingZeros(s)
	}
	return stripTrailingZeros(s[:i]) + s[i:]
}

// softStrOf converts a value to str without Markup unwrapping.
func softStrOf(v Value) string {
	return strOf(v)
}

// asciiOf implements Python's ascii().
func asciiOf(v Value) string {
	s := reprOf(v)
	var b strings.Builder
	for _, c := range s {
		if c < 128 {
			b.WriteRune(c)
			continue
		}
		if c < 0x100 {
			b.WriteString("\\x" + hex2(byte(c)))
		} else if c < 0x10000 {
			b.WriteString("\\u" + hex4(c))
		} else {
			b.WriteString("\\U" + hex8(c))
		}
	}
	return b.String()
}
