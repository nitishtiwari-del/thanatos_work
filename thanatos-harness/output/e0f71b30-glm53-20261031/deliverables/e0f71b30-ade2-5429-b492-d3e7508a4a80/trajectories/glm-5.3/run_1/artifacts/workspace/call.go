/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"sync"
)

// evaluateSortExpression evaluates the order-by operator. The terms of the
// clause are evaluated in the context of each item to order them.
func (ev *evaluator) evaluateSortExpression(expr *Node, input Value, env *Frame) (Value, error) {
	lhs := input
	// a tuple stream is sorted by its tuples; anything else by its values
	_, isTupleSort := lhs.(*Array)
	if arr, ok := lhs.(*Array); ok {
		isTupleSort = arr.TupleStream
	}

	comparator := defineFunction(func(focus *Focus, args []Value) (Value, error) {
		a, b := args[0], args[1]
		// expr.terms is an array of order-by terms in priority order
		comp := 0
		for index := 0; comp == 0 && index < len(expr.Terms); index++ {
			term := expr.Terms[index]
			// evaluate the sort term in the context of a
			aContext, aEnv := a, env
			if isTupleSort {
				if tuple, ok := a.(*Object); ok {
					if v, ok := tuple.Get("@"); ok {
						aContext = v
					}
					aEnv = createFrameFromTuple(env, tuple)
				}
			}
			aa, err := ev.evaluate(term.Expression, aContext, aEnv)
			if err != nil {
				return nil, err
			}
			// evaluate the sort term in the context of b
			bContext, bEnv := b, env
			if isTupleSort {
				if tuple, ok := b.(*Object); ok {
					if v, ok := tuple.Get("@"); ok {
						bContext = v
					}
					bEnv = createFrameFromTuple(env, tuple)
				}
			}
			bb, err := ev.evaluate(term.Expression, bContext, bEnv)
			if err != nil {
				return nil, err
			}

			// type checks
			// undefined should be last in sort order
			if isUndefined(aa) {
				// swap them, unless btype is also undefined
				if isUndefined(bb) {
					comp = 0
				} else {
					comp = 1
				}
				continue
			}
			if isUndefined(bb) {
				comp = -1
				continue
			}
			// if aa or bb are not string or numeric values, then throw an error
			atype, btype := typeOfValue(aa), typeOfValue(bb)
			if !(atype == "string" || atype == "number") || !(btype == "string" || btype == "number") {
				err := newError("T2008")
				err.setPosition(expr.Position)
				if !(atype == "string" || atype == "number") {
					err.set("value", aa)
				} else {
					err.set("value", bb)
				}
				return nil, err
			}
			// if aa and bb are not of the same type
			if atype != btype {
				err := newError("T2007")
				err.setPosition(expr.Position)
				err.set("value", aa)
				err.set("value2", bb)
				return nil, err
			}
			cmp, _ := compareValues(aa, bb)
			switch {
			case cmp == 0:
				// both the same - move on to the next term
				continue
			case cmp < 0:
				comp = -1
			default:
				comp = 1
			}
			if term.Descending {
				comp = -comp
			}
		}
		// only swap a & b if comp equals 1
		return comp == 1, nil
	}, "", []string{"a", "b"})

	focus := &Focus{Env: env, Input: input, ev: ev}
	return sortValues(focus, lhs, comparator)
}

