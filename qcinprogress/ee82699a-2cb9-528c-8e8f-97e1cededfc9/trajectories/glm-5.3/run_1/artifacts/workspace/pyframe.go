// Frames, scope analysis and statement execution.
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

// env is a module-level namespace (globals or builtins).
type env struct {
	names map[string]Value
}

func newEnv() *env { return &env{names: map[string]Value{}} }

func (e *env) get(name string) (Value, bool) {
	v, ok := e.names[name]
	return v, ok
}

func (e *env) set(name string, v Value) { e.names[name] = v }

// frame is a function execution scope.
type frame struct {
	locals    map[string]Value
	parent    *frame
	globals   *env
	builtins  *env
	localsSet map[string]bool
	globalSet map[string]bool
	excStack  []*pyExcT
	signal    int
	retValue  Value
}

const (
	sigNone = iota
	sigBreak
	sigContinue
	sigReturn
)

// analyzer computes the set of names a function binds.
type analyzer struct {
	locals   map[string]bool
	globals  map[string]bool
	inNested int
}

func analyzeFunction(params []paramDecl, body []stmt) (locals, globals map[string]bool) {
	a := &analyzer{locals: map[string]bool{}, globals: map[string]bool{}}
	for _, p := range params {
		if p.name != "" {
			a.locals[p.name] = true
		}
	}
	for _, s := range body {
		a.stmt(s)
	}
	for g := range a.globals {
		delete(a.locals, g)
	}
	return a.locals, a.globals
}

func (a *analyzer) mark(name string) {
	if a.inNested == 0 {
		a.locals[name] = true
	}
}

func (a *analyzer) target(e expr) {
	switch t := e.(type) {
	case *nameExpr:
		a.mark(t.id)
	case *tupleExpr:
		for _, it := range t.items {
			a.target(it)
		}
	case *starredExpr:
		a.target(t.val)
	case *attrExpr:
		a.expr(t.val)
	case *subExpr:
		a.expr(t.val)
		a.expr(t.index)
	}
}

func (a *analyzer) clausesOf(e expr) (item, key, val expr, clauses []compClause) {
	switch c := e.(type) {
	case *listCompExpr:
		return c.item, nil, nil, c.clauses
	case *setCompExpr:
		return c.item, nil, nil, c.clauses
	case *dictCompExpr:
		return nil, c.key, c.val, c.clauses
	case *genExpExpr:
		return c.item, nil, nil, c.clauses
	}
	return nil, nil, nil, nil
}

func (a *analyzer) expr(e expr) {
	switch t := e.(type) {
	case nil:
		return
	case *nameExpr:
		if t.kind == 1 {
			a.mark(t.id)
		}
	case *constExpr, *symbolExpr:
		return
	case *attrExpr:
		a.expr(t.val)
	case *subExpr:
		a.expr(t.val)
		a.expr(t.index)
	case *sliceExpr:
		a.expr(t.low)
		a.expr(t.high)
		a.expr(t.step)
	case *tupleExpr:
		for _, it := range t.items {
			if t.kind == 1 {
				a.target(it)
			} else {
				a.expr(it)
			}
		}
	case *listExpr:
		for _, it := range t.items {
			a.expr(it)
		}
	case *dictExpr:
		for i := range t.keys {
			a.expr(t.keys[i])
			a.expr(t.vals[i])
		}
	case *setExpr:
		for _, it := range t.items {
			a.expr(it)
		}
	case *callExpr:
		a.expr(t.fn)
		for _, ar := range t.args {
			a.expr(ar)
		}
		for _, kw := range t.kwargs {
			a.expr(kw.value)
		}
		a.expr(t.star)
		a.expr(t.dstar)
	case *binExpr:
		a.expr(t.left)
		a.expr(t.right)
	case *boolOpExpr:
		for _, v := range t.values {
			a.expr(v)
		}
	case *unaryExpr:
		a.expr(t.operand)
	case *compareExpr:
		a.expr(t.left)
		for _, r := range t.right {
			a.expr(r)
		}
	case *ifExpExpr:
		a.expr(t.test)
		a.expr(t.body)
		a.expr(t.orelse)
	case *lambdaExpr:
		a.inNested++
		a.expr(t.body)
		a.inNested--
	case *listCompExpr, *setCompExpr, *dictCompExpr, *genExpExpr:
		a.inNested++
		item, key, val, clauses := a.clausesOf(e)
		a.expr(item)
		a.expr(key)
		a.expr(val)
		for _, cl := range clauses {
			a.expr(cl.iter)
			for _, cd := range cl.conds {
				a.expr(cd)
			}
		}
		a.inNested--
	case *joinedStrExpr:
		for _, p := range t.parts {
			a.expr(p)
		}
	case *formattedValueExpr:
		a.expr(t.val)
		a.expr(t.formatSpec)
	case *starredExpr:
		a.expr(t.val)
	}
}

