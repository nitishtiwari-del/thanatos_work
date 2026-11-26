// Expression evaluation, function calls and operators.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"math"
	"math/big"
	"strings"
)

func (in *interp) evalExpr(f *frame, e expr) (Value, error) {
	switch t := e.(type) {
	case nil:
		return nil, nil
	case *constExpr:
		return t.val, nil
	case *symbolExpr:
		return t.val, nil
	case *nameExpr:
		return f.resolveLoad(t.id)
	case *attrExpr:
		v, err := in.evalExpr(f, t.val)
		if err != nil {
			return nil, err
		}
		return pyGetAttr(v, t.attr)
	case *subExpr:
		v, err := in.evalExpr(f, t.val)
		if err != nil {
			return nil, err
		}
		key, err := in.evalExpr(f, t.index)
		if err != nil {
			return nil, err
		}
		return pyGetItem(v, key)
	case *sliceExpr:
		return in.evalSlice(f, t)
	case *tupleExpr:
		if t.kind == 1 {
			return nil, raiseErr(newExc("SyntaxError", strVal("cannot use tuple store as value")))
		}
		items := make([]Value, len(t.items))
		for i, it := range t.items {
			v, err := in.evalExpr(f, it)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return &pyTupleT{items}, nil
	case *listExpr:
		items := make([]Value, len(t.items))
		for i, it := range t.items {
			v, err := in.evalExpr(f, it)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return &pyListT{items}, nil
	case *dictExpr:
		d := newDict()
		for i := range t.keys {
			k, err := in.evalExpr(f, t.keys[i])
			if err != nil {
				return nil, err
			}
			v, err := in.evalExpr(f, t.vals[i])
			if err != nil {
				return nil, err
			}
			if err := d.set(k, v); err != nil {
				return nil, err
			}
		}
		return d, nil
	case *setExpr:
		s := newSetVal()
		for _, it := range t.items {
			v, err := in.evalExpr(f, it)
			if err != nil {
				return nil, err
			}
			if err := s.add(v); err != nil {
				return nil, err
			}
		}
		return s, nil
	case *callExpr:
		return in.evalCall(f, t)
	case *binExpr:
		l, err := in.evalExpr(f, t.left)
		if err != nil {
			return nil, err
		}
		r, err := in.evalExpr(f, t.right)
		if err != nil {
			return nil, err
		}
		return in.binaryOp(f, l, t.op, r)
	case *boolOpExpr:
		return in.evalBoolOp(f, t)
	case *unaryExpr:
		return in.evalUnary(f, t)
	case *compareExpr:
		return in.evalCompare(f, t)
	case *ifExpExpr:
		test, err := in.evalExpr(f, t.test)
		if err != nil {
			return nil, err
		}
		truth, err := pyTruth(test)
		if err != nil {
			return nil, err
		}
		if truth {
			return in.evalExpr(f, t.body)
		}
		return in.evalExpr(f, t.orelse)
	case *lambdaExpr:
		return in.makeLambda(f, t), nil
	case *listCompExpr:
		var items []Value
		err := in.iterComprehension(f, t.clauses, func() error {
			v, err := in.evalExpr(f, t.item)
			if err != nil {
				return err
			}
			items = append(items, v)
			return nil
		})
		if err != nil {
			return nil, err
		}
		return &pyListT{items}, nil
	case *setCompExpr:
		s := newSetVal()
		err := in.iterComprehension(f, t.clauses, func() error {
			v, err := in.evalExpr(f, t.item)
			if err != nil {
				return err
			}
			return s.add(v)
		})
		if err != nil {
			return nil, err
		}
		return s, nil
	case *dictCompExpr:
		d := newDict()
		err := in.iterComprehension(f, t.clauses, func() error {
			k, err := in.evalExpr(f, t.key)
			if err != nil {
				return err
			}
			v, err := in.evalExpr(f, t.val)
			if err != nil {
				return err
			}
			return d.set(k, v)
		})
		if err != nil {
			return nil, err
		}
		return d, nil
	case *genExpExpr:
		return in.makeGenExp(f, t), nil
	case *joinedStrExpr:
		var b strings.Builder
		for _, p := range t.parts {
			v, err := in.evalExpr(f, p)
			if err != nil {
				return nil, err
			}
			s, err := strOf(v)
			if err != nil {
				return nil, err
			}
			b.WriteString(s)
		}
		return strVal(b.String()), nil
	case *formattedValueExpr:
		return in.evalFormattedValue(f, t)
	case *starredExpr:
		return nil, raiseTypeErr("can't use starred expression here")
	}
	return nil, raiseErr(newExc("SyntaxError", strVal("unknown expression")))
}

func (in *interp) evalSlice(f *frame, t *sliceExpr) (Value, error) {
	get := func(e expr) (Value, error) {
		if e == nil {
			return nil, nil
		}
		return in.evalExpr(f, e)
	}
	low, err := get(t.low)
	if err != nil {
		return nil, err
	}
	high, err := get(t.high)
	if err != nil {
		return nil, err
	}
	step, err := get(t.step)
	if err != nil {
		return nil, err
	}
	return &pySliceT{low, high, step}, nil
}

func (in *interp) binaryOp(f *frame, l Value, op string, r Value) (Value, error) {
	switch op {
	case "+":
		return pyAdd(l, r)
	case "-":
		return pySub(l, r)
	case "*":
		return pyMul(l, r)
	case "/":
		return pyTrueDiv(l, r)
	case "//":
		q, _, err := pyDivMod(l, r)
		return q, err
	case "%":
		if ls, ok := l.(*pyStrT); ok {
			return pyFormatPercent(ls, r)
		}
		if _, ok := l.(*pyBytesT); ok {
			return nil, raiseTypeErr("not all arguments converted during bytes formatting")
		}
		_, m, err := pyDivMod(l, r)
		return m, err
	case "**":
		return pyPow(l, r)
	case "<<":
		return pyLShift(l, r)
	case ">>":
		return pyRShift(l, r)
	case "&":
		return pyBitAnd(l, r)
	case "|":
		return pyBitOr(l, r)
	case "^":
		return pyBitXor(l, r)
	case "==":
		eq, err := pyEq(l, r)
		return Bool(eq), err
	case "!=":
		eq, err := pyEq(l, r)
		return Bool(!eq), err
	case "<", "<=", ">", ">=":
		return in.compareValues(l, op, r)
	case "is":
		return Bool(pyIsIdentical(l, r)), nil
	case "is not":
		return Bool(!pyIsIdentical(l, r)), nil
	case "in":
		found, err := pyContains(r, l)
		if err != nil {
			return nil, err
		}
		return Bool(found), nil
	case "not in":
		found, err := pyContains(r, l)
		if err != nil {
			return nil, err
		}
		return Bool(!found), nil
	}
	return nil, raiseNotImplementedType(op, l, r)
}

func (in *interp) compareValues(l Value, op string, r Value) (Value, error) {
	c, err := pyCompare(l, r)
	if err != nil {
		return nil, err
	}
	if c == 2 { // unordered (NaN involved)
		switch op {
		case "<":
			return Bool(false), nil
		case "<=":
			if lf, ok := l.(*pyFloatT); ok {
				if rf, ok2 := r.(*pyFloatT); ok2 {
					return Bool(lf.v <= rf.v), nil
				}
			}
			return Bool(false), nil
		case ">":
			return Bool(false), nil
		default:
			if lf, ok := l.(*pyFloatT); ok {
				if rf, ok2 := r.(*pyFloatT); ok2 {
					return Bool(lf.v >= rf.v), nil
				}
			}
			return Bool(false), nil
		}
	}
	switch op {
	case "<":
		return Bool(c < 0), nil
	case "<=":
		return Bool(c <= 0), nil
	case ">":
		return Bool(c > 0), nil
	default:
		return Bool(c >= 0), nil
	}
}

func (in *interp) evalBoolOp(f *frame, t *boolOpExpr) (Value, error) {
	var last Value = NoneVal
	for _, v := range t.values {
		val, err := in.evalExpr(f, v)
		if err != nil {
			return nil, err
		}
		last = val
		truth, err := pyTruth(val)
		if err != nil {
			return nil, err
		}
		if t.op == "and" && !truth {
			return val, nil
		}
		if t.op == "or" && truth {
			return val, nil
		}
	}
	return last, nil
}

func (in *interp) evalUnary(f *frame, t *unaryExpr) (Value, error) {
	v, err := in.evalExpr(f, t.operand)
	if err != nil {
		return nil, err
	}
	switch t.op {
	case "not":
		truth, err := pyTruth(v)
		if err != nil {
			return nil, err
		}
		return Bool(!truth), nil
	case "-":
		return pyNegate(v)
	case "+":
		return pyPos(v)
	case "~":
		return pyInvert(v)
	}
	return nil, raiseUnaryTypeErr(t.op, v)
}

func (in *interp) evalCompare(f *frame, t *compareExpr) (Value, error) {
	left, err := in.evalExpr(f, t.left)
	if err != nil {
		return nil, err
	}
	for i, op := range t.ops {
		right, err := in.evalExpr(f, t.right[i])
		if err != nil {
			return nil, err
		}
		res, err := in.binaryOp(f, left, op, right)
		if err != nil {
			return nil, err
		}
		truth, err := pyTruth(res)
		if err != nil {
			return nil, err
		}
		if !truth {
			return FalseVal, nil
		}
		left = right
	}
	return TrueVal, nil
}

func (in *interp) evalFormattedValue(f *frame, t *formattedValueExpr) (Value, error) {
	v, err := in.evalExpr(f, t.val)
	if err != nil {
		return nil, err
	}
	if t.debugText != "" {
		var s string
		if t.formatSpec != nil {
			spec, err := in.evalExpr(f, t.formatSpec)
			if err != nil {
				return nil, err
			}
			s, err = formatValue(v, mustGoStr(spec), t.conversion)
		} else {
			s, err = reprOf(v)
		}
		if err != nil {
			return nil, err
		}
		return strVal(t.debugText + s), nil
	}
	if t.conversion == "r" || t.conversion == "a" {
		s, err := reprOf(v)
		if err != nil {
			return nil, err
		}
		v = strVal(s)
	} else if t.conversion == "s" {
		s, err := strOf(v)
		if err != nil {
			return nil, err
		}
		v = strVal(s)
	}
	if t.formatSpec != nil {
		spec, err := in.evalExpr(f, t.formatSpec)
		if err != nil {
			return nil, err
		}
		specStr, err := strOf(spec)
		if err != nil {
			return nil, err
		}
		s, err := formatValue(v, specStr, t.conversion)
		if err != nil {
			return nil, err
		}
		return strVal(s), nil
	}
	return v, nil
}

// iterComprehension runs the nested clauses of a comprehension, calling
// emit for each item that passes all conditions.
func (in *interp) iterComprehension(f *frame, clauses []compClause, emit func() error) error {
	var rec func(ci int) error
	rec = func(ci int) error {
		if ci == len(clauses) {
			return emit()
		}
		cl := clauses[ci]
		iter, err := in.evalExpr(f, cl.iter)
		if err != nil {
			return err
		}
		it, err := iterOf(iter, false)
		if err != nil {
			return err
		}
		defer it.cleanup()
		for {
			item, ok := it.next()
			if !ok {
				return nil
			}
			if err := in.assignTo(f, cl.target[0], item); err != nil {
				return err
			}
			ok2 := true
			for _, cd := range cl.conds {
				cv, err := in.evalExpr(f, cd)
				if err != nil {
					return err
				}
				truth, err := pyTruth(cv)
				if err != nil {
					return err
				}
				if !truth {
					ok2 = false
					break
				}
			}
			if !ok2 {
				continue
			}
			if err := rec(ci + 1); err != nil {
				return err
			}
		}
	}
	return rec(0)
}

// makeGenExp creates a semi-lazy generator: values are materialized on the
// first next() call.
func (in *interp) makeGenExp(f *frame, t *genExpExpr) Value {
	g := &pyGenT{name: "genexpr"}
	var pulled bool
	var items []Value
	var err error
	g.next = func() (Value, error, bool) {
		if !pulled {
			pulled = true
			err = in.iterComprehension(f, t.clauses, func() error {
				v, ierr := in.evalExpr(f, t.item)
				if ierr != nil {
					return ierr
				}
				items = append(items, v)
				return nil
			})
			if err != nil {
				return nil, err, true
			}
		}
		if len(items) == 0 {
			return nil, nil, true
		}
		v := items[0]
		items = items[1:]
		return v, nil, false
	}
	return g
}

// ---------------------------------------------------------------- functions

func (in *interp) makeFunction(f *frame, t *funcDefStmt) Value {
	code := &pyFuncCode{
		name:         t.name,
		params:       paramsFromDecls(t.params),
		body:         t.body,
		frame:        f,
		frameGlobals: f.globals,
		defaults:     defaultExprs(t.params),
		decls:        t.params,
	}
	in.analysisFor(code, t.params, t.body)
	return &pyFuncT{name: t.name, code: code}
}

func paramsFromDecls(decls []paramDecl) []paramInfo {
	out := make([]paramInfo, len(decls))
	for i, d := range decls {
		kind := 0
		switch d.kind {
		case 1:
			kind = 1
		case 2:
			kind = 2
		case 3:
			kind = 3
		}
		out[i] = paramInfo{name: d.name, kind: kind}
	}
	return out
}

func defaultExprs(decls []paramDecl) []expr {
	var out []expr
	for _, d := range decls {
		if d.deflt != nil {
			out = append(out, d.deflt)
		}
	}
	return out
}

func (in *interp) makeLambda(f *frame, t *lambdaExpr) Value {
	code := &pyFuncCode{
		name:         "<lambda>",
		params:       paramsFromDecls(t.params),
		body:         []stmt{&returnStmt{val: t.body}},
		frame:        f,
		frameGlobals: f.globals,
		defaults:     defaultExprs(t.params),
		decls:        t.params,
	}
	in.analysisFor(code, t.params, code.body)
	return &pyFuncT{name: "<lambda>", code: code}
}

// callValue invokes a callable value.
func (in *interp) callValue(fn Value, args []Value, kwargs []Keyword) (Value, error) {
	switch t := fn.(type) {
	case *pyFuncT:
		return in.callFunc(t, args, kwargs)
	case *pyTypeT:
		return in.callType(t, args, kwargs)
	case *pyClassT:
		return in.callClass(t, args, kwargs)
	case *pyObjectT:
		if t.o.Call != nil {
			v, err := t.o.Call(args, kwargs)
			if err != nil {
				return nil, hostErrorToPy(err)
			}
			return v, nil
		}
		return nil, raiseTypeErr("'%s' object is not callable", typeName(fn))
	case *pyMacroT:
		return nil, raiseTypeErr("'Macro' object is not callable")
	case *pyViewT:
		return nil, raiseTypeErr("'dict_%s' object is not callable", t.kind)
	case *pyRangeT:
		return nil, raiseTypeErr("'range' object is not callable")
	case *pyIterT:
		return nil, raiseTypeErr("'%s' object is not callable", t.typeName)
	case *pyGenT:
		return nil, raiseTypeErr("'generator' object is not callable")
	case *pyExcT:
		return nil, raiseTypeErr("'%s' object is not callable", typeName(fn))
	}
	return nil, raiseTypeErr("'%s' object is not callable", typeName(fn))
}

// hostErrorToPy converts an error returned by a host hook.
func hostErrorToPy(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return raiseErr(e.exc)
	}
	if p, ok := err.(*pyError); ok {
		return p
	}
	return raiseErr(newExc("RuntimeError", strVal(err.Error())))
}

func (in *interp) callFunc(fn *pyFuncT, args []Value, kwargs []Keyword) (Value, error) {
	if fn.goFn != nil {
		fargs := args
		if fn.self != nil {
			fargs = append([]Value{fn.self}, args...)
		}
		return fn.goFn(fargs, kwargs)
	}
	code := fn.code
	if code == nil {
		return nil, raiseTypeErr("'%s' object is not callable", typeName(fn))
	}
	nf := newFrame(code.frame, code.frameGlobals, code.frame.builtins)
	a := in.analysisFor(code, code.decls, code.body)
	nf.localsSet = a.locals
	nf.globalSet = a.globals
	if err := in.bindArgs(nf, code, args, kwargs); err != nil {
		return nil, err
	}
	if err := in.execStmts(nf, code.body); err != nil {
		return nil, err
	}
	if nf.signal == sigReturn {
		return nf.retValue, nil
	}
	return NoneVal, nil
}

// bindArgs binds call arguments to the function's parameters.
func (in *interp) bindArgs(nf *frame, code *pyFuncCode, args []Value, kwargs []Keyword) error {
	var posNames []string
	var posDefaults []expr
	starIdx := -1
	kwStar := false
	var kwOnly []paramDecl
	afterStar := false
	for _, d := range code.decls {
		switch d.kind {
		case 0:
			posNames = append(posNames, d.name)
			if d.deflt != nil {
				posDefaults = append(posDefaults, d.deflt)
			} else if len(posDefaults) > 0 {
				return raiseTypeErr("non-default argument follows default argument")
			}
		case 1:
			starIdx = len(posNames)
			afterStar = true
		case 2:
			kwOnly = append(kwOnly, d)
		case 3:
			kwStar = true
		}
	}
	// map from name to declaration for defaults
	defMap := map[string]expr{}
	for _, d := range code.decls {
		if d.deflt != nil {
			defMap[d.name] = d.deflt
		}
	}
	// keyword lookup helper
	kwVal := func(name string) (Value, bool) {
		for _, kv := range kwargs {
			if kv.Name == name {
				return kv.Value, true
			}
		}
		return nil, false
	}
	// positional binding
	ai := 0
	for _, name := range posNames {
		if ai < len(args) {
			nf.locals[name] = args[ai]
			ai++
			continue
		}
		if kv, ok := kwVal(name); ok {
			// conflict check: position filled by kw, that's fine
			nf.locals[name] = kv
			continue
		}
		if d, ok := defMap[name]; ok {
			v, err := in.evalExpr(code.frame, d)
			if err != nil {
				return err
			}
			nf.locals[name] = v
			continue
		}
		if starIdx >= 0 {
			// gather rest below
			break
		}
		return raiseTypeErr("%s() missing %d required positional argument%s: '%s'",
			code.name, len(posNames)-ai, plural(len(posNames)-ai), name)
	}
	// star-args
	if starIdx >= 0 {
		var rest []Value
		if ai < len(args) {
			rest = append(rest, args[ai:]...)
		}
		name := code.decls[starIdx].name
		_ = name
		nf.locals[code.decls[starIdx].name] = &pyTupleT{rest}
		// continue binding remaining positional names (keyword-only handled
		// separately; but names after * with no default are keyword-only
		// and thus handled below)
	} else if ai < len(args) {
		return raiseTypeErr("%s() takes from %d to %d positional arguments but %d were given",
			code.name, len(posNames)-len(posDefaults), len(posNames), len(args))
	}
	// keyword-only params
	for _, d := range kwOnly {
		if kv, ok := kwVal(d.name); ok {
			nf.locals[d.name] = kv
			continue
		}
		if d.deflt != nil {
			v, err := in.evalExpr(code.frame, d.deflt)
			if err != nil {
				return err
			}
			nf.locals[d.name] = v
			continue
		}
		return raiseTypeErr("%s() missing 1 required keyword-only argument: '%s'",
			code.name, d.name)
	}
	// **kwargs
	if kwStar {
		extra := newDict()
		for _, kv := range kwargs {
			known := false
			for _, name := range posNames {
				if name == kv.Name {
					known = true
				}
			}
			for _, d := range kwOnly {
				if d.name == kv.Name {
					known = true
				}
			}
			if !known {
				_ = extra.set(strVal(kv.Name), kv.Value)
			}
		}
		for _, d := range code.decls {
			if d.kind == 3 {
				nf.locals[d.name] = extra
			}
		}
	} else {
		// unknown keyword arguments
		for _, kv := range kwargs {
			known := false
			for _, name := range posNames {
				if name == kv.Name {
					known = true
				}
			}
			for _, d := range kwOnly {
				if d.name == kv.Name {
					known = true
				}
			}
			if !known {
				return raiseTypeErr("%s() got an unexpected keyword argument '%s'",
					code.name, kv.Name)
			}
		}
	}
	// duplicate positional/keyword conflicts
	for _, kv := range kwargs {
		for i, name := range posNames {
			if name == kv.Name && i < len(args) {
				return raiseTypeErr("%s() got multiple values for argument '%s'",
					code.name, kv.Name)
			}
		}
	}
	_ = posDefaults
	_ = afterStar
	return nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// ---------------------------------------------------------------- operators

func pyNegate(v Value) (Value, error) {
	switch t := v.(type) {
	case *pyIntT:
		return &pyIntT{new(big.Int).Neg(t.v)}, nil
	case *pyFloatT:
		return &pyFloatT{-t.v}, nil
	case *pyBoolT:
		return &pyIntT{big.NewInt(int64(-b2i2(t)))}, nil
	}
	return nil, raiseUnaryTypeErr("-", v)
}

func pyPos(v Value) (Value, error) {
	switch t := v.(type) {
	case *pyIntT:
		return t, nil
	case *pyFloatT:
		return t, nil
	case *pyBoolT:
		return intFromInt64(b2i2(t)), nil
	}
	return nil, raiseUnaryTypeErr("+", v)
}

func pyInvert(v Value) (Value, error) {
	if i, ok := v.(*pyIntT); ok {
		n := new(big.Int).Neg(i.v)
		n.Sub(n, bigOne)
		return &pyIntT{n}, nil
	}
	if b, ok := v.(*pyBoolT); ok {
		n := big.NewInt(int64(-b2i2(b)))
		n.Sub(n, bigOne)
		return &pyIntT{n}, nil
	}
	return nil, raiseUnaryTypeErr("~", v)
}

func pyTrueDiv(a, b Value) (Value, error) {
	af, aerr := toFloatValue(a)
	if aerr != nil {
		return nil, raiseNotImplementedType("/", a, b)
	}
	bf, berr := toFloatValue(b)
	if berr != nil {
		return nil, raiseNotImplementedType("/", a, b)
	}
	if bf.v == 0 {
		return nil, raiseZeroDiv("float division by zero")
	}
	return &pyFloatT{af.v / bf.v}, nil
}

func pyPow(a, b Value) (Value, error) {
	ai, aok := a.(*pyIntT)
	bi, bok := b.(*pyIntT)
	if aok && bok {
		if !bi.v.IsInt64() || bi.v.Int64() < 0 {
			if bi.v.Sign() < 0 {
				fa, err := bigToFloat(ai.v)
				if err != nil {
					return nil, err
				}
				if fa == 0 {
					return nil, raiseZeroDiv("0.0 cannot be raised to a negative power")
				}
				e, _ := toFloatValue(b)
				return &pyFloatT{math.Pow(fa, e.v)}, nil
			}
			return nil, raiseErr(newExc("OverflowError", strVal("exponent too large")))
		}
		e := bi.v.Int64()
		if e > 1_000_000 {
			return nil, raiseValueErr("integer exponent too large")
		}
		return &pyIntT{new(big.Int).Exp(ai.v, bi.v, nil)}, nil
	}
	af, aerr := toFloatValue(a)
	if aerr != nil {
		return nil, raiseNotImplementedType("** or pow()", a, b)
	}
	bf, berr := toFloatValue(b)
	if berr != nil {
		return nil, raiseNotImplementedType("** or pow()", a, b)
	}
	return &pyFloatT{math.Pow(af.v, bf.v)}, nil
}

func pyLShift(a, b Value) (Value, error) {
	ai, err := toIntValue(a)
	if err != nil {
		return nil, raiseNotImplementedType("<<", a, b)
	}
	bi, err := toIntValue(b)
	if err != nil {
		return nil, raiseNotImplementedType("<<", a, b)
	}
	if bi.v.Sign() < 0 {
		return nil, raiseValueErr("negative shift count")
	}
	if !bi.v.IsInt64() || bi.v.Int64() > 4096 {
		return nil, raiseOverflow("shift count too large")
	}
	return &pyIntT{new(big.Int).Lsh(ai.v, uint(bi.v.Int64()))}, nil
}

func pyRShift(a, b Value) (Value, error) {
	ai, err := toIntValue(a)
	if err != nil {
		return nil, raiseNotImplementedType(">>", a, b)
	}
	bi, err := toIntValue(b)
	if err != nil {
		return nil, raiseNotImplementedType(">>", a, b)
	}
	if bi.v.Sign() < 0 {
		return nil, raiseValueErr("negative shift count")
	}
	if !bi.v.IsInt64() {
		return nil, raiseOverflow("shift count too large")
	}
	n := bi.v.Int64()
	if n > 1_000_000 {
		return nil, raiseValueErr("shift count too large")
	}
	return &pyIntT{new(big.Int).Rsh(ai.v, uint(n))}, nil
}

func pyBitAnd(a, b Value) (Value, error) {
	ai, err := toIntValue(a)
	if err != nil {
		return nil, raiseNotImplementedType("&", a, b)
	}
	bi, err := toIntValue(b)
	if err != nil {
		return nil, raiseNotImplementedType("&", a, b)
	}
	return &pyIntT{new(big.Int).And(ai.v, bi.v)}, nil
}

func pyBitOr(a, b Value) (Value, error) {
	switch at := a.(type) {
	case *pySetT:
		if bs, ok := b.(*pySetT); ok {
			return setBinary(at, bs, "union")
		}
	case *pyFrozenSetT:
		if bs, ok := b.(*pySetT); ok {
			return setBinary(&at.pySetT, bs, "union")
		}
	}
	ai, err := toIntValue(a)
	if err != nil {
		return nil, raiseNotImplementedType("|", a, b)
	}
	bi, err := toIntValue(b)
	if err != nil {
		return nil, raiseNotImplementedType("|", a, b)
	}
	return &pyIntT{new(big.Int).Or(ai.v, bi.v)}, nil
}

func pyBitXor(a, b Value) (Value, error) {
	switch at := a.(type) {
	case *pySetT:
		if bs, ok := b.(*pySetT); ok {
			return setBinary(at, bs, "symdiff")
		}
	case *pyFrozenSetT:
		if bs, ok := b.(*pySetT); ok {
			return setBinary(&at.pySetT, bs, "symdiff")
		}
	}
	ai, err := toIntValue(a)
	if err != nil {
		return nil, raiseNotImplementedType("^", a, b)
	}
	bi, err := toIntValue(b)
	if err != nil {
		return nil, raiseNotImplementedType("^", a, b)
	}
	return &pyIntT{new(big.Int).Xor(ai.v, bi.v)}, nil
}

func setBinary(a, b *pySetT, op string) (Value, error) {
	var vals []Value
	if op == "union" {
		vals = append(vals, a.keys()...)
		for _, k := range b.keys() {
			h, err := pyHash(k)
			if err != nil {
				return nil, err
			}
			idx, _ := a.lookup(k, h)
			if idx < 0 {
				vals = append(vals, k)
			}
		}
	} else {
		for _, k := range a.keys() {
			h, err := pyHash(k)
			if err != nil {
				return nil, err
			}
			idx, _ := b.lookup(k, h)
			if idx < 0 {
				vals = append(vals, k)
			}
		}
		for _, k := range b.keys() {
			h, err := pyHash(k)
			if err != nil {
				return nil, err
			}
			idx, _ := a.lookup(k, h)
			if idx < 0 {
				vals = append(vals, k)
			}
		}
	}
	return buildSetLike(a, vals)
}

// pyContains implements item in container.
func pyContains(container, item Value) (bool, error) {
	switch t := container.(type) {
	case *pyStrT:
		sub, ok := item.(*pyStrT)
		if !ok {
			return false, raiseTypeErr("'in <string>' requires string as left operand, not %s", typeName(item))
		}
		return strings.Contains(t.v, sub.v), nil
	case *pyBytesT:
		switch si := item.(type) {
		case *pyBytesT:
			return bytesContains(t.v, si.v), nil
		case *pyIntT:
			if si.v.IsInt64() {
				c := si.v.Int64()
				if c < 0 || c > 255 {
					return false, raiseValueErr("byte must be in range(0, 256)")
				}
				return bytesContains(t.v, []byte{byte(c)}), nil
			}
			return false, raiseValueErr("byte must be in range(0, 256)")
		}
		return false, raiseTypeErr("a bytes-like object is required, not '%s'", typeName(item))
	case *pyListT:
		for _, it := range t.items {
			eq, err := pyEq(it, item)
			if err != nil {
				return false, err
			}
			if eq {
				return true, nil
			}
		}
		return false, nil
	case *pyTupleT:
		for _, it := range t.items {
			eq, err := pyEq(it, item)
			if err != nil {
				return false, err
			}
			if eq {
				return true, nil
			}
		}
		return false, nil
	case *pyDictT:
		_, found := t.get(item)
		return found, nil
	case *pySetT:
		return t.contains(item)
	case *pyFrozenSetT:
		return t.contains(item)
	case *pyRangeT:
		if ri, ok := item.(*pyIntT); ok {
			return rangeContains(t, ri), nil
		}
		if b, ok := item.(*pyBoolT); ok {
			return rangeContains(t, intFromInt64(b2i2(b))), nil
		}
		return false, nil
	case *pyObjectT:
		if t.o.Iter != nil {
			items, err := t.o.Iter()
			if err != nil {
				return false, err
			}
			for _, it := range items {
				eq, err := pyEq(it, item)
				if err != nil {
					return false, err
				}
				if eq {
					return true, nil
				}
			}
			return false, nil
		}
	}
	return false, raiseTypeErr("argument of type '%s' is not iterable", typeName(container))
}

func rangeContains(r *pyRangeT, item *pyIntT) bool {
	if r.step.Sign() > 0 {
		if item.v.Cmp(r.start) < 0 || item.v.Cmp(r.stop) >= 0 {
			return false
		}
	} else {
		if item.v.Cmp(r.start) > 0 || item.v.Cmp(r.stop) <= 0 {
			return false
		}
	}
	diff := new(big.Int).Sub(item.v, r.start)
	return new(big.Int).Rem(diff, r.step).Sign() == 0
}

func bytesContains(hay, needle []byte) bool {
	n := len(needle)
	if n == 0 {
		return true
	}
	if n > len(hay) {
		return false
	}
	for i := 0; i+n <= len(hay); i++ {
		if hay[i] == needle[0] && string(hay[i:i+n]) == string(needle) {
			return true
		}
	}
	return false
}

// unpackSequence unpacks a value into exactly n targets.
func unpackSequence(v Value, n int) ([]Value, error) {
	items, err := pyIterate(v)
	if err != nil {
		if n == 1 {
			return nil, raiseTypeErr("cannot unpack non-iterable %s object", typeName(v))
		}
		return nil, err
	}
	if len(items) != n {
		if len(items) < n {
			return nil, raiseValueErr("not enough values to unpack (expected %d, got %d)", n, len(items))
		}
		return nil, raiseValueErr("too many values to unpack (expected %d)", n)
	}
	return items, nil
}
