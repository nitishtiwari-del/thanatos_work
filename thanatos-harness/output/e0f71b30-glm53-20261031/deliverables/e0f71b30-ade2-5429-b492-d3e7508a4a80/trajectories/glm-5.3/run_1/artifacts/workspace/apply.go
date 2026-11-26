/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import "math"

// evaluateBinary evaluates a binary operator. The right side of the and and or
// operators is evaluated only when it is needed.
func (ev *evaluator) evaluateBinary(expr *Node, input Value, env *Frame) (Value, error) {
	lhs, err := ev.evaluate(expr.LHS, input, env)
	if err != nil {
		return nil, err
	}
	op, _ := expr.Value.(string)
	if op == "and" || op == "or" {
		result, err := ev.evaluateBooleanExpression(lhs, expr, input, env, op)
		if err != nil {
			if e, ok := err.(*Error); ok {
				p := expr.Position
				e.Position = &p
				e.set("token", op)
			}
			return nil, err
		}
		return result, nil
	}
	rhs, err := ev.evaluate(expr.RHS, input, env)
	if err != nil {
		return nil, err
	}
	result, err := ev.evaluateBinaryValues(lhs, rhs, op)
	if err != nil {
		if e, ok := err.(*Error); ok {
			e.setPosition(expr.Position)
			e.set("token", op)
		}
		return nil, err
	}
	return result, nil
}

// evaluateBinaryValues applies an operator to its operands.
func (ev *evaluator) evaluateBinaryValues(lhs, rhs Value, op string) (Value, error) {
	switch op {
	case "+", "-", "*", "/", "%":
		return evaluateNumericExpression(lhs, rhs, op)
	case "=", "!=":
		return evaluateEqualityExpression(lhs, rhs, op)
	case "<", "<=", ">", ">=":
		return evaluateComparisonExpression(lhs, rhs, op)
	case "&":
		return evaluateStringConcat(lhs, rhs)
	case "..":
		return ev.evaluateRangeExpression(lhs, rhs)
	case "in":
		return evaluateIncludesExpression(lhs, rhs)
	}
	return nil, nil
}

// evaluateUnary evaluates a unary operator: negation, an array constructor, or an
// object constructor.
func (ev *evaluator) evaluateUnary(expr *Node, input Value, env *Frame) (Value, error) {
	switch value, _ := expr.Value.(string); value {
	case "-":
		result, err := ev.evaluate(expr.Expression, input, env)
		if err != nil {
			return nil, err
		}
		if isUndefined(result) {
			return Undefined{}, nil
		}
		ok, err := isNumeric(result)
		if err != nil {
			return nil, err
		}
		if !ok {
			err := newError("D1002")
			err.setPosition(expr.Position)
			err.set("token", expr.Value)
			err.set("value", result)
			return nil, err
		}
		return -result.(float64), nil
	case "[":
		// array constructor - evaluate each item
		result := &Array{}
		for idx, item := range expr.Expressions {
			env.isParallelCall = idx > 0
			value, err := ev.evaluate(item, input, env)
			if err != nil {
				return nil, err
			}
			if isUndefined(value) {
				continue
			}
			if op, _ := item.Value.(string); op == "[" {
				if err := result.push(value); err != nil {
					return nil, err
				}
			} else {
				appended, err := appendValues(&Focus{Options: ev.options, ev: ev}, result, value)
				if err != nil {
					return nil, err
				}
				result, _ = appended.(*Array)
			}
		}
		if expr.ConsArray {
			result.Cons = true
		}
		return result, nil
	case "{":
		// object constructor - apply grouping
		group := groupFromPairs(expr.LHSPairs)
		group.Position = expr.Position
		return ev.evaluateGroupExpression(group, input, env)
	}
	return nil, nil
}

// groupFromPairs builds the grouping expression of an object constructor.
func groupFromPairs(pairs []Pair) *Group {
	g := &Group{}
	for _, pair := range pairs {
		g.Pairs = append(g.Pairs, Pair{Name: pair.Name, Value: pair.Value})
	}
	return g
}

// evaluateName evaluates a name step: it looks the name up in the input.
func (ev *evaluator) evaluateName(expr *Node, input Value, env *Frame) (Value, error) {
	focus := &Focus{ev: ev}
	return lookup(focus, input, expr.Value)
}

