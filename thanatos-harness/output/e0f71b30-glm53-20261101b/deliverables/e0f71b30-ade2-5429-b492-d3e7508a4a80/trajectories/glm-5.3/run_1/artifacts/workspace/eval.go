package jsonata

import (
	"math"
)

// This file implements the evaluator: it walks a syntax tree and computes a
// value from an input document and an environment.

// evaluate evaluates an expression against an input value in an environment.
func evaluate(expr *Node, input Value, environment *Frame) (Value, *Error) {
	var result Value
	var err *Error

	environment.base.depth++
	if environment.base.maxDepth > 0 && environment.base.depth > environment.base.maxDepth {
		environment.base.depth--
		return nil, newError("D1011").withValue(float64(environment.base.maxDepth))
	}

	switch expr.Type {
	case "path":
		result, err = evaluatePath(expr, input, environment)
	case "binary":
		result, err = evaluateBinary(expr, input, environment)
	case "unary":
		result, err = evaluateUnary(expr, input, environment)
	case "name":
		result, err = evaluateName(expr, input, environment)
	case "string", "number", "value":
		result = expr.Value
	case "wildcard":
		result, err = evaluateWildcard(expr, input, environment)
	case "descendant":
		result, err = evaluateDescendants(expr, input, environment)
	case "parent":
		result, _ = environment.Lookup(expr.Slot.Label)
	case "condition":
		result, err = evaluateCondition(expr, input, environment)
	case "block":
		result, err = evaluateBlock(expr, input, environment)
	case "bind":
		result, err = evaluateBindExpression(expr, input, environment)
	case "regex":
		result = evaluateRegex(expr, environment)
	case "function":
		result, err = evaluateFunction(expr, input, environment, nil)
	case "variable":
		result = evaluateVariable(expr, input, environment)
	case "lambda":
		result = evaluateLambda(expr, input, environment)
	case "partial":
		result, err = evaluatePartialApplication(expr, input, environment)
	case "apply":
		result, err = evaluateApplyExpression(expr, input, environment)
	case "transform":
		result = evaluateTransformExpression(expr, environment)
	}
	if err != nil {
		environment.base.depth--
		return nil, err
	}

	if expr.has("predicate") {
		for _, stage := range expr.Predicate {
			result, err = evaluateFilter(stage.Expr, result, environment)
			if err != nil {
				environment.base.depth--
				return nil, err
			}
		}
	}

	if expr.Type != "path" && expr.has("group") {
		result, err = evaluateGroupExpression(expr.Group, result, environment)
		if err != nil {
			environment.base.depth--
			return nil, err
		}
	}

	if seq, ok := result.(*Sequence); ok && seq.Sequence && !seq.TupleStream {
		if expr.KeepArray {
			seq.KeepSingleton = true
		}
		if len(seq.Items) == 0 {
			result = nil
		} else if len(seq.Items) == 1 {
			if !seq.KeepSingleton {
				result = seq.Items[0]
			}
		}
	}

	environment.base.depth--
	return result, nil
}

// evaluatePath evaluates a location path: a list of steps applied in turn.
func evaluatePath(expr *Node, input Value, environment *Frame) (Value, *Error) {
	var inputSequence *Sequence
	// if the first step is a variable reference ($...), including the root
	// reference ($$), then the path is absolute rather than relative
	if seq, ok := input.(*Sequence); ok && !isFirstStepVariable(expr) {
		inputSequence = seq
	} else {
		// if input is not an array, make it so
		inputSequence = environment.createSequence(input)
	}

	var resultSequence *Sequence
	isTupleStream := false
	var tupleBindings *Sequence

	for ii := 0; ii < len(expr.Steps); ii++ {
		step := expr.Steps[ii]

		if step.Tuple {
			isTupleStream = true
		}

		var err *Error
		if ii == 0 && step.Consarray {
			// the first step is an explicit array constructor, so evaluate it
			// as a whole rather than iterating over a context array
			var value Value
			value, err = evaluate(step, inputSequence, environment)
			if err != nil {
				return nil, err
			}
			resultSequence, _ = value.(*Sequence)
			if resultSequence == nil && value != nil {
				resultSequence = environment.createSequence(value)
			}
		} else {
			if isTupleStream {
				tupleBindings, err = evaluateTupleStep(step, inputSequence, tupleBindings, environment)
			} else {
				resultSequence, err = evaluateStep(step, inputSequence, environment, ii == len(expr.Steps)-1)
			}
		}
		if err != nil {
			return nil, err
		}

		if !isTupleStream && (resultSequence == nil || len(resultSequence.Items) == 0) {
			break
		}

		if !step.has("focus") {
			inputSequence = resultSequence
		}
	}

	if isTupleStream {
		if expr.Tuple {
			// the tuple stream is carrying ancestry information - keep it
			resultSequence = tupleBindings
		} else {
			resultSequence = environment.createSequence()
			for ii := 0; ii < len(tupleBindings.Items); ii++ {
				tuple, _ := tupleBindings.Items[ii].(*Object)
				at, _ := tuple.Get("@")
				resultSequence.Items = append(resultSequence.Items, at)
			}
		}
	}

	if expr.KeepSingletonArray {
		// if the array is explicitly constructed in the expression and marked
		// to promote singleton sequences to an array
		if resultSequence != nil && resultSequence.Cons && !resultSequence.Sequence {
			resultSequence = environment.createSequence(resultSequence)
		}
		if resultSequence != nil {
			resultSequence.KeepSingleton = true
		}
	}

	if expr.has("group") {
		var groupInput Value = resultSequence
		if isTupleStream {
			groupInput = tupleBindings
		}
		return evaluateGroupExpression(expr.Group, groupInput, environment)
	}

	return resultSequence, nil
}

// isFirstStepVariable reports whether the first step of a path is a variable.
func isFirstStepVariable(expr *Node) bool {
	if len(expr.Steps) == 0 {
		return false
	}
	return expr.Steps[0].Type == "variable"
}

// createFrameFromTuple creates a frame that binds the members of a tuple.
func createFrameFromTuple(environment *Frame, tuple *Object) *Frame {
	frame := NewFrame(environment)
	for _, prop := range tuple.Keys() {
		value, _ := tuple.Get(prop)
		frame.Bind(prop, value)
	}
	return frame
}

