// The compiler, ported from chameleon/compiler.py. Instead of generating
// Python source it builds a tree of closures with the same semantics.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"strconv"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// instr is one compiled statement.
type instr func(rs *renderState) error

// compiledMacro is one compiled render function.
type compiledMacro struct {
	name    string
	hasName string
	body    []instr
	slots   []string
}

// compiled is a compiled template program.
type compiled struct {
	main   *compiledMacro
	macros map[string]*compiledMacro
	names  []string
}

var compilerInternals = map[string]bool{
	"econtext": true,
	"rcontext": true,
}

var defaultsNames = map[string]bool{
	"translate":        true,
	"decode":           true,
	"on_error_handler": true,
}

// compiler holds the compile-time state.
type compiler struct {
	tpl       *Template
	resolver  *py.Resolver
	aliases   []map[string]string
	cache     map[node]string
	counter   int
	slots     map[string]bool
	trans     []map[string]bool
	transVars []map[string]string
	strict    bool
}

func newCompiler(tpl *Template) *compiler {
	c := &compiler{
		tpl:     tpl,
		aliases: []map[string]string{{}},
		cache:   map[node]string{},
		strict:  tpl.strict,
	}
	c.resolver = py.NewResolver()
	c.resolver.IsBuiltin = func(name string) bool {
		if py.IsBuiltinName(name) {
			return true
		}
		_, ok := tpl.builtins()[name]
		return ok
	}
	c.resolver.Alias = func(name string) (string, bool) {
		a, ok := c.aliases[len(c.aliases)-1][name]
		return a, ok
	}
	c.resolver.IsInternal = func(name string) bool {
		return compilerInternals[name] || defaultsNames[name]
	}
	return c
}

func (c *compiler) gensym(prefix string) string {
	c.counter++
	return "__" + prefix + "_" + strconv.Itoa(c.counter)
}

// compileProgram compiles every macro of a program.
func (c *compiler) compileProgram(p *macroProgram) (*compiled, error) {
	out := &compiled{macros: map[string]*compiledMacro{}}
	for _, m := range p.macros() {
		cm, err := c.compileMacro(m)
		if err != nil {
			return nil, err
		}
		if m.hasName {
			name := strings.ReplaceAll(m.name, "-", "_")
			out.macros[name] = cm
			out.names = append(out.names, m.name)
		} else {
			out.main = cm
		}
	}
	return out, nil
}

func (c *compiler) compileMacro(m nMacro) (*compiledMacro, error) {
	saved := c.slots
	c.slots = map[string]bool{}
	body, err := c.visit(m.body)
	if err != nil {
		return nil, err
	}
	slots := make([]string, 0, len(c.slots))
	for name := range c.slots {
		slots = append(slots, name)
	}
	c.slots = saved
	return &compiledMacro{name: m.name, body: body, slots: slots}, nil
}

// visit compiles a node into instructions.
func (c *compiler) visit(n node) ([]instr, error) {
	if n == nil {
		return nil, nil
	}
	switch t := n.(type) {
	case *nSequence:
		var out []instr
		for _, item := range t.items {
			is, err := c.visit(item)
			if err != nil {
				return nil, err
			}
			out = append(out, is...)
		}
		return out, nil
	case *nText:
		s := t.value.text
		if s == "" {
			return nil, nil
		}
		return []instr{func(rs *renderState) error {
			rs.out.addString(s)
			return nil
		}}, nil
	case *nElement:
		var out []instr
		is, err := c.visit(t.start)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
		is, err = c.visit(t.content)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
		if t.end != nil {
			is, err = c.visit(t.end)
			if err != nil {
				return nil, err
			}
			out = append(out, is...)
		}
		return out, nil
	case *nStart:
		var out []instr
		head := t.prefix.text + t.name.text
		out = append(out, func(rs *renderState) error {
			rs.out.addString(head)
			return nil
		})
		is, err := c.visit(t.attributes)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
		suffix := t.suffix.String()
		out = append(out, func(rs *renderState) error {
			rs.out.addString(suffix)
			return nil
		})
		return out, nil
	case *nEnd:
		s := t.prefix.String() + t.name.String() + t.space.String() + t.suffix.String()
		return []instr{func(rs *renderState) error {
			rs.out.addString(s)
			return nil
		}}, nil
	case *nAttribute:
		return c.visitAttribute(t)
	case *nDictAttributes:
		return c.visitDictAttributes(t)
	case *nContent:
		return c.visitContent(t)
	case *nInterpolation:
		return c.visitInterpolation(t)
	case *nCondition:
		return c.visitCondition(t)
	case *nDefine:
		return c.visitDefine(t)
	case *nAssignment:
		return c.visitAssignment(t)
	case *nAlias:
		return c.visitAlias(t)
	case *nRepeat:
		return c.visitRepeat(t)
	case *nCache:
		return c.visitCache(t)
	case *nCancel:
		return c.visitCancel(t)
	case *nTranslate:
		return c.visitTranslate(t)
	case *nName:
		return c.visitName(t)
	case *nDomain:
		return c.visitDomain(t)
	case *nTxContext:
		return c.visitTxContext(t)
	case *nTarget:
		return c.visitTarget(t)
	case *nOnError:
		return c.visitOnError(t)
	case *nUseInternalMacro:
		return c.visitUseInternalMacro(t)
	case *nUseExternalMacro:
		return c.visitUseExternalMacro(t)
	case *nDefineSlot:
		return c.visitDefineSlot(t)
	case *nCodeBlock:
		return c.visitCodeBlock(t)
	case *nReplace:
		return nil, py.RuntimeErrorf("unexpected node")
	}
	return nil, py.RuntimeErrorf("cannot compile node %T", n)
}

