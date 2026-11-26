package glom

import "strings"

var (
	clsMatch      = newType("Match", "glom.matching", clsObject)
	clsRegex      = newType("Regex", "glom.matching", clsObject)
	clsAnd        = newType("And", "glom.matching", clsObject)
	clsOr         = newType("Or", "glom.matching", clsObject)
	clsNot        = newType("Not", "glom.matching", clsObject)
	clsMType      = newType("_MType", "glom.matching", clsObject)
	clsMSubspec   = newType("_MSubspec", "glom.matching", clsObject)
	clsMExpr      = newType("_MExpr", "glom.matching", clsObject)
	clsOptional   = newType("Optional", "glom.matching", clsObject)
	clsRequired   = newType("Required", "glom.matching", clsObject)
	clsSwitch     = newType("Switch", "glom.matching", clsObject)
	clsCheck      = newType("Check", "glom.matching", clsObject)
	clsValidErr   = newType("_ValidationError", "glom.matching", clsException)
	modeMatch     = &pyFunc{name: "_glom_match", kind: kindNative, module: "glom.matching", native: glomMatchMode}
	fnCheckTruthy = &pyFunc{name: "truthy", kind: kindNative, module: "glom.matching",
		fn: func(_ Value, args []Value, kw []KW) Value {
			return Bool(pyTruth(exactlyOne("truthy", args, kw)))
		}}
)

func newMatchError(format string, args ...Value) *pyExc {
	all := append([]Value{str(format)}, args...)
	e := &pyExc{cls: clsMatchError, args: all}
	e.getMessage = func() string { return bbformat(format, args...) }
	return e
}

func newTypeMatchError(actual, expected *pyType) *pyExc {
	format := "expected type {0.__name__}, not {1.__name__}"
	e := &pyExc{cls: clsTypeMatchError, args: []Value{str(format), expected, actual}}
	e.getMessage = func() string { return bbformat(format, expected, actual) }
	return e
}

// ---------------------------------------------------------------- Match

// Match is glom's Match.
type Match struct {
	spec       Value
	defaultVal Value
}

func (m *Match) typ() *pyType { return clsMatch }

// NewMatch is Match(spec, default=defaultValue); nil is not passing it.
func NewMatch(spec, defaultValue Value) *Match {
	d := Value(sMISSING)
	if defaultValue != nil {
		d = defaultValue
	}
	return &Match{spec: spec, defaultVal: d}
}

func (m *Match) glomit(target Value, scope *pyScope) Value {
	scope.setItem(MODE, modeMatch)
	var ret Value
	e := catchPy(func() { ret = scopeGlom(scope)(target, m.spec, scope) })
	if e != nil {
		if !isExcInstance(e, clsGlomError) {
			raiseExc(e)
		}
		if m.defaultVal == Value(sMISSING) {
			raiseExc(e)
		}
		return argVal(target, m.defaultVal, scope)
	}
	return ret
}

func (m *Match) reprStr() string { return "Match(" + bbrepr(m.spec) + ")" }

// Verify is match.verify(target).
func (m *Match) Verify(target Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	v, exc := glomRun(target, m, Options{}, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}

// Matches is match.matches(target).
func (m *Match) Matches(target Value) (res bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = false, panicToError(r)
		}
	}()
	_, exc := glomRun(target, m, Options{}, nil)
	if exc != nil {
		if isExcInstance(exc, clsGlomError) {
			return false, nil
		}
		return false, excToError(exc)
	}
	return true, nil
}

// ---------------------------------------------------------------- Regex

type regexSpec struct {
	pattern  string
	flags    int
	funcName string
	re       *pyRegex
}

func (r *regexSpec) typ() *pyType { return clsRegex }

// Regex is Regex(pattern, flags=flags, func=fn), fn being "" (None),
// "match", "search" or "fullmatch".
func Regex(pattern string, flags int, fn string) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch fn {
	case "", "match", "search", "fullmatch":
	default:
		raiseExc(valueErr("'func' must be one of None, fullmatch, match, search"))
	}
	re := reCompile(pattern, flags)
	return &regexSpec{pattern: pattern, flags: flags, funcName: fn, re: re}, nil
}

