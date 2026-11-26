package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

func strconvParseFloat(s string) (float64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, valueErrorf("could not convert string to float: %s", reprStr(s))
	}
	return f, nil
}

func formatFloatFixed(f float64, n int) string {
	if n >= 0 {
		return strconv.FormatFloat(f, 'f', n, 64)
	}
	p := math.Pow(10, float64(-n))
	return strconv.FormatFloat(math.RoundToEven(f/p)*p, 'f', -1, 64)
}

// escapeString is markupsafe's escaping of a plain string.
func escapeString(s string) string {
	if !strings.ContainsAny(s, "&<>'\"") {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '\'':
			b.WriteString("&#39;")
		case '"':
			b.WriteString("&#34;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// escapeValue is markupsafe.escape.
func escapeValue(v Value) (Value, error) {
	if s, ok := v.(strVal); ok {
		if s.html {
			return s, nil
		}
		return Markup(escapeString(s.s)), nil
	}
	if u, ok := v.(*undefinedVal); ok {
		s, err := u.str()
		if err != nil {
			return nil, err
		}
		if u.kind == ChainableUndefined {
			return Markup(s), nil
		}
		return Markup(escapeString(s)), nil
	}
	if m, ok := v.(*moduleVal); ok {
		return Markup(m.body), nil
	}
	if b, ok := v.(*blockRefVal); ok {
		s, err := b.render()
		if err != nil {
			return nil, err
		}
		return Markup(s), nil
	}
	s, err := ToString(v)
	if err != nil {
		return nil, err
	}
	return Markup(escapeString(s)), nil
}

type convSpec struct {
	key       string
	hasKey    bool
	flagMinus bool
	flagPlus  bool
	flagSpace bool
	flagHash  bool
	flagZero  bool
	width     int
	hasWidth  bool
	prec      int
	hasPrec   bool
	verb      byte
}

// formatPercent implements str.__mod__ / Markup.__mod__.
func formatPercent(f strVal, args Value) (Value, error) {
	var list []Value
	mapping, isMapping := args.(*Dict)
	if t, ok := args.(*tupleVal); ok {
		list = t.items
	} else {
		list = []Value{args}
	}
	argIdx := 0
	var b strings.Builder
	s := f.s
	i := 0
	for i < len(s) {
		c := s[i]
		if c != '%' {
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(s) {
			return nil, valueErrorf("incomplete format")
		}
		if s[i] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		spec := convSpec{}
		if s[i] == '(' {
			depth := 1
			j := i + 1
			for j < len(s) && depth > 0 {
				switch s[j] {
				case '(':
					depth++
				case ')':
					depth--
				}
				j++
			}
			if depth != 0 {
				return nil, valueErrorf("incomplete format key")
			}
			spec.key = s[i+1 : j-1]
			spec.hasKey = true
			i = j
		}
	flags:
		for i < len(s) {
			switch s[i] {
			case '-':
				spec.flagMinus = true
			case '+':
				spec.flagPlus = true
			case ' ':
				spec.flagSpace = true
			case '#':
				spec.flagHash = true
			case '0':
				spec.flagZero = true
			default:
				break flags
			}
			i++
		}
		if i < len(s) && s[i] == '*' {
			v, err := nextPercentArg(list, &argIdx)
			if err != nil {
				return nil, err
			}
			n, err := pyIndex(v, "str")
			if err != nil {
				return nil, typeErrorf("* wants int")
			}
			spec.width, spec.hasWidth = n, true
			i++
		} else {
			start := i
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
			if i > start {
				n, _ := strconv.Atoi(s[start:i])
				spec.width, spec.hasWidth = n, true
			}
		}
		if i < len(s) && s[i] == '.' {
			i++
			if i < len(s) && s[i] == '*' {
				v, err := nextPercentArg(list, &argIdx)
				if err != nil {
					return nil, err
				}
				n, err := pyIndex(v, "str")
				if err != nil {
					return nil, typeErrorf("* wants int")
				}
				spec.prec, spec.hasPrec = n, true
				i++
			} else {
				start := i
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					i++
				}
				n := 0
				if i > start {
					n, _ = strconv.Atoi(s[start:i])
				}
				spec.prec, spec.hasPrec = n, true
			}
		}
		for i < len(s) && (s[i] == 'l' || s[i] == 'h' || s[i] == 'L') {
			i++
		}
		if i >= len(s) {
			return nil, valueErrorf("incomplete format")
		}
		spec.verb = s[i]
		i++

		var arg Value
		if spec.hasKey {
			if !isMapping {
				return nil, typeErrorf("format requires a mapping")
			}
			v, ok := mapping.getStr(spec.key)
			if !ok {
				return nil, keyErrorf("%s", reprStr(spec.key))
			}
			arg = v
		} else if spec.verb != '%' {
			v, err := nextPercentArg(list, &argIdx)
			if err != nil {
				return nil, err
			}
			arg = v
		}
		if f.html {
			esc, err := escapeValue(arg)
			if err != nil {
				return nil, err
			}
			arg = esc
		}
		out, err := applyPercentSpec(spec, arg)
		if err != nil {
			return nil, err
		}
		b.WriteString(out)
	}
	if !percentArgsConsumed(isMapping, list, argIdx) {
		return nil, typeErrorf("not all arguments converted during string formatting")
	}
	if f.html {
		return Markup(b.String()), nil
	}
	return Str(b.String()), nil
}

func percentArgsConsumed(isMapping bool, list []Value, argIdx int) bool {
	if isMapping {
		return true
	}
	return argIdx >= len(list)
}

func nextPercentArg(list []Value, idx *int) (Value, error) {
	if *idx >= len(list) {
		return nil, typeErrorf("not enough arguments for format string")
	}
	v := list[*idx]
	*idx++
	return v, nil
}

func applyPercentSpec(spec convSpec, arg Value) (string, error) {
	var body string
	var sign string
	numeric := false
	switch spec.verb {
	case 's':
		s, err := ToString(arg)
		if err != nil {
			return "", err
		}
		body = s
		if spec.hasPrec {
			body = truncateRunes(body, spec.prec)
		}
	case 'r':
		body = Repr(arg)
		if spec.hasPrec {
			body = truncateRunes(body, spec.prec)
		}
	case 'a':
		body = asciiRepr(Repr(arg))
		if spec.hasPrec {
			body = truncateRunes(body, spec.prec)
		}
	case 'd', 'i', 'u':
		i, err := percentInt(arg, spec.verb)
		if err != nil {
			return "", err
		}
		numeric = true
		if i.Sign() < 0 {
			sign = "-"
		}
		body = new(big.Int).Abs(i).String()
	case 'x', 'X', 'o', 'b':
		i, err := percentIntStrict(arg, spec.verb)
		if err != nil {
			return "", err
		}
		numeric = true
		if i.Sign() < 0 {
			sign = "-"
		}
		abs := new(big.Int).Abs(i)
		switch spec.verb {
		case 'x':
			body = abs.Text(16)
			if spec.flagHash {
				body = "0x" + body
			}
		case 'X':
			body = strings.ToUpper(abs.Text(16))
			if spec.flagHash {
				body = "0X" + body
			}
		case 'o':
			body = abs.Text(8)
			if spec.flagHash {
				body = "0o" + body
			}
		case 'b':
			body = abs.Text(2)
			if spec.flagHash {
				body = "0b" + body
			}
		}
	case 'e', 'E', 'f', 'F', 'g', 'G':
		fl, err := percentFloat(arg)
		if err != nil {
			return "", err
		}
		numeric = true
		if fl < 0 || (fl == 0 && math.Signbit(fl)) {
			sign = "-"
			fl = -fl
		}
		prec := 6
		if spec.hasPrec {
			prec = spec.prec
		}
		body = formatFloatVerb(fl, spec.verb, prec, spec.flagHash)
	case 'c':
		switch t := arg.(type) {
		case strVal:
			r := []rune(t.s)
			if len(r) != 1 {
				return "", typeErrorf("%%c requires int or char")
			}
			body = t.s
		default:
			i, err := percentIntStrict(arg, 'c')
			if err != nil {
				return "", typeErrorf("%%c requires int or char")
			}
			if !i.IsInt64() || i.Int64() < 0 || i.Int64() > 0x10FFFF {
				return "", overflowErrorf("%%c arg not in range(0x110000)")
			}
			body = string(rune(i.Int64()))
		}
	default:
		return "", valueErrorf("unsupported format character '%c' (0x%x) at index %d", spec.verb, spec.verb, 0)
	}
	if numeric {
		if sign == "" {
			if spec.flagPlus {
				sign = "+"
			} else if spec.flagSpace {
				sign = " "
			}
		}
	}
	if spec.hasWidth {
		width := spec.width
		if spec.flagMinus {
			return padRight(sign+body, width), nil
		}
		if spec.flagZero && numeric {
			n := width - len([]rune(sign+body))
			if n > 0 {
				return sign + strings.Repeat("0", n) + body, nil
			}
			return sign + body, nil
		}
		return padLeft(sign+body, width), nil
	}
	return sign + body, nil
}

func padLeft(s string, width int) string {
	n := width - len([]rune(s))
	if n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

func padRight(s string, width int) string {
	n := width - len([]rune(s))
	if n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func asciiRepr(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x80 {
			b.WriteRune(r)
		} else if r < 0x10000 {
			b.WriteString("\\u" + leftPad(strconv.FormatInt(int64(r), 16), 4))
		} else {
			b.WriteString("\\U" + leftPad(strconv.FormatInt(int64(r), 16), 8))
		}
	}
	return b.String()
}

func leftPad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	return s
}

func percentInt(v Value, verb byte) (*big.Int, error) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	case intVal:
		return t.i, nil
	case floatVal:
		f := float64(t)
		if math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, overflowErrorf("cannot convert float infinity to integer")
		}
		bi, _ := big.NewFloat(math.Trunc(f)).Int(nil)
		return bi, nil
	case *undefinedVal:
		return nil, t.fail()
	}
	return nil, typeErrorf("%%%c format: a real number is required, not %s", verb, TypeName(v))
}