func (a *analyzer) stmt(s stmt) {
	switch t := s.(type) {
	case *assignStmt:
		for _, tg := range t.targets[:len(t.targets)-1] {
			a.target(tg)
		}
		a.expr(t.targets[len(t.targets)-1])
	case *augAssignStmt:
		a.target(t.target)
		a.expr(t.val)
	case *exprStmt:
		a.expr(t.val)
	case *ifStmt:
		a.expr(t.test)
		a.stmts(t.body)
		a.stmts(t.orelse)
	case *whileStmt:
		a.expr(t.test)
		a.stmts(t.body)
		a.stmts(t.orelse)
	case *forStmt:
		for _, tg := range t.target {
			a.target(tg)
		}
		a.expr(t.iter)
		a.stmts(t.body)
		a.stmts(t.orelse)
	case *funcDefStmt:
		a.mark(t.name)
	case *returnStmt:
		a.expr(t.val)
	case *passStmt, *breakStmt, *continueStmt, *nopStmt, *emitTextStmt, *setTokenStmt:
	case *delStmt:
		for _, tg := range t.targets {
			a.target(tg)
		}
	case *assertStmt:
		a.expr(t.test)
		a.expr(t.msg)
	case *raiseStmt:
		a.expr(t.exc)
		a.expr(t.cause)
	case *tryStmt:
		a.stmts(t.body)
		for _, h := range t.handlers {
			a.expr(h.typ)
			if h.name != "" {
				a.mark(h.name)
			}
			a.stmts(h.body)
		}
		a.stmts(t.orelse)
		a.stmts(t.finalbody)
	case *globalStmt:
		for _, n := range t.names {
			a.globals[n] = true
		}
	case *withStmt:
		for _, it := range t.items {
			a.expr(it.ctx)
			for _, v := range it.optVars {
				a.target(v)
			}
		}
		a.stmts(t.body)
	}
}

func (a *analyzer) stmts(list []stmt) {
	for _, s := range list {
		a.stmt(s)
	}
}

// ---------------------------------------------------------------- frames

func newFrame(parent *frame, globals, builtins *env) *frame {
	return &frame{
		locals:    map[string]Value{},
		parent:    parent,
		globals:   globals,
		builtins:  builtins,
		localsSet: map[string]bool{},
		globalSet: map[string]bool{},
	}
}

func moduleFrame(globals, builtins *env) *frame {
	f := newFrame(nil, globals, builtins)
	f.localsSet = nil
	return f
}

// resolveLoad finds a name per Python's LEGB rules.
func (f *frame) resolveLoad(name string) (Value, error) {
	if f.localsSet != nil && f.localsSet[name] {
		if v, ok := f.locals[name]; ok {
			return v, nil
		}
		return nil, raiseErr(newExc("UnboundLocalError", strVal(
			"cannot access local variable '"+name+"' where it is not associated with a value")))
	}
	for p := f.parent; p != nil; p = p.parent {
		if p.localsSet != nil && p.localsSet[name] {
			if v, ok := p.locals[name]; ok {
				return v, nil
			}
			return nil, raiseErr(newExc("NameError", strVal(
				"cannot access free variable '"+name+"' where it is not associated with a value in enclosing scope")))
		}
	}
	if v, ok := f.globals.get(name); ok {
		return v, nil
	}
	if v, ok := f.builtins.get(name); ok {
		return v, nil
	}
	return nil, raiseNameErr(name)
}