func (r *regexSpec) glomit(target Value, scope *pyScope) Value {
	switch target.(type) {
	case *pyStr, *pyBytes:
	default:
		raiseExc(newMatchError("{0!r} not valid as a Regex target -- expected {1!r}",
			target.typ(), newTuple([]Value{clsStr, clsBytes})))
	}
	var s string
	if t, ok := target.(*pyStr); ok {
		s = t.s
	} else {
		s = string(target.(*pyBytes).b)
	}
	kind := r.funcName
	if kind == "" {
		kind = "fullmatch"
	}
	m := r.re.run(s, kind)
	if m == nil {
		raiseExc(newMatchError("target did not match pattern {0!r}", str(r.pattern)))
	}
	for name, val := range m.groupDict(target) {
		scope.setItem(str(name), val)
	}
	return target
}

func (r *regexSpec) reprStr() string {
	args := "(" + bbrepr(str(r.pattern))
	if r.flags != 0 {
		args += ", flags=" + bbrepr(Int(int64(r.flags)))
	}
	if r.funcName != "" {
		args += ", func=" + r.funcName
	}
	args += ")"
	return "Regex" + args
}

// ---------------------------------------------------------------- M

type mType struct{}

func (*mType) typ() *pyType { return clsMType }

// M is glom's M.
var M Value = &mType{}

func (m *mType) glomit(target Value, scope *pyScope) Value {
	if pyTruth(target) {
		return target
	}
	raiseExc(newMatchError("{0!r} not truthy", target))
	return nil
}

func (m *mType) reprStr() string { return "M" }

func (m *mType) eqOp(other Value) Value { return &mExpr{lhs: m, op: "=", rhs: other} }

type mSubspec struct{ spec Value }

func (*mSubspec) typ() *pyType { return clsMSubspec }

func (m *mSubspec) eqOp(other Value) Value { return &mExpr{lhs: m, op: "=", rhs: other} }

func (m *mSubspec) reprStr() string { return "M(" + bbrepr(m.spec) + ")" }

func (m *mSubspec) glomit(target Value, scope *pyScope) Value {
	match := scopeGlom(scope)(target, m.spec, scope)
	if pyTruth(match) {
		return target
	}
	raiseExc(newMatchError("expected truthy value from {0!r}, got {1!r}", m.spec, match))
	return nil
}

type mExpr struct {
	lhs Value
	op  string
	rhs Value
}

func (*mExpr) typ() *pyType { return clsMExpr }

func (e *mExpr) glomit(target Value, scope *pyScope) Value {
	lhs, rhs := e.lhs, e.rhs
	if lhs == M {
		lhs = target
	}
	if rhs == M {
		rhs = target
	}
	if s, ok := lhs.(*mSubspec); ok {
		lhs = scopeGlom(scope)(target, s.spec, scope)
	}
	if s, ok := rhs.(*mSubspec); ok {
		rhs = scopeGlom(scope)(target, s.spec, scope)
	}
	var matched bool
	switch e.op {
	case "=":
		matched = pyTruth(pyEqRich(lhs, rhs))
	case "!":
		matched = !pyTruth(pyEqRich(lhs, rhs))
	case ">":
		matched = pyGreater(lhs, rhs)
	case "<":
		matched = pyLess(lhs, rhs)
	case "g":
		matched = pyGreaterEq(lhs, rhs)
	case "l":
		matched = pyLessEq(lhs, rhs)
	}
	if matched {
		return target
	}
	raiseExc(newMatchError("{0!r} {1} {2!r}", lhs, str(mOpName(e.op)), rhs))
	return nil
}

func mOpName(op string) string {
	switch op {
	case "=":
		return "=="
	case "!":
		return "!="
	case "g":
		return ">="
	case "l":
		return "<="
	}
	return op
}

func (e *mExpr) reprStr() string {
	return pyRepr(e.lhs) + " " + mOpName(e.op) + " " + pyRepr(e.rhs)
}

// MSub is M(spec).
func MSub(spec Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if _, ok := spec.(*TExpr); !ok {
		raiseExc(typeErr("M() only accepts T-style specs, not %s", spec.typ().Name))
	}
	return &mSubspec{spec: spec}, nil
}