// ---------------------------------------------------------------------------
// expressions

// optsFor builds the engine options of an expression node.
func optsFor(def *Token, hasDef bool, marker py.Value, charEscape []string,
	literalFalse bool) exprOpts {

	return exprOpts{
		charEscape:   charEscape,
		def:          def,
		hasDef:       hasDef,
		marker:       marker,
		literalFalse: literalFalse,
	}
}

// compileValueNode compiles an expression node for its value. When the
// template is not strict, an expression error is raised at evaluation time
// instead of compile time.
func (c *compiler) compileValueNode(n node) (evalFn, error) {
	fn, err := c.compileValueNodeStrict(n)
	if err != nil && !c.strict {
		if te, ok := err.(*templateError); ok && te.class == "ExpressionError" {
			exc := te.toExc()
			token := te.token
			return func(rs *renderState) (py.Value, error) {
				rs.token = token
				return nil, exc
			}, nil
		}
	}
	return fn, err
}

func (c *compiler) compileValueNodeStrict(n node) (evalFn, error) {
	if name, ok := c.cache[n]; ok {
		return func(rs *renderState) (py.Value, error) {
			v, found := rs.frame.GetLocal(name)
			if !found {
				return nil, py.NameErrorf("name '%s' is not defined", name)
			}
			return v, nil
		}, nil
	}
	switch t := n.(type) {
	case *nValue:
		o := optsFor(t.def, t.hasDef, t.marker, nil, true)
		e, err := c.compileExpression(t.value, o, true)
		if err != nil {
			return nil, err
		}
		return e.eval, nil
	case *nSubstitution:
		// The engine itself carries no escape set here; only the final
		// conversion escapes, as visit_Substitution does.
		o := optsFor(t.def, t.hasDef, t.marker, nil, t.literalFalse)
		e, err := c.compileTextExpression(t.value, o, t.charEscape, true)
		if err != nil {
			return nil, err
		}
		return e.eval, nil
	case *nBoolean:
		o := optsFor(t.def, t.hasDef, t.marker, nil, true)
		e, err := c.compileBoolExpression(t.value, o, t.s)
		if err != nil {
			return nil, err
		}
		return e.eval, nil
	case *nNegate:
		sub, err := c.compileValueNode(t.value)
		if err != nil {
			return nil, err
		}
		return func(rs *renderState) (py.Value, error) {
			v, err := sub(rs)
			if err != nil {
				return nil, err
			}
			b, err := py.Truth(v)
			if err != nil {
				return nil, err
			}
			return py.NewBool(!b), nil
		}, nil
	case *nBinOp:
		left, err := c.compileValueNode(t.left)
		if err != nil {
			return nil, err
		}
		right, err := c.compileValueNode(t.right)
		if err != nil {
			return nil, err
		}
		op := t.op
		return func(rs *renderState) (py.Value, error) {
			l, err := left(rs)
			if err != nil {
				return nil, err
			}
			r, err := right(rs)
			if err != nil {
				return nil, err
			}
			return py.Compare(l, r, op)
		}, nil
	case *nStatic:
		v := t.value
		return func(rs *renderState) (py.Value, error) { return v, nil }, nil
	case *nMarker:
		v := t.value
		return func(rs *renderState) (py.Value, error) { return v, nil }, nil
	case *nConst:
		v := py.NewStr(t.s)
		return func(rs *renderState) (py.Value, error) { return v, nil }, nil
	case *nNameRef:
		name := t.name
		return func(rs *renderState) (py.Value, error) {
			switch name {
			case "target_language":
				return rs.lang, nil
			}
			if v, ok := rs.scope.ScopeGet(name); ok {
				return v, nil
			}
			return nil, py.NameErrorf("%s", name)
		}, nil
	case *nInterpolation:
		return c.compileInterpolationValue(t)
	case *nTranslate:
		sub, err := c.compileValueNode(t.body)
		if err != nil {
			return nil, err
		}
		msgid := t.msgid
		hasMsgid := t.hasMsgid
		return func(rs *renderState) (py.Value, error) {
			v, err := sub(rs)
			if err != nil {
				return nil, err
			}
			id := v
			if hasMsgid {
				id = py.NewStrSub(msgid.text, py.TokenType)
			}
			return rs.callTranslate(id, nil, v)
		}, nil
	case *nReplace:
		sub, err := c.compileValueNode(t.value)
		if err != nil {
			return nil, err
		}
		s := t.s
		return func(rs *renderState) (py.Value, error) {
			v, err := sub(rs)
			if err != nil {
				return nil, err
			}
			b, err := py.Truth(v)
			if err != nil {
				return nil, err
			}
			if b {
				return py.NewStr(s), nil
			}
			return v, nil
		}, nil
	case *nAnd, *nOr:
		return c.compileLogical(n)
	}
	return nil, py.RuntimeErrorf("cannot compile expression node %T", n)
}