// evaluateStep evaluates one step of a path against a sequence of inputs.
func evaluateStep(expr *Node, input *Sequence, environment *Frame, lastStep bool) (*Sequence, *Error) {
	if expr.Type == "sort" {
		sorted, err := evaluateSortExpression(expr, input, environment)
		if err != nil {
			return nil, err
		}
		seq, _ := sorted.(*Sequence)
		if seq == nil {
			seq = environment.createSequence(sorted)
		}
		if expr.has("stages") {
			return evaluateStages(expr.Stages, seq, environment)
		}
		return seq, nil
	}

	result := environment.createSequence()
	for ii := 0; ii < len(input.Items); ii++ {
		res, err := evaluate(expr, input.Items[ii], environment)
		if err != nil {
			return nil, err
		}
		if expr.has("stages") {
			for ss := 0; ss < len(expr.Stages); ss++ {
				res, err = evaluateFilter(expr.Stages[ss].Expr, res, environment)
				if err != nil {
					return nil, err
				}
			}
		}
		if res != nil {
			result.Items = append(result.Items, res)
		}
	}

	resultSequence := environment.createSequence()
	if lastStep && len(result.Items) == 1 {
		if seq, ok := result.Items[0].(*Sequence); ok && !IsSequence(seq) {
			return seq, nil
		}
	}
	// flatten the sequence
	for _, res := range result.Items {
		if seq, ok := res.(*Sequence); !ok || seq.Cons {
			// it's not an array - just push into the result sequence
			resultSequence.Items = append(resultSequence.Items, res)
		} else {
			// res is a sequence - flatten it into the parent sequence
			resultSequence.Items = append(resultSequence.Items, seq.Items...)
		}
	}
	return resultSequence, nil
}

// evaluateStages applies the filter and index stages of a step.
func evaluateStages(stages []Stage, input *Sequence, environment *Frame) (*Sequence, *Error) {
	result := input
	for _, stage := range stages {
		switch stage.Type {
		case "filter":
			next, err := evaluateFilter(stage.Expr, result, environment)
			if err != nil {
				return nil, err
			}
			if seq, ok := next.(*Sequence); ok {
				result = seq
			} else if next != nil {
				result = environment.createSequence(next)
			}
		case "index":
			for ee := 0; ee < len(result.Items); ee++ {
				tuple, _ := result.Items[ee].(*Object)
				tuple.Set(stage.Value, float64(ee))
			}
		}
	}
	return result, nil
}

// evaluateTupleStep evaluates a step that binds the context, index or an
// ancestor as a tuple, producing a stream of tuples.
func evaluateTupleStep(expr *Node, input *Sequence, tupleBindings *Sequence, environment *Frame) (*Sequence, *Error) {
	var result *Sequence
	if expr.Type == "sort" {
		if tupleBindings != nil {
			sorted, err := evaluateSortExpression(expr, tupleBindings, environment)
			if err != nil {
				return nil, err
			}
			result, _ = sorted.(*Sequence)
			if result == nil {
				result = environment.createSequence()
			}
		} else {
			sorted, err := evaluateSortExpression(expr, input, environment)
			if err != nil {
				return nil, err
			}
			sortedSeq, _ := sorted.(*Sequence)
			result = environment.createSequence()
			result.TupleStream = true
			for ss := 0; ss < len(sortedSeq.Items); ss++ {
				tuple := NewObject()
				tuple.Set("@", sortedSeq.Items[ss])
				tuple.Set(expr.Index, float64(ss))
				result.Items = append(result.Items, tuple)
			}
		}
		if expr.has("stages") {
			return evaluateStages(expr.Stages, result, environment)
		}
		return result, nil
	}

	result = environment.createSequence()
	result.TupleStream = true
	if tupleBindings == nil {
		tupleBindings = &Sequence{}
		for _, item := range input.Items {
			tuple := NewObject()
			tuple.Set("@", item)
			tupleBindings.Items = append(tupleBindings.Items, tuple)
		}
	}

	for ee := 0; ee < len(tupleBindings.Items); ee++ {
		bindingTuple, _ := tupleBindings.Items[ee].(*Object)
		stepEnv := createFrameFromTuple(environment, bindingTuple)
		res, err := evaluate(expr, tupleBindings.Items[ee], stepEnv)
		if err != nil {
			return nil, err
		}
		// res is the binding sequence for the output tuple stream
		if res != nil {
			resSequence, ok := res.(*Sequence)
			if !ok {
				resSequence = &Sequence{Items: []Value{res}}
			}
			for bb := 0; bb < len(resSequence.Items); bb++ {
				tuple := NewObject()
				for _, key := range bindingTuple.Keys() {
					value, _ := bindingTuple.Get(key)
					tuple.Set(key, value)
				}
				if resSequence.TupleStream {
					resTuple, _ := resSequence.Items[bb].(*Object)
					for _, key := range resTuple.Keys() {
						value, _ := resTuple.Get(key)
						tuple.Set(key, value)
					}
				} else {
					if expr.has("focus") {
						tuple.Set(expr.Focus, resSequence.Items[bb])
						at, _ := bindingTuple.Get("@")
						tuple.Set("@", at)
					} else {
						tuple.Set("@", resSequence.Items[bb])
					}
					if expr.has("index") {
						tuple.Set(expr.Index, float64(bb))
					}
					if expr.has("ancestor") {
						at, _ := bindingTuple.Get("@")
						tuple.Set(expr.Ancestor.Label, at)
					}
				}
				result.Items = append(result.Items, tuple)
			}
		}
	}

	if expr.has("stages") {
		return evaluateStages(expr.Stages, result, environment)
	}

	return result, nil
}

