// The evaluator: Python expression and statement execution with the scoping
// rules Chameleon's compiler produces.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"strings"
)

// Frame is an execution frame. Template variables live in the scope; only
// function parameters, def names and except-clause names are frame locals.
type Frame struct {
	parent   *Frame
	locals   map[string]Value
	scope    *Dict
	builtins map[string]Value
}

// NewFrame returns a frame bound to a template scope.
func NewFrame(scope *Dict) *Frame {
	return &Frame{locals: map[string]Value{}, scope: scope}
}

// SetBuiltins sets the extra builtins the template provides.
func (f *Frame) SetBuiltins(m map[string]Value) { f.builtins = m }

// NewChildFrame returns a frame nested in parent, as a function defined
// inside another function has.
func NewChildFrame(parent *Frame, scope *Dict) *Frame {
	f := &Frame{parent: parent, locals: map[string]Value{}, scope: scope}
	if parent != nil {
		f.builtins = parent.builtins
	}
	return f
}

// Scope returns the frame's template scope.
func (f *Frame) Scope() *Dict { return f.scope }

// WithScope returns a copy of the frame bound to another scope.
func (f *Frame) WithScope(scope *Dict) *Frame {
	return &Frame{parent: f.parent, locals: f.locals, scope: scope}
}

// SetLocal sets a frame-local variable.
func (f *Frame) SetLocal(name string, v Value) { f.locals[name] = v }