// evaluateWildcard evaluates a wildcard step: the values of the members of the
// input.
func (ev *evaluator) evaluateWildcard(expr *Node, input Value, env *Frame) (Value, error) {
	focus := &Focus{Options: ev.options, ev: ev}
	results := ev.createSequence()
	if arr, ok := input.(*Array); ok && arr.OuterWrapper && arr.Len() > 0 {
		input = arr.Items[0]
	}
	if isObject(input) || isArray(input) {
		for _, key := range keys(input) {
			value := memberValue(input, key)
			if arr, ok := value.(*Array); ok {
				flattened := flattenValue(arr, &Array{})
				appended, err := appendValues(focus, results, flattened)
				if err != nil {
					return nil, err
				}
				results, _ = appended.(*Array)
			} else {
				if err := results.push(value); err != nil {
					return nil, err
				}
			}
		}
	}
	return results, nil
}

// memberValue returns the value of an object's member, or of an array's item at
// the index given by a key, as the original implementation does when it indexes
// a value with a string.
func memberValue(v Value, key string) Value {
	switch t := v.(type) {
	case *Object:
		if value, ok := t.Get(key); ok {
			return value
		}
	case *Array:
		index := 0
		for i := 0; i < len(key); i++ {
			if key[i] < '0' || key[i] > '9' {
				return Undefined{}
			}
			index = index*10 + int(key[i]-'0')
		}
		if index >= 0 && index < len(t.Items) {
			return t.Items[index]
		}
	}
	return Undefined{}
}

// flattenValue returns a flattened copy of an array.
func flattenValue(arg *Array, flattened *Array) *Array {
	for _, item := range arg.Items {
		if arr, ok := item.(*Array); ok {
			flattenValue(arr, flattened)
		} else {
			flattened.Items = append(flattened.Items, item)
		}
	}
	return flattened
}

// evaluateDescendants evaluates a descendant wildcard step: all of the
// descendants of the input.
func (ev *evaluator) evaluateDescendants(expr *Node, input Value, env *Frame) (Value, error) {
	result := Value(Undefined{})
	resultSequence := ev.createSequence()
	if !isUndefined(input) {
		recurseDescendants(input, resultSequence)
		if resultSequence.Len() == 1 {
			result = resultSequence.Items[0]
		} else {
			result = resultSequence
		}
	}
	return result, nil
}

// recurseDescendants collects every descendant of the input: each value that is
// not an array, followed by the descendants of its members. This is the
// equivalent of //* in XPath.
func recurseDescendants(input Value, results *Array) {
	if _, ok := input.(*Array); !ok {
		results.Items = append(results.Items, input)
	}
	switch t := input.(type) {
	case *Array:
		for _, member := range t.Items {
			recurseDescendants(member, results)
		}
	case *Object:
		for _, key := range t.Keys() {
			recurseDescendants(t.vals[key], results)
		}
	}
}

// evaluateNumericExpression applies an arithmetic operator to two numbers.
func evaluateNumericExpression(lhs, rhs Value, op string) (Value, error) {
	if !isUndefined(lhs) {
		ok, err := isNumeric(lhs)
		if err != nil {
			return nil, err
		}
		if !ok {
			err := newError("T2001")
			err.set("value", lhs)
			return nil, err
		}
	}
	if !isUndefined(rhs) {
		ok, err := isNumeric(rhs)
		if err != nil {
			return nil, err
		}
		if !ok {
			err := newError("T2002")
			err.set("value", rhs)
			return nil, err
		}
	}
	if isUndefined(lhs) || isUndefined(rhs) {
		// if either side is undefined, the result is undefined
		return Undefined{}, nil
	}
	l, r := lhs.(float64), rhs.(float64)
	switch op {
	case "+":
		return l + r, nil
	case "-":
		return l - r, nil
	case "*":
		return l * r, nil
	case "/":
		return l / r, nil
	case "%":
		return math.Mod(l, r), nil
	}
	return Undefined{}, nil
}

// evaluateEqualityExpression applies an equality operator. Values of different
// types are never equal.
func evaluateEqualityExpression(lhs, rhs Value, op string) (Value, error) {
	if isUndefined(lhs) || isUndefined(rhs) {
		// if either side is undefined, the result is false
		return false, nil
	}
	equal := isDeepEqual(lhs, rhs)
	if op == "!=" {
		return !equal, nil
	}
	return equal, nil
}

