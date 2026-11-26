package jinja

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

func itoa(i int) string { return strconv.Itoa(i) }

// formatFloatRepr is CPython's repr() of a float.
func formatFloatRepr(f float64) string {
	if math.IsNaN(f) {
		return "nan"
	}
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	sign := ""
	if f < 0 || (f == 0 && math.Signbit(f)) {
		sign = "-"
		f = -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expPart, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expPart)
	digits := strings.Replace(mantissa, ".", "", 1)
	// strip trailing zeros (shortest representation already, but be safe)
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		digits = "0"
	}
	decpt := exp + 1
	if digits == "0" {
		decpt = 1
	}
	var b strings.Builder
	b.WriteString(sign)
	if decpt > -4 && decpt <= 16 {
		switch {
		case decpt <= 0:
			b.WriteString("0.")
			b.WriteString(strings.Repeat("0", -decpt))
			b.WriteString(digits)
		case decpt >= len(digits):
			b.WriteString(digits)
			b.WriteString(strings.Repeat("0", decpt-len(digits)))
			b.WriteString(".0")
		default:
			b.WriteString(digits[:decpt])
			b.WriteString(".")
			b.WriteString(digits[decpt:])
		}
		return b.String()
	}
	b.WriteString(digits[:1])
	if len(digits) > 1 {
		b.WriteString(".")
		b.WriteString(digits[1:])
	}
	ex := decpt - 1
	if ex < 0 {
		b.WriteString("e-")
		ex = -ex
	} else {
		b.WriteString("e+")
	}
	s := itoa(ex)
	if len(s) < 2 {
		s = "0" + s
	}
	b.WriteString(s)
	return b.String()
}

func formatComplexRepr(c complex128) string {
	re, im := real(c), imag(c)
	imStr := formatFloatRepr(im)
	if im >= 0 && !strings.HasPrefix(imStr, "-") && !math.Signbit(im) {
		imStr = "+" + imStr
	}
	if re == 0 && !math.Signbit(re) {
		return strings.TrimPrefix(imStr, "+") + "j"
	}
	return "(" + formatFloatRepr(re) + imStr + "j)"
}

// reprStr is CPython's repr() of a str.
func reprStr(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, "\"") {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\\':
			b.WriteString("\\\\")
		case r == '\n':
			b.WriteString("\\n")
		case r == '\r':
			b.WriteString("\\r")
		case r == '\t':
			b.WriteString("\\t")
		case r < 0x20 || r == 0x7f:
			b.WriteString(fmt.Sprintf("\\x%02x", r))
		case r < 0x7f:
			b.WriteRune(r)
		case !isPrintableRune(r):
			switch {
			case r < 0x100:
				b.WriteString(fmt.Sprintf("\\x%02x", r))
			case r < 0x10000:
				b.WriteString(fmt.Sprintf("\\u%04x", r))
			default:
				b.WriteString(fmt.Sprintf("\\U%08x", r))
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// isPrintableRune mirrors str.isprintable for a single character.
func isPrintableRune(r rune) bool {
	if r == ' ' {
		return true
	}
	if unicode.IsSpace(r) {
		return false
	}
	switch {
	case unicode.Is(unicode.Cc, r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Cs, r),
		unicode.Is(unicode.Co, r), unicode.Is(unicode.Zl, r), unicode.Is(unicode.Zp, r),
		unicode.Is(unicode.Zs, r):
		return false
	}
	return unicode.IsGraphic(r) || unicode.IsLetter(r) || unicode.IsDigit(r) ||
		unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsMark(r)
}

func identityKey(v Value) string {
	return fmt.Sprintf("@%p", v)
}

// Repr is Python's repr().
func Repr(v Value) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case noneVal:
		return "None"
	case boolVal:
		if t {
			return "True"
		}
		return "False"
	case intVal:
		return t.i.String()
	case floatVal:
		return formatFloatRepr(float64(t))
	case complexVal:
		return formatComplexRepr(complex128(t))
	case strVal:
		if t.html {
			return "Markup(" + reprStr(t.s) + ")"
		}
		return reprStr(t.s)
	case *listVal:
		parts := make([]string, len(t.items))
		for i, item := range t.items {
			parts[i] = Repr(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *tupleVal:
		if len(t.items) == 0 {
			return "()"
		}
		parts := make([]string, len(t.items))
		for i, item := range t.items {
			parts[i] = Repr(item)
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case *Dict:
		parts := make([]string, 0, t.Len())
		for i, k := range t.keys {
			parts = append(parts, Repr(k)+": "+Repr(t.values[i]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *undefinedVal:
		return t.className()
	case *rangeVal:
		if t.step == 1 {
			return fmt.Sprintf("range(%d, %d)", t.start, t.stop)
		}
		return fmt.Sprintf("range(%d, %d, %d)", t.start, t.stop, t.step)
	case *macroVal:
		if t.name == "" {
			return "<Macro anonymous>"
		}
		return "<Macro " + reprStr(t.name) + ">"
	case *loopVal:
		n, err := t.length()
		if err != nil {
			return "<LoopContext>"
		}
		return fmt.Sprintf("<LoopContext %d/%d>", t.index0+1, n)
	case *nsVal:
		return "<Namespace " + Repr(t.attrs) + ">"
	case *moduleVal:
		if t.name == "" {
			return fmt.Sprintf("<TemplateModule memory:%p>", t)
		}
		return "<TemplateModule " + reprStr(t.name) + ">"
	case *selfRefVal:
		if t.ctx.name == "" {
			return "<TemplateReference None>"
		}
		return "<TemplateReference " + reprStr(t.ctx.name) + ">"
	case *viewVal:
		parts := make([]string, len(t.items))
		for i, item := range t.items {
			parts[i] = Repr(item)
		}
		return t.kind + "([" + strings.Join(parts, ", ") + "])"
	case *genVal:
		return fmt.Sprintf("<generator object %s at %p>", t.name, t)
	case *cyclerVal:
		return fmt.Sprintf("<jinja2.utils.Cycler object at %p>", t)
	case *joinerVal:
		return fmt.Sprintf("<jinja2.utils.Joiner object at %p>", t)
	case *blockRefVal:
		return fmt.Sprintf("<jinja2.runtime.BlockReference object at %p>", t)
	case *typeVal:
		return "<class '" + t.qualname + "'>"
	case *funcVal:
		if t.builtin {
			return fmt.Sprintf("<built-in function %s>", t.name)
		}
		return fmt.Sprintf("<function %s at %p>", t.name, t)
	case *boundMethod:
		return fmt.Sprintf("<built-in method %s of %s object at %p>", t.name, t.recv.typeName(), t)
	}
	return fmt.Sprintf("<object at %p>", v)
}

// ToString is Python's str().
func ToString(v Value) (string, error) {
	switch t := v.(type) {
	case strVal:
		return t.s, nil
	case intVal:
		if err := intDigitCheck(t.i); err != nil {
			return "", err
		}
		return t.i.String(), nil
	case *undefinedVal:
		return t.str()
	case *moduleVal:
		return t.body, nil
	case *blockRefVal:
		s, err := t.render()
		if err != nil {
			return "", err
		}
		return s, nil
	case *loopVal:
		return Repr(v), nil
	}
	return Repr(v), nil
}

func mustToString(v Value) string {
	s, err := ToString(v)
	if err != nil {
		return ""
	}
	return s
}