// evaluateTransformExpression evaluates an object transformer, which returns a
// function that applies the transform to an object.
func (ev *evaluator) evaluateTransformExpression(expr *Node, env *Frame) (Value, error) {
	transformer := defineFunction(func(focus *Focus, args []Value) (Value, error) {
		obj := argAt(args, 0)
		// undefined inputs always return undefined
		if isUndefined(obj) {
			return Undefined{}, nil
		}
		// this function returns a copy of obj with changes specified by the
		// pattern/operation
		cloneFunction := env.lookup("clone")
		if !isFunction(cloneFunction) {
			// throw type error
			err := newError("T2013")
			err.setPosition(expr.Position)
			return nil, err
		}
		result, err := ev.apply(cloneFunction, []Value{obj}, nil, env, "clone", expr.Position)
		if err != nil {
			return nil, err
		}
		matches, err := ev.evaluate(expr.Pattern, result, env)
		if err != nil {
			return nil, err
		}
		if !isUndefined(matches) {
			if !isArray(matches) {
				matches = &Array{Items: []Value{matches}}
			}
			for _, match := range matches.(*Array).Items {
				// evaluate the update value for each match
				update, err := ev.evaluate(expr.Update, match, env)
				if err != nil {
					return nil, err
				}
				// update must be an object
				if !isUndefined(update) {
					if !isObject(update) {
						// throw type error
						err := newError("T2011")
						err.setPosition(expr.Update.Position)
						err.set("value", update)
						return nil, err
					}
					// merge the update
					for _, prop := range update.(*Object).Keys() {
						if v, ok := update.(*Object).Get(prop); ok {
							if obj, ok := match.(*Object); ok {
								obj.Set(prop, v)
							}
						}
					}
				}
				// delete, if specified, must be an array of strings (or a
				// single string)
				if expr.Delete != nil {
					deletions, err := ev.evaluate(expr.Delete, match, env)
					if err != nil {
						return nil, err
					}
					if !isUndefined(deletions) {
						val := deletions
						if !isArray(deletions) {
							deletions = &Array{Items: []Value{deletions}}
						}
						if !isArrayOfStrings(deletions) {
							// throw type error
							err := newError("T2012")
							err.setPosition(expr.Delete.Position)
							err.set("value", val)
							return nil, err
						}
						for _, del := range deletions.(*Array).Items {
							if obj, ok := match.(*Object); ok {
								obj.Delete(del.(string))
							}
						}
					}
				}
			}
		}
		return result, nil
	}, "<(oa):o>", []string{"obj"})
	return transformer, nil
}

// evaluateApplyExpression applies the function on the right side to the value on
// the left.
func (ev *evaluator) evaluateApplyExpression(expr *Node, input Value, env *Frame) (Value, error) {
	lhs, err := ev.evaluate(expr.LHS, input, env)
	if err != nil {
		return nil, err
	}
	if expr.RHS.Type == "function" {
		// this is a function _invocation_; invoke it with the left side's value
		// as the first argument
		return ev.evaluateFunction(expr.RHS, input, env, &applyTo{context: lhs})
	}
	fn, err := ev.evaluate(expr.RHS, input, env)
	if err != nil {
		return nil, err
	}
	if !isFunction(fn) {
		err := newError("T2006")
		err.setPosition(expr.Position)
		err.set("value", fn)
		return nil, err
	}
	if isFunction(lhs) {
		// this is function chaining (func1 ~> func2):
		// λ($f, $g) { λ($x){ $g($f($x)) } }
		chain, err := ev.evaluate(chainAST(), nil, env)
		if err != nil {
			return nil, err
		}
		return ev.apply(chain, []Value{lhs, fn}, nil, env, nil, 0)
	}
	return ev.apply(fn, []Value{lhs}, nil, env, nil, 0)
}

// applyTo carries the context value of a function application.
type applyTo struct {
	context Value
}

// chainAST returns the syntax tree of the function that chains two functions:
// λ($f, $g) { λ($x){ $g($f($x)) } }.
func chainAST() *Node {
	chainOnce.Do(func() {
		tree, err := parse("function($f, $g) { function($x){ $g($f($x)) } }", false)
		if err != nil {
			panic(err)
		}
		chainTree = tree
	})
	return chainTree
}

var (
	chainOnce sync.Once
	chainTree *Node
)