// evaluateComparisonExpression applies a comparison operator to two strings or
// two numbers.
func evaluateComparisonExpression(lhs, rhs Value, op string) (Value, error) {
	ltype, rtype := typeOfValue(lhs), typeOfValue(rhs)
	lcomparable := ltype == "undefined" || ltype == "string" || ltype == "number"
	rcomparable := rtype == "undefined" || rtype == "string" || rtype == "number"
	if !lcomparable || !rcomparable {
		err := newError("T2010")
		if !(ltype == "string" || ltype == "number") {
			err.set("value", lhs)
		} else {
			err.set("value", rhs)
		}
		return nil, err
	}
	if ltype == "undefined" || rtype == "undefined" {
		// if either side is undefined, the result is undefined
		return Undefined{}, nil
	}
	if ltype != rtype {
		err := newError("T2009")
		err.set("value", lhs)
		err.set("value2", rhs)
		return nil, err
	}
	comp, _ := compareValues(lhs, rhs)
	switch op {
	case "<":
		return comp < 0, nil
	case "<=":
		return comp <= 0, nil
	case ">":
		return comp > 0, nil
	case ">=":
		return comp >= 0, nil
	}
	return Undefined{}, nil
}

// evaluateIncludesExpression applies the in operator.
func evaluateIncludesExpression(lhs, rhs Value) (Value, error) {
	if isUndefined(lhs) || isUndefined(rhs) {
		// if either side is undefined, the result is false
		return false, nil
	}
	arr, ok := rhs.(*Array)
	if !ok {
		arr = &Array{Items: []Value{rhs}}
	}
	for _, item := range arr.Items {
		if item == lhs {
			return true, nil
		}
	}
	return false, nil
}

// evaluateBooleanExpression applies the and and or operators.
func (ev *evaluator) evaluateBooleanExpression(lhs Value, expr *Node, input Value, env *Frame, op string) (Value, error) {
	lBool, err := boolize(lhs)
	if err != nil {
		return nil, err
	}
	if op == "and" && !lBool {
		return false, nil
	}
	if op == "or" && lBool {
		return true, nil
	}
	rhs, err := ev.evaluate(expr.RHS, input, env)
	if err != nil {
		return nil, err
	}
	rBool, err := boolize(rhs)
	if err != nil {
		return nil, err
	}
	return rBool, nil
}

// boolize casts a value to its effective boolean value, treating an undefined
// value as false.
func boolize(value Value) (bool, error) {
	booled, err := boolValue(value)
	if err != nil {
		return false, err
	}
	return booled, nil
}

// evaluateStringConcat concatenates the string representations of two values.
func evaluateStringConcat(lhs, rhs Value) (Value, error) {
	var lstr, rstr string
	if !isUndefined(lhs) {
		s, err := stringifyValue(lhs, false)
		if err != nil {
			return nil, err
		}
		lstr = s
	}
	if !isUndefined(rhs) {
		s, err := stringifyValue(rhs, false)
		if err != nil {
			return nil, err
		}
		rstr = s
	}
	return lstr + rstr, nil
}