// setVar binds a name in the proper scope.
func (f *frame) setVar(name string, v Value) {
	if f.localsSet == nil {
		f.globals.set(name, v)
		return
	}
	if f.globalSet[name] {
		f.globals.set(name, v)
		return
	}
	if f.localsSet[name] {
		f.locals[name] = v
		return
	}
	for p := f.parent; p != nil; p = p.parent {
		if p.localsSet != nil && p.localsSet[name] {
			p.locals[name] = v
			return
		}
	}
	f.locals[name] = v
}

// ---------------------------------------------------------------- interp

type interp struct {
	builtins *env
	globals  *env
	analyses map[interface{}]*analysis
}

type analysis struct {
	locals  map[string]bool
	globals map[string]bool
}

func newInterp() *interp {
	i := &interp{builtins: newEnv(), globals: newEnv(), analyses: map[interface{}]*analysis{}}
	buildBuiltinEnv(i.builtins)
	return i
}

func (in *interp) analysisFor(key interface{}, params []paramDecl, body []stmt) *analysis {
	if a, ok := in.analyses[key]; ok {
		return a
	}
	locals, globals := analyzeFunction(params, body)
	a := &analysis{locals: locals, globals: globals}
	in.analyses[key] = a
	return a
}

// runModule executes module-level statements.
func (in *interp) runModule(body []stmt) (*frame, error) {
	f := moduleFrame(in.globals, in.builtins)
	err := in.execStmts(f, body)
	return f, err
}

func (in *interp) execStmts(f *frame, list []stmt) error {
	for _, s := range list {
		if err := in.execStmt(f, s); err != nil {
			return err
		}
		if f.signal != sigNone {
			return nil
		}
	}
	return nil
}