// MCompare is lhs <op> rhs where one side is M or an M(...) subspec; op is
// "==", "!=", ">", "<", ">=" or "<=".
func MCompare(lhs Value, op string, rhs Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	var code string
	switch op {
	case "==":
		code = "="
	case "!=":
		code = "!"
	case ">":
		code = ">"
	case "<":
		code = "<"
	case ">=":
		code = "g"
	case "<=":
		code = "l"
	default:
		raiseExc(valueErr("unsupported comparison operator: %s", op))
	}
	if isMLike(lhs) {
		return &mExpr{lhs: lhs, op: code, rhs: rhs}, nil
	}
	if isMLike(rhs) {
		// Python resolves the reflected comparison on the M operand
		switch code {
		case "=", "!":
			return &mExpr{lhs: rhs, op: code, rhs: lhs}, nil
		case ">":
			return &mExpr{lhs: rhs, op: "<", rhs: lhs}, nil
		case "<":
			return &mExpr{lhs: rhs, op: ">", rhs: lhs}, nil
		case "g":
			return &mExpr{lhs: rhs, op: "l", rhs: lhs}, nil
		case "l":
			return &mExpr{lhs: rhs, op: "g", rhs: lhs}, nil
		}
	}
	raiseExc(typeErr("neither operand is M"))
	return nil, nil
}

func isMLike(v Value) bool {
	switch v.(type) {
	case *mType, *mSubspec:
		return true
	}
	return false
}

// ---------------------------------------------------------------- And/Or/Not

type boolSpec struct {
	cls        *pyType
	op         string
	children   []Value
	defaultVal Value
}

func (b *boolSpec) typ() *pyType { return b.cls }

func newBoolSpec(cls *pyType, op string, children []Value, defaultValue Value) *boolSpec {
	if len(children) == 0 {
		raiseExc(valueErr("need at least one operand for %s", cls.Name))
	}
	d := Value(sMISSING)
	if defaultValue != nil {
		d = defaultValue
	}
	return &boolSpec{cls: cls, op: op, children: children, defaultVal: d}
}

// And is And(*children, default=defaultValue); nil is not passing it.
func And(children []Value, defaultValue Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return newBoolSpec(clsAnd, "&", append([]Value(nil), children...), defaultValue), nil
}

// Or is Or(*children, default=defaultValue); nil is not passing it.
func Or(children []Value, defaultValue Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return newBoolSpec(clsOr, "|", append([]Value(nil), children...), defaultValue), nil
}

// Not is Not(child).
func Not(child Value) Value {
	return &notSpec{child: child}
}

func (b *boolSpec) glomit(target Value, scope *pyScope) Value {
	var ret Value
	e := catchPy(func() { ret = b.inner(target, scope) })
	if e != nil {
		if !isExcInstance(e, clsGlomError) {
			raiseExc(e)
		}
		if b.defaultVal != Value(sMISSING) {
			return argVal(target, b.defaultVal, scope)
		}
		raiseExc(e)
	}
	return ret
}

func (b *boolSpec) inner(target Value, scope *pyScope) Value {
	if b.cls == clsAnd {
		result := target
		for _, child := range b.children {
			result = scopeGlom(scope)(target, child, scope)
		}
		return result
	}
	for _, child := range b.children[:len(b.children)-1] {
		var res Value
		e := catchPy(func() { res = scopeGlom(scope)(target, child, scope) })
		if e == nil {
			return res
		}
		if !isExcInstance(e, clsGlomError) {
			raiseExc(e)
		}
	}
	return scopeGlom(scope)(target, b.children[len(b.children)-1], scope)
}

func boolChildRepr(child Value) string {
	if child == M {
		return pyRepr(child)
	}
	if _, ok := child.(*mExpr); ok {
		return "(" + bbrepr(child) + ")"
	}
	return bbrepr(child)
}

func mRepr(v Value) bool {
	switch t := v.(type) {
	case *mType, *mSubspec, *mExpr:
		return true
	case *boolSpec:
		return t.mReprChildren()
	case *notSpec:
		return t.mReprChild()
	}
	return false
}

func (b *boolSpec) mReprChildren() bool {
	first := b.children[0]
	switch first.(type) {
	case *mType, *mExpr:
		return true
	}
	switch first.(type) {
	case *boolSpec, *notSpec:
		return mRepr(first)
	}
	return false
}