// evaluateFilter applies a filter predicate to a sequence.
func evaluateFilter(predicate *Node, input Value, environment *Frame) (Value, *Error) {
	results := environment.createSequence()
	if seq, ok := input.(*Sequence); ok && seq.TupleStream {
		results.TupleStream = true
	}
	var inputSequence *Sequence
	if seq, ok := input.(*Sequence); ok {
		inputSequence = seq
	} else {
		inputSequence = environment.createSequence(input)
	}
	if predicate.Type == "number" {
		index := int(math.Floor(predicate.Value.(float64)))
		if index < 0 {
			// count in from end of array
			index = len(inputSequence.Items) + index
		}
		var item Value
		if index >= 0 && index < len(inputSequence.Items) {
			item = inputSequence.Items[index]
		}
		if item != nil {
			if seq, ok := item.(*Sequence); ok {
				return seq, nil
			}
			results.Items = append(results.Items, item)
		}
	} else {
		for index := 0; index < len(inputSequence.Items); index++ {
			item := inputSequence.Items[index]
			context := item
			env := environment
			if inputSequence.TupleStream {
				tuple, _ := item.(*Object)
				at, _ := tuple.Get("@")
				context = at
				env = createFrameFromTuple(environment, tuple)
			}
			res, err := evaluate(predicate, context, env)
			if err != nil {
				return nil, err
			}
			if isNumericValue(res) {
				res = &Sequence{Items: []Value{res}}
			}
			if isArrayOfNumbers(res) {
				for _, ires := range res.(*Sequence).Items {
					// round it down
					ii := int(math.Floor(ires.(float64)))
					if ii < 0 {
						// count in from end of array
						ii = len(inputSequence.Items) + ii
					}
					if ii == index {
						results.Items = append(results.Items, item)
					}
				}
			} else if boolize(res) {
				results.Items = append(results.Items, item)
			}
		}
	}
	return results, nil
}

// isNumericValue reports whether a value is a finite number, ignoring the
// error that the reference implementation raises for an infinite value.
func isNumericValue(v Value) bool {
	ok, err := isNumeric(v)
	return ok && err == nil
}

// evaluateBinary evaluates the binary operators.
func evaluateBinary(expr *Node, input Value, environment *Frame) (Value, *Error) {
	lhs, err := evaluate(expr.LHS, input, environment)
	if err != nil {
		return nil, err
	}
	op, _ := expr.Value.(string)
	if op == "and" || op == "or" {
		result, err := evaluateBooleanExpression(lhs, expr.RHS, op, input, environment)
		if err != nil {
			err.withPosition(expr.Position)
			err.withToken(op)
			return nil, err
		}
		return result, nil
	}
	rhs, err := evaluate(expr.RHS, input, environment)
	if err != nil {
		return nil, err
	}
	var result Value
	switch op {
	case "+", "-", "*", "/", "%":
		result, err = evaluateNumericExpression(lhs, rhs, op)
	case "=", "!=":
		result = evaluateEqualityExpression(lhs, rhs, op)
	case "<", "<=", ">", ">=":
		result, err = evaluateComparisonExpression(lhs, rhs, op)
	case "&":
		result = evaluateStringConcat(lhs, rhs)
	case "..":
		result, err = evaluateRangeExpression(lhs, rhs, environment)
	case "in":
		result = evaluateIncludesExpression(lhs, rhs)
	}
	if err != nil {
		err.withPosition(expr.Position)
		err.withToken(op)
		return nil, err
	}
	return result, nil
}

// evaluateNumericExpression evaluates the arithmetic operators.
func evaluateNumericExpression(lhs, rhs Value, op string) (Value, *Error) {
	if lhs != nil && !isNumericValue(lhs) {
		return nil, newError("T2001").withValue(lhs)
	}
	if rhs != nil && !isNumericValue(rhs) {
		return nil, newError("T2002").withValue(rhs)
	}
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is undefined
		return nil, nil
	}
	l := lhs.(float64)
	r := rhs.(float64)
	switch op {
	case "+":
		return jsAdd(l, r), nil
	case "-":
		return jsSubtract(l, r), nil
	case "*":
		return jsMultiply(l, r), nil
	case "/":
		return jsDivide(l, r), nil
	case "%":
		return jsModulo(l, r), nil
	}
	return nil, nil
}

// evaluateEqualityExpression evaluates the equality operators.
func evaluateEqualityExpression(lhs, rhs Value, op string) Value {
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is false
		return false
	}
	if op == "=" {
		return isDeepEqual(lhs, rhs)
	}
	return !isDeepEqual(lhs, rhs)
}

// evaluateComparisonExpression evaluates the comparison operators.
func evaluateComparisonExpression(lhs, rhs Value, op string) (Value, *Error) {
	ltype := jsTypeOf(lhs)
	rtype := jsTypeOf(rhs)
	lcomparable := ltype == "undefined" || ltype == "string" || ltype == "number"
	rcomparable := rtype == "undefined" || rtype == "string" || rtype == "number"
	// if either value is not comparable (string or numeric) then throw an error
	if !lcomparable || !rcomparable {
		if !(ltype == "string" || ltype == "number") {
			return nil, newError("T2010").withValue(lhs)
		}
		return nil, newError("T2010").withValue(rhs)
	}
	// if either side is undefined, the result is undefined
	if ltype == "undefined" || rtype == "undefined" {
		return nil, nil
	}
	// if the values are not of the same type
	if ltype != rtype {
		return nil, newError("T2009").withValue(lhs).withValue2(rhs)
	}
	switch op {
	case "<":
		return valueLess(lhs, rhs), nil
	case "<=":
		return !valueGreaterThan(lhs, rhs), nil
	case ">":
		return valueGreaterThan(lhs, rhs), nil
	case ">=":
		return !valueLess(lhs, rhs), nil
	}
	return nil, nil
}

// valueLess compares two values of the same type as JavaScript's < operator.
func valueLess(a, b Value) bool {
	switch l := a.(type) {
	case float64:
		if r, ok := b.(float64); ok {
			return l < r
		}
	case string:
		if r, ok := b.(string); ok {
			return l < r
		}
	}
	return false
}

// evaluateIncludesExpression evaluates the in operator.
func evaluateIncludesExpression(lhs, rhs Value) Value {
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is false
		return false
	}
	var items []Value
	if seq, ok := rhs.(*Sequence); ok {
		items = seq.Items
	} else {
		items = []Value{rhs}
	}
	for _, item := range items {
		if valueIdentical(item, lhs) {
			return true
		}
	}
	return false
}

