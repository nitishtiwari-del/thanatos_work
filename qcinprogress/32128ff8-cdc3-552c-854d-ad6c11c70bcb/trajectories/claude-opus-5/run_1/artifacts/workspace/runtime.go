package jinja

import (
	"strings"
)

// UndefinedKind selects the class an environment uses for undefined values.
type UndefinedKind int

const (
	DefaultUndefined UndefinedKind = iota
	StrictUndefined
	ChainableUndefined
	DebugUndefined
)

type undefinedVal struct {
	hint     string
	hasHint  bool
	obj      Value
	hasObj   bool
	name     Value
	hasName  bool
	kind     UndefinedKind
	strict   bool
	excClass string
}

func newUndefined(kind UndefinedKind, hint string, hasHint bool, obj Value, hasObj bool, name Value, hasName bool) *undefinedVal {
	return &undefinedVal{
		hint: hint, hasHint: hasHint,
		obj: obj, hasObj: hasObj,
		name: name, hasName: hasName,
		kind:     kind,
		strict:   kind == StrictUndefined,
		excClass: "UndefinedError",
	}
}

func (u *undefinedVal) typeName() string { return u.className() }

func (u *undefinedVal) className() string {
	switch u.kind {
	case StrictUndefined:
		return "StrictUndefined"
	case ChainableUndefined:
		return "ChainableUndefined"
	case DebugUndefined:
		return "DebugUndefined"
	}
	return "Undefined"
}

func (u *undefinedVal) message() string {
	if u.hasHint {
		return u.hint
	}
	if !u.hasObj {
		if !u.hasName {
			return "None is undefined"
		}
		return Repr(u.name) + " is undefined"
	}
	if !isString(u.name) {
		return objectTypeRepr(u.obj) + " has no element " + Repr(u.name)
	}
	s, _ := asString(u.name)
	return reprStr(objectTypeRepr(u.obj)) + " has no attribute " + reprStr(s)
}

func (u *undefinedVal) fail() *Error {
	return &Error{Class: u.excClass, Message: u.message()}
}

func (u *undefinedVal) str() (string, error) {
	switch u.kind {
	case StrictUndefined:
		return "", u.fail()
	case DebugUndefined:
		var message string
		switch {
		case u.hasHint:
			message = "undefined value printed: " + u.hint
		case !u.hasObj:
			if u.hasName {
				if s, ok := asString(u.name); ok {
					message = s
				} else {
					message = mustToString(u.name)
				}
			}
		default:
			message = "no such element: " + objectTypeRepr(u.obj) + "[" + Repr(u.name) + "]"
		}
		return "{{ " + message + " }}", nil
	}
	return "", nil
}

// Func is a callable implemented in Go.
type Func func(args []Value, kwargs *Dict) (Value, error)

type funcVal struct {
	name    string
	fn      Func
	ctxFn   func(*fctx, []Value, *Dict) (Value, error)
	builtin bool
}

func (*funcVal) typeName() string { return "function" }

// NewFunc makes a Go function callable from a template.
func NewFunc(name string, fn Func) Value {
	return &funcVal{name: name, fn: fn}
}

type typeVal struct {
	name     string
	qualname string
	fn       Func
}

func (*typeVal) typeName() string { return "type" }

type boundMethod struct {
	recv Value
	name string
	fn   Func
}

func (*boundMethod) typeName() string { return "builtin_function_or_method" }

type macroVal struct {
	name           string
	arguments      []string
	catchKwargs    bool
	catchVarargs   bool
	caller         bool
	explicitCaller bool
	autoescape     bool
	invoke         func(args []Value) (Value, error)
}

func (*macroVal) typeName() string { return "Macro" }

// nameRepr is repr() of the macro's name; call blocks have no name.
func (m *macroVal) nameRepr() string {
	if m.name == "" {
		return "None"
	}
	return reprStr(m.name)
}