func (b *boolSpec) reprStr() string {
	childReprs := make([]string, 0, len(b.children))
	for _, c := range b.children {
		childReprs = append(childReprs, boolChildRepr(c))
	}
	if b.mReprChildren() && b.defaultVal == Value(sMISSING) {
		return strings.Join(childReprs, " "+b.op+" ")
	}
	if b.defaultVal != Value(sMISSING) {
		childReprs = append(childReprs, "default="+pyRepr(b.defaultVal))
	}
	return b.cls.Name + "(" + strings.Join(childReprs, ", ") + ")"
}

type notSpec struct{ child Value }

func (*notSpec) typ() *pyType { return clsNot }

func (n *notSpec) glomit(target Value, scope *pyScope) Value {
	e := catchPy(func() { scopeGlom(scope)(target, n.child, scope) })
	if e != nil {
		if !isExcInstance(e, clsGlomError) {
			raiseExc(e)
		}
		return target
	}
	raiseExc(&pyExc{cls: clsGlomError, args: []Value{str("child shouldn't have passed"), n.child}})
	return nil
}

func (n *notSpec) mReprChild() bool {
	switch n.child.(type) {
	case *mType, *mExpr:
		return true
	}
	switch n.child.(type) {
	case *boolSpec, *notSpec:
		return mRepr(n.child)
	}
	return false
}

func (n *notSpec) reprStr() string {
	if n.child == M {
		return "~M"
	}
	if n.mReprChild() {
		return "~(" + bbrepr(n.child) + ")"
	}
	return "Not(" + bbrepr(n.child) + ")"
}

// BitAnd is a & b.
func BitAnd(a, b Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch t := a.(type) {
	case *mType, *mSubspec, *mExpr:
		return newBoolSpec(clsAnd, "&", []Value{a, b}, nil), nil
	case *boolSpec:
		if t.cls == clsAnd {
			return newBoolSpec(clsAnd, "&", append(append([]Value(nil), t.children...), b), nil), nil
		}
		return newBoolSpec(clsAnd, "&", []Value{a, b}, nil), nil
	case *notSpec:
		return newBoolSpec(clsAnd, "&", []Value{a, b}, nil), nil
	}
	switch b.(type) {
	case *mType, *mExpr:
		// __rand__ keeps the M operand on the left
		return newBoolSpec(clsAnd, "&", []Value{b, a}, nil), nil
	}
	return bitOp("&", a, b), nil
}

// BitOr is a | b.
func BitOr(a, b Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch t := a.(type) {
	case *mType, *mSubspec, *mExpr:
		return newBoolSpec(clsOr, "|", []Value{a, b}, nil), nil
	case *boolSpec:
		if t.cls == clsOr {
			return newBoolSpec(clsOr, "|", append(append([]Value(nil), t.children...), b), nil), nil
		}
		return newBoolSpec(clsOr, "|", []Value{a, b}, nil), nil
	case *notSpec:
		return newBoolSpec(clsOr, "|", []Value{a, b}, nil), nil
	}
	return bitOp("|", a, b), nil
}

// Invert is ~a.
func Invert(a Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch a.(type) {
	case *mType, *mSubspec, *mExpr, *boolSpec, *notSpec:
		return Not(a), nil
	}
	return pyInvert(a), nil
}

// ---------------------------------------------------------------- keys

type optionalSpec struct {
	key        Value
	defaultVal Value
}

func (*optionalSpec) typ() *pyType { return clsOptional }

// Optional is Optional(key, default=defaultValue); nil is not passing it.
func Optional(key, defaultValue Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch key.(type) {
	case *requiredSpec, *optionalSpec:
		raiseExc(typeErr("double wrapping of Optional"))
	}
	pyHash(key)
	if precedence(key) != 0 {
		raiseExc(valueErr("Optional() keys must be == match constants, not %s", pyRepr(key)))
	}
	d := Value(sMISSING)
	if defaultValue != nil {
		d = defaultValue
	}
	return &optionalSpec{key: key, defaultVal: d}, nil
}

func (o *optionalSpec) glomit(target Value, scope *pyScope) Value {
	if !pyEq(target, o.key) {
		raiseExc(newMatchError("target {0} != spec {1}", target, o.key))
	}
	return target
}