// evaluateGroupExpression evaluates an object constructor, or the grouping of a
// step by the pairs of an object constructor.
func (ev *evaluator) evaluateGroupExpression(group *Group, input Value, env *Frame) (Value, error) {
	result := NewObject()
	groups := NewObject()
	reduce := false
	if arr, ok := input.(*Array); ok && arr.TupleStream {
		reduce = true
	}
	focus := &Focus{Options: ev.options, ev: ev}
	// group the input sequence by the key expressions
	if arr, ok := input.(*Array); !ok {
		_ = arr
		input = ev.createSequence(input)
	}
	inputArray, _ := input.(*Array)
	// if the array is empty, add an undefined entry to enable a literal JSON
	// object to be generated
	if inputArray != nil && inputArray.Len() == 0 && !reduce {
		if err := inputArray.push(Undefined{}); err != nil {
			return nil, err
		}
	}

	for itemIndex := 0; itemIndex < inputArray.Len(); itemIndex++ {
		item := inputArray.Items[itemIndex]
		evalEnv := env
		if reduce {
			if tuple, ok := item.(*Object); ok {
				evalEnv = createFrameFromTuple(env, tuple)
			}
		}
		for pairIndex, pair := range group.Pairs {
			keyInput := item
			if reduce {
				if tuple, ok := item.(*Object); ok {
					if v, ok := tuple.Get("@"); ok {
						keyInput = v
					}
				}
			}
			key, err := ev.evaluate(pair.Name, keyInput, evalEnv)
			if err != nil {
				return nil, err
			}
			// the key has to be a string
			if !isString(key) && !isUndefined(key) {
				err := newError("T1003")
				err.setPosition(group.Position)
				err.set("value", key)
				return nil, err
			}
			if isUndefined(key) {
				continue
			}
			keyStr := key.(string)
			// reject any attempts to set the internal JSONata flags
			if keyStr == "_jsonata_lambda" || keyStr == "_jsonata_function" {
				err := newError("D1013")
				err.setPosition(group.Position)
				err.set("value", key)
				return nil, err
			}
			if entry, ok := groups.Get(keyStr); ok {
				// a value already exists in this slot
				if e, ok := entry.(*groupEntry); ok {
					if e.exprIndex != pairIndex {
						// this key has been generated by another expression in
						// this group
						err := newError("D1009")
						err.setPosition(group.Position)
						err.set("value", key)
						return nil, err
					}
					// append it as an array
					appended, err := appendValues(focus, e.data, item)
					if err != nil {
						return nil, err
					}
					e.data = appended
				}
			} else {
				groups.Set(keyStr, &groupEntry{data: item, exprIndex: pairIndex})
			}
		}
	}

	// iterate over the groups to evaluate the value expressions
	for idx, key := range groups.Keys() {
		env.isParallelCall = idx > 0
		entry, _ := groups.Get(key)
		e, _ := entry.(*groupEntry)
		if e == nil {
			continue
		}
		context := e.data
		valueEnv := env
		if reduce {
			tuple, err := reduceTupleStream(e.data, ev.options)
			if err != nil {
				return nil, err
			}
			if v, ok := tuple.Get("@"); ok {
				context = v
			}
			tuple.Delete("@")
			valueEnv = createFrameFromTuple(env, tuple)
		}
		value, err := ev.evaluate(group.Pairs[e.exprIndex].Value, context, valueEnv)
		if err != nil {
			return nil, err
		}
		if !isUndefined(value) {
			result.Set(key, value)
		}
	}

	return result, nil
}

// groupEntry is a value grouped by its key, together with the index of the
// expression that generated the key.
type groupEntry struct {
	data      Value
	exprIndex int
}

// reduceTupleStream merges the tuples of a tuple stream into a single tuple,
// appending the values of each member.
func reduceTupleStream(tupleStream Value, options *Options) (*Object, error) {
	arr, ok := tupleStream.(*Array)
	if !ok {
		obj, _ := tupleStream.(*Object)
		if obj != nil {
			return obj, nil
		}
		return NewObject(), nil
	}
	result := NewObject()
	if len(arr.Items) > 0 {
		if first, ok := arr.Items[0].(*Object); ok {
			for _, k := range first.Keys() {
				if v, ok := first.Get(k); ok {
					result.Set(k, v)
				}
			}
		}
	}
	focus := &Focus{Options: options}
	for ii := 1; ii < len(arr.Items); ii++ {
		if tuple, ok := arr.Items[ii].(*Object); ok {
			for _, prop := range tuple.Keys() {
				if v, ok := tuple.Get(prop); ok {
					existing, _ := result.Get(prop)
					appended, err := appendValues(focus, existing, v)
					if err != nil {
						return nil, err
					}
					result.Set(prop, appended)
				}
			}
		}
	}
	return result, nil
}

// evaluateRangeExpression applies the range operator to two integers.
func (ev *evaluator) evaluateRangeExpression(lhs, rhs Value) (Value, error) {
	if !isUndefined(lhs) && !isInteger(lhs) {
		err := newError("T2003")
		err.set("value", lhs)
		return nil, err
	}
	if !isUndefined(rhs) && !isInteger(rhs) {
		err := newError("T2004")
		err.set("value", rhs)
		return nil, err
	}
	if isUndefined(lhs) || isUndefined(rhs) {
		// if either side is undefined, the result is undefined
		return Undefined{}, nil
	}
	l, r := lhs.(float64), rhs.(float64)
	if l > r {
		// if the left side is greater than the right side, return undefined
		return Undefined{}, nil
	}
	// limit the size of the array to ten million entries
	size := int(r - l + 1)
	if size > 1e7 {
		err := newError("D2014")
		err.set("value", float64(size))
		return nil, err
	}
	if ev.sequenceExceeded(size) {
		err := newError("D2015")
		err.set("value", float64(size))
		return nil, err
	}
	result := &Array{Sequence: true}
	for item := l; item <= r; item++ {
		result.Items = append(result.Items, item)
	}
	return result, nil
}