// valueIdentical reports whether two values are the same value, as the
// reference implementation's strict equality test.
func valueIdentical(a, b Value) bool {
	return a == b
}

// evaluateBooleanExpression evaluates the and and or operators, which
// short-circuit the evaluation of their right hand side.
func evaluateBooleanExpression(lhs Value, rhs *Node, op string, input Value, environment *Frame) (Value, *Error) {
	lBool := boolize(lhs)
	var result bool
	if op == "and" {
		if lBool {
			rhsValue, err := evaluate(rhs, input, environment)
			if err != nil {
				return nil, err
			}
			result = boolize(rhsValue)
		}
	} else {
		if !lBool {
			rhsValue, err := evaluate(rhs, input, environment)
			if err != nil {
				return nil, err
			}
			result = boolize(rhsValue)
		} else {
			result = true
		}
	}
	return result, nil
}

// boolize casts a value to its effective boolean value, with undefined
// mapping to false.
func boolize(value Value) bool {
	b := booleanValue(value)
	if b == nil {
		return false
	}
	return b.(bool)
}

// evaluateStringConcat evaluates the string concatenation operator.
func evaluateStringConcat(lhs, rhs Value) Value {
	var lstr, rstr string
	if lhs != nil {
		v, _ := fnString(nil, []Value{lhs})
		lstr, _ = v.(string)
	}
	if rhs != nil {
		v, _ := fnString(nil, []Value{rhs})
		rstr, _ = v.(string)
	}
	return lstr + rstr
}

// groupEntry records the input value and the pair that produced a group.
type groupEntry struct {
	data      Value
	exprIndex int
}

// evaluateGroupExpression evaluates an object constructor or a group-by
// expression.
func evaluateGroupExpression(expr *GroupDef, input Value, environment *Frame) (Value, *Error) {
	result := NewObject()
	groups := NewObject()
	reduce := false
	if seq, ok := input.(*Sequence); ok && seq.TupleStream {
		reduce = true
	}
	var inputSequence *Sequence
	if seq, ok := input.(*Sequence); ok {
		inputSequence = seq
	} else {
		inputSequence = environment.createSequence(input)
	}
	// if the array is empty, add an undefined entry to enable a literal JSON
	// object to be generated
	if len(inputSequence.Items) == 0 && !reduce {
		inputSequence.Items = append(inputSequence.Items, nil)
	}
	for itemIndex := 0; itemIndex < len(inputSequence.Items); itemIndex++ {
		item := inputSequence.Items[itemIndex]
		env := environment
		context := item
		if reduce {
			tuple := item.(*Object)
			env = createFrameFromTuple(environment, tuple)
			at, _ := tuple.Get("@")
			context = at
		}
		for pairIndex := 0; pairIndex < len(expr.LHS); pairIndex++ {
			pair := expr.LHS[pairIndex]
			key, err := evaluate(pair[0], context, env)
			if err != nil {
				return nil, err
			}
			// key has to be a string
			if _, ok := key.(string); !ok && key != nil {
				return nil, newError("T1003").withPosition(expr.Position).withValue(key)
			}
			if key != nil {
				keyStr := key.(string)
				// reject any attempts to set the internal JSONata flags
				if keyStr == "_jsonata_lambda" || keyStr == "_jsonata_function" {
					return nil, newError("D1013").withPosition(expr.Position).withValue(key)
				}
				if existing, ok := groups.Get(keyStr); ok {
					entry := existing.(*groupEntry)
					if entry.exprIndex != pairIndex {
						// this key has been generated by another expression in
						// this group
						return nil, newError("D1009").withPosition(expr.Position).withValue(key)
					}
					focus := &Focus{Env: environment, Options: environment.base.options}
					appended, err := fnAppend(focus, []Value{entry.data, item})
					if err != nil {
						return nil, err
					}
					entry.data = appended
				} else {
					groups.Set(keyStr, &groupEntry{data: item, exprIndex: pairIndex})
				}
			}
		}
	}
	// iterate over the groups to evaluate the 'value' expression
	for _, key := range groups.Keys() {
		entry, _ := groups.Get(key)
		group := entry.(*groupEntry)
		context := group.data
		env := environment
		if reduce {
			tuple := reduceTupleStream(group.data, environment)
			context, _ = tuple.Get("@")
			tuple.Delete("@")
			env = createFrameFromTuple(environment, tuple)
		}
		value, err := evaluate(expr.LHS[group.exprIndex][1], context, env)
		if err != nil {
			return nil, err
		}
		if value != nil {
			result.Set(key, value)
		}
	}
	return result, nil
}

// reduceTupleStream reduces a stream of tuples into a single tuple whose
// members are the concatenated values of each tuple's members.
func reduceTupleStream(tupleStream Value, environment *Frame) *Object {
	result := NewObject()
	seq, ok := tupleStream.(*Sequence)
	if !ok {
		if obj, ok := tupleStream.(*Object); ok {
			return obj
		}
		return result
	}
	if len(seq.Items) == 0 {
		return result
	}
	first, _ := seq.Items[0].(*Object)
	if first != nil {
		for _, key := range first.Keys() {
			value, _ := first.Get(key)
			result.Set(key, value)
		}
	}
	focus := &Focus{Env: environment, Options: environment.base.options}
	for ii := 1; ii < len(seq.Items); ii++ {
		tuple, _ := seq.Items[ii].(*Object)
		if tuple == nil {
			continue
		}
		for _, prop := range tuple.Keys() {
			value, _ := tuple.Get(prop)
			existing, _ := result.Get(prop)
			appended, err := fnAppend(focus, []Value{existing, value})
			if err != nil {
				continue
			}
			result.Set(prop, appended)
		}
	}
	return result
}