// evaluateFunction evaluates a function invocation.
func (ev *evaluator) evaluateFunction(expr *Node, input Value, env *Frame, applyTo *applyTo) (Value, error) {
	// create the procedure
	// can't assume that expr.procedure is a lambda type directly
	// could be an expression that evaluates to a function (e.g. variable
	// reference, parens expr etc.)
	proc, err := ev.evaluate(expr.Procedure, input, env)
	if err != nil {
		return nil, err
	}

	if isUndefined(proc) && expr.Procedure.Type == "path" && !isFalsy(env.lookup(procedureName(expr.Procedure))) {
		// help the user out here if they simply forgot the leading $
		err := newError("T1005")
		err.setPosition(expr.Position)
		err.set("token", pathStepName(expr.Procedure))
		return nil, err
	}

	var evaluatedArgs []Value
	if applyTo != nil {
		evaluatedArgs = append(evaluatedArgs, applyTo.context)
	}
	// eager evaluation - evaluate the arguments
	for _, arg := range expr.Arguments {
		value, err := ev.evaluate(arg, input, env)
		if err != nil {
			return nil, err
		}
		if isFunction(value) {
			// wrap this in a closure
			fn := value.(*Function)
			closureEnv := env
			closure := defineFunction(func(focus *Focus, args []Value) (Value, error) {
				return ev.apply(fn, args, nil, closureEnv, nil, 0)
			}, "", []string{"...params"})
			closure.Arity = functionArity(fn)
			evaluatedArgs = append(evaluatedArgs, closure)
		} else {
			evaluatedArgs = append(evaluatedArgs, value)
		}
	}
	// apply the procedure
	result, err := ev.apply(proc, evaluatedArgs, input, env, pathStepName(expr.Procedure), expr.Position)
	if err != nil {
		if e, ok := err.(*Error); ok {
			if e.Position == nil || *e.Position == 0 {
				// add the position field to the error
				e.setPosition(expr.Position)
			}
			if !e.has("token") || isFalsy(e.Token) {
				// and the function identifier
				e.set("token", pathStepName(expr.Procedure))
			}
		}
		return nil, err
	}
	return result, nil
}

// pathStepName returns the name of a procedure, which the original
// implementation reports as the name of a function invocation: the name of the
// first step of a path, or the value of the node.
func pathStepName(node *Node) Value {
	if node.Type == "path" && len(node.Steps) > 0 {
		node = node.Steps[0]
	}
	if !node.hasMember("value") {
		// the node has no value, as the original implementation's nodes for
		// blocks, sorts and parents do not
		return Undefined{}
	}
	return node.Value
}

// procedureName returns the name of a procedure as a string.
func procedureName(node *Node) string {
	if name, ok := pathStepName(node).(string); ok {
		return name
	}
	return jsToString(pathStepName(node))
}

// apply applies a procedure or function, unwinding the thunks that tail call
// optimization produces.
func (ev *evaluator) apply(proc Value, args []Value, input Value, env *Frame, token Value, position int) (Value, error) {
	result, err := ev.applyInner(proc, args, input, env, token, position)
	if err != nil {
		return nil, err
	}
	for {
		fn, ok := result.(*Function)
		if !ok || fn.Lambda == nil || !fn.Lambda.Thunk {
			return result, nil
		}
		// trampoline loop - this gets invoked as a result of tail-call
		// optimization: the function returned a tail-call thunk, so unpack it,
		// evaluate its arguments, and apply the tail call
		body := fn.Lambda.Body
		next, err := ev.evaluate(body.Procedure, fn.Lambda.Input, fn.Lambda.Env)
		if err != nil {
			return nil, err
		}
		nextToken := token
		if body.Procedure.Type == "variable" {
			nextToken = body.Procedure.Value
		}
		nextPosition := body.Procedure.Position
		var evaluatedArgs []Value
		for _, arg := range body.Arguments {
			value, err := ev.evaluate(arg, fn.Lambda.Input, fn.Lambda.Env)
			if err != nil {
				return nil, err
			}
			evaluatedArgs = append(evaluatedArgs, value)
		}
		result, err = ev.applyInner(next, evaluatedArgs, input, env, nextToken, nextPosition)
		if err != nil {
			return nil, err
		}
	}
}