// call implements jinja2.runtime.Macro.__call__.
func (m *macroVal) call(args []Value, kwargs *Dict, autoescape bool, hasAutoescape bool) (Value, error) {
	esc := m.autoescape
	if hasAutoescape {
		esc = autoescape
	}
	if kwargs == nil {
		kwargs = NewDict()
	} else {
		kwargs = kwargs.copy()
	}
	count := len(m.arguments)
	n := count
	if len(args) < n {
		n = len(args)
	}
	arguments := make([]Value, 0, count+3)
	arguments = append(arguments, args[:n]...)
	off := len(arguments)
	foundCaller := false
	if off != count {
		for _, name := range m.arguments[off:] {
			var value Value
			if v, ok := kwargs.getStr(name); ok {
				value = v
				kwargs.delete(Str(name))
			} else {
				value = nil // missing
			}
			if name == "caller" {
				foundCaller = true
			}
			arguments = append(arguments, value)
		}
	} else {
		foundCaller = m.explicitCaller
	}
	if m.caller && !foundCaller {
		var caller Value
		if v, ok := kwargs.getStr("caller"); ok {
			caller = v
			kwargs.delete(Str("caller"))
		}
		if caller == nil || caller == Value(noneValue) {
			caller = newUndefined(DefaultUndefined, "No caller defined", true, nil, false, Str("caller"), true)
		}
		arguments = append(arguments, caller)
	}
	if m.catchKwargs {
		arguments = append(arguments, kwargs)
	} else if kwargs.Len() > 0 {
		if _, ok := kwargs.getStr("caller"); ok {
			return nil, typeErrorf("macro %s was invoked with two values for the special caller argument. This is most likely a bug.", m.nameRepr())
		}
		first, _ := asString(kwargs.keys[0])
		return nil, typeErrorf("macro %s takes no keyword argument %s", m.nameRepr(), reprStr(first))
	}
	if m.catchVarargs {
		extra := []Value{}
		if len(args) > count {
			extra = args[count:]
		}
		arguments = append(arguments, newTuple(extra))
	} else if len(args) > count {
		return nil, typeErrorf("macro %s takes not more than %d argument(s)", m.nameRepr(), len(m.arguments))
	}
	rv, err := m.invoke(arguments)
	if err != nil {
		return nil, err
	}
	if esc {
		s, err := ToString(rv)
		if err != nil {
			return nil, err
		}
		return Markup(s), nil
	}
	return rv, nil
}

type loopVal struct {
	items       []Value
	index0      int
	depth0      int
	recurse     func(iterable Value, depth int) (Value, error)
	lastChanged []Value
	hasChanged  bool
	undefKind   UndefinedKind
}

func (*loopVal) typeName() string { return "LoopContext" }

func (l *loopVal) length() (int, error) { return len(l.items), nil }

func (l *loopVal) remaining() ([]Value, error) {
	if l.index0+1 >= len(l.items) {
		return nil, nil
	}
	return l.items[l.index0+1:], nil
}

type nsVal struct{ attrs *Dict }

func (*nsVal) typeName() string { return "Namespace" }

type cyclerVal struct {
	items []Value
	pos   int
}

func (*cyclerVal) typeName() string { return "Cycler" }

type joinerVal struct {
	sep  string
	used bool
}

func (*joinerVal) typeName() string { return "Joiner" }

type moduleVal struct {
	name     string
	body     string
	exported *Dict
}

func (*moduleVal) typeName() string { return "TemplateModule" }

type rangeVal struct{ start, stop, step int64 }

func (*rangeVal) typeName() string { return "range" }

func (r *rangeVal) len() int {
	if r.step > 0 {
		if r.stop <= r.start {
			return 0
		}
		return int((r.stop - r.start + r.step - 1) / r.step)
	}
	if r.stop >= r.start {
		return 0
	}
	return int((r.start - r.stop - r.step - 1) / -r.step)
}

func (r *rangeVal) values() []Value {
	n := r.len()
	out := make([]Value, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Int(r.start+int64(i)*r.step))
	}
	return out
}

type genVal struct {
	items []Value
	pos   int
	name  string
	kind  string
}

func (g *genVal) typeName() string {
	if g.kind == "" {
		return "generator"
	}
	return g.kind
}

func (g *genVal) drain() []Value {
	items := g.items[g.pos:]
	g.pos = len(g.items)
	return items
}

type viewVal struct {
	kind  string
	items []Value
}

func (v *viewVal) typeName() string { return v.kind }

type blockRefVal struct {
	name  string
	ctx   *context
	stack []*blockFunc
	depth int
}

func (*blockRefVal) typeName() string { return "BlockReference" }

func (b *blockRefVal) render() (string, error) {
	out, err := b.stack[b.depth].render(b.ctx)
	if err != nil {
		return "", err
	}
	return out, nil
}

type selfRefVal struct{ ctx *context }

func (*selfRefVal) typeName() string { return "TemplateReference" }

// markupJoin is jinja2.runtime.markup_join.
func markupJoin(items []Value) (Value, error) {
	var buf []string
	for i, item := range items {
		sv, err := softStr(item)
		if err != nil {
			return nil, err
		}
		s := sv.(strVal)
		if s.html {
			// From here on everything is joined by Markup, which escapes
			// every element, including the ones collected so far.
			var b strings.Builder
			for _, prev := range items[:i] {
				ev, err := escapeValue(prev)
				if err != nil {
					return nil, err
				}
				es, _ := asString(ev)
				b.WriteString(es)
			}
			b.WriteString(s.s)
			for _, rest := range items[i+1:] {
				ev, err := escapeValue(rest)
				if err != nil {
					return nil, err
				}
				es, _ := asString(ev)
				b.WriteString(es)
			}
			return Markup(b.String()), nil
		}
		buf = append(buf, s.s)
	}
	return Str(strings.Join(buf, "")), nil
}

// strJoin is jinja2.runtime.str_join.
func strJoin(items []Value) (Value, error) {
	var b strings.Builder
	for _, item := range items {
		s, err := ToString(item)
		if err != nil {
			return nil, err
		}
		b.WriteString(s)
	}
	return Str(b.String()), nil
}