// isInteger reports whether the value is a number with no fractional part.
func isInteger(v Value) bool {
	n, ok := v.(float64)
	return ok && !math.IsNaN(n) && n == math.Trunc(n)
}

// evaluateBindExpression binds the value of the right side to the variable on the
// left.
func (ev *evaluator) evaluateBindExpression(expr *Node, input Value, env *Frame) (Value, error) {
	value, err := ev.evaluate(expr.RHS, input, env)
	if err != nil {
		return nil, err
	}
	env.bind(expr.LHS.Value.(string), value)
	return value, nil
}

// evaluateCondition evaluates a conditional expression.
func (ev *evaluator) evaluateCondition(expr *Node, input Value, env *Frame) (Value, error) {
	condition, err := ev.evaluate(expr.Condition, input, env)
	if err != nil {
		return nil, err
	}
	truthy, err := boolValue(condition)
	if err != nil {
		return nil, err
	}
	if truthy {
		return ev.evaluate(expr.Then, input, env)
	}
	if expr.Else != nil {
		return ev.evaluate(expr.Else, input, env)
	}
	return Undefined{}, nil
}

// evaluateBlock evaluates a block: each expression in turn, returning the result
// of the last one. A block with no expressions has no result.
func (ev *evaluator) evaluateBlock(expr *Node, input Value, env *Frame) (Value, error) {
	result := Value(Undefined{})
	// create a new frame to limit the scope of variable assignments
	frame := newFrame(env)
	for _, expression := range expr.Expressions {
		r, err := ev.evaluate(expression, input, frame)
		if err != nil {
			return nil, err
		}
		result = r
	}
	return result, nil
}

// evaluateRegex prepares a regular expression: it returns the function that
// matches a string against the expression, repeatedly.
func (ev *evaluator) evaluateRegex(expr *Node, env *Frame) (Value, error) {
	re, _ := expr.Value.(*Regex)
	engine := ev.engine
	if engine == nil {
		engine = defaultRegexEngine
	}
	matcher, err := engine(re)
	if err != nil {
		return nil, err
	}
	return regexClosure(matcher, expr.Position, re.Source), nil
}

// regexClosure returns the function that a regular expression evaluates to: it
// matches a string from a given position, and returns a function that matches
// the rest of the string.
func regexClosure(matcher RegexMatcher, position int, source string) *Function {
	var closure func(str string, fromIndex int) Value
	closure = func(str string, fromIndex int) Value {
		match := matcher.Exec(str, fromIndex)
		if match == nil {
			return Undefined{}
		}
		result := NewObject()
		result.Set("match", match.Match)
		result.Set("start", float64(match.Start))
		result.Set("end", float64(match.End))
		groups := &Array{}
		for _, g := range match.Groups {
			groups.Items = append(groups.Items, g)
		}
		result.Set("groups", groups)
		next := defineFunction(func(focus *Focus, args []Value) (Value, error) {
			if match.End >= len(str) {
				return Undefined{}, nil
			}
			next := closure(str, match.End)
			if next != nil {
				if obj, ok := next.(*Object); ok {
					if m, ok := obj.Get("match"); ok {
						if s, ok := m.(string); ok && s == "" {
							// matches a zero length string; this will never
							// progress
							err := newError("D1004")
							err.setPosition(position)
							err.set("value", source)
							return nil, err
						}
					}
				}
			}
			return next, nil
		}, "", []string{"_"})
		result.Set("next", next)
		return result
	}
	return defineFunction(func(focus *Focus, args []Value) (Value, error) {
		str := ""
		if len(args) > 0 {
			if s, ok := args[0].(string); ok {
				str = s
			}
		}
		fromIndex := 0
		if len(args) > 1 {
			if n, ok := args[1].(float64); ok {
				fromIndex = int(n)
			}
		}
		return closure(str, fromIndex), nil
	}, "", []string{"str", "fromIndex"})
}

// evaluateVariable evaluates a variable reference. An empty name refers to the
// context value.
func (ev *evaluator) evaluateVariable(expr *Node, input Value, env *Frame) Value {
	if value, ok := expr.Value.(string); ok && value == "" {
		if arr, ok := input.(*Array); ok && arr.OuterWrapper {
			return arr.Items[0]
		}
		return input
	}
	return env.lookup(expr.Value.(string))
}