// compileLogical compiles the And/Or nodes of tal:case.
func (c *compiler) compileLogical(n node) (evalFn, error) {
	var exprs []node
	isAnd := false
	switch t := n.(type) {
	case *nAnd:
		exprs = t.expressions
		isAnd = true
	case *nOr:
		exprs = t.expressions
	}
	fns := make([]evalFn, 0, len(exprs))
	for _, e := range exprs {
		fn, err := c.compileValueNode(e)
		if err != nil {
			return nil, err
		}
		fns = append(fns, fn)
	}
	return func(rs *renderState) (py.Value, error) {
		var v py.Value = py.None
		for i, fn := range fns {
			var err error
			v, err = fn(rs)
			if err != nil {
				return nil, err
			}
			if i == len(fns)-1 {
				break
			}
			// The original compares the result with the True or False
			// singleton by identity.
			if isAnd && !py.Identical(v, py.True) {
				break
			}
			if !isAnd && !py.Identical(v, py.False) {
				break
			}
		}
		return v, nil
	}, nil
}

// compileInterpolationValue compiles an Interpolation node to a value.
func (c *compiler) compileInterpolationValue(t *nInterpolation) (evalFn, error) {
	var o exprOpts
	var value *Token
	switch e := t.value.(type) {
	case *nSubstitution:
		o = optsFor(e.def, e.hasDef, e.marker, e.charEscape, e.literalFalse)
		value = e.value
	case *nValue:
		o = optsFor(e.def, e.hasDef, e.marker, nil, true)
		value = e.value
	default:
		return nil, py.RuntimeErrorf("bad interpolation value")
	}
	inner, err := c.interpolator(value, o, t.bracesRequired, t.translation, true)
	if err != nil {
		return nil, err
	}
	// The outer conversion uses an empty character escape set.
	outer := c.textConverter(exprOpts{literalFalse: o.literalFalse}, nil)
	token := value.Strip()
	return func(rs *renderState) (py.Value, error) {
		rs.token = token
		v, err := inner(rs)
		if err != nil {
			return nil, err
		}
		return outer(rs, v)
	}, nil
}

// ---------------------------------------------------------------------------
// node compilers

func (c *compiler) visitContent(t *nContent) ([]instr, error) {
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	escape := len(t.charEscape) > 0
	translate := t.translate
	entity := char2entity(0)
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		if translate {
			v, err = rs.callTranslate(v, nil, v)
			if err != nil {
				return err
			}
		}
		if escape {
			v, err = rs.quote(v, "", false, entity, nil, nil)
		} else {
			v, err = rs.convert(v)
		}
		if err != nil {
			return err
		}
		if !py.IsNone(v) {
			rs.out.addValue(v)
		}
		return nil
	}}, nil
}

func (c *compiler) visitInterpolation(t *nInterpolation) ([]instr, error) {
	fn, err := c.compileInterpolationValue(t)
	if err != nil {
		return nil, err
	}
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		if !py.IsNone(v) {
			rs.out.addValue(v)
		}
		return nil
	}}, nil
}