// evaluateRangeExpression evaluates the range operator.
func evaluateRangeExpression(lhs, rhs Value, environment *Frame) (Value, *Error) {
	if lhs != nil && !jsIsInteger(lhs.(float64)) {
		return nil, newError("T2003").withValue(lhs)
	}
	if rhs != nil && !jsIsInteger(rhs.(float64)) {
		return nil, newError("T2004").withValue(rhs)
	}
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is undefined
		return nil, nil
	}
	l := lhs.(float64)
	r := rhs.(float64)
	if l > r {
		// if the lhs is greater than the rhs, return undefined
		return nil, nil
	}
	// limit the size of the array to ten million entries (1e7)
	size := r - l + 1
	if size > 1e7 {
		return nil, newError("D2014").withValue(size)
	}
	if environment.base.options != nil && environment.base.options.Sequence != nil && size > float64(*environment.base.options.Sequence) {
		return nil, newError("D2015").withValue(size)
	}
	items := make([]Value, 0, int(size))
	for item := l; item <= r; item++ {
		items = append(items, item)
	}
	return &Sequence{Items: items, Sequence: true}, nil
}

// evaluateBindExpression evaluates a variable binding.
func evaluateBindExpression(expr *Node, input Value, environment *Frame) (Value, *Error) {
	value, err := evaluate(expr.RHS, input, environment)
	if err != nil {
		return nil, err
	}
	environment.Bind(stringValue(expr.LHS.Value), value)
	return value, nil
}

// evaluateCondition evaluates a conditional expression.
func evaluateCondition(expr *Node, input Value, environment *Frame) (Value, *Error) {
	condition, err := evaluate(expr.Condition, input, environment)
	if err != nil {
		return nil, err
	}
	if boolize(condition) {
		return evaluate(expr.Then, input, environment)
	} else if expr.has("else") {
		return evaluate(expr.Else, input, environment)
	}
	return nil, nil
}

