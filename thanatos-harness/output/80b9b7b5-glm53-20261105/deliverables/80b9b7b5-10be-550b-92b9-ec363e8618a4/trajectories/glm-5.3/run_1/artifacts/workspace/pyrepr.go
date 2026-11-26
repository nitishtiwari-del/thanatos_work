package yaml

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"sort"
	"strings"
)

// reprLimitError carries the exception repr() raises.
type reprError struct{ err error }

// Repr renders v as Python 3.12's repr() does.
func Repr(v any) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			if re, ok := r.(reprError); ok {
				text, err = "", re.err
				return
			}
			panic(r)
		}
	}()
	st := &reprState{active: make(map[any]bool), slices: make(map[uintptr]bool)}
	return st.repr(v), nil
}

// pyRepr is repr() for internal use, where an exception cannot happen.
func pyRepr(v any) string {
	st := &reprState{active: make(map[any]bool), slices: make(map[uintptr]bool)}
	return st.repr(v)
}

type reprState struct {
	active map[any]bool
	slices map[uintptr]bool
}

func (st *reprState) enter(v any) bool {
	if st.active[v] {
		return false
	}
	st.active[v] = true
	return true
}

func (st *reprState) leave(v any) { delete(st.active, v) }

func throwRepr(err error) { panic(reprError{err: err}) }

func (st *reprState) repr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return pyReprString(decodePyString(x))
	case *big.Int:
		s, err := pyIntStr(x)
		if err != nil {
			throwRepr(err)
		}
		return s
	case float64:
		return pyFloatRepr(x)
	case []byte:
		return pyReprBytes(x)
	case *List:
		return st.reprList(x)
	case *Tuple:
		return st.reprTuple(x)
	case *Dict:
		return st.reprDict(x)
	case *PySet:
		return st.reprSet(x)
	case *Complex:
		return st.reprComplex(x)
	case *Date:
		return pyDateRepr(x)
	case *DateTime:
		return pyDateTimeRepr(x)
	case *Timezone:
		return pyTimezoneRepr(x)
	case *Token:
		return st.reprToken(x)
	case *Event:
		return st.reprEvent(x)
	case *Node:
		return st.reprNode(x)
	case *Mark:
		return fmt.Sprintf("yaml.Mark(%v)", x)
	case []any:
		return st.reprValues(x)
	case []*Token:
		items := make([]any, len(x))
		for i, tok := range x {
			items[i] = tok
		}
		return st.reprValues(items)
	case []*Event:
		items := make([]any, len(x))
		for i, ev := range x {
			items[i] = ev
		}
		return st.reprValues(items)
	case []*Node:
		items := make([]any, len(x))
		for i, n := range x {
			items[i] = n
		}
		return st.reprValues(items)
	}
	return "<" + pyTypeName(v) + " object>"
}