func (c *compiler) visitAttribute(t *nAttribute) ([]instr, error) {
	attrFormat := func(v string) string {
		return t.space.String() + t.name.String() + t.eq + t.quote + v + t.quote
	}
	var filterNames []string
	for _, f := range *t.filters {
		if name, ok := c.cache[f]; ok {
			filterNames = append(filterNames, name)
		}
	}
	name := t.name.String()
	filterCondition := func(rs *renderState) (bool, error) {
		for _, fn := range filterNames {
			v, ok := rs.frame.GetLocal(fn)
			if !ok {
				continue
			}
			items, err := py.Iterate(v)
			if err != nil {
				return false, err
			}
			for _, k := range items {
				s, ok := py.AsStr(k)
				if ok && s == name {
					return false, nil
				}
			}
		}
		return true, nil
	}
	if con, ok := t.expression.(*nConst); ok {
		s := attrFormat(con.s)
		if len(*t.filters) > 0 {
			return []instr{func(rs *renderState) error {
				ok, err := filterCondition(rs)
				if err != nil {
					return err
				}
				if ok {
					rs.out.addString(s)
				}
				return nil
			}}, nil
		}
		return []instr{func(rs *renderState) error {
			rs.out.addString(s)
			return nil
		}}, nil
	}
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	hasFilters := len(*t.filters) > 0
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		if py.IsNone(v) {
			return nil
		}
		if hasFilters {
			ok, err := filterCondition(rs)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
		}
		s, err := py.ToStr(v)
		if err != nil {
			return err
		}
		rs.out.addString(attrFormat(s))
		return nil
	}}, nil
}

func (c *compiler) visitDictAttributes(t *nDictAttributes) ([]instr, error) {
	name := c.gensym("attr")
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	c.cache[t.expression] = name
	quote := t.quote
	entity := char2entity(quoteRune(quote))
	exclude := t.exclude
	boolNames := t.boolNames
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		rs.frame.SetLocal(name, v)
		itemsFn, err := py.GetAttr(v, "items")
		if err != nil {
			return err
		}
		pairs, err := py.Call(itemsFn, nil, nil)
		if err != nil {
			return err
		}
		items, err := py.Iterate(pairs)
		if err != nil {
			return err
		}
		for _, pair := range items {
			kv, err := py.Iterate(pair)
			if err != nil {
				return err
			}
			if len(kv) != 2 {
				return py.ValueErrorf("too many values to unpack (expected 2)")
			}
			key, val := kv[0], kv[1]
			ks, _ := py.AsStr(key)
			if len(boolNames) > 0 && boolNames[ks] {
				b, err := py.Truth(val)
				if err != nil {
					return err
				}
				if !b {
					continue
				}
				val = key
			}
			if exclude[ks] || py.IsNone(val) {
				continue
			}
			if len(boolNames) > 0 && boolNames[ks] {
				b, err := py.Truth(val)
				if err != nil {
					return err
				}
				if !b {
					continue
				}
				val = key
			}
			q, err := rs.quote(val, quote, true, entity, nil, nil)
			if err != nil {
				return err
			}
			qs, err := py.ToStr(q)
			if err != nil {
				return err
			}
			rs.out.addString(" " + ks + "=" + quote + qs + quote)
		}
		return nil
	}}, nil
}

func (c *compiler) visitCondition(t *nCondition) ([]instr, error) {
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	var orelse []instr
	if t.hasOrelse {
		orelse, err = c.visit(t.orelse)
		if err != nil {
			return nil, err
		}
	}
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		b, err := py.Truth(v)
		if err != nil {
			return err
		}
		if b {
			return execInstrs(body, rs)
		}
		return execInstrs(orelse, rs)
	}}, nil
}

func (c *compiler) visitAlias(t *nAlias) ([]instr, error) {
	target := c.gensym("alias_" + mangleName(t.name))
	c.aliases[len(c.aliases)-1][t.name] = target
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		rs.frame.SetLocal(target, v)
		return nil
	}}, nil
}

func mangleName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func (c *compiler) visitAssignment(t *nAssignment) ([]instr, error) {
	for i, name := range t.names {
		if compilerInternals[name] {
			return nil, newTranslationError("Name disallowed by compiler.",
				t.nameTokens[i])
		}
		if strings.HasPrefix(name, "__") {
			return nil, newTranslationError(
				"Name disallowed by compiler (double underscore).",
				t.nameTokens[i])
		}
	}
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	names := t.names
	local := t.local
	return []instr{func(rs *renderState) error {
		v, err := fn(rs)
		if err != nil {
			return err
		}
		if len(names) != 1 {
			items, err := py.Iterate(v)
			if err != nil {
				return py.TypeErrorf("cannot unpack non-iterable %s object",
					py.TypeName(v))
			}
			if len(items) < len(names) {
				return py.ValueErrorf("not enough values to unpack (expected %d, got %d)",
					len(names), len(items))
			}
			if len(items) > len(names) {
				return py.ValueErrorf("too many values to unpack (expected %d)",
					len(names))
			}
			for i, name := range names {
				rs.scope.ScopeSetLocal(name, items[i])
			}
		} else {
			rs.scope.ScopeSetLocal(names[0], v)
		}
		if !local {
			for _, name := range names {
				if err := rs.rc.vars.SetItem(py.NewStr(name), v); err != nil {
					return err
				}
			}
		}
		return nil
	}}, nil
}

