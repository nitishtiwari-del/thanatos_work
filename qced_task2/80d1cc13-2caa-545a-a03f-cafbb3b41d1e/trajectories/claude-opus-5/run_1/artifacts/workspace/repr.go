package glom

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// reprer is implemented by values with a custom __repr__.
type reprer interface {
	reprStr() string
}

var reprGuard = map[Value]bool{}

// pyRepr is repr(v).
func pyRepr(v Value) string {
	switch t := v.(type) {
	case *pyNone:
		return "None"
	case *pyBool:
		if t.b {
			return "True"
		}
		return "False"
	case *pyInt:
		return intRepr(t.v)
	case *pyFloat:
		return floatRepr(t.v)
	case *pyStr:
		return strRepr(t.s)
	case *pyBytes:
		return bytesRepr(t.b)
	case *pyType:
		return "<class '" + t.qualName() + "'>"
	case *pyExc:
		return excRepr(t)
	case *pySentinel:
		return "Sentinel(" + strRepr(t.name) + ")"
	case *pySlice:
		return "slice(" + pyRepr(t.start) + ", " + pyRepr(t.stop) + ", " + pyRepr(t.step) + ")"
	case *pyFunc:
		return t.reprStr()
	case *pyList:
		if reprGuard[v] {
			return "[...]"
		}
		reprGuard[v] = true
		defer delete(reprGuard, v)
		parts := make([]string, len(t.items))
		for i, it := range t.items {
			parts[i] = pyRepr(it)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *pyTuple:
		if reprGuard[v] {
			return "(...)"
		}
		reprGuard[v] = true
		defer delete(reprGuard, v)
		parts := make([]string, len(t.items))
		for i, it := range t.items {
			parts[i] = pyRepr(it)
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case *pyDict:
		if reprGuard[v] {
			return "{...}"
		}
		reprGuard[v] = true
		defer delete(reprGuard, v)
		var parts []string
		for _, e := range t.items() {
			parts = append(parts, pyRepr(e.key)+": "+pyRepr(e.val))
		}
		body := "{" + strings.Join(parts, ", ") + "}"
		if t.cls == clsOrderedDict {
			return "OrderedDict(" + body + ")"
		}
		return body
	case *pySet:
		if reprGuard[v] {
			if t.frozen {
				return "frozenset(...)"
			}
			return "set(...)"
		}
		reprGuard[v] = true
		defer delete(reprGuard, v)
		elems := t.elems()
		if len(elems) == 0 {
			if t.frozen {
				return "frozenset()"
			}
			return "set()"
		}
		parts := make([]string, len(elems))
		for i, it := range elems {
			parts[i] = pyRepr(it)
		}
		body := "{" + strings.Join(parts, ", ") + "}"
		if t.frozen {
			return "frozenset(" + body + ")"
		}
		return body
	case *pyDictView:
		parts := make([]string, 0)
		for _, it := range t.list() {
			parts = append(parts, pyRepr(it))
		}
		return t.typ().Name + "([" + strings.Join(parts, ", ") + "])"
	case *pyObj:
		var parts []string
		for _, e := range t.dict.items() {
			parts = append(parts, pyStrOf(e.key)+"="+pyRepr(e.val))
		}
		return t.cls.Name + "(" + strings.Join(parts, ", ") + ")"
	case *pyScopeVars:
		return "ScopeVars(" + bbrepr(t.dict) + ")"
	case *pyIter:
		return "<generator object>"
	case reprer:
		return t.reprStr()
	}
	return fmt.Sprintf("<%s object>", v.typ().Name)
}

// pyStrOf is str(v).
func pyStrOf(v Value) string {
	switch t := v.(type) {
	case *pyStr:
		return t.s
	case *pyExc:
		return excStr(t)
	}
	return pyRepr(v)
}

// ---------------------------------------------------------------- numbers

const intMaxStrDigits = 4300

func intRepr(i *big.Int) string {
	s := i.String()
	n := len(s)
	if i.Sign() < 0 {
		n--
	}
	if n > intMaxStrDigits {
		raiseExc(valueErr("Exceeds the limit (%d digits) for integer string conversion;"+
			" use sys.set_int_max_str_digits() to increase the limit", intMaxStrDigits))
	}
	return s
}

func floatRepr(f float64) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if math.IsNaN(f) {
		return "nan"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	sign := ""
	if e[0] == '-' {
		sign = "-"
		e = e[1:]
	}
	epos := strings.IndexByte(e, 'e')
	mant := e[:epos]
	exp, _ := strconv.Atoi(e[epos+1:])
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1
	if decpt > 16 || decpt <= -4 {
		out := digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		ex := decpt - 1
		es := "+"
		if ex < 0 {
			es = "-"
			ex = -ex
		}
		return sign + out + "e" + es + fmt.Sprintf("%02d", ex)
	}
	switch {
	case decpt <= 0:
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		return sign + digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	default:
		return sign + digits[:decpt] + "." + digits[decpt:]
	}
}

// ---------------------------------------------------------------- strings

func isPyPrintable(r rune) bool {
	if r == ' ' {
		return true
	}
	if !unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Zs, unicode.Zl, unicode.Zp, unicode.C) {
		return false // unassigned (Cn)
	}
	return !unicode.In(r, unicode.Cc, unicode.Cf, unicode.Cs, unicode.Co, unicode.Zl, unicode.Zp, unicode.Zs)
}

func strRepr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString("\\t")
		case r == '\n':
			b.WriteString("\\n")
		case r == '\r':
			b.WriteString("\\r")
		case isPyPrintable(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, "\\x%02x", r)
		case r < 0x10000:
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			fmt.Fprintf(&b, "\\U%08x", r)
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
		case c == '\t':
			b.WriteString("\\t")
		case c == '\n':
			b.WriteString("\\n")
		case c == '\r':
			b.WriteString("\\r")
		case c >= 0x20 && c < 0x7f:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "\\x%02x", c)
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