func (in *interp) execStmt(f *frame, s stmt) error {
	switch t := s.(type) {
	case *emitTextStmt:
		if app, ok := f.locals["__append"]; ok {
			_, err := in.callValue(app, []Value{strVal(t.s)}, nil)
			return err
		}
		return nil
	case *setTokenStmt:
		f.locals["__token"] = intFromInt64(int64(t.pos))
		return nil
	case *nopStmt:
		return nil
	case *assignStmt:
		val, err := in.evalExpr(f, t.targets[len(t.targets)-1])
		if err != nil {
			return err
		}
		for _, tg := range t.targets[:len(t.targets)-1] {
			if err := in.assignTo(f, tg, val); err != nil {
				return err
			}
		}
		return nil
	case *augAssignStmt:
		cur, err := in.evalExpr(f, t.target)
		if err != nil {
			return err
		}
		rhs, err := in.evalExpr(f, t.val)
		if err != nil {
			return err
		}
		res, err := in.binaryOp(f, cur, t.op, rhs)
		if err != nil {
			return err
		}
		return in.assignTo(f, t.target, res)
	case *exprStmt:
		_, err := in.evalExpr(f, t.val)
		return err
	case *ifStmt:
		test, err := in.evalExpr(f, t.test)
		if err != nil {
			return err
		}
		truth, err := pyTruth(test)
		if err != nil {
			return err
		}
		if truth {
			return in.execStmts(f, t.body)
		}
		if t.orelse != nil {
			return in.execStmts(f, t.orelse)
		}
		return nil
	case *whileStmt:
		for {
			test, err := in.evalExpr(f, t.test)
			if err != nil {
				return err
			}
			truth, err := pyTruth(test)
			if err != nil {
				return err
			}
			if !truth {
				break
			}
			if err := in.execStmts(f, t.body); err != nil {
				return err
			}
			if f.signal == sigBreak {
				f.signal = sigNone
				return nil
			}
			if f.signal == sigContinue {
				f.signal = sigNone
			}
			if f.signal == sigReturn {
				return nil
			}
		}
		if t.orelse != nil {
			return in.execStmts(f, t.orelse)
		}
		return nil
	case *forStmt:
		iter, err := in.evalExpr(f, t.iter)
		if err != nil {
			return err
		}
		return in.execFor(f, t, iter)
	case *funcDefStmt:
		fn := in.makeFunction(f, t)
		f.setVar(t.name, fn)
		return nil
	case *returnStmt:
		var v Value = NoneVal
		if t.val != nil {
			var err error
			v, err = in.evalExpr(f, t.val)
			if err != nil {
				return err
			}
		}
		f.signal = sigReturn
		f.retValue = v
		return nil
	case *passStmt:
		return nil
	case *breakStmt:
		f.signal = sigBreak
		return nil
	case *continueStmt:
		f.signal = sigContinue
		return nil
	case *delStmt:
		for _, tg := range t.targets {
			if err := in.deleteTarget(f, tg); err != nil {
				return err
			}
		}
		return nil
	case *assertStmt:
		test, err := in.evalExpr(f, t.test)
		if err != nil {
			return err
		}
		truth, err := pyTruth(test)
		if err != nil {
			return err
		}
		if !truth {
			var msg Value = NoneVal
			if t.msg != nil {
				msg, err = in.evalExpr(f, t.msg)
				if err != nil {
					return err
				}
			}
			if isNone(msg) {
				return raiseErr(newExc("AssertionError"))
			}
			return raiseErr(newExc("AssertionError", msg))
		}
		return nil
	case *raiseStmt:
		if t.bare {
			if len(f.excStack) > 0 {
				return raiseErr(f.excStack[len(f.excStack)-1])
			}
			return raiseErr(newExc("RuntimeError", strVal("No active exception to re-raise")))
		}
		v, err := in.evalExpr(f, t.exc)
		if err != nil {
			return err
		}
		exc, err := in.exceptionFromValue(v)
		if err != nil {
			return err
		}
		return raiseErr(exc)
	case *tryStmt:
		return in.execTry(f, t)
	case *globalStmt:
		for _, n := range t.names {
			f.globalSet[n] = true
		}
		return nil
	case *withStmt:
		return raiseErr(newExc("SyntaxError", strVal("'with' statements are not supported")))
	}
	return raiseErr(newExc("SyntaxError", strVal("unknown statement")))
}

// exceptionFromValue converts a value raised to an exception instance.
func (in *interp) exceptionFromValue(v Value) (*pyExcT, error) {
	switch t := v.(type) {
	case *pyExcT:
		return t, nil
	case *pyTypeT:
		return in.callExcClass(t, nil, nil)
	case *pyClassT:
		return newExc(t.name), nil
	}
	return nil, raiseTypeErr("exceptions must derive from BaseException")
}

func (in *interp) execFor(f *frame, t *forStmt, iter Value) error {
	it, err := iterOf(iter, false)
	if err != nil {
		return err
	}
	defer it.cleanup()
	for {
		item, ok := it.next()
		if !ok {
			break
		}
		if err := in.assignTo(f, t.target[0], item); err != nil {
			return err
		}
		if err := in.execStmts(f, t.body); err != nil {
			return err
		}
		if f.signal == sigBreak {
			f.signal = sigNone
			return nil
		}
		if f.signal == sigContinue {
			f.signal = sigNone
		}
		if f.signal == sigReturn {
			return nil
		}
	}
	if t.orelse != nil {
		return in.execStmts(f, t.orelse)
	}
	return nil
}