func (c *compiler) visitDefine(t *nDefine) ([]instr, error) {
	c.aliases = append(c.aliases, copyStrMap(c.aliases[len(c.aliases)-1]))
	var out []instr
	type backup struct {
		names []string
		vars  []string
	}
	var backups []backup
	for _, a := range t.assignments {
		if asg, ok := a.(*nAssignment); ok && asg.local {
			b := backup{names: asg.names}
			for _, name := range asg.names {
				v := c.gensym("backup_" + mangleName(name))
				b.vars = append(b.vars, v)
			}
			backups = append(backups, b)
			bb := b
			out = append(out, func(rs *renderState) error {
				for i, name := range bb.names {
					if v, ok := rs.scope.ScopeGet(name); ok {
						rs.frame.SetLocal(bb.vars[i], v)
					} else {
						rs.frame.SetLocal(bb.vars[i], markerValue)
					}
				}
				return nil
			})
		}
		is, err := c.visit(a)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	out = append(out, body...)
	for i := len(backups) - 1; i >= 0; i-- {
		bb := backups[i]
		out = append(out, func(rs *renderState) error {
			for j, name := range bb.names {
				v, _ := rs.frame.GetLocal(bb.vars[j])
				if v == markerValue {
					if !rs.scope.ScopeDelete(name) {
						return py.KeyErrorV(py.NewStr(name))
					}
				} else {
					rs.scope.ScopeSetLocal(name, v)
				}
			}
			return nil
		})
	}
	c.aliases = c.aliases[:len(c.aliases)-1]
	return out, nil
}

// markerValue is the compiler's __marker object.
var markerValue py.Value = &py.Marker{Name: "marker"}

func copyStrMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (c *compiler) visitRepeat(t *nRepeat) ([]instr, error) {
	for i, name := range t.names {
		if compilerInternals[name] {
			return nil, newTranslationError("Name disallowed by compiler.",
				t.nameTokens[i])
		}
	}
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	names := t.names
	local := t.local
	whitespace := t.whitespace
	var backupVars []string
	if local {
		for _, name := range names {
			backupVars = append(backupVars, c.gensym("backup_"+mangleName(name)))
		}
	}
	return []instr{func(rs *renderState) error {
		if local {
			for i, name := range names {
				if v, ok := rs.scope.ScopeGet(name); ok {
					rs.frame.SetLocal(backupVars[i], v)
				} else {
					rs.frame.SetLocal(backupVars[i], markerValue)
				}
			}
		}
		iterable, err := fn(rs)
		if err != nil {
			return err
		}
		var key py.Value
		if len(names) > 1 {
			parts := make([]py.Value, len(names))
			for i, n := range names {
				parts[i] = py.NewStr(n)
			}
			key = py.NewTuple(parts...)
		} else {
			key = py.NewStr(names[0])
		}
		repeatFn, ok := rs.scope.ScopeGet("repeat")
		if !ok {
			return py.NameErrorf("repeat")
		}
		res, err := py.Call(repeatFn, []py.Value{key, iterable}, nil)
		if err != nil {
			return err
		}
		pair, err := py.Iterate(res)
		if err != nil {
			return err
		}
		if len(pair) != 2 {
			return py.ValueErrorf("too many values to unpack (expected 2)")
		}
		it, err := py.GetIter(pair[0])
		if err != nil {
			return err
		}
		index := 0
		if n, ok := py.AsInt(pair[1]); ok {
			index = n
		}
		for _, name := range names {
			rs.scope.ScopeSetLocal(name, py.None)
		}
		for {
			item, err := it.Next()
			if err != nil {
				if e, ok := err.(*py.Exc); ok && e.Matches("StopIteration") {
					break
				}
				return err
			}
			if len(names) > 1 {
				items, err := py.Iterate(item)
				if err != nil {
					return py.TypeErrorf("cannot unpack non-iterable %s object",
						py.TypeName(item))
				}
				if len(items) < len(names) {
					return py.ValueErrorf("not enough values to unpack (expected %d, got %d)",
						len(names), len(items))
				}
				if len(items) > len(names) {
					return py.ValueErrorf("too many values to unpack (expected %d)",
						len(names))
				}
				for i, name := range names {
					rs.scope.ScopeSetLocal(name, items[i])
					if !local {
						if err := rs.rc.vars.SetItem(py.NewStr(name), items[i]); err != nil {
							return err
						}
					}
				}
			} else {
				rs.scope.ScopeSetLocal(names[0], item)
				if !local {
					if err := rs.rc.vars.SetItem(py.NewStr(names[0]), item); err != nil {
						return err
					}
				}
			}
			if err := execInstrs(body, rs); err != nil {
				return err
			}
			index--
			if index > 0 {
				rs.out.addString(whitespace)
			}
		}
		if local {
			for i, name := range names {
				v, _ := rs.frame.GetLocal(backupVars[i])
				if v == markerValue {
					if !rs.scope.ScopeDelete(name) {
						return py.KeyErrorV(py.NewStr(name))
					}
				} else {
					rs.scope.ScopeSetLocal(name, v)
				}
			}
		}
		return nil
	}}, nil
}

func (c *compiler) visitCache(t *nCache) ([]instr, error) {
	var out []instr
	for _, e := range t.expressions {
		if _, ok := c.cache[e]; ok {
			continue
		}
		fn, err := c.compileValueNode(e)
		if err != nil {
			return nil, err
		}
		name := c.gensym("cache")
		c.cache[e] = name
		out = append(out, func(rs *renderState) error {
			v, err := fn(rs)
			if err != nil {
				return err
			}
			rs.frame.SetLocal(name, v)
			return nil
		})
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	return append(out, body...), nil
}

func (c *compiler) visitCancel(t *nCancel) ([]instr, error) {
	var out []instr
	for _, e := range t.expressions {
		name, ok := c.cache[e]
		if !ok {
			return nil, py.RuntimeErrorf("expression not cached")
		}
		fn, err := c.compileValueNode(t.value)
		if err != nil {
			return nil, err
		}
		target := name
		out = append(out, func(rs *renderState) error {
			v, err := fn(rs)
			if err != nil {
				return err
			}
			rs.frame.SetLocal(target, v)
			return nil
		})
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	return append(out, body...), nil
}

func (c *compiler) visitDomain(t *nDomain) ([]instr, error) {
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	name := py.NewStr(t.name.text)
	return []instr{func(rs *renderState) error {
		backup := rs.domain
		rs.domain = name
		err := execInstrs(body, rs)
		rs.domain = backup
		return err
	}}, nil
}

func (c *compiler) visitTxContext(t *nTxContext) ([]instr, error) {
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	name := py.NewStr(t.name.text)
	return []instr{func(rs *renderState) error {
		backup := rs.ctx
		rs.ctx = name
		err := execInstrs(body, rs)
		rs.ctx = backup
		return err
	}}, nil
}

func (c *compiler) visitTarget(t *nTarget) ([]instr, error) {
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	return []instr{func(rs *renderState) error {
		backup := rs.lang
		v, err := fn(rs)
		if err != nil {
			return err
		}
		rs.lang = v
		err = execInstrs(body, rs)
		rs.lang = backup
		return err
	}}, nil
}

func (c *compiler) visitTranslate(t *nTranslate) ([]instr, error) {
	c.trans = append(c.trans, map[string]bool{})
	c.transVars = append(c.transVars, map[string]string{})
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	names := c.trans[len(c.trans)-1]
	vars := c.transVars[len(c.transVars)-1]
	c.trans = c.trans[:len(c.trans)-1]
	c.transVars = c.transVars[:len(c.transVars)-1]

	nameList := make([]string, 0, len(names))
	for n := range names {
		nameList = append(nameList, n)
	}
	msgid := t.msgid
	hasMsgid := t.hasMsgid
	return []instr{func(rs *renderState) error {
		saved := rs.out
		inner := &outStream{}
		rs.out = inner
		// Initialise the translation name variables.
		for _, n := range nameList {
			rs.frame.SetLocal(vars[n], py.NewStr(""))
		}
		err := execInstrs(body, rs)
		rs.out = saved
		if err != nil {
			return err
		}
		text, err := inner.join()
		if err != nil {
			return err
		}
		computed := strings.TrimSpace(reWhitespaceSub.ReplaceAllString(text, " "))
		var mapping py.Value
		if len(nameList) > 0 {
			d := py.NewEmptyDict()
			for _, n := range nameList {
				v, _ := rs.frame.GetLocal(vars[n])
				if v == nil {
					v = py.NewStr("")
				}
				if err := d.SetItem(py.NewStr(n), v); err != nil {
					return err
				}
			}
			mapping = d
		}
		var id py.Value = py.NewStr(computed)
		if hasMsgid {
			id = py.NewStrSub(msgid.text, py.TokenType)
		}
		if !hasMsgid && computed == "" {
			return nil
		}
		v, err := rs.callTranslate(id, mapping, py.NewStr(computed))
		if err != nil {
			return err
		}
		rs.out.addValue(v)
		return nil
	}}, nil
}

func (c *compiler) visitName(t *nName) ([]instr, error) {
	if len(c.trans) == 0 {
		return nil, newTranslationError("Not allowed outside of translation.",
			t.name)
	}
	name := t.name.text
	if c.trans[len(c.trans)-1][name] {
		return nil, newTranslationError("Duplicate translation name: %s.", t.name)
	}
	c.trans[len(c.trans)-1][name] = true
	varName := c.gensym("stream_" + mangleName(name))
	c.transVars[len(c.transVars)-1][name] = varName
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	placeholder := "${" + name + "}"
	return []instr{func(rs *renderState) error {
		saved := rs.out
		inner := &outStream{}
		rs.out = inner
		err := execInstrs(body, rs)
		rs.out = saved
		if err != nil {
			return err
		}
		rs.out.addString(placeholder)
		text, err := inner.join()
		if err != nil {
			return err
		}
		rs.frame.SetLocal(varName, py.NewStr(text))
		return nil
	}}, nil
}

func (c *compiler) visitOnError(t *nOnError) ([]instr, error) {
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	fallback, err := c.visit(t.fallback)
	if err != nil {
		return nil, err
	}
	key := t.name
	return []instr{func(rs *renderState) error {
		mark := len(rs.out.parts)
		err := execInstrs(body, rs)
		if err == nil {
			return nil
		}
		exc, ok := err.(*py.Exc)
		if !ok {
			return err
		}
		if !exc.IsInstanceOf("Exception") {
			return err
		}
		var line, col py.Value = py.None, py.None
		if rs.token == nil {
			return py.KeyErrorV(py.None)
		}
		l, c2 := rs.token.Location()
		line = py.NewInt(int64(l))
		col = py.NewInt(int64(c2))
		info := &errorInfo{
			typ:   py.TypeOf(exc),
			value: exc,
			line:  line,
			col:   col,
		}
		rs.scope.ScopeSetLocal(key, info)
		if rs.onError != nil && !py.IsNone(rs.onError) {
			if _, err := py.Call(rs.onError, []py.Value{exc}, nil); err != nil {
				return err
			}
		}
		rs.out.parts = rs.out.parts[:mark]
		return execInstrs(fallback, rs)
	}}, nil
}

func (c *compiler) visitUseInternalMacro(t *nUseInternalMacro) ([]instr, error) {
	name := strings.ReplaceAll(t.name, "-", "_")
	return []instr{func(rs *renderState) error {
		rs.token = nil
		cm, ok := rs.tpl.compiledProgram.macros[name]
		if !ok {
			return py.AttributeErrorf("macro does not exist: '%s'", t.name)
		}
		sub := &renderState{
			tpl:       rs.tpl,
			out:       rs.out,
			scope:     rs.scope.ScopeCopy(),
			rc:        rs.rc,
			domain:    rs.domain,
			ctx:       rs.ctx,
			lang:      rs.lang,
			translate: rs.translate,
			decode:    rs.decode,
			onError:   rs.onError,
		}
		if err := runMacro(cm, sub); err != nil {
			return err
		}
		rs.scope.ScopeUpdate(rs.rc.vars)
		return nil
	}}, nil
}

func (c *compiler) visitDefineSlot(t *nDefineSlot) ([]instr, error) {
	name := "__slot_" + mangleName(t.name.text)
	body, err := c.visit(t.body)
	if err != nil {
		return nil, err
	}
	c.slots[name] = true
	return []instr{func(rs *renderState) error {
		slot, ok := rs.frame.GetLocal(name)
		if !ok || py.IsNone(slot) {
			return execInstrs(body, rs)
		}
		scope := rs.scope.ScopeCopy()
		_, err := py.Call(slot, []py.Value{
			&opaque{name: "stream", v: rs.out},
			scope,
			&opaque{name: "rcontext", v: rs.rc},
		}, nil)
		return err
	}}, nil
}

func (c *compiler) visitUseExternalMacro(t *nUseExternalMacro) ([]instr, error) {
	type slotFill struct {
		key    string
		body   []instr
		extend bool
	}
	var fills []slotFill
	for _, slot := range t.slots {
		key := "__slot_" + mangleName(slot.name.text)
		body, err := c.visitContext(slot.body)
		if err != nil {
			return nil, err
		}
		fills = append(fills, slotFill{key: key, body: body, extend: t.extend})
	}
	fn, err := c.compileValueNode(t.expression)
	if err != nil {
		return nil, err
	}
	var exprToken *Token
	if v, ok := t.expression.(*nValue); ok {
		exprToken = v.value
	}
	return []instr{func(rs *renderState) error {
		for _, fill := range fills {
			body := fill.body
			defDomain, defCtx, defLang := rs.domain, rs.ctx, rs.lang
			callback := py.NewFunc(fill.key, func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
				if len(args) < 3 {
					return nil, py.TypeErrorf(
						"%s() missing required positional arguments", fill.key)
				}
				streamOp, ok := args[0].(*opaque)
				if !ok {
					return nil, py.TypeErrorf("bad stream argument")
				}
				scope, ok := args[1].(*py.Dict)
				if !ok {
					return nil, py.TypeErrorf("bad context argument")
				}
				rcOp, ok := args[2].(*opaque)
				if !ok {
					return nil, py.TypeErrorf("bad rcontext argument")
				}
				domain, ctx, lang := defDomain, defCtx, defLang
				if len(args) > 3 {
					domain = args[3]
				}
				if len(args) > 4 {
					ctx = args[4]
				}
				if len(args) > 5 {
					lang = args[5]
				}
				sub := &renderState{
					tpl:   rs.tpl,
					out:   streamOp.v.(*outStream),
					scope: scope,
					rc:    rcOp.v.(*renderContext),
					// The slot filler is a nested function and sees the
					// locals of the macro that defined it.
					frame:     py.NewChildFrame(rs.frame, scope),
					domain:    domain,
					ctx:       ctx,
					lang:      lang,
					translate: rs.translate,
					decode:    rs.decode,
					onError:   rs.onError,
				}
				if err := execInstrs(body, sub); err != nil {
					return nil, err
				}
				return py.None, nil
			})
			if fill.extend {
				if existing, ok := rs.scope.ScopeGet(fill.key); ok {
					if l, ok := existing.(*py.List); ok {
						items := append([]py.Value{callback}, l.Items()...)
						*l = *py.NewList(items...)
						continue
					}
				}
			}
			rs.scope.ScopeSetLocal(fill.key, py.NewList(callback))
		}
		macro, err := fn(rs)
		if err != nil {
			return err
		}
		if exprToken != nil {
			rs.token = exprToken
		}
		include, err := py.GetAttr(macro, "include")
		if err != nil {
			return err
		}
		_, err = py.Call(include, []py.Value{
			&opaque{name: "stream", v: rs.out},
			rs.scope.ScopeCopy(),
			&opaque{name: "rcontext", v: rs.rc},
			rs.domain,
			rs.ctx,
			rs.lang,
		}, nil)
		if err != nil {
			return err
		}
		rs.scope.ScopeUpdate(rs.rc.vars)
		return nil
	}}, nil
}

// visitContext compiles a node with fresh name lookup helpers, as
// visit_Context does.
func (c *compiler) visitContext(n node) ([]instr, error) {
	return c.visit(n)
}

func (c *compiler) visitCodeBlock(t *nCodeBlock) ([]instr, error) {
	src := dedent(strings.Trim(t.source.text, "\n"))
	stmts, err := py.ParseStmts(src)
	if err != nil {
		return nil, err
	}
	if err := c.resolver.ResolveStmts(stmts); err != nil {
		return nil, err
	}
	token := t.source
	return []instr{func(rs *renderState) error {
		rs.token = token
		return rs.frame.Exec(stmts)
	}}, nil
}

// dedent implements textwrap.dedent.
func dedent(s string) string {
	lines := strings.Split(s, "\n")
	prefix := ""
	first := true
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if first {
			prefix = indent
			first = false
			continue
		}
		prefix = commonPrefix(prefix, indent)
	}
	if prefix == "" {
		return s
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = strings.TrimLeft(line, " \t")
			if lines[i] != "" {
				lines[i] = line
			}
			continue
		}
		lines[i] = strings.TrimPrefix(line, prefix)
	}
	return strings.Join(lines, "\n")
}

func commonPrefix(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}

// execInstrs runs a list of instructions.
func execInstrs(body []instr, rs *renderState) error {
	for _, in := range body {
		if err := in(rs); err != nil {
			return err
		}
	}
	return nil
}