// ---------------------------------------------------------------- reprlib

const bbMax = 1024

// bbrepr is glom.core.bbrepr: reprlib with every limit raised to 1024.
func bbrepr(v Value) string {
	return bbRepr1(v, bbMax)
}

func bbRepr1(v Value, level int) string {
	ret := reprlibRepr1(v, level)
	if !strings.HasPrefix(ret, "<") {
		return ret
	}
	if name, ok := builtinNameOf(v); ok {
		return name
	}
	return ret
}

func reprlibRepr1(v Value, level int) string {
	switch t := v.(type) {
	case *pyStr:
		return reprlibStr(t.s)
	case *pyInt:
		s := intRepr(t.v)
		return truncateMiddle(s, bbMax, func(i, j int) string {
			return s[:i] + "..." + s[len(s)-j:]
		})
	case *pyList:
		return reprlibIterable(t.items, level, "[", "]", "")
	case *pyTuple:
		return reprlibIterable(t.items, level, "(", ")", ",")
	case *pySet:
		if t.used == 0 {
			if t.frozen {
				return "frozenset()"
			}
			return "set()"
		}
		items := possiblySorted(t.elems())
		if t.frozen {
			return reprlibIterable(items, level, "frozenset({", "})", "")
		}
		return reprlibIterable(items, level, "{", "}", "")
	case *pyDict:
		n := t.len()
		if n == 0 {
			return "{}"
		}
		if level <= 0 {
			return "{...}"
		}
		keys := possiblySorted(t.keys())
		var parts []string
		for i, k := range keys {
			if i >= bbMax {
				break
			}
			val, _ := t.getItemOK(k)
			parts = append(parts, bbRepr1(k, level-1)+": "+bbRepr1(val, level-1))
		}
		if n > bbMax {
			parts = append(parts, "...")
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return reprlibInstance(v)
}

func reprlibStr(s string) string {
	rs := []rune(s)
	head := s
	if len(rs) > bbMax {
		head = string(rs[:bbMax])
	}
	out := strRepr(head)
	if len([]rune(out)) > bbMax {
		i := (bbMax - 3) / 2
		j := bbMax - 3 - i
		out = strRepr(string(rs[:i]) + string(rs[len(rs)-j:]))
		orunes := []rune(out)
		out = string(orunes[:i]) + "..." + string(orunes[len(orunes)-j:])
	}
	return out
}

func truncateMiddle(s string, max int, f func(i, j int) string) string {
	if len(s) <= max {
		return s
	}
	i := (max - 3) / 2
	if i < 0 {
		i = 0
	}
	j := max - 3 - i
	if j < 0 {
		j = 0
	}
	return f(i, j)
}

func reprlibIterable(items []Value, level int, left, right, trail string) string {
	n := len(items)
	var s string
	if level <= 0 && n > 0 {
		s = "..."
	} else {
		var parts []string
		for i, it := range items {
			if i >= bbMax {
				break
			}
			parts = append(parts, bbRepr1(it, level-1))
		}
		if n > bbMax {
			parts = append(parts, "...")
		}
		s = strings.Join(parts, ", ")
		if n == 1 && trail != "" {
			right = trail + right
		}
	}
	return left + s + right
}

func reprlibInstance(v Value) string {
	var s string
	err := catchPy(func() { s = pyRepr(v) })
	if err != nil {
		return fmt.Sprintf("<%s instance at %#x>", v.typ().Name, objID(v))
	}
	if utf8.RuneCountInString(s) > bbMax {
		rs := []rune(s)
		i := (bbMax - 3) / 2
		j := bbMax - 3 - i
		return string(rs[:i]) + "..." + string(rs[len(rs)-j:])
	}
	return s
}

// bbformat renders a format string the way glom's bbformat does: {!r}
// conversions go through bbrepr.
func bbformat(format string, args ...Value) string {
	var b strings.Builder
	i := 0
	for i < len(format) {
		c := format[i]
		if c == '{' {
			if i+1 < len(format) && format[i+1] == '{' {
				b.WriteByte('{')
				i += 2
				continue
			}
			end := strings.IndexByte(format[i:], '}')
			if end < 0 {
				b.WriteString(format[i:])
				break
			}
			field := format[i+1 : i+end]
			i += end + 1
			b.WriteString(formatField(field, args))
			continue
		}
		if c == '}' {
			if i+1 < len(format) && format[i+1] == '}' {
				b.WriteByte('}')
				i += 2
				continue
			}
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

func formatField(field string, args []Value) string {
	conv := ""
	if k := strings.IndexByte(field, '!'); k >= 0 {
		conv = field[k+1:]
		field = field[:k]
	}
	if k := strings.IndexByte(field, ':'); k >= 0 {
		field = field[:k]
	}
	parts := strings.Split(field, ".")
	idx, err := strconv.Atoi(parts[0])
	if err != nil || idx >= len(args) {
		return "{" + field + "}"
	}
	v := args[idx]
	for _, attr := range parts[1:] {
		v = pyGetAttr(v, attr)
	}
	if conv == "r" {
		return strings.ReplaceAll(bbrepr(v), "\\'", "'")
	}
	return pyStrOf(v)
}

// formatInvocation is glom.core.format_invocation with repr=bbrepr.
func formatInvocation(name string, args []Value, kwargs []KW) string {
	var parts []string
	for _, a := range args {
		parts = append(parts, bbrepr(a))
	}
	for _, kw := range kwargs {
		parts = append(parts, kw.Name+"="+bbrepr(kw.Value))
	}
	return name + "(" + strings.Join(parts, ", ") + ")"
}

// formatInvocationSorted is format_invocation with a dict of kwargs, whose
// keys are iterated in sorted order.
func formatInvocationSorted(name string, args []Value, kwargs []KW) string {
	sorted := append([]KW(nil), kwargs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	return formatInvocation(name, args, sorted)
}