func (in *interp) execTry(f *frame, t *tryStmt) error {
	bodyErr := in.execStmts(f, t.body)
	if bodyErr == nil && t.orelse != nil {
		bodyErr = in.execStmts(f, t.orelse)
	}
	if bodyErr != nil {
		exc := pyExcFrom(bodyErr)
		if exc == nil {
			if t.finalbody != nil {
				if err := in.execStmts(f, t.finalbody); err != nil {
					return err
				}
			}
			return bodyErr
		}
		for _, h := range t.handlers {
			var matched bool
			if h.typ == nil {
				matched = true
			} else {
				m, err := in.handlerMatches(f, h.typ, exc)
				if err != nil {
					if t.finalbody != nil {
						if ferr := in.execStmts(f, t.finalbody); ferr != nil {
							return ferr
						}
					}
					return err
				}
				matched = m
			}
			if !matched {
				continue
			}
			if h.name != "" {
				f.setVar(h.name, exc)
			}
			f.excStack = append(f.excStack, exc)
			err := in.execStmts(f, h.body)
			f.excStack = f.excStack[:len(f.excStack)-1]
			if h.name != "" {
				in.deleteTarget(f, &nameExpr{id: h.name, kind: 2})
			}
			if t.finalbody != nil {
				if ferr := in.execStmts(f, t.finalbody); ferr != nil {
					return ferr
				}
			}
			return err
		}
		if t.finalbody != nil {
			if err := in.execStmts(f, t.finalbody); err != nil {
				return err
			}
		}
		return bodyErr
	}
	if t.finalbody != nil {
		return in.execStmts(f, t.finalbody)
	}
	return nil
}

func (in *interp) handlerMatches(f *frame, typ expr, exc *pyExcT) (bool, error) {
	tv, err := in.evalExpr(f, typ)
	if err != nil {
		return false, err
	}
	if tu, ok := tv.(*pyTupleT); ok {
		for _, it := range tu.items {
			m, err := matchExcClass(it, exc)
			if err != nil {
				return false, err
			}
			if m {
				return true, nil
			}
		}
		return false, nil
	}
	return matchExcClass(tv, exc)
}

func matchExcClass(cls Value, exc *pyExcT) (bool, error) {
	switch t := cls.(type) {
	case *pyTypeT:
		return excMatches(exc, t), nil
	case *pyClassT:
		return excIsSub(exc.typ.name, t.name), nil
	}
	return false, raiseTypeErr("catching classes that do not inherit from BaseException is not allowed")
}

func (in *interp) assignTo(f *frame, target expr, val Value) error {
	switch t := target.(type) {
	case *nameExpr:
		f.setVar(t.id, val)
		return nil
	case *tupleExpr:
		items, err := unpackSequence(val, len(t.items))
		if err != nil {
			return err
		}
		for i, tg := range t.items {
			if err := in.assignTo(f, tg, items[i]); err != nil {
				return err
			}
		}
		return nil
	case *starredExpr:
		return in.assignTo(f, t.val, val)
	case *attrExpr:
		obj, err := in.evalExpr(f, t.val)
		if err != nil {
			return err
		}
		return pySetAttr(obj, t.attr, val)
	case *subExpr:
		obj, err := in.evalExpr(f, t.val)
		if err != nil {
			return err
		}
		key, err := in.evalExpr(f, t.index)
		if err != nil {
			return err
		}
		return pySetItem(obj, key, val)
	}
	return raiseErr(newExc("SyntaxError", strVal("cannot assign to expression")))
}

func (in *interp) deleteTarget(f *frame, target expr) error {
	switch t := target.(type) {
	case *nameExpr:
		if f.localsSet != nil && f.localsSet[t.id] {
			if _, ok := f.locals[t.id]; !ok {
				return raiseNameErr(t.id)
			}
			delete(f.locals, t.id)
			return nil
		}
		if _, ok := f.globals.get(t.id); ok {
			delete(f.globals.names, t.id)
			return nil
		}
		return raiseNameErr(t.id)
	case *subExpr:
		obj, err := in.evalExpr(f, t.val)
		if err != nil {
			return err
		}
		key, err := in.evalExpr(f, t.index)
		if err != nil {
			return err
		}
		return pyDelItem(obj, key)
	case *attrExpr:
		obj, err := in.evalExpr(f, t.val)
		if err != nil {
			return err
		}
		return pyDelAttr(obj, t.attr)
	}
	return raiseErr(newExc("SyntaxError", strVal("cannot delete expression")))
}