// applyInner applies a procedure or function once.
func (ev *evaluator) applyInner(proc Value, args []Value, input Value, env *Frame, token Value, position int) (Value, error) {
	fn, ok := proc.(*Function)
	if !ok {
		return nil, newError("T1006")
	}
	result, err := ev.invokeFunction(fn, args, input, env)
	if err != nil {
		if e, ok := err.(*Error); ok {
			if !e.has("token") && token != nil && !isUndefined(token) {
				e.set("token", token)
			}
			if position != 0 {
				p := position
				e.Position = &p
			}
		}
		return nil, err
	}
	return result, nil
}

// invokeFunction validates the arguments of a call and applies the function.
func (ev *evaluator) invokeFunction(fn *Function, args []Value, input Value, env *Frame) (Value, error) {
	validatedArgs := args
	if fn.Signature != nil {
		var err error
		validatedArgs, err = fn.Signature.validate(args, input)
		if err != nil {
			return nil, err
		}
	}
	if fn.Lambda != nil {
		return ev.applyProcedure(fn, validatedArgs)
	}
	if fn.Implementation == nil {
		return nil, newError("T1006")
	}
	// the focus is the value the function is invoked with
	focus := &Focus{
		Env:     env,
		Input:   input,
		Options: ev.options,
		ev:      ev,
	}
	return fn.Implementation(focus, validatedArgs)
}

// evaluateLambda evaluates a lambda expression: a closure over the input and the
// environment.
func (ev *evaluator) evaluateLambda(expr *Node, input Value, env *Frame) Value {
	fn := &Function{
		Signature: expr.Signature,
		Lambda: &Lambda{
			Arguments: lambdaArguments(expr.Arguments),
			Body:      expr.Body,
			Thunk:     expr.Thunk,
			Input:     input,
			Env:       env,
		},
	}
	fn.Arity = len(fn.Lambda.Arguments)
	return fn
}

