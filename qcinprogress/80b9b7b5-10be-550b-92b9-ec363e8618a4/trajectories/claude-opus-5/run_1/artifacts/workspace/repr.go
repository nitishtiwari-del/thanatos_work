package yaml

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// maxStrDigits is sys.get_int_max_str_digits().
const maxStrDigits = 4300

// Repr renders v as Python 3.12's repr() does. It handles the Go values that stand for Python values
// and *Token, *Event and *Node. The error is the exception repr() raises, as for an int of more than
// 4300 decimal digits.
func Repr(v any) (text string, err error) {
	defer catch(&err)
	var b strings.Builder
	writeRepr(&b, v, map[any]bool{})
	return b.String(), nil
}

// mustRepr is repr(v) where the caller knows no exception can escape, as in a
// message the library itself builds.
func mustRepr(v any) string {
	var b strings.Builder
	writeRepr(&b, v, map[any]bool{})
	return b.String()
}

// writeRepr appends repr(v). seen holds the containers whose repr is in
// progress, which is how Python keeps a recursive value from recursing.
func writeRepr(b *strings.Builder, v any, seen map[any]bool) {
	switch t := v.(type) {
	case nil:
		b.WriteString("None")
	case bool:
		if t {
			b.WriteString("True")
		} else {
			b.WriteString("False")
		}
	case string:
		b.WriteString(reprStr(t))
	case *big.Int:
		b.WriteString(reprInt(t))
	case float64:
		b.WriteString(reprFloat(t))
	case []byte:
		b.WriteString(reprBytes(t))
	case *Complex:
		b.WriteString(reprComplex(t))
	case *List:
		if seen[v] {
			b.WriteString("[...]")
			return
		}
		seen[v] = true
		b.WriteByte('[')
		for i, item := range t.Items {
			if i > 0 {
				b.WriteString(", ")
			}
			writeRepr(b, item, seen)
		}
		b.WriteByte(']')
		delete(seen, v)
	case *Tuple:
		if seen[v] {
			b.WriteString("(...)")
			return
		}
		seen[v] = true
		b.WriteByte('(')
		for i, item := range t.Items {
			if i > 0 {
				b.WriteString(", ")
			}
			writeRepr(b, item, seen)
		}
		if len(t.Items) == 1 {
			b.WriteByte(',')
		}
		b.WriteByte(')')
		delete(seen, v)
	case *Dict:
		if seen[v] {
			b.WriteString("{...}")
			return
		}
		seen[v] = true
		b.WriteByte('{')
		for i, key := range t.keys {
			if i > 0 {
				b.WriteString(", ")
			}
			writeRepr(b, key, seen)
			b.WriteString(": ")
			writeRepr(b, t.vals[i], seen)
		}
		b.WriteByte('}')
		delete(seen, v)
	case *PySet:
		if seen[v] {
			b.WriteString("set(...)")
			return
		}
		if t.Len() == 0 {
			b.WriteString("set()")
			return
		}
		seen[v] = true
		b.WriteByte('{')
		for i, item := range t.Items() {
			if i > 0 {
				b.WriteString(", ")
			}
			writeRepr(b, item, seen)
		}
		b.WriteByte('}')
		delete(seen, v)
	case *Date:
		fmt.Fprintf(b, "datetime.date(%d, %d, %d)", t.Year, t.Month, t.Day)
	case *DateTime:
		var args string
		switch {
		case t.Microsecond != 0:
			args = fmt.Sprintf("%d, %d, %d, %d, %d, %d, %d",
				t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second, t.Microsecond)
		case t.Second != 0:
			args = fmt.Sprintf("%d, %d, %d, %d, %d, %d",
				t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second)
		default:
			args = fmt.Sprintf("%d, %d, %d, %d, %d", t.Year, t.Month, t.Day, t.Hour, t.Minute)
		}
		if t.TZ != nil {
			args += ", tzinfo=" + reprTimezone(t.TZ)
		}
		b.WriteString("datetime.datetime(" + args + ")")
	case *Timezone:
		b.WriteString(reprTimezone(t))
	case *Token:
		b.WriteString(t.repr())
	case *Event:
		b.WriteString(t.repr())
	case *Node:
		writeNodeRepr(b, t, seen)
	default:
		raise(typeError("cannot represent %T", v))
	}
}

func reprTimezone(tz *Timezone) string {
	if tz.OffsetMicroseconds == 0 {
		return "datetime.timezone.utc"
	}
	return "datetime.timezone(" + reprTimedelta(tz.OffsetMicroseconds) + ")"
}