// reprValues renders one of the lists the API itself returns, which stands for
// the Python list the original hands back.
func (st *reprState) reprValues(items []any) string {
	if len(items) == 0 {
		return "[]"
	}
	key := reflect.ValueOf(items).Pointer()
	if st.slices[key] {
		return "[...]"
	}
	st.slices[key] = true
	defer delete(st.slices, key)
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = st.repr(item)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func (st *reprState) reprList(l *List) string {
	if !st.enter(l) {
		return "[...]"
	}
	defer st.leave(l)
	parts := make([]string, len(l.Items))
	for i, item := range l.Items {
		parts[i] = st.repr(item)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func (st *reprState) reprTuple(t *Tuple) string {
	if !st.enter(t) {
		return "(...)"
	}
	defer st.leave(t)
	parts := make([]string, len(t.Items))
	for i, item := range t.Items {
		parts[i] = st.repr(item)
	}
	switch len(parts) {
	case 0:
		return "()"
	case 1:
		return "(" + parts[0] + ",)"
	default:
		return "(" + strings.Join(parts, ", ") + ")"
	}
}

func (st *reprState) reprDict(d *Dict) string {
	if !st.enter(d) {
		return "{...}"
	}
	defer st.leave(d)
	parts := make([]string, d.Len())
	for i, e := range d.entries {
		parts[i] = st.repr(e.key) + ": " + st.repr(e.value)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func (st *reprState) reprSet(s *PySet) string {
	if s.Len() == 0 {
		return "set()"
	}
	if !st.enter(s) {
		return "{...}"
	}
	defer st.leave(s)
	items := s.Items()
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = st.repr(item)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func (st *reprState) reprComplex(c *Complex) string {
	if c.Real == 0 && !math.Signbit(c.Real) {
		// The real part is +0: only the imaginary part is printed.
		return pyComplexPartRepr(c.Imag) + "j"
	}
	sign := "+"
	imag := c.Imag
	if c.Imag < 0 || (c.Imag == 0 && math.Signbit(c.Imag)) {
		sign = "-"
		imag = -imag
	}
	if math.IsNaN(imag) {
		sign = "+"
	}
	return "(" + pyComplexPartRepr(c.Real) + sign + pyComplexPartRepr(imag) + "j)"
}

// pyComplexPartRepr is one part of a complex number, which repr() prints
// without the ".0" a float adds to an integral value.
func pyComplexPartRepr(f float64) string {
	s := pyFloatRepr(f)
	if strings.HasSuffix(s, ".0") {
		return s[:len(s)-2]
	}
	return s
}

// pyReprString is repr(str).
func pyReprString(rs []rune) string {
	single, double := false, false
	for _, r := range rs {
		switch r {
		case '\'':
			single = true
		case '"':
			double = true
		}
	}
	quote := byte('\'')
	if single && !double {
		quote = '"'
	}
	var b strings.Builder
	b.Grow(len(rs) + 2)
	b.WriteByte(quote)
	for _, r := range rs {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == rune(quote):
			b.WriteByte('\\')
			b.WriteByte(quote)
		case pyIsPrintable(r):
			b.WriteString(encodePyRunes([]rune{r}))
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// pyReprStringString is repr() of a Go string holding a Python str.
func pyReprStringOf(s string) string { return pyReprString(decodePyString(s)) }

// pyReprBytes is repr(bytes).
func pyReprBytes(b []byte) string {
	single, double := false, false
	for _, c := range b {
		switch c {
		case '\'':
			single = true
		case '"':
			double = true
		}
	}
	quote := byte('\'')
	if single && !double {
		quote = '"'
	}
	var sb strings.Builder
	sb.WriteByte('b')
	sb.WriteByte(quote)
	for _, c := range b {
		switch {
		case c == '\\':
			sb.WriteString(`\\`)
		case c == '\n':
			sb.WriteString(`\n`)
		case c == '\r':
			sb.WriteString(`\r`)
		case c == '\t':
			sb.WriteString(`\t`)
		case c == quote:
			sb.WriteByte('\\')
			sb.WriteByte(quote)
		case c >= 0x20 && c <= 0x7E:
			sb.WriteByte(c)
		default:
			fmt.Fprintf(&sb, `\x%02x`, c)
		}
	}
	sb.WriteByte(quote)
	return sb.String()
}

// reprToken is repr(token): the instance attributes except the marks, sorted.
func (st *reprState) reprToken(t *Token) string {
	type attr struct {
		name  string
		value any
	}
	var attrs []attr
	switch t.Kind {
	case DirectiveToken:
		attrs = append(attrs, attr{"name", t.Name}, attr{"value", t.Value})
	case StreamStartToken:
		var enc any
		if t.Encoding != nil {
			enc = *t.Encoding
		}
		attrs = append(attrs, attr{"encoding", enc})
	case AliasToken, AnchorToken, TagToken:
		attrs = append(attrs, attr{"value", t.Value})
	case ScalarToken:
		var style any
		if t.Style != "" {
			style = t.Style
		}
		attrs = append(attrs, attr{"plain", t.Plain}, attr{"style", style}, attr{"value", t.Value})
	}
	sort.Slice(attrs, func(i, j int) bool { return attrs[i].name < attrs[j].name })
	parts := make([]string, len(attrs))
	for i, a := range attrs {
		parts[i] = a.name + "=" + st.repr(a.value)
	}
	return t.Kind + "(" + strings.Join(parts, ", ") + ")"
}

// reprEvent is repr(event).
func (st *reprState) reprEvent(e *Event) string {
	var parts []string
	addStr := func(name string, s *string) {
		if s == nil {
			return
		}
		parts = append(parts, name+"="+st.repr(*s))
	}
	switch e.Kind {
	case AliasEvent:
		addStr("anchor", e.Anchor)
	case ScalarEvent:
		addStr("anchor", e.Anchor)
		addStr("tag", e.Tag)
		parts = append(parts, "implicit="+st.repr(&Tuple{Items: []any{e.Implicit[0], e.Implicit[1]}}))
		parts = append(parts, "value="+st.repr(e.Value))
	case SequenceStartEvent, MappingStartEvent:
		addStr("anchor", e.Anchor)
		addStr("tag", e.Tag)
		parts = append(parts, "implicit="+st.repr(e.Implicit[0]))
	}
	return e.Kind + "(" + strings.Join(parts, ", ") + ")"
}

// reprNode is repr(node).
func (st *reprState) reprNode(n *Node) string {
	return n.Kind + "(tag=" + st.repr(n.Tag) + ", value=" + st.reprNodeValue(n) + ")"
}

func (st *reprState) reprNodeValue(n *Node) string {
	// The value is a list, of nodes for a sequence, of pairs for a mapping.
	if !st.enter(n) {
		return "[...]"
	}
	defer st.leave(n)
	switch n.Kind {
	case SequenceNode:
		parts := make([]string, len(n.Items))
		for i, item := range n.Items {
			parts[i] = st.repr(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case MappingNode:
		parts := make([]string, len(n.Pairs))
		for i, p := range n.Pairs {
			parts[i] = "(" + st.repr(p[0]) + ", " + st.repr(p[1]) + ")"
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		return st.repr(n.Value)
	}
}