// lambdaArguments returns the parameter names of a lambda.
func lambdaArguments(args []*Node) []string {
	var names []string
	for _, arg := range args {
		if name, ok := arg.Value.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

// evaluatePartialApplication evaluates a partially applied function invocation.
func (ev *evaluator) evaluatePartialApplication(expr *Node, input Value, env *Frame) (Value, error) {
	// evaluate the arguments
	var evaluatedArgs []Value
	for _, arg := range expr.Arguments {
		if arg.Type == "operator" && arg.Value == "?" {
			evaluatedArgs = append(evaluatedArgs, arg)
			continue
		}
		value, err := ev.evaluate(arg, input, env)
		if err != nil {
			return nil, err
		}
		evaluatedArgs = append(evaluatedArgs, value)
	}
	// lookup the procedure
	proc, err := ev.evaluate(expr.Procedure, input, env)
	if err != nil {
		return nil, err
	}
	if isUndefined(proc) && expr.Procedure.Type == "path" && !isFalsy(env.lookup(procedureName(expr.Procedure))) {
		// help the user out here if they simply forgot the leading $
		err := newError("T1007")
		err.setPosition(expr.Position)
		err.set("token", pathStepName(expr.Procedure))
		return nil, err
	}
	switch p := proc.(type) {
	case *Function:
		if p.Lambda != nil {
			return ev.partialApplyProcedure(p, evaluatedArgs, env), nil
		}
		return ev.partialApplyNativeFunction(p, evaluatedArgs, env), nil
	}
	err2 := newError("T1008")
	err2.setPosition(expr.Position)
	err2.set("token", pathStepName(expr.Procedure))
	return nil, err2
}

// applyProcedure applies a lambda: it binds the arguments in a new frame and
// evaluates the body.
func (ev *evaluator) applyProcedure(proc *Function, args []Value) (Value, error) {
	env := newFrame(proc.Lambda.Env)
	for index, param := range proc.Lambda.Arguments {
		env.bind(param, argAt(args, index))
	}
	if proc.Lambda.Native != nil {
		return ev.applyNativeFunction(proc.Lambda.Native, env, proc.Lambda.NativeParams)
	}
	return ev.evaluate(proc.Lambda.Body, proc.Lambda.Input, env)
}

// partialApplyProcedure partially applies a lambda: it binds the arguments that
// were supplied and returns a function that takes the rest.
func (ev *evaluator) partialApplyProcedure(proc *Function, args []Value, env *Frame) *Function {
	lambdaEnv := proc.Lambda.Env
	if lambdaEnv == nil {
		lambdaEnv = env
	}
	newEnv := newFrame(lambdaEnv)
	var unboundArgs []string
	for index, param := range proc.Lambda.Arguments {
		arg := argAt(args, index)
		if node, ok := arg.(*Node); ok && node.Type == "operator" && node.Value == "?" {
			unboundArgs = append(unboundArgs, param)
		} else {
			newEnv.bind(param, arg)
		}
	}
	return &Function{
		Signature: proc.Signature,
		Arity:     len(unboundArgs),
		Lambda: &Lambda{
			Arguments: unboundArgs,
			Body:      proc.Lambda.Body,
			Native:       proc.Lambda.Native,
			NativeParams: proc.Lambda.NativeParams,
			Input:     proc.Lambda.Input,
			Env:       newEnv,
		},
	}
}

// partialApplyNativeFunction partially applies a built-in function: it returns a
// function that binds the arguments that were supplied, and invokes the function
// with them together with the rest.
func (ev *evaluator) partialApplyNativeFunction(proc *Function, args []Value, env *Frame) *Function {
	// wrap the function in a lambda that takes its parameters, then partially
	// apply that
	wrapped := &Function{
		Arity: len(proc.Params),
		Lambda: &Lambda{
			Arguments:    proc.Params,
			Native:       proc.Implementation,
			NativeParams: proc.Params,
			Env:          env,
		},
	}
	return ev.partialApplyProcedure(wrapped, args, env)
}

// applyNativeFunction invokes a built-in function that has been partially
// applied, looking up its arguments in the environment.
func (ev *evaluator) applyNativeFunction(impl func(*Focus, []Value) (Value, error), env *Frame, params []string) (Value, error) {
	var args []Value
	for _, param := range params {
		args = append(args, env.lookup(param))
	}
	focus := &Focus{Env: env, ev: ev}
	return impl(focus, args)
}

// defineFunction creates a function value, with an optional signature.
func defineFunction(impl func(*Focus, []Value) (Value, error), signature string, params []string) *Function {
	fn := &Function{Implementation: impl, Params: params, Arity: len(params)}
	if signature != "" {
		sig, err := parseSignature(signature)
		if err != nil {
			panic(err)
		}
		fn.Signature = sig
	}
	return fn
}

// functionArity returns the number of arguments a function takes.
func functionArity(fn *Function) int {
	if fn.Arity != 0 {
		return fn.Arity
	}
	if fn.Lambda != nil {
		return len(fn.Lambda.Arguments)
	}
	return len(fn.Params)
}

// functionEval implements the $eval function: it parses and evaluates an
// expression against the input.
func (ev *evaluator) functionEval(focus *Focus, args []Value) (Value, error) {
	expr := argAt(args, 0)
	if isUndefined(expr) {
		return Undefined{}, nil
	}
	input := focus.Input
	if len(args) > 1 && !isUndefined(args[1]) {
		input = args[1]
		// if the input is a JSON array, then wrap it in a singleton sequence so
		// it gets treated as a single input
		if arr, ok := input.(*Array); ok && !arr.Sequence {
			wrapped := ev.createSequence(input)
			wrapped.OuterWrapper = true
			input = wrapped
		}
	}
	ast, err := parse(expr.(string), false)
	if err != nil {
		if e, ok := err.(*Error); ok {
			_ = e.Error()
			wrapped := newError("D3120")
			wrapped.set("value", e.Message)
			wrapped.Nested = e
			return nil, wrapped
		}
		return nil, newHostError(err)
	}
	result, err := ev.evaluate(ast, input, focus.Env)
	if err != nil {
		if e, ok := err.(*Error); ok {
			_ = e.Error()
			wrapped := newError("D3121")
			wrapped.set("value", e.Message)
			wrapped.Nested = e
			return nil, wrapped
		}
		return nil, newHostError(err)
	}
	return result, nil
}

// functionClone implements the $clone function: a deep copy of a value.
func functionClone(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	return cloneValue(arg), nil
}

// isFalsy reports whether a value is falsy, as the host runtime counts truth.
func isFalsy(v Value) bool {
	switch t := v.(type) {
	case nil:
		return true
	case Undefined:
		return true
	case bool:
		return !t
	case float64:
		return t == 0 || t != t
	case string:
		return t == ""
	}
	return false
}

// typeOfValue returns the host runtime's type of a value.
func typeOfValue(v Value) string {
	switch v.(type) {
	case Undefined:
		return "undefined"
	case nil:
		return "object"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case *Function:
		return "function"
	}
	return "object"
}

// stringifyValue converts a value to a string, as the $string function does.
func stringifyValue(v Value, prettify bool) (string, error) {
	if isUndefined(v) {
		return "", nil
	}
	if s, ok := v.(string); ok {
		return s, nil
	}
	if isFunction(v) {
		return "", nil
	}
	if n, ok := v.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
		err := newError("D3001")
		err.set("value", v)
		return "", err
	}
	// a value nested within the argument must be a finite number
	if err := checkNumbers(v); err != nil {
		return "", err
	}
	indent := ""
	if prettify {
		indent = "  "
	}
	if arr, ok := v.(*Array); ok && arr.OuterWrapper {
		v = arr.Items[0]
	}
	return stringify(v, stringReplacer, indent), nil
}

// checkNumbers reports an error for a non-finite number within a value, as the
// $string function's replacer does.
func checkNumbers(v Value) error {
	switch t := v.(type) {
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			err := newError("D1001")
			err.set("value", t)
			return err
		}
	case *Array:
		for _, item := range t.Items {
			if err := checkNumbers(item); err != nil {
				return err
			}
		}
	case *Object:
		for _, k := range t.Keys() {
			value, _ := t.Get(k)
			if err := checkNumbers(value); err != nil {
				return err
			}
		}
	}
	return nil
}