// GetLocal looks a frame-local variable up along the frame chain.
func (f *Frame) GetLocal(name string) (Value, bool) {
	for fr := f; fr != nil; fr = fr.parent {
		if v, ok := fr.locals[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// control flow signals

type ctrlKind int

const (
	ctrlBreak ctrlKind = iota
	ctrlContinue
	ctrlReturn
)

type ctrl struct {
	kind  ctrlKind
	value Value
}

func (c *ctrl) Error() string { return "control flow" }

// ---------------------------------------------------------------------------
// expression evaluation

// Eval evaluates an expression.
func (f *Frame) Eval(e Expr) (Value, error) {
	switch t := e.(type) {
	case *Const:
		return t.Val, nil
	case *Name:
		return f.lookup(t)
	case *TupleExpr:
		items, err := f.evalElts(t.Elts)
		if err != nil {
			return nil, err
		}
		return NewTuple(items...), nil
	case *ListDisplay:
		items, err := f.evalElts(t.Elts)
		if err != nil {
			return nil, err
		}
		return NewList(items...), nil
	case *SetDisplay:
		items, err := f.evalElts(t.Elts)
		if err != nil {
			return nil, err
		}
		s := NewSet()
		for _, it := range items {
			if err := s.Add(it); err != nil {
				return nil, err
			}
		}
		return s, nil
	case *DictDisplay:
		d := NewEmptyDict()
		for i, k := range t.Keys {
			v, err := f.Eval(t.Values[i])
			if err != nil {
				return nil, err
			}
			if k == nil {
				other, ok := v.(*Dict)
				if !ok {
					return nil, TypeErrorf("'%s' object is not a mapping", TypeName(v))
				}
				for _, e := range other.entries {
					if err := d.SetItem(e.key, e.val); err != nil {
						return nil, err
					}
				}
				continue
			}
			kv, err := f.Eval(k)
			if err != nil {
				return nil, err
			}
			if err := d.SetItem(kv, v); err != nil {
				return nil, err
			}
		}
		return d, nil
	case *UnaryExpr:
		v, err := f.Eval(t.X)
		if err != nil {
			return nil, err
		}
		return UnaryOp(t.Op, v)
	case *BinOp:
		l, err := f.Eval(t.L)
		if err != nil {
			return nil, err
		}
		r, err := f.Eval(t.R)
		if err != nil {
			return nil, err
		}
		return BinaryOp(t.Op, l, r)
	case *BoolOp:
		var last Value = None
		for i, v := range t.Values {
			val, err := f.Eval(v)
			if err != nil {
				return nil, err
			}
			b, err := Truth(val)
			if err != nil {
				return nil, err
			}
			if t.Op == "and" && !b {
				return val, nil
			}
			if t.Op == "or" && b {
				return val, nil
			}
			last = val
			_ = i
		}
		return last, nil
	case *CompareOp:
		left, err := f.Eval(t.Left)
		if err != nil {
			return nil, err
		}
		for i, op := range t.Ops {
			right, err := f.Eval(t.Comps[i])
			if err != nil {
				return nil, err
			}
			r, err := Compare(left, right, op)
			if err != nil {
				return nil, err
			}
			b, err := Truth(r)
			if err != nil {
				return nil, err
			}
			if !b {
				return False, nil
			}
			left = right
		}
		return True, nil
	case *IfExp:
		c, err := f.Eval(t.Test)
		if err != nil {
			return nil, err
		}
		b, err := Truth(c)
		if err != nil {
			return nil, err
		}
		if b {
			return f.Eval(t.Body)
		}
		return f.Eval(t.Orelse)
	case *Lambda:
		return &Func{Name: "<lambda>", Def: &FuncDef{Name: "<lambda>",
			Params: t.Params, Body: []Stmt{&Return{stmtBase{pos{t.Offset()}}, t.Body}}},
			Frame: f}, nil
	case *CallExpr:
		return f.evalCall(t)
	case *Attribute:
		v, err := f.Eval(t.X)
		if err != nil {
			return nil, err
		}
		if t.ItemFallback {
			return LookupAttr(v, t.Attr)
		}
		return GetAttr(v, t.Attr)
	case *Subscript:
		v, err := f.Eval(t.X)
		if err != nil {
			return nil, err
		}
		idx, err := f.Eval(t.Index)
		if err != nil {
			return nil, err
		}
		return GetItem(v, idx)
	case *SliceExpr:
		var lo, hi, st Value = None, None, None
		var err error
		if t.Lower != nil {
			lo, err = f.Eval(t.Lower)
			if err != nil {
				return nil, err
			}
		}
		if t.Upper != nil {
			hi, err = f.Eval(t.Upper)
			if err != nil {
				return nil, err
			}
		}
		if t.Step != nil {
			st, err = f.Eval(t.Step)
			if err != nil {
				return nil, err
			}
		}
		return NewSlice(lo, hi, st), nil
	case *Starred:
		return nil, SyntaxErrorf("can't use starred expression here")
	case *Comp:
		return f.evalComp(t)
	case *FStr:
		return f.evalFStr(t)
	}
	return nil, SyntaxErrorf("cannot evaluate expression")
}

func (f *Frame) evalElts(elts []Expr) ([]Value, error) {
	var out []Value
	for _, e := range elts {
		if st, ok := e.(*Starred); ok {
			v, err := f.Eval(st.X)
			if err != nil {
				return nil, err
			}
			items, err := Iterate(v)
			if err != nil {
				return nil, err
			}
			out = append(out, items...)
			continue
		}
		v, err := f.Eval(e)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// LookupAttr implements chameleon.utils.lookup_attr: the attribute is tried
// first and the item only if the object has __getitem__ at all; a KeyError
// re-raises the attribute error, while any other exception propagates.
func LookupAttr(v Value, name string) (Value, error) {
	r, err := GetAttr(v, name)
	if err == nil {
		return r, nil
	}
	if e, ok := err.(*Exc); !ok || !e.IsInstanceOf("AttributeError") {
		return nil, err
	}
	if !HasGetItem(v) {
		return nil, err
	}
	item, ierr := GetItem(v, NewStr(name))
	if ierr != nil {
		if e, ok := ierr.(*Exc); ok && e.IsInstanceOf("KeyError") {
			return nil, err
		}
		return nil, ierr
	}
	return item, nil
}

// HasGetItem reports whether a value has a __getitem__ method.
func HasGetItem(v Value) bool {
	switch t := v.(type) {
	case *Str, *Bytes, *List, *Tuple, *Dict, *Range:
		return true
	case *Object:
		return t.GetItem != nil
	case HostObject:
		return true
	}
	return false
}

func (f *Frame) lookup(n *Name) (Value, error) {
	switch n.Resolve {
	case ResolveLocal:
		if v, ok := f.GetLocal(n.ID); ok {
			return v, nil
		}
		return nil, NameErrorf("name '%s' is not defined", n.ID)
	case ResolveAlias:
		if v, ok := f.GetLocal(n.Alias); ok {
			return v, nil
		}
		return nil, NameErrorf("name '%s' is not defined", n.Alias)
	case ResolveBuiltin:
		if f.scope != nil {
			if v, ok := f.scope.ScopeGet(n.ID); ok {
				return v, nil
			}
		}
		if f.builtins != nil {
			if v, ok := f.builtins[n.ID]; ok {
				return v, nil
			}
		}
		if v, ok := Builtin(n.ID); ok {
			return v, nil
		}
		return nil, NameErrorf("%s", n.ID)
	default:
		if f.scope != nil {
			if v, ok := f.scope.ScopeGet(n.ID); ok {
				return v, nil
			}
		}
		return nil, NameErrorf("%s", n.ID)
	}
}

func (f *Frame) evalCall(c *CallExpr) (Value, error) {
	fn, err := f.Eval(c.Func)
	if err != nil {
		return nil, err
	}
	var args []Value
	for _, a := range c.Args {
		if st, ok := a.(*Starred); ok {
			v, err := f.Eval(st.X)
			if err != nil {
				return nil, err
			}
			items, err := Iterate(v)
			if err != nil {
				return nil, TypeErrorf("argument after * must be an iterable, not %s", TypeName(v))
			}
			args = append(args, items...)
			continue
		}
		v, err := f.Eval(a)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	var kwargs []Keyword
	for _, kw := range c.Keywords {
		v, err := f.Eval(kw.Value)
		if err != nil {
			return nil, err
		}
		if kw.Name == "" {
			d, ok := v.(*Dict)
			if !ok {
				return nil, TypeErrorf("argument after ** must be a mapping, not %s", TypeName(v))
			}
			for _, e := range d.entries {
				ks, ok := e.key.(*Str)
				if !ok {
					return nil, TypeErrorf("keywords must be strings")
				}
				kwargs = append(kwargs, Keyword{ks.s, e.val})
			}
			continue
		}
		kwargs = append(kwargs, Keyword{kw.Name, v})
	}
	return Call(fn, args, kwargs)
}

func (f *Frame) evalFStr(fs *FStr) (Value, error) {
	s, err := f.formatFStrParts(fs.Parts)
	if err != nil {
		return nil, err
	}
	return NewStr(s), nil
}

func (f *Frame) formatFStrParts(parts []FStrPart) (string, error) {
	var b strings.Builder
	for _, p := range parts {
		if p.Expr == nil {
			b.WriteString(p.Literal)
			continue
		}
		v, err := f.Eval(p.Expr)
		if err != nil {
			return "", err
		}
		if p.Debug != "" {
			b.WriteString(p.Debug + "=")
			if !p.HasSpec && p.Conv == 0 {
				p.Conv = 'r'
			}
		}
		switch p.Conv {
		case 0:
		case 's':
			s, err := ToStr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(s)
		case 'r':
			s, err := Repr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(s)
		case 'a':
			s, err := Repr(v)
			if err != nil {
				return "", err
			}
			v = NewStr(asciiEscape(s))
		default:
			return "", SyntaxErrorf("f-string: invalid conversion character")
		}
		spec := ""
		if p.HasSpec {
			s, err := f.formatFStrParts(p.Spec)
			if err != nil {
				return "", err
			}
			spec = s
		}
		s, err := Format(v, spec)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// ---------------------------------------------------------------------------
// comprehensions

func (f *Frame) evalComp(c *Comp) (Value, error) {
	if c.Kind == CompGen {
		return f.makeGenerator(c)
	}
	var list []Value
	set := NewSet()
	dict := NewEmptyDict()
	err := f.iterateComp(c, func() error {
		switch c.Kind {
		case CompList:
			v, err := f.Eval(c.Elt)
			if err != nil {
				return err
			}
			list = append(list, v)
		case CompSet:
			v, err := f.Eval(c.Elt)
			if err != nil {
				return err
			}
			return set.Add(v)
		case CompDict:
			k, err := f.Eval(c.Elt)
			if err != nil {
				return err
			}
			v, err := f.Eval(c.Val)
			if err != nil {
				return err
			}
			return dict.SetItem(k, v)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	switch c.Kind {
	case CompSet:
		return set, nil
	case CompDict:
		return dict, nil
	}
	return NewList(list...), nil
}

func (f *Frame) iterateComp(c *Comp, emit func() error) error {
	var rec func(d int) error
	rec = func(d int) error {
		if d == len(c.Generators) {
			return emit()
		}
		g := c.Generators[d]
		iterable, err := f.Eval(g.Iter)
		if err != nil {
			return err
		}
		it, err := GetIter(iterable)
		if err != nil {
			return err
		}
		for {
			v, err := it.Next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					return nil
				}
				return err
			}
			if err := f.Assign(g.Target, v); err != nil {
				return err
			}
			ok := true
			for _, cond := range g.Ifs {
				cv, err := f.Eval(cond)
				if err != nil {
					return err
				}
				b, err := Truth(cv)
				if err != nil {
					return err
				}
				if !b {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			if err := rec(d + 1); err != nil {
				return err
			}
		}
	}
	return rec(0)
}

func (f *Frame) makeGenerator(c *Comp) (Value, error) {
	n := len(c.Generators)
	iters := make([]*Iterator, n)
	d := -1
	done := false
	var it *Iterator
	it = NewIterator("generator", func() (Value, error) {
		if done {
			return nil, StopIterationErr()
		}
		if d < 0 {
			iterable, err := f.Eval(c.Generators[0].Iter)
			if err != nil {
				done = true
				return nil, err
			}
			src, err := GetIter(iterable)
			if err != nil {
				done = true
				return nil, err
			}
			iters[0] = src
			d = 0
		}
		for d >= 0 {
			g := c.Generators[d]
			v, err := iters[d].Next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					iters[d] = nil
					d--
					continue
				}
				done = true
				return nil, err
			}
			if err := f.Assign(g.Target, v); err != nil {
				done = true
				return nil, err
			}
			ok := true
			for _, cond := range g.Ifs {
				cv, err := f.Eval(cond)
				if err != nil {
					done = true
					return nil, err
				}
				b, err := Truth(cv)
				if err != nil {
					done = true
					return nil, err
				}
				if !b {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			if d == n-1 {
				return f.Eval(c.Elt)
			}
			iterable, err := f.Eval(c.Generators[d+1].Iter)
			if err != nil {
				done = true
				return nil, err
			}
			src, err := GetIter(iterable)
			if err != nil {
				done = true
				return nil, err
			}
			d++
			iters[d] = src
		}
		done = true
		return nil, StopIterationErr()
	})
	return it, nil
}

// ---------------------------------------------------------------------------
// assignment

// Assign assigns a value to a target expression.
func (f *Frame) Assign(target Expr, v Value) error {
	switch t := target.(type) {
	case *Name:
		switch t.Resolve {
		case ResolveLocal:
			f.locals[t.ID] = v
			return nil
		case ResolveAlias:
			f.locals[t.Alias] = v
			return nil
		default:
			if f.scope == nil {
				return NameErrorf("%s", t.ID)
			}
			f.scope.ScopeSetLocal(t.ID, v)
			return nil
		}
	case *TupleExpr:
		return f.assignSeq(t.Elts, v)
	case *ListDisplay:
		return f.assignSeq(t.Elts, v)
	case *Attribute:
		obj, err := f.Eval(t.X)
		if err != nil {
			return err
		}
		return SetAttr(obj, t.Attr, v)
	case *Subscript:
		obj, err := f.Eval(t.X)
		if err != nil {
			return err
		}
		idx, err := f.Eval(t.Index)
		if err != nil {
			return err
		}
		return SetItemValue(obj, idx, v)
	case *Starred:
		return f.Assign(t.X, v)
	}
	return SyntaxErrorf("cannot assign to expression")
}

func (f *Frame) assignSeq(targets []Expr, v Value) error {
	items, err := Iterate(v)
	if err != nil {
		return TypeErrorf("cannot unpack non-iterable %s object", TypeName(v))
	}
	starIdx := -1
	for i, t := range targets {
		if _, ok := t.(*Starred); ok {
			starIdx = i
			break
		}
	}
	if starIdx < 0 {
		if len(items) < len(targets) {
			return ValueErrorf("not enough values to unpack (expected %d, got %d)",
				len(targets), len(items))
		}
		if len(items) > len(targets) {
			return ValueErrorf("too many values to unpack (expected %d)", len(targets))
		}
		for i, t := range targets {
			if err := f.Assign(t, items[i]); err != nil {
				return err
			}
		}
		return nil
	}
	after := len(targets) - starIdx - 1
	if len(items) < starIdx+after {
		return ValueErrorf("not enough values to unpack (expected at least %d, got %d)",
			starIdx+after, len(items))
	}
	for i := 0; i < starIdx; i++ {
		if err := f.Assign(targets[i], items[i]); err != nil {
			return err
		}
	}
	mid := items[starIdx : len(items)-after]
	if err := f.Assign(targets[starIdx], NewList(mid...)); err != nil {
		return err
	}
	for i := 0; i < after; i++ {
		if err := f.Assign(targets[starIdx+1+i], items[len(items)-after+i]); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// statements

// Exec executes a list of statements.
func (f *Frame) Exec(stmts []Stmt) error {
	for _, s := range stmts {
		if err := f.execStmt(s); err != nil {
			return err
		}
	}
	return nil
}

func (f *Frame) execStmt(s Stmt) error {
	switch t := s.(type) {
	case *ExprStmt:
		_, err := f.Eval(t.X)
		return err
	case *Assign:
		v, err := f.Eval(t.Value)
		if err != nil {
			return err
		}
		for _, tg := range t.Targets {
			if err := f.Assign(tg, v); err != nil {
				return err
			}
		}
		return nil
	case *AugAssign:
		cur, err := f.readTarget(t.Target)
		if err != nil {
			return err
		}
		val, err := f.Eval(t.Value)
		if err != nil {
			return err
		}
		res, err := augOp(t.Op, cur, val)
		if err != nil {
			return err
		}
		return f.Assign(t.Target, res)
	case *If:
		c, err := f.Eval(t.Test)
		if err != nil {
			return err
		}
		b, err := Truth(c)
		if err != nil {
			return err
		}
		if b {
			return f.Exec(t.Body)
		}
		return f.Exec(t.Orelse)
	case *While:
		for {
			c, err := f.Eval(t.Test)
			if err != nil {
				return err
			}
			b, err := Truth(c)
			if err != nil {
				return err
			}
			if !b {
				break
			}
			if err := f.Exec(t.Body); err != nil {
				if c, ok := err.(*ctrl); ok {
					if c.kind == ctrlBreak {
						return nil
					}
					if c.kind == ctrlContinue {
						continue
					}
				}
				return err
			}
		}
		return f.Exec(t.Orelse)
	case *For:
		iterable, err := f.Eval(t.Iter)
		if err != nil {
			return err
		}
		it, err := GetIter(iterable)
		if err != nil {
			return err
		}
		for {
			v, err := it.Next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					break
				}
				return err
			}
			if err := f.Assign(t.Target, v); err != nil {
				return err
			}
			if err := f.Exec(t.Body); err != nil {
				if c, ok := err.(*ctrl); ok {
					if c.kind == ctrlBreak {
						return nil
					}
					if c.kind == ctrlContinue {
						continue
					}
				}
				return err
			}
		}
		return f.Exec(t.Orelse)
	case *Break:
		return &ctrl{kind: ctrlBreak}
	case *Continue:
		return &ctrl{kind: ctrlContinue}
	case *Pass:
		return nil
	case *FuncDef:
		fn := &Func{Name: t.Name, Def: t, Frame: f}
		f.locals[t.Name] = fn
		return nil
	case *Return:
		var v Value = None
		if t.Value != nil {
			r, err := f.Eval(t.Value)
			if err != nil {
				return err
			}
			v = r
		}
		return &ctrl{kind: ctrlReturn, value: v}
	case *RaiseStmt:
		if t.Exc == nil {
			return RuntimeErrorf("No active exception to re-raise")
		}
		v, err := f.Eval(t.Exc)
		if err != nil {
			return err
		}
		switch e := v.(type) {
		case *Exc:
			return e
		case *Type:
			if e.IsExc {
				return NewExc(e)
			}
		}
		return TypeErrorf("exceptions must derive from BaseException")
	case *AssertStmt:
		c, err := f.Eval(t.Test)
		if err != nil {
			return err
		}
		b, err := Truth(c)
		if err != nil {
			return err
		}
		if b {
			return nil
		}
		if t.Msg != nil {
			m, err := f.Eval(t.Msg)
			if err != nil {
				return err
			}
			return NewExc(AssertionErrorType, m)
		}
		return NewExc(AssertionErrorType)
	case *DelStmt:
		for _, tg := range t.Targets {
			if err := f.del(tg); err != nil {
				return err
			}
		}
		return nil
	case *Try:
		return f.execTry(t)
	}
	return SyntaxErrorf("cannot execute statement")
}

func (f *Frame) execTry(t *Try) error {
	err := f.Exec(t.Body)
	if err != nil {
		if _, isCtrl := err.(*ctrl); isCtrl {
			if len(t.Final) > 0 {
				if ferr := f.Exec(t.Final); ferr != nil {
					return ferr
				}
			}
			return err
		}
		exc := AsExc(err)
		for _, h := range t.Handlers {
			match, merr := f.handlerMatches(h, exc)
			if merr != nil {
				if len(t.Final) > 0 {
					if ferr := f.Exec(t.Final); ferr != nil {
						return ferr
					}
				}
				return merr
			}
			if !match {
				continue
			}
			if h.Name != "" {
				f.locals[h.Name] = exc
			}
			herr := f.Exec(h.Body)
			if len(t.Final) > 0 {
				if ferr := f.Exec(t.Final); ferr != nil {
					return ferr
				}
			}
			return herr
		}
		if len(t.Final) > 0 {
			if ferr := f.Exec(t.Final); ferr != nil {
				return ferr
			}
		}
		return err
	}
	if len(t.Orelse) > 0 {
		if oerr := f.Exec(t.Orelse); oerr != nil {
			if len(t.Final) > 0 {
				if ferr := f.Exec(t.Final); ferr != nil {
					return ferr
				}
			}
			return oerr
		}
	}
	if len(t.Final) > 0 {
		return f.Exec(t.Final)
	}
	return nil
}

func (f *Frame) handlerMatches(h ExceptClause, exc *Exc) (bool, error) {
	if h.Type == nil {
		return true, nil
	}
	v, err := f.Eval(h.Type)
	if err != nil {
		return false, err
	}
	return excMatchesValue(exc, v)
}

func excMatchesValue(exc *Exc, v Value) (bool, error) {
	switch t := v.(type) {
	case *Type:
		if !t.IsExc {
			return false, TypeErrorf("catching classes that do not inherit from BaseException is not allowed")
		}
		return exc.cls.IsSubtype(t), nil
	case *Tuple:
		for _, it := range t.items {
			ok, err := excMatchesValue(exc, it)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	return false, TypeErrorf("catching classes that do not inherit from BaseException is not allowed")
}

func (f *Frame) readTarget(target Expr) (Value, error) {
	switch t := target.(type) {
	case *Name:
		switch t.Resolve {
		case ResolveLocal:
			if v, ok := f.GetLocal(t.ID); ok {
				return v, nil
			}
			return nil, NameErrorf("name '%s' is not defined", t.ID)
		case ResolveAlias:
			if v, ok := f.GetLocal(t.Alias); ok {
				return v, nil
			}
			return nil, NameErrorf("name '%s' is not defined", t.Alias)
		default:
			// Augmented assignment reads through the scope mapping, which
			// raises KeyError rather than NameError.
			if f.scope != nil {
				if v, ok := f.scope.ScopeGet(t.ID); ok {
					return v, nil
				}
			}
			return nil, KeyErrorV(NewStr(t.ID))
		}
	}
	return f.Eval(target)
}

func (f *Frame) del(target Expr) error {
	switch t := target.(type) {
	case *Name:
		switch t.Resolve {
		case ResolveLocal:
			if _, ok := f.locals[t.ID]; ok {
				delete(f.locals, t.ID)
				return nil
			}
			return NameErrorf("name '%s' is not defined", t.ID)
		default:
			// Chameleon compiles a scope name reference to a function call,
			// which cannot be deleted.
			return SyntaxErrorf("cannot delete function call")
		}
	case *Subscript:
		obj, err := f.Eval(t.X)
		if err != nil {
			return err
		}
		idx, err := f.Eval(t.Index)
		if err != nil {
			return err
		}
		return DelItemValue(obj, idx)
	case *Attribute:
		return TypeErrorf("cannot delete attribute")
	case *TupleExpr:
		for _, e := range t.Elts {
			if err := f.del(e); err != nil {
				return err
			}
		}
		return nil
	}
	return SyntaxErrorf("cannot delete expression")
}

func augOp(op string, a, b Value) (Value, error) {
	if op == "+" {
		if l, ok := a.(*List); ok {
			items, err := Iterate(b)
			if err != nil {
				return nil, TypeErrorf("'%s' object is not iterable", TypeName(b))
			}
			l.items = append(l.items, items...)
			return l, nil
		}
	}
	return BinaryOp(op, a, b)
}

// ---------------------------------------------------------------------------
// user function calls

// callDepth guards against unbounded recursion, as CPython's recursion limit
// does.
var callDepth int

const maxCallDepth = 900

func callUser(fn *Func, args []Value, kwargs []Keyword) (Value, error) {
	if callDepth >= maxCallDepth {
		return nil, NewExc(RecursionErrorType,
			NewStr("maximum recursion depth exceeded"))
	}
	callDepth++
	defer func() { callDepth-- }()
	def := fn.Def
	frame := &Frame{parent: fn.Frame, locals: map[string]Value{}, scope: fn.Frame.scope}
	if err := bindParams(fn.Name, def.Params, args, kwargs, frame, fn.Frame); err != nil {
		return nil, err
	}
	err := frame.Exec(def.Body)
	if err != nil {
		if c, ok := err.(*ctrl); ok {
			if c.kind == ctrlReturn {
				return c.value, nil
			}
			return nil, SyntaxErrorf("'%s' outside loop", "break")
		}
		return nil, err
	}
	return None, nil
}

func bindParams(name string, p *Params, args []Value, kwargs []Keyword,
	frame *Frame, defFrame *Frame) error {

	nparams := len(p.Params)
	posParams := make([]Param, 0, nparams)
	for _, prm := range p.Params {
		if !prm.KwOnly {
			posParams = append(posParams, prm)
		}
	}
	assigned := map[string]bool{}
	if len(args) > len(posParams) && !p.HasVar {
		expected := len(posParams)
		return TypeErrorf("%s() takes %d positional argument%s but %d %s given",
			name, expected, pluralS(expected), len(args), wereWas(len(args)))
	}
	for i, prm := range posParams {
		if i < len(args) {
			frame.locals[prm.Name] = args[i]
			assigned[prm.Name] = true
		}
	}
	if p.HasVar {
		extra := []Value{}
		if len(args) > len(posParams) {
			extra = args[len(posParams):]
		}
		frame.locals[p.VarArg] = NewTuple(extra...)
	}
	var kwdict *Dict
	if p.HasKw {
		kwdict = NewEmptyDict()
	}
	for _, kw := range kwargs {
		found := false
		for _, prm := range p.Params {
			if prm.Name == kw.Name {
				if assigned[prm.Name] {
					return TypeErrorf("%s() got multiple values for argument '%s'",
						name, kw.Name)
				}
				frame.locals[prm.Name] = kw.Value
				assigned[prm.Name] = true
				found = true
				break
			}
		}
		if found {
			continue
		}
		if kwdict != nil {
			if err := kwdict.SetItem(NewStr(kw.Name), kw.Value); err != nil {
				return err
			}
			continue
		}
		return TypeErrorf("%s() got an unexpected keyword argument '%s'", name, kw.Name)
	}
	if kwdict != nil {
		frame.locals[p.KwArg] = kwdict
	}
	var missingPos []string
	var missingKw []string
	for _, prm := range p.Params {
		if assigned[prm.Name] {
			continue
		}
		if prm.Default != nil {
			v, err := defFrame.Eval(prm.Default)
			if err != nil {
				return err
			}
			frame.locals[prm.Name] = v
			continue
		}
		if prm.KwOnly {
			missingKw = append(missingKw, prm.Name)
		} else {
			missingPos = append(missingPos, prm.Name)
		}
	}
	if len(missingPos) > 0 {
		return TypeErrorf("%s() missing %d required positional argument%s: %s",
			name, len(missingPos), pluralS(len(missingPos)), joinNames(missingPos))
	}
	if len(missingKw) > 0 {
		return TypeErrorf("%s() missing %d required keyword-only argument%s: %s",
			name, len(missingKw), pluralS(len(missingKw)), joinNames(missingKw))
	}
	return nil
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func wereWas(n int) string {
	if n == 1 {
		return "was"
	}
	return "were"
}

func joinNames(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = "'" + n + "'"
	}
	switch len(quoted) {
	case 1:
		return quoted[0]
	case 2:
		return quoted[0] + " and " + quoted[1]
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + " and " + quoted[len(quoted)-1]
}
