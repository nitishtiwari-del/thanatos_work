// repr() and str() following CPython 3.12.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

const maxIntStrDigits = 4300

// Repr returns Python's repr() of a value.
func Repr(v Value) (string, error) {
	switch t := v.(type) {
	case *noneType:
		return "None", nil
	case *notImplementedType:
		return "NotImplemented", nil
	case *ellipsisType:
		return "Ellipsis", nil
	case *boolVal:
		if t.b {
			return "True", nil
		}
		return "False", nil
	case *Int:
		return intStr(t.i)
	case *Float:
		return FloatRepr(t.f), nil
	case *Complex:
		return complexRepr(t), nil
	case *Str:
		if t.cls == MarkupType {
			return "s'" + t.s + "'", nil
		}
		return StrRepr(t.s), nil
	case *Bytes:
		if t.cls == ByteArrayType {
			return "bytearray(" + bytesRepr(t.b) + ")", nil
		}
		return bytesRepr(t.b), nil
	case *List:
		parts := make([]string, 0, len(t.items))
		for _, it := range t.items {
			s, err := Repr(it)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case *Tuple:
		parts := make([]string, 0, len(t.items))
		for _, it := range t.items {
			s, err := Repr(it)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)", nil
		}
		return "(" + strings.Join(parts, ", ") + ")", nil
	case *Dict:
		var entries []dentry
		if t.IsScope() {
			for _, k := range t.ScopeKeys() {
				v, _, _ := t.GetItem(k)
				if v == nil {
					if sv, ok := t.ScopeGet(mustStr(k)); ok {
						v = sv
					}
				}
				entries = append(entries, dentry{key: k, val: v})
			}
		} else {
			entries = t.entries
		}
		parts := make([]string, 0, len(entries))
		for _, e := range entries {
			ks, err := Repr(e.key)
			if err != nil {
				return "", err
			}
			vs, err := Repr(e.val)
			if err != nil {
				return "", err
			}
			parts = append(parts, ks+": "+vs)
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	case *Set:
		items := t.List()
		parts := make([]string, 0, len(items))
		for _, it := range items {
			s, err := Repr(it)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		if t.frozen {
			if len(parts) == 0 {
				return "frozenset()", nil
			}
			return "frozenset({" + strings.Join(parts, ", ") + "})", nil
		}
		if len(parts) == 0 {
			return "set()", nil
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	case *Range:
		if t.step.Cmp(big.NewInt(1)) == 0 {
			return "range(" + t.start.String() + ", " + t.stop.String() + ")", nil
		}
		return "range(" + t.start.String() + ", " + t.stop.String() + ", " + t.step.String() + ")", nil
	case *Slice:
		a, err := Repr(t.start)
		if err != nil {
			return "", err
		}
		b, err := Repr(t.stop)
		if err != nil {
			return "", err
		}
		c, err := Repr(t.step)
		if err != nil {
			return "", err
		}
		return "slice(" + a + ", " + b + ", " + c + ")", nil
	case *Type:
		return t.PyRepr(), nil
	case *Func:
		if t.Builtin {
			if t.Self != nil {
				return fmt.Sprintf("<built-in method %s of %s object at 0x%x>",
					t.Name, TypeName(t.Self), ID(t.Self)), nil
			}
			return fmt.Sprintf("<built-in function %s>", t.Name), nil
		}
		return fmt.Sprintf("<function %s at 0x%x>", t.Name, ID(v)), nil
	case *Iterator:
		if t.name == "generator" {
			return fmt.Sprintf("<generator object <genexpr> at 0x%x>", ID(v)), nil
		}
		return fmt.Sprintf("<%s object at 0x%x>", t.name, ID(v)), nil
	case *DictView:
		items := t.list()
		parts := make([]string, 0, len(items))
		for _, it := range items {
			s, err := Repr(it)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return t.typeName() + "([" + strings.Join(parts, ", ") + "])", nil
	case *Marker:
		return "<" + t.Name + ">", nil
	case *Exc:
		return excRepr(t)
	case *Object:
		if t.Repr != nil {
			return t.Repr()
		}
		return fmt.Sprintf("<%s object at 0x%x>", t.Class, ID(v)), nil
	case HostObject:
		return t.PyRepr(), nil
	}
	return fmt.Sprintf("<object at 0x%x>", ID(v)), nil
}

func mustStr(v Value) string {
	if s, ok := v.(*Str); ok {
		return s.s
	}
	s, _ := ToStr(v)
	return s
}

// Str returns Python's str() of a value.
func ToStr(v Value) (string, error) {
	switch t := v.(type) {
	case *Str:
		return t.s, nil
	case *Exc:
		return t.StrText(), nil
	case *Object:
		if t.Str != nil {
			return t.Str()
		}
		if t.Repr != nil {
			return t.Repr()
		}
		return fmt.Sprintf("<%s object at 0x%x>", t.Class, ID(v)), nil
	}
	return Repr(v)
}

func intStr(i *big.Int) (string, error) {
	s := i.String()
	n := len(s)
	if i.Sign() < 0 {
		n--
	}
	if n > maxIntStrDigits {
		return "", ValueErrorf("Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", maxIntStrDigits)
	}
	return s, nil
}

// StrRepr returns Python's repr() of a string.
func StrRepr(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, "\"") {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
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
		case !unicode.IsPrint(r):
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

func bytesRepr(bs []byte) string {
	quote := byte('\'')
	if bytesContains(bs, '\'') && !bytesContains(bs, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteString("b")
	b.WriteByte(quote)
	for _, c := range bs {
		switch {
		case c == quote || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString("\\n")
		case c == '\r':
			b.WriteString("\\r")
		case c == '\t':
			b.WriteString("\\t")
		case c < 0x20 || c >= 0x7f:
			b.WriteString(fmt.Sprintf("\\x%02x", c))
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func bytesContains(bs []byte, c byte) bool {
	for _, x := range bs {
		if x == c {
			return true
		}
	}
	return false
}

// FloatRepr returns Python's repr() of a float.
func FloatRepr(f float64) string {
	if math.IsNaN(f) {
		return "nan"
	}
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	digits, decpt, neg := shortestDigits(f)
	return formatShort(digits, decpt, neg, false)
}

// shortestDigits returns the shortest round-tripping decimal digits of f,
// the decimal point position and the sign.
func shortestDigits(f float64) (string, int, bool) {
	neg := false
	if f < 0 || (f == 0 && math.Signbit(f)) {
		neg = true
		f = -f
	}
	if f == 0 {
		return "0", 1, neg
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	// s looks like "d.dddde±dd"
	ePos := strings.IndexByte(s, 'e')
	mant := s[:ePos]
	exp, _ := strconv.Atoi(s[ePos+1:])
	mant = strings.Replace(mant, ".", "", 1)
	// Strip trailing zeros.
	mant = strings.TrimRight(mant, "0")
	if mant == "" {
		mant = "0"
	}
	return mant, exp + 1, neg
}

// formatShort renders digits/decpt using Python's repr rules.
func formatShort(digits string, decpt int, neg bool, forceExp bool) string {
	useExp := forceExp || decpt <= -4 || decpt > 16
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if useExp {
		b.WriteByte(digits[0])
		if len(digits) > 1 {
			b.WriteByte('.')
			b.WriteString(digits[1:])
		}
		e := decpt - 1
		if e < 0 {
			b.WriteString(fmt.Sprintf("e-%02d", -e))
		} else {
			b.WriteString(fmt.Sprintf("e+%02d", e))
		}
		return b.String()
	}
	if decpt <= 0 {
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", -decpt))
		b.WriteString(digits)
	} else if decpt >= len(digits) {
		b.WriteString(digits)
		b.WriteString(strings.Repeat("0", decpt-len(digits)))
		b.WriteString(".0")
	} else {
		b.WriteString(digits[:decpt])
		b.WriteByte('.')
		b.WriteString(digits[decpt:])
	}
	return b.String()
}

func complexRepr(c *Complex) string {
	if c.re == 0 && !math.Signbit(c.re) {
		return FloatRepr(c.im) + "j"
	}
	im := FloatRepr(c.im)
	if !strings.HasPrefix(im, "-") {
		im = "+" + im
	}
	return "(" + FloatRepr(c.re) + im + "j)"
}