// stringReplacer is the replacer the $string function applies: values that are
// not whole numbers are rounded to 15 significant digits, and functions are
// written as empty strings.
func stringReplacer(key string, value Value) Value {
	if !isUndefined(value) && value != nil {
		if ok, err := isNumeric(value); err == nil && ok {
			if n, ok := value.(float64); ok && !isInteger(value) {
				return jsToPrecision(n, 15)
			}
		}
	}
	if isFunction(value) {
		return ""
	}
	return value
}

// appendValues implements the $append function.
func appendValues(focus *Focus, arg1, arg2 Value) (Value, error) {
	if isUndefined(arg1) {
		return arg2, nil
	}
	if isUndefined(arg2) {
		return arg1, nil
	}
	// if either argument is not an array, make it so
	arr1, ok := arg1.(*Array)
	if !ok {
		arr1 = &Array{Sequence: true, Items: []Value{arg1}}
	}
	arr2, ok := arg2.(*Array)
	if !ok {
		arr2 = &Array{Items: []Value{arg2}}
	}
	size := arr1.Len() + arr2.Len()
	if focus.Options != nil && focus.Options.Sequence > 0 && size > focus.Options.Sequence {
		err := newError("D2015")
		err.set("value", float64(size))
		return nil, err
	}
	result := &Array{Items: make([]Value, 0, size)}
	result.Items = append(result.Items, arr1.Items...)
	result.Items = append(result.Items, arr2.Items...)
	return result, nil
}

// lookup implements the $lookup function: the value of a member of an object,
// or of the members of each item of an array.
func lookup(focus *Focus, input Value, key Value) (Value, error) {
	var result Value
	if arr, ok := input.(*Array); ok {
		result = focus.createSequence()
		for _, item := range arr.Items {
			res, err := lookup(focus, item, key)
			if err != nil {
				return nil, err
			}
			if isUndefined(res) {
				continue
			}
			if resArray, ok := res.(*Array); ok {
				for _, val := range resArray.Items {
					if err := result.(*Array).push(val); err != nil {
						return nil, err
					}
				}
			} else {
				if err := result.(*Array).push(res); err != nil {
					return nil, err
				}
			}
		}
		return result, nil
	}
	if isObject(input) {
		if keyStr, ok := key.(string); ok {
			if value, ok := input.(*Object).Get(keyStr); ok {
				return value, nil
			}
		}
	}
	return Undefined{}, nil
}