// evaluateBlock evaluates a block of expressions.
func evaluateBlock(expr *Node, input Value, environment *Frame) (Value, *Error) {
	// create a new frame to limit the scope of variable assignments
	frame := NewFrame(environment)
	frame.base = environment.base
	var result Value
	var err *Error
	for ii := 0; ii < len(expr.Expressions); ii++ {
		result, err = evaluate(expr.Expressions[ii], input, frame)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// evaluateRegex compiles a regular expression into a closure that matches
// against a string and reports the next match.
func evaluateRegex(expr *Node, environment *Frame) Value {
	literal, _ := expr.Value.(*regexLiteral)
	pattern, flags := "", "g"
	if literal != nil {
		pattern, flags = literal.pattern, literal.flags
	}
	engine, _ := compileRegexp(pattern, flags)
	position := expr.Position
	return &Func{
		Arity: 1,
		Implementation: func(focus *Focus, args []Value) (Value, *Error) {
			str, _ := args[0].(string)
			return regexMatch(engine, str, position)
		},
	}
}

// regexMatch runs one match of a regular expression, building the object that
// the match functions consume, including the function that yields the next
// match.
func regexMatch(engine *regexpEngine, str string, position int) (Value, *Error) {
	match, index, groups, ok := engine.exec(str)
	if !ok {
		return nil, nil
	}
	result := NewObject()
	result.Set("match", match)
	result.Set("start", float64(index))
	result.Set("end", float64(index+len(match)))
	groupItems := []Value{}
	for _, g := range groups {
		if g == "" {
			groupItems = append(groupItems, nil)
			continue
		}
		groupItems = append(groupItems, g)
	}
	result.Set("groups", &Sequence{Items: groupItems})
	// the next function resumes the search from where this match ended
	next := &Func{
		Name:     "next",
		Arity:    0,
		Position: &position,
		Implementation: func(focus *Focus, args []Value) (Value, *Error) {
			if engine.lastIndex >= len(str) {
				return nil, nil
			}
			next, err := regexMatch(engine, str, position)
			if err != nil {
				return nil, err
			}
			if next != nil {
				obj := next.(*Object)
				m, _ := obj.Get("match")
				if m == "" {
					return nil, newError("D1004").withPosition(position).withValue(engine.pattern)
				}
			}
			return next, nil
		},
	}
	next.Position = &position
	result.Set("next", next)
	return result, nil
}

// evaluateVariable looks up a variable in the environment.
func evaluateVariable(expr *Node, input Value, environment *Frame) Value {
	if expr.Value == "" {
		// the variable name is the empty string, so it refers to the context
		// value
		if seq, ok := input.(*Sequence); ok && seq.OuterWrapper && len(seq.Items) > 0 {
			return seq.Items[0]
		}
		return input
	}
	result, _ := environment.Lookup(stringValue(expr.Value))
	return result
}

// evaluateSortExpression evaluates the order-by operator.
func evaluateSortExpression(expr *Node, input Value, environment *Frame) (Value, *Error) {
	isTupleSort := false
	if seq, ok := input.(*Sequence); ok && seq.TupleStream {
		isTupleSort = true
	}
	compare := func(a, b Value) (bool, *Error) {
		// expr.Terms is an array of order-by terms in priority order
		comp := 0
		for index := 0; comp == 0 && index < len(expr.Terms); index++ {
			term := expr.Terms[index]
			aa, err := evaluateTermValue(term, a, isTupleSort, environment)
			if err != nil {
				return false, err
			}
			bb, err := evaluateTermValue(term, b, isTupleSort, environment)
			if err != nil {
				return false, err
			}
			// type checks - undefined should be last in sort order
			atype := jsTypeOf(aa)
			btype := jsTypeOf(bb)
			if atype == "undefined" {
				if btype != "undefined" {
					comp = 1
				}
				continue
			}
			if btype == "undefined" {
				comp = -1
				continue
			}
			// if the values are not string or numeric then throw an error
			if !(atype == "string" || atype == "number") {
				return false, newError("T2008").withPosition(expr.Position).withValue(aa)
			}
			if !(btype == "string" || btype == "number") {
				return false, newError("T2008").withPosition(expr.Position).withValue(bb)
			}
			// if the values are not of the same type
			if atype != btype {
				return false, newError("T2007").withPosition(expr.Position).withValue(aa).withValue2(bb)
			}
			if valueIdentical(aa, bb) {
				// both the same - move on to the next term
				continue
			} else if valueLess(aa, bb) {
				comp = -1
			} else {
				comp = 1
			}
			if term.Descending {
				comp = -comp
			}
		}
		// only swap a & b if comp equals 1
		return comp == 1, nil
	}
	var items []Value
	if seq, ok := input.(*Sequence); ok {
		items = seq.Items
	} else if input != nil {
		items = []Value{input}
	}
	sorted, err := msort(items, compare)
	if err != nil {
		return nil, err
	}
	return &Sequence{Items: sorted}, nil
}

// evaluateTermValue evaluates one order-by term for a value being compared.
func evaluateTermValue(term SortTerm, value Value, isTupleSort bool, environment *Frame) (Value, *Error) {
	context := value
	env := environment
	if isTupleSort {
		tuple, _ := value.(*Object)
		if tuple != nil {
			at, _ := tuple.Get("@")
			context = at
			env = createFrameFromTuple(environment, tuple)
		}
	}
	return evaluate(term.Expression, context, env)
}

// evaluateTransformExpression creates a transformer function.
func evaluateTransformExpression(expr *Node, environment *Frame) Value {
	transformer := &Func{
		Arity:     1,
		Signature: parseSignatureString("<(oa):o>"),
		Implementation: func(focus *Focus, args []Value) (Value, *Error) {
			obj := args[0]
			// undefined inputs always return undefined
			if obj == nil {
				return nil, nil
			}
			cloneFunction, _ := environment.Lookup("clone")
			if !isFunction(cloneFunction) {
				return nil, newError("T2013").withPosition(expr.Position)
			}
			result, err := applyFunction(environment, cloneFunction, []Value{obj}, nil)
			if err != nil {
				return nil, err
			}
			matches, err := evaluate(expr.Pattern, result, environment)
			if err != nil {
				return nil, err
			}
			if matches != nil {
				var matchItems []Value
				if seq, ok := matches.(*Sequence); ok {
					matchItems = seq.Items
				} else {
					matchItems = []Value{matches}
				}
				for ii := 0; ii < len(matchItems); ii++ {
					match := matchItems[ii]
					// evaluate the update value for each match
					update, err := evaluate(expr.Update, match, environment)
					if err != nil {
						return nil, err
					}
					// update must be an object
					if update != nil {
						if _, ok := update.(*Object); !ok {
							return nil, newError("T2011").withPosition(expr.Update.Position).withValue(update)
						}
						// merge the update
						updateObj := update.(*Object)
						matchObj := match.(*Object)
						for _, prop := range updateObj.Keys() {
							value, _ := updateObj.Get(prop)
							matchObj.Set(prop, value)
						}
					}
					// delete, if specified, must be an array of strings (or a
					// single string)
					if expr.has("delete") {
						deletions, err := evaluate(expr.Delete, match, environment)
						if err != nil {
							return nil, err
						}
						if deletions != nil {
							val := deletions
							var deletionItems []Value
							if seq, ok := deletions.(*Sequence); ok {
								deletionItems = seq.Items
							} else {
								deletionItems = []Value{deletions}
							}
							if !isArrayOfStrings(deletions) {
								return nil, newError("T2012").withPosition(expr.Delete.Position).withValue(val)
							}
							matchObj := match.(*Object)
							for jj := 0; jj < len(deletionItems); jj++ {
								matchObj.Delete(deletionItems[jj].(string))
							}
						}
					}
				}
			}
			return result, nil
		},
	}
	return transformer
}

// evaluateApplyExpression evaluates the function application operator.
func evaluateApplyExpression(expr *Node, input Value, environment *Frame) (Value, *Error) {
	lhs, err := evaluate(expr.LHS, input, environment)
	if err != nil {
		return nil, err
	}
	if expr.RHS.Type == "function" {
		// this is a function _invocation_; invoke it with the lhs as the
		// first argument
		return evaluateFunction(expr.RHS, input, environment, lhs)
	}
	fn, err := evaluate(expr.RHS, input, environment)
	if err != nil {
		return nil, err
	}
	if !isFunction(fn) {
		return nil, newError("T2006").withPosition(expr.Position).withValue(fn)
	}
	if isFunction(lhs) {
		// this is function chaining (func1 ~> func2)
		chain, err := evaluate(chainAST, nil, environment)
		if err != nil {
			return nil, err
		}
		return applyFunction(environment, chain, []Value{lhs, fn}, nil)
	}
	return applyFunction(environment, fn, []Value{lhs}, nil)
}

// evaluateFunction evaluates a function invocation.
func evaluateFunction(expr *Node, input Value, environment *Frame, applyto Value) (Value, *Error) {
	// evaluate the procedure generically first, then check that it is a
	// function
	proc, err := evaluate(expr.Procedure, input, environment)
	if err != nil {
		return nil, err
	}
	if proc == nil && expr.Procedure.Type == "path" && len(expr.Procedure.Steps) > 0 {
		if _, ok := environment.Lookup(stringValue(expr.Procedure.Steps[0].Value)); ok {
			// help the user out here if they simply forgot the leading $
			return nil, newError("T1005").withPosition(expr.Position).withToken(expr.Procedure.Steps[0].Value)
		}
	}
	var evaluatedArgs []Value
	if applyto != nil {
		evaluatedArgs = append(evaluatedArgs, applyto)
	}
	// eager evaluation - evaluate the arguments
	for jj := 0; jj < len(expr.Arguments); jj++ {
		arg, err := evaluate(expr.Arguments[jj], input, environment)
		if err != nil {
			return nil, err
		}
		if isFunction(arg) {
			// wrap this in a closure
			closureArg := arg
			env := environment
			evaluatedArgs = append(evaluatedArgs, &Func{
				Arity: getFunctionArity(arg),
				Implementation: func(focus *Focus, cargs []Value) (Value, *Error) {
					return applyFunction(env, closureArg, cargs, nil)
				},
			})
		} else {
			evaluatedArgs = append(evaluatedArgs, arg)
		}
	}
	// apply the procedure
	var procName Value
	if expr.Procedure.Type == "path" && len(expr.Procedure.Steps) > 0 {
		procName = expr.Procedure.Steps[0].Value
	} else {
		procName = expr.Procedure.Value
	}
	position := expr.Position
	if proc != nil {
		switch p := proc.(type) {
		case *Func:
			p.Token = procName
			p.Position = &position
		case *Lambda:
			p.Token = procName
			p.Position = &position
		}
	}
	result, err := applyFunction(environment, proc, evaluatedArgs, input)
	if err != nil {
		if err.Position == nil {
			err.withPosition(position)
		}
		if !err.Token.Present {
			err.withToken(procName)
		}
		return nil, err
	}
	return result, nil
}

// evaluateLambda creates a closure from a lambda expression.
func evaluateLambda(expr *Node, input Value, environment *Frame) Value {
	return &Lambda{
		Input:       input,
		Environment: environment,
		Arguments:   expr.Arguments,
		Signature:   expr.Signature,
		Body:        expr.Body,
		Thunk:       expr.Thunk,
	}
}

// evaluatePartialApplication evaluates a partial function application.
func evaluatePartialApplication(expr *Node, input Value, environment *Frame) (Value, *Error) {
	var evaluatedArgs []Value
	for ii := 0; ii < len(expr.Arguments); ii++ {
		arg := expr.Arguments[ii]
		if arg.Type == "operator" && arg.Value == "?" {
			evaluatedArgs = append(evaluatedArgs, arg)
		} else {
			value, err := evaluate(arg, input, environment)
			if err != nil {
				return nil, err
			}
			evaluatedArgs = append(evaluatedArgs, value)
		}
	}
	proc, err := evaluate(expr.Procedure, input, environment)
	if err != nil {
		return nil, err
	}
	if proc == nil && expr.Procedure.Type == "path" && len(expr.Procedure.Steps) > 0 {
		if _, ok := environment.Lookup(stringValue(expr.Procedure.Steps[0].Value)); ok {
			return nil, newError("T1007").withPosition(expr.Position).withToken(expr.Procedure.Steps[0].Value)
		}
	}
	if isLambda(proc) {
		return partialApplyProcedure(proc.(*Lambda), evaluatedArgs, environment), nil
	}
	if isNativeFunc(proc) {
		return partialApplyNativeFunction(proc.(*Func), evaluatedArgs, environment), nil
	}
	token := expr.Procedure.Value
	if expr.Procedure.Type == "path" && len(expr.Procedure.Steps) > 0 {
		token = expr.Procedure.Steps[0].Value
	}
	return nil, newError("T1008").withPosition(expr.Position).withToken(token)
}

// partialApplyProcedure creates a closure that binds the supplied arguments of
// a lambda and takes the unbound ones.
func partialApplyProcedure(proc *Lambda, args []Value, environment *Frame) *Lambda {
	env := NewFrame(environment)
	env.base = environment.base
	var unboundArgs []*Node
	for index, param := range proc.Arguments {
		var arg Value
		if index < len(args) {
			arg = args[index]
		}
		if node, ok := arg.(*Node); ok && node.Type == "operator" && node.Value == "?" {
			unboundArgs = append(unboundArgs, param)
		} else {
			env.Bind(stringValue(param.Value), arg)
		}
	}
	return &Lambda{
		Input:       proc.Input,
		Environment: env,
		Arguments:   unboundArgs,
		Body:        proc.Body,
		Signature:   proc.Signature,
		Thunk:       proc.Thunk,
	}
}

// paramNames holds the parameter names used when a built-in function is
// partially applied; the reference implementation reads them from the
// function's source, and the names only have to be unique within a function.
var paramNames = []string{
	"a", "b", "c", "d", "e", "f", "g", "h", "i", "j",
	"k", "l", "m", "n", "o", "p", "q", "r", "s", "t",
}

// partialApplyNativeFunction creates a lambda that wraps a built-in function
// with some of its arguments bound.
func partialApplyNativeFunction(native *Func, args []Value, environment *Frame) *Lambda {
	// build a lambda whose parameters are the native function's parameters
	params := make([]*Node, 0, native.Arity)
	for i := 0; i < native.Arity; i++ {
		params = append(params, &Node{Type: "variable", Value: "$" + paramNames[i]})
	}
	return partialApplyProcedure(&Lambda{Arguments: params, Body: native}, args, environment)
}

// applyFunction applies a procedure to a list of arguments, unwrapping any tail
// call thunks that the procedure returns.
func applyFunction(environment *Frame, proc Value, args []Value, input Value) (Value, *Error) {
	result, err := applyInner(environment, proc, args, input)
	if err != nil {
		return nil, err
	}
	for {
		lambda, ok := result.(*Lambda)
		if !ok || !lambda.Thunk {
			break
		}
		// trampoline loop - this gets invoked as a result of tail-call
		// optimization; unpack the thunk, evaluate its arguments, and apply
		// the tail call
		body := lambda.Body.(*Node)
		next, err := evaluate(body.Procedure, lambda.Input, lambda.Environment)
		if err != nil {
			return nil, err
		}
		if next != nil {
			if body.Procedure.Type == "variable" {
				setToken(next, body.Procedure.Value, body.Procedure.Position)
			} else {
				setToken(next, nil, body.Procedure.Position)
			}
		}
		var evaluatedArgs []Value
		for ii := 0; ii < len(body.Arguments); ii++ {
			arg, err := evaluate(body.Arguments[ii], lambda.Input, lambda.Environment)
			if err != nil {
				return nil, err
			}
			evaluatedArgs = append(evaluatedArgs, arg)
		}
		result, err = applyInner(environment, next, evaluatedArgs, input)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// setToken records a token and position on a procedure value.
func setToken(proc Value, token Value, position int) {
	switch p := proc.(type) {
	case *Func:
		p.Token = token
		p.Position = &position
	case *Lambda:
		p.Token = token
		p.Position = &position
	}
}

// applyInner applies a procedure to a list of arguments.
func applyInner(environment *Frame, proc Value, args []Value, input Value) (Value, *Error) {
	var result Value
	var err *Error
	validatedArgs := args
	if proc != nil {
		var signature *Signature
		switch p := proc.(type) {
		case *Func:
			signature = p.Signature
		case *Lambda:
			signature = p.Signature
		}
		if signature != nil {
			validatedArgs, err = signature.validate(args, input)
			if err != nil {
				return nil, annotateError(err, proc)
			}
		}
	}
	switch p := proc.(type) {
	case *Lambda:
		result, err = applyProcedure(p, validatedArgs)
	case *Func:
		focus := &Focus{Env: environment, Input: input, Options: optionsOf(environment)}
		result, err = p.Implementation(focus, validatedArgs)
	default:
		return nil, annotateError(newError("T1006"), proc)
	}
	if err != nil {
		return nil, annotateError(err, proc)
	}
	return result, nil
}

// annotateError adds the token and position of a procedure to an error that
// does not already carry them.
func annotateError(err *Error, proc Value) *Error {
	if proc == nil {
		return err
	}
	switch p := proc.(type) {
	case *Func:
		if !err.Token.Present && p.Token != nil {
			err.withToken(p.Token)
		}
		if p.Position != nil {
			err.withPosition(*p.Position)
		}
	case *Lambda:
		if !err.Token.Present && p.Token != nil {
			err.withToken(p.Token)
		}
		if p.Position != nil {
			err.withPosition(*p.Position)
		}
	}
	return err
}

// optionsOf returns the options of an environment.
func optionsOf(environment *Frame) *Options {
	if environment == nil || environment.base == nil {
		return nil
	}
	return environment.base.options
}

// applyProcedure applies a lambda to a list of arguments.
func applyProcedure(proc *Lambda, args []Value) (Value, *Error) {
	env := NewFrame(proc.Environment)
	env.base = proc.Environment.base
	for index, param := range proc.Arguments {
		var arg Value
		if index < len(args) {
			arg = args[index]
		}
		env.Bind(stringValue(param.Value), arg)
	}
	if native, ok := proc.Body.(*Func); ok {
		// this is a lambda that wraps a built-in function - generated by
		// partially evaluating a built-in
		return applyNativeFunction(native, env)
	}
	body, _ := proc.Body.(*Node)
	return evaluate(body, proc.Input, env)
}

// applyNativeFunction invokes the built-in function that a lambda wraps.
func applyNativeFunction(proc *Func, env *Frame) (Value, *Error) {
	focus := &Focus{Env: env, Options: optionsOf(env)}
	args := make([]Value, 0, proc.Arity)
	for i := 0; i < proc.Arity; i++ {
		value, _ := env.Lookup("$" + paramNames[i])
		args = append(args, value)
	}
	return proc.Implementation(focus, args)
}

// chainAST is the syntax tree of the function chaining expression that the
// function application operator uses.
var chainAST = mustParse("function($f, $g) { function($x){ $g($f($x)) } }")

// mustParse compiles an expression that is part of the implementation.
func mustParse(expr string) *Node {
	tree, _, err := parse(expr, false)
	if err != nil {
		panic("jsonata: cannot parse " + expr + ": " + err.Message)
	}
	return tree
}

// parseSignatureString parses a function signature.
func parseSignatureString(signature string) *Signature {
	sig, err := parseSignature(signature)
	if err != nil {
		return nil
	}
	return sig
}

// evaluateName looks up a name in the input value.
func evaluateName(expr *Node, input Value, environment *Frame) (Value, *Error) {
	focus := &Focus{Env: environment, Options: environment.base.options}
	return fnLookup(focus, []Value{input, expr.Value})
}

// evaluateWildcard evaluates the wildcard *.
func evaluateWildcard(expr *Node, input Value, environment *Frame) (Value, *Error) {
	results := environment.createSequence()
	if seq, ok := input.(*Sequence); ok && seq.OuterWrapper && len(seq.Items) > 0 {
		input = seq.Items[0]
	}
	if obj, ok := input.(*Object); ok {
		for _, key := range obj.Keys() {
			value, _ := obj.Get(key)
			if valueSeq, ok := value.(*Sequence); ok && !valueSeq.Cons {
				focus := &Focus{Env: environment, Options: environment.base.options}
				appended, err := fnAppend(focus, []Value{results, valueSeq})
				if err != nil {
					return nil, err
				}
				results = appended.(*Sequence)
			} else {
				results.Items = append(results.Items, value)
			}
		}
	}
	return results, nil
}

// evaluateDescendants evaluates the descendant operator //.
func evaluateDescendants(expr *Node, input Value, environment *Frame) (Value, *Error) {
	if input == nil {
		return nil, nil
	}
	resultSequence := environment.createSequence()
	// traverse all descendants of this object/array
	recurseDescendants(input, resultSequence)
	if len(resultSequence.Items) == 1 {
		return resultSequence.Items[0], nil
	}
	return resultSequence, nil
}

// recurseDescendants collects a value and all of its descendants.
func recurseDescendants(input Value, results *Sequence) {
	// this is the equivalent of //* in XPath
	if seq, ok := input.(*Sequence); ok {
		for _, member := range seq.Items {
			recurseDescendants(member, results)
		}
		return
	}
	results.Items = append(results.Items, input)
	if obj, ok := input.(*Object); ok {
		for _, key := range obj.Keys() {
			value, _ := obj.Get(key)
			recurseDescendants(value, results)
		}
	}
}

// evaluateUnary evaluates the unary operators.
func evaluateUnary(expr *Node, input Value, environment *Frame) (Value, *Error) {
	switch value, _ := expr.Value.(string); value {
	case "-":
		result, err := evaluate(expr.ExpressionNode, input, environment)
		if err != nil {
			return nil, err
		}
		if result == nil {
			return nil, nil
		}
		if isNumericValue(result) {
			return -result.(float64), nil
		}
		return nil, newError("D1002").withPosition(expr.Position).withToken(expr.Value).withValue(result)
	case "[":
		// array constructor - evaluate each item
		items := []Value{}
		for _, item := range expr.Expressions {
			value, err := evaluate(item, input, environment)
			if err != nil {
				return nil, err
			}
			if value != nil {
				if v, _ := item.Value.(string); v == "[" && item.Type == "unary" {
					items = append(items, value)
				} else {
					focus := &Focus{Env: environment, Input: input, Options: environment.base.options}
					appended, err := fnAppend(focus, []Value{&Sequence{Items: items}, value})
					if err != nil {
						return nil, err
					}
					items = appended.(*Sequence).Items
				}
			}
		}
		return &Sequence{Items: items, Cons: expr.Consarray}, nil
	case "{":
		// object constructor - apply grouping
		return evaluateGroupExpression(&GroupDef{LHS: expr.Pairs, Position: expr.Position}, input, environment)
	}
	return nil, nil
}