func (o *optionalSpec) reprStr() string { return "Optional(" + bbrepr(o.key) + ")" }

type requiredSpec struct{ key Value }

func (*requiredSpec) typ() *pyType { return clsRequired }

// Required is Required(key).
func Required(key Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	switch key.(type) {
	case *requiredSpec, *optionalSpec:
		raiseExc(typeErr("double wrapping of Required"))
	}
	pyHash(key)
	if precedence(key) == 0 {
		raiseExc(valueErr("%s", "== match constants are already required: "+bbrepr(key)))
	}
	return &requiredSpec{key: key}, nil
}

func (r *requiredSpec) reprStr() string { return "Required(" + bbrepr(r.key) + ")" }

func precedence(match Value) int {
	switch t := match.(type) {
	case *requiredSpec:
		match = t.key
	case *optionalSpec:
		match = t.key
	}
	switch t := match.(type) {
	case *pyTuple:
		if len(t.items) == 0 {
			return 0
		}
		best := 0
		for _, item := range t.items {
			if p := precedence(item); p > best {
				best = p
			}
		}
		return best
	case *pySet:
		if !t.frozen {
			break
		}
		if t.used == 0 {
			return 0
		}
		best := 0
		for _, item := range t.elems() {
			if p := precedence(item); p > best {
				best = p
			}
		}
		return best
	}
	if _, ok := match.(*pyType); ok {
		return 2
	}
	if hasCallableGlomit(match) {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- match mode

func matchHandleDict(target Value, spec *pyDict, scope *pyScope) Value {
	td, ok := target.(*pyDict)
	if !ok {
		raiseExc(newTypeMatchError(target.typ(), clsDict))
	}
	specKeys := spec.keys()
	required := newSet(false)
	for _, key := range specKeys {
		_, isOpt := key.(*optionalSpec)
		_, isReq := key.(*requiredSpec)
		if (precedence(key) == 0 && !isOpt) || isReq {
			required.add(key)
		}
	}
	defaults := newDict()
	for _, key := range specKeys {
		if o, ok := key.(*optionalSpec); ok && o.defaultVal != Value(sMISSING) {
			defaults.setItem(o.key, o.defaultVal)
		}
	}
	result := newDict()
	for _, e := range td.items() {
		key, val := e.key, e.val
		matchedAny := false
		for _, maybeSpecKey := range specKeys {
			specKey := maybeSpecKey
			if r, ok := maybeSpecKey.(*requiredSpec); ok {
				specKey = r.key
			}
			var newKey Value
			err := catchPy(func() { newKey = scopeGlom(scope)(key, specKey, scope) })
			if err != nil {
				if !isExcInstance(err, clsGlomError) {
					raiseExc(err)
				}
				continue
			}
			key = newKey
			subspec, _ := spec.getItemOK(maybeSpecKey)
			result.setItem(key, scopeGlom(scope)(val, subspec, chainChild(scope)))
			required.discard(maybeSpecKey)
			matchedAny = true
			break
		}
		if !matchedAny {
			raiseExc(newMatchError("key {0!r} didn't match any of {1!r}", key, newList(specKeys)))
		}
	}
	for _, k := range defaults.keys() {
		if result.contains(k) {
			continue
		}
		d, _ := defaults.getItemOK(k)
		result.setItem(k, argVal(target, d, scope))
	}
	if required.used > 0 {
		var parts []string
		for _, r := range required.elems() {
			parts = append(parts, bbrepr(r))
		}
		raiseExc(newMatchError("target missing expected keys: {0}", str(strings.Join(parts, ", "))))
	}
	return result
}

func glomMatchMode(target, spec Value, scope *pyScope) Value {
	if t, ok := spec.(*pyType); ok {
		if !isInstance(target, t) {
			raiseExc(newTypeMatchError(target.typ(), t))
		}
		return target
	}
	switch sp := spec.(type) {
	case *pyDict:
		return matchHandleDict(target, sp, scope)
	case *pyList:
		if _, ok := target.(*pyList); !ok {
			raiseExc(newTypeMatchError(target.typ(), clsList))
		}
		return matchSequence(target, sp.items, spec, scope)
	case *pySet:
		ts, ok := target.(*pySet)
		if !ok || ts.frozen != sp.frozen {
			raiseExc(newTypeMatchError(target.typ(), spec.typ()))
		}
		return matchSequence(target, sp.elems(), spec, scope)
	case *pyTuple:
		tt, ok := target.(*pyTuple)
		if !ok {
			raiseExc(newTypeMatchError(target.typ(), clsTuple))
		}
		if len(tt.items) != len(sp.items) {
			raiseExc(newMatchError("{0!r} does not match {1!r}", target, spec))
		}
		result := make([]Value, 0, len(sp.items))
		for i, subSpec := range sp.items {
			result = append(result, scopeGlom(scope)(tt.items[i], subSpec, scope))
		}
		return newTuple(result)
	}
	if pyCallable(spec) {
		var res Value
		e := catchPy(func() { res = pyCall(spec, []Value{target}, nil) })
		if e != nil {
			name := spec.typ().Name
			if v, ok := pyGetAttrOK(spec, "__name__"); ok {
				name = pyStrOf(v)
			}
			raiseExc(newMatchError("{0}({1!r}) did not validate (got exception {2!r})",
				str(name), target, e))
		}
		if pyTruth(res) {
			return target
		}
		name := spec.typ().Name
		if v, ok := pyGetAttrOK(spec, "__name__"); ok {
			name = pyStrOf(v)
		}
		raiseExc(newMatchError("{0}({1!r}) did not validate (non truthy return)", str(name), target))
	}
	if !pyEq(target, spec) {
		raiseExc(newMatchError("{0!r} does not match {1!r}", target, spec))
	}
	return target
}

func matchSequence(target Value, children []Value, spec Value, scope *pyScope) Value {
	items := iterableItems(target, "match")
	result := []Value{}
	for _, item := range items {
		var lastError Value
		matched := false
		for _, child := range children {
			var res Value
			e := catchPy(func() { res = scopeGlom(scope)(item, child, scope) })
			if e == nil {
				result = append(result, res)
				matched = true
				break
			}
			if !isExcInstance(e, clsGlomError) {
				raiseExc(e)
			}
			lastError = e
		}
		if matched {
			continue
		}
		if pyTruth(target) && len(children) == 0 {
			raiseExc(newMatchError("{0!r} does not match empty {1}", target, str(spec.typ().Name)))
		}
		raiseExc(lastError)
	}
	if s, ok := spec.(*pySet); ok {
		out := newSet(s.frozen)
		for _, v := range result {
			out.add(v)
		}
		return out
	}
	return newList(result)
}

// ---------------------------------------------------------------- Switch

type switchSpec struct {
	cases      *pyList
	defaultVal Value
}

func (*switchSpec) typ() *pyType { return clsSwitch }

// Switch is Switch(cases, default=defaultValue); nil is not passing it.
func Switch(cases, defaultValue Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	var caseList *pyList
	switch c := cases.(type) {
	case *pyDict:
		items := []Value{}
		for _, e := range c.items() {
			items = append(items, newTuple([]Value{e.key, e.val}))
		}
		caseList = newList(items)
	case *pyList:
		caseList = c
	default:
		raiseExc(typeErr("expected cases argument to be of format {keyspec: valspec}"+
			" or [(keyspec, valspec)] not: %s", pyRepr(cases.typ())))
	}
	d := Value(sMISSING)
	if defaultValue != nil {
		d = defaultValue
	}
	s := &switchSpec{cases: caseList, defaultVal: d}
	if len(caseList.items) == 0 {
		raiseExc(valueErr("expected at least one case in Switch, got: %s", pyRepr(caseList)))
	}
	return s, nil
}

func (s *switchSpec) glomit(target Value, scope *pyScope) Value {
	for _, c := range s.cases.items {
		pair := sequenceAsSlice(c)
		if len(pair) != 2 {
			raiseExc(valueErr("too many values to unpack (expected 2)"))
		}
		keyspec, valspec := pair[0], pair[1]
		e := catchPy(func() { scopeGlom(scope)(target, keyspec, scope) })
		if e != nil {
			if !isExcInstance(e, clsGlomError) {
				raiseExc(e)
			}
			continue
		}
		return scopeGlom(scope)(target, valspec, chainChild(scope))
	}
	if s.defaultVal != Value(sMISSING) {
		return argVal(target, s.defaultVal, scope)
	}
	raiseExc(newMatchError("no matches for target in Switch"))
	return nil
}

func (s *switchSpec) reprStr() string { return "Switch(" + bbrepr(s.cases) + ")" }

// ---------------------------------------------------------------- Check

type checkSpec struct {
	spec       Value
	origKwargs []KW
	defaultVal Value
	validators []Value
	instanceOf []Value
	types      []Value
	vals       Value // the raw one_of iterable, or a 1-tuple for equal_to
	valItems   []Value
}

func (*checkSpec) typ() *pyType { return clsCheck }

// CheckOptions are Check's keyword arguments; nil fields are not passed.
type CheckOptions struct {
	Type       Value
	InstanceOf Value
	EqualTo    Value
	OneOf      Value
	Validate   Value
	Default    Value
}

// Check is Check(spec, **options); spec nil is not passing it.
func Check(spec Value, opts CheckOptions) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	c := &checkSpec{spec: spec}
	if spec == nil {
		c.spec = T
	}
	// _orig_kwargs follows the order the caller passed them in Python,
	// which format_invocation sorts anyway.
	add := func(name string, v Value) {
		if v != nil {
			c.origKwargs = append(c.origKwargs, KW{Name: name, Value: v})
		}
	}
	add("type", opts.Type)
	add("instance_of", opts.InstanceOf)
	add("equal_to", opts.EqualTo)
	add("one_of", opts.OneOf)
	add("validate", opts.Validate)
	add("default", opts.Default)

	c.defaultVal = sRaise
	if opts.Default != nil {
		c.defaultVal = opts.Default
	}
	hasOther := opts.Type != nil || opts.InstanceOf != nil || opts.EqualTo != nil ||
		opts.OneOf != nil
	validate := opts.Validate
	if validate == nil {
		if hasOther {
			validate = sMISSING
		} else {
			validate = fnCheckTruthy
		}
	}
	getArgVal := func(name, cond string, fn func(Value) bool, val Value, canBeEmpty bool) []Value {
		if val == Value(sMISSING) {
			return nil
		}
		var items []Value
		if !isIterable(val) {
			items = []Value{val}
		} else {
			items = iterableItems(val, name)
			if len(items) == 0 && !canBeEmpty {
				raiseExc(valueErr("expected %s argument to contain at least one value, not: %s",
					strRepr(name), pyRepr(val)))
			}
		}
		for _, v := range items {
			if !fn(v) {
				raiseExc(valueErr("expected %s argument to be %s, not: %s",
					strRepr(name), cond, pyRepr(v)))
			}
		}
		return items
	}
	isCallable := func(v Value) bool { return pyCallable(v) }
	isTypeVal := func(v Value) bool { _, ok := v.(*pyType); return ok }
	c.validators = getArgVal("validate", "callable", isCallable, validate, true)
	instOf := Value(sMISSING)
	if opts.InstanceOf != nil {
		instOf = opts.InstanceOf
	}
	c.instanceOf = getArgVal("instance_of", "a type", isTypeVal, instOf, false)
	typeArg := Value(sMISSING)
	if opts.Type != nil {
		typeArg = opts.Type
	}
	c.types = getArgVal("type", "a type", isTypeVal, typeArg, false)

	switch {
	case opts.EqualTo != nil:
		c.vals = newTuple([]Value{opts.EqualTo})
		c.valItems = []Value{opts.EqualTo}
		if opts.OneOf != nil {
			raiseExc(typeErr("expected \"one_of\" argument to be unset when \"equal_to\" argument is passed"))
		}
	case opts.OneOf != nil:
		if !isIterable(opts.OneOf) {
			raiseExc(valueErr("expected \"one_of\" argument to be iterable , not: %s", pyRepr(opts.OneOf)))
		}
		if !pyTruth(opts.OneOf) {
			raiseExc(valueErr("expected \"one_of\" to contain at least one value, not: %s", pyRepr(opts.OneOf)))
		}
		c.vals = opts.OneOf
		c.valItems = iterableItems(opts.OneOf, "one_of")
	default:
		c.vals = emptyTuple
	}
	return c, nil
}

func (c *checkSpec) glomit(target Value, scope *pyScope) Value {
	ret := target
	var errs []Value
	if c.spec != Value(T) {
		target = scopeGlom(scope)(target, c.spec, scope)
	}
	if len(c.types) > 0 {
		found := false
		for _, t := range c.types {
			if t == Value(target.typ()) {
				found = true
				break
			}
		}
		if !found {
			if c.defaultVal != Value(sRaise) {
				return argVal(target, c.defaultVal, scope)
			}
			var expected string
			if len(c.types) == 1 {
				expected = strRepr(c.types[0].(*pyType).Name)
			} else {
				names := make([]Value, len(c.types))
				for i, t := range c.types {
					names[i] = str(t.(*pyType).Name)
				}
				expected = pyRepr(newTuple(names))
			}
			errs = append(errs, str("expected type to be "+expected+", found type "+
				strRepr(target.typ().Name)))
		}
	}
	if pyTruth(c.vals) && !pyContains(c.vals, target) {
		if c.defaultVal != Value(sRaise) {
			return argVal(target, c.defaultVal, scope)
		}
		if len(c.valItems) == 1 {
			errs = append(errs, str("expected "+pyStrOf(c.valItems[0])+", found "+pyStrOf(target)))
		} else {
			errs = append(errs, str("expected one of "+pyStrOf(c.vals)+", found "+pyStrOf(target)))
		}
	}
	if len(c.validators) > 0 {
		for _, validator := range c.validators {
			var res Value
			e := catchPy(func() {
				res = pyCall(validator, []Value{target}, nil)
				if b, ok := res.(*pyBool); ok && !b.b {
					raiseExc(&pyExc{cls: clsValidErr})
				}
			})
			if e != nil {
				name := Value(None())
				if v, ok := pyGetAttrOK(validator, "__name__"); ok {
					name = v
				}
				msg := "expected " + pyRepr(name) + " check to validate target"
				if isExcInstance(e, clsValidErr) {
					if c.defaultVal != Value(sRaise) {
						return c.defaultVal
					}
				} else {
					msg += " (got exception: " + pyRepr(e) + ")"
				}
				errs = append(errs, str(msg))
			}
		}
	}
	if len(c.instanceOf) > 0 {
		found := false
		for _, t := range c.instanceOf {
			if isInstance(target, t.(*pyType)) {
				found = true
				break
			}
		}
		if !found {
			if c.defaultVal != Value(sRaise) {
				return argVal(target, c.defaultVal, scope)
			}
			var expected string
			if len(c.instanceOf) == 1 {
				expected = strRepr(c.instanceOf[0].(*pyType).Name)
			} else {
				names := make([]Value, len(c.instanceOf))
				for i, t := range c.instanceOf {
					names[i] = str(t.(*pyType).Name)
				}
				expected = pyRepr(newTuple(names))
			}
			errs = append(errs, str("expected instance of "+expected+", found instance of "+
				strRepr(target.typ().Name)))
		}
	}
	if len(errs) > 0 {
		raiseExc(newCheckError(errs, c, scope.getItem(clsPath)))
	}
	return ret
}

func (c *checkSpec) reprStr() string {
	var posargs []Value
	if c.spec != Value(T) {
		posargs = []Value{c.spec}
	}
	return formatInvocationSorted("Check", posargs, c.origKwargs)
}

func newCheckError(msgs []Value, check *checkSpec, path Value) *pyExc {
	e := &pyExc{cls: clsCheckError, args: []Value{newList(msgs), check, path},
		path: path, checkMsg: msgs}
	e.getMessage = func() string {
		msg := "target at path " + pyRepr(path) + " failed check,"
		if check.spec != Value(T) {
			msg += " subtarget at " + pyRepr(check.spec)
		}
		if len(msgs) == 1 {
			msg += " got error: " + pyRepr(msgs[0])
		} else {
			msg += " got " + itoa(len(msgs)) + " errors: " + pyRepr(newList(msgs))
		}
		return msg
	}
	e.reprFn = func() string {
		return "CheckError(" + pyRepr(newList(msgs)) + ", " + pyRepr(check) + ", " + pyRepr(path) + ")"
	}
	return e
}