// createSequence returns a new sequence seeded with the given values, as a
// built-in function creates them.
func (f *Focus) createSequence(initial ...Value) *Array {
	seq := &Array{Sequence: true}
	if f.sequenceLimit() > 0 {
		seq.limit = f.sequenceLimit()
	}
	seq.Items = append(seq.Items, initial...)
	return seq
}

// sequenceLimit returns the maximum sequence length the focus allows, or 0 for
// no limit.
func (f *Focus) sequenceLimit() int {
	if f.Options == nil {
		return 0
	}
	return f.Options.Sequence
}

// boolValue implements the $boolean function: the effective boolean value of a
// value. An undefined value has no boolean value, which the and and or operators
// treat as false.
func boolValue(v Value) (bool, error) {
	if isUndefined(v) {
		return false, nil
	}
	var result bool
	switch t := v.(type) {
	case *Array:
		switch {
		case t.Len() == 1:
			return boolValue(t.Items[0])
		case t.Len() > 1:
			for _, val := range t.Items {
				b, err := boolValue(val)
				if err != nil {
					return false, err
				}
				if b {
					return true, nil
				}
			}
		}
		return false, nil
	case string:
		result = len(t) > 0
	case *Object:
		// a function value has no members, so it is not a truthy object
		result = len(t.Keys()) > 0
	case float64:
		ok, err := isNumeric(v)
		if err != nil {
			return false, err
		}
		if ok {
			result = t != 0
		}
	case bool:
		result = t
	}
	return result, nil
}

// booleanValue implements the $boolean function, whose undefined argument has an
// undefined result.
func booleanValue(v Value) (Value, error) {
	if isUndefined(v) {
		return Undefined{}, nil
	}
	return boolValue(v)
}

// sortValues sorts an array with a merge sort, applying the comparator to pairs
// of values. The sort is stable, as the original implementation's is.
func sortValues(focus *Focus, arr Value, comparator *Function) (Value, error) {
	if isUndefined(arr) {
		return Undefined{}, nil
	}
	array, ok := arr.(*Array)
	if !ok || array.Len() <= 1 {
		return arr, nil
	}

	compare := func(a, b Value) (bool, error) {
		result, err := focus.invoke(comparator, []Value{a, b})
		if err != nil {
			return false, err
		}
		truthy, ok := result.(bool)
		if !ok {
			return false, nil
		}
		return truthy, nil
	}

	var merge func(left, right []Value) ([]Value, error)
	merge = func(left, right []Value) ([]Value, error) {
		var merged []Value
		var mergeIter func(left, right []Value) error
		mergeIter = func(left, right []Value) error {
			if len(left) == 0 {
				merged = append(merged, right...)
				return nil
			}
			if len(right) == 0 {
				merged = append(merged, left...)
				return nil
			}
			swap, err := compare(left[0], right[0])
			if err != nil {
				return err
			}
			if swap {
				// if the comparator returns true - swap left and right
				merged = append(merged, right[0])
				return mergeIter(left, right[1:])
			}
			// otherwise keep the same order
			merged = append(merged, left[0])
			return mergeIter(left[1:], right)
		}
		if err := mergeIter(left, right); err != nil {
			return nil, err
		}
		return merged, nil
	}

	var msort func(items []Value) ([]Value, error)
	msort = func(items []Value) ([]Value, error) {
		if len(items) <= 1 {
			return items, nil
		}
		middle := len(items) / 2
		left, err := msort(items[:middle])
		if err != nil {
			return nil, err
		}
		right, err := msort(items[middle:])
		if err != nil {
			return nil, err
		}
		return merge(left, right)
	}

	sorted, err := msort(array.Items)
	if err != nil {
		return nil, err
	}
	// the result is a plain array, as the original's merge produces
	return &Array{Items: sorted}, nil
}