func percentIntStrict(v Value, verb byte) (*big.Int, error) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	case intVal:
		return t.i, nil
	case *undefinedVal:
		return nil, t.fail()
	}
	return nil, typeErrorf("%%%c format: an integer is required, not %s", verb, TypeName(v))
}

func percentFloat(v Value) (float64, error) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return 1, nil
		}
		return 0, nil
	case intVal:
		return bigToFloat(t.i)
	case floatVal:
		return float64(t), nil
	case *undefinedVal:
		return 0, t.fail()
	}
	return 0, typeErrorf("must be real number, not %s", TypeName(v))
}

func formatFloatVerb(f float64, verb byte, prec int, alt bool) string {
	if math.IsInf(f, 0) {
		if verb == 'E' || verb == 'G' || verb == 'F' {
			return "INF"
		}
		return "inf"
	}
	if math.IsNaN(f) {
		if verb == 'E' || verb == 'G' || verb == 'F' {
			return "NAN"
		}
		return "nan"
	}
	switch verb {
	case 'f', 'F':
		s := strconv.FormatFloat(f, 'f', prec, 64)
		if alt && prec == 0 {
			s += "."
		}
		return s
	case 'e', 'E':
		s := strconv.FormatFloat(f, 'e', prec, 64)
		s = fixExponent(s)
		if verb == 'E' {
			s = strings.ToUpper(s)
		}
		if alt && prec == 0 {
			s = strings.Replace(s, "e", ".e", 1)
		}
		return s
	case 'g', 'G':
		if prec == 0 {
			prec = 1
		}
		s := formatGeneral(f, prec, alt)
		if verb == 'G' {
			s = strings.ToUpper(s)
		}
		return s
	}
	return strconv.FormatFloat(f, 'f', prec, 64)
}