// reprTimedelta is repr(datetime.timedelta(microseconds=n)), whose arguments are
// the normalised days, seconds and microseconds, with the zero ones left out.
func reprTimedelta(micros int64) string {
	days := micros / 86400000000
	rest := micros % 86400000000
	if rest < 0 {
		days--
		rest += 86400000000
	}
	seconds := rest / 1000000
	micro := rest % 1000000
	var args []string
	if days != 0 {
		args = append(args, fmt.Sprintf("days=%d", days))
	}
	if seconds != 0 {
		args = append(args, fmt.Sprintf("seconds=%d", seconds))
	}
	if micro != 0 {
		args = append(args, fmt.Sprintf("microseconds=%d", micro))
	}
	if len(args) == 0 {
		args = append(args, "0")
	}
	return "datetime.timedelta(" + strings.Join(args, ", ") + ")"
}

func reprInt(i *big.Int) string {
	s := i.String()
	digits := len(s)
	if i.Sign() < 0 {
		digits--
	}
	if digits > maxStrDigits {
		raise(valueError("Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", maxStrDigits))
	}
	return s
}

// reprFloat is repr(float): the shortest digit string that reads back as this
// value, in exponential notation when the decimal point lies outside the range
// repr() keeps it in.
func reprFloat(f float64) string { return formatFloat(f, true) }

// formatFloat is PyOS_double_to_string in repr mode; addDot0 is the flag
// Py_DTSF_ADD_DOT_0, which repr() passes and a complex's parts do not.
func formatFloat(f float64, addDot0 bool) string {
	switch {
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case math.IsNaN(f):
		return "nan"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	shortest := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expText, _ := strings.Cut(shortest, "e")
	exp, _ := strconv.Atoi(expText)
	digits := strings.Replace(mantissa, ".", "", 1)
	decpt := exp + 1
	if decpt <= -4 || decpt > 16 {
		out := digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		esign := "+"
		if decpt-1 < 0 {
			esign = "-"
		}
		e := decpt - 1
		if e < 0 {
			e = -e
		}
		return fmt.Sprintf("%s%se%s%02d", sign, out, esign, e)
	}
	switch {
	case decpt <= 0:
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		whole := sign + digits + strings.Repeat("0", decpt-len(digits))
		if addDot0 {
			whole += ".0"
		}
		return whole
	default:
		return sign + digits[:decpt] + "." + digits[decpt:]
	}
}

// reprComplex is repr(complex), whose parts carry no trailing '.0' and whose
// imaginary part always carries its sign.
func reprComplex(c *Complex) string {
	if c.Real == 0 && !math.Signbit(c.Real) {
		return formatFloat(c.Imag, false) + "j"
	}
	im := formatFloat(c.Imag, false)
	if !strings.HasPrefix(im, "-") {
		im = "+" + im
	}
	return "(" + formatFloat(c.Real, false) + im + "j)"
}

func reprStr(s string) string {
	rs := pyRunes(s)
	squote, dquote := false, false
	for _, r := range rs {
		switch r {
		case '\'':
			squote = true
		case '"':
			dquote = true
		}
	}
	quote := byte('\'')
	if squote && !dquote {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range rs {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(r))
		case r == '\t':
			b.WriteString("\\t")
		case r == '\n':
			b.WriteString("\\n")
		case r == '\r':
			b.WriteString("\\r")
		case r < 0x20 || r == 0x7F:
			fmt.Fprintf(&b, "\\x%02x", r)
		case r < 0x7F:
			b.WriteByte(byte(r))
		case pyIsPrintable(r):
			appendRune(&b, r)
		case r <= 0xFF:
			fmt.Fprintf(&b, "\\x%02x", r)
		case r <= 0xFFFF:
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			fmt.Fprintf(&b, "\\U%08x", r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func reprBytes(data []byte) string {
	squote, dquote := false, false
	for _, c := range data {
		switch c {
		case '\'':
			squote = true
		case '"':
			dquote = true
		}
	}
	quote := byte('\'')
	if squote && !dquote {
		quote = '"'
	}
	var b strings.Builder
	b.WriteString("b")
	b.WriteByte(quote)
	for _, c := range data {
		switch {
		case c == quote || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\t':
			b.WriteString("\\t")
		case c == '\n':
			b.WriteString("\\n")
		case c == '\r':
			b.WriteString("\\r")
		case c < 0x20 || c >= 0x7F:
			fmt.Fprintf(&b, "\\x%02x", c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(quote)
	return b.String()
}