// fixExponent makes Go's exponent at least two digits, as Python does.
func fixExponent(s string) string {
	idx := strings.IndexAny(s, "eE")
	if idx < 0 {
		return s
	}
	mant, exp := s[:idx], s[idx+1:]
	sign := "+"
	if exp[0] == '+' || exp[0] == '-' {
		sign = string(exp[0])
		exp = exp[1:]
	}
	for len(exp) < 2 {
		exp = "0" + exp
	}
	return mant + "e" + sign + exp
}

func formatGeneral(f float64, prec int, alt bool) string {
	if f == 0 {
		if alt {
			return "0." + strings.Repeat("0", prec-1)
		}
		return "0"
	}
	exp := int(math.Floor(math.Log10(math.Abs(f))))
	// Refine exponent using the rounded representation.
	rounded, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'e', prec-1, 64), 64)
	if rounded != 0 {
		exp = int(math.Floor(math.Log10(math.Abs(rounded))))
	}
	if exp < -4 || exp >= prec {
		s := strconv.FormatFloat(f, 'e', prec-1, 64)
		if !alt {
			s = trimTrailingZerosExp(s)
		}
		return fixExponent(s)
	}
	s := strconv.FormatFloat(f, 'f', prec-1-exp, 64)
	if !alt {
		s = trimTrailingZerosFixed(s)
	}
	return s
}

func trimTrailingZerosFixed(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func trimTrailingZerosExp(s string) string {
	idx := strings.IndexAny(s, "eE")
	if idx < 0 {
		return trimTrailingZerosFixed(s)
	}
	return trimTrailingZerosFixed(s[:idx]) + s[idx:]
}
