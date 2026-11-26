/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"time"
)

// Options are the evaluation options of an expression.
type Options struct {
	// Recover collects syntax errors instead of reporting them.
	Recover bool
	// Timeout limits the time an evaluation may take, in milliseconds.
	Timeout int
	// Stack limits the depth to which an expression may evaluate.
	Stack int
	// Sequence limits the length of a sequence.
	Sequence int
	// RegexEngine compiles the regular expressions of an expression. The
	// default engine handles the regular expression syntax that JSONata
	// expressions use.
	RegexEngine RegexEngine
}

// Frame is an environment: the variable bindings of a scope, within the
// enclosing scope.
type Frame struct {
	bindings map[string]Value
	parent   *Frame
	base     *Frame

	// timestamp is the instant captured for the evaluation, which the $now()
	// and $millis() functions return.
	timestamp time.Time
	// isParallelCall marks an evaluation that the original implementation
	// performs in parallel with others, which its evaluation hooks skip.
	isParallelCall bool
	// framePushHook is called when a frame is created within this one.
	framePushHook FramePushFunc
}

// newFrame creates a frame within the enclosing environment.
func newFrame(enclosing *Frame) *Frame {
	frame := &Frame{bindings: map[string]Value{}}
	if enclosing != nil {
		frame.parent = enclosing
		frame.isParallelCall = enclosing.isParallelCall
		frame.base = enclosing.base
		frame.timestamp = enclosing.timestamp
		frame.framePushHook = enclosing.framePushHook
	}
	if enclosing != nil && enclosing.framePushHook != nil {
		enclosing.framePushHook(enclosing, frame)
	}
	return frame
}

// bind binds a name in the frame.
func (f *Frame) bind(name string, value Value) {
	f.bindings[name] = value
}

// lookup returns the value bound to a name, searching the enclosing scopes. A
// name that is not bound anywhere has the undefined value.
func (f *Frame) lookup(name string) Value {
	if f == nil {
		return Undefined{}
	}
	if v, ok := f.bindings[name]; ok {
		return v
	}
	return f.parent.lookup(name)
}

// evaluator evaluates a compiled expression against an input document.
type evaluator struct {
	ast        *Node
	options    *Options
	engine     RegexEngine
	timestamp  time.Time
	depth      int
	start      time.Time
	entryHook  EvaluateEntryFunc
	exitHook   EvaluateExitFunc
}

// createSequence returns a new sequence, seeded with the given values if any.
// The sequence enforces the maximum sequence length when values are pushed to
// it.
func (ev *evaluator) createSequence(initial ...Value) *Array {
	seq := &Array{Sequence: true}
	if ev.sequenceLimit() > 0 {
		seq.limit = ev.sequenceLimit()
	}
	seq.Items = append(seq.Items, initial...)
	return seq
}

// sequenceLimit returns the maximum sequence length, or 0 for no limit.
func (ev *evaluator) sequenceLimit() int {
	if ev.options == nil {
		return 0
	}
	return ev.options.Sequence
}

// guardrails protects against runaway expressions: a stack that is too deep, or
// an evaluation that runs for too long.
func (ev *evaluator) guardrails() error {
	if ev.options == nil {
		return nil
	}
	if ev.options.Stack > 0 && ev.depth > ev.options.Stack {
		err := newError("D1011")
		err.set("value", float64(ev.options.Stack))
		return err
	}
	if ev.options.Timeout > 0 && time.Since(ev.start) > time.Duration(ev.options.Timeout)*time.Millisecond {
		err := newError("D1012")
		err.set("value", float64(ev.options.Timeout))
		return err
	}
	return nil
}

// sequenceExceeded reports whether a sequence of the given length exceeds the
// maximum sequence length.
func (ev *evaluator) sequenceExceeded(size int) bool {
	return ev.options != nil && ev.options.Sequence > 0 && size > ev.options.Sequence
}

// evaluate evaluates a node of the syntax tree against an input value in an
// environment.
func (ev *evaluator) evaluate(expr *Node, input Value, env *Frame) (Value, error) {
	ev.depth++
	if err := ev.guardrails(); err != nil {
		return nil, err
	}
	if ev.entryHook != nil && !env.isParallelCall {
		if err := ev.entryHook(expr, input, env); err != nil {
			return nil, err
		}
	}

	var result Value
	var err error
	switch expr.Type {
	case "path":
		result, err = ev.evaluatePath(expr, input, env)
	case "binary":
		result, err = ev.evaluateBinary(expr, input, env)
	case "unary":
		result, err = ev.evaluateUnary(expr, input, env)
	case "name":
		result, err = ev.evaluateName(expr, input, env)
	case "string", "number", "value":
		result = expr.Value
	case "wildcard":
		result, err = ev.evaluateWildcard(expr, input, env)
	case "descendant":
		result, err = ev.evaluateDescendants(expr, input, env)
	case "parent":
		result = env.lookup(expr.Slot.Label)
	case "condition":
		result, err = ev.evaluateCondition(expr, input, env)
	case "block":
		result, err = ev.evaluateBlock(expr, input, env)
	case "bind":
		result, err = ev.evaluateBindExpression(expr, input, env)
	case "regex":
		result, err = ev.evaluateRegex(expr, env)
	case "function":
		result, err = ev.evaluateFunction(expr, input, env, nil)
	case "variable":
		result = ev.evaluateVariable(expr, input, env)
	case "lambda":
		result = ev.evaluateLambda(expr, input, env)
	case "partial":
		result, err = ev.evaluatePartialApplication(expr, input, env)
	case "apply":
		result, err = ev.evaluateApplyExpression(expr, input, env)
	case "transform":
		result, err = ev.evaluateTransformExpression(expr, env)
	}
	if err != nil {
		return nil, err
	}

	if expr.hasMember("predicate") {
		for _, predicate := range expr.Predicate {
			result, err = ev.evaluateFilter(predicate.Expr, result, env)
			if err != nil {
				return nil, err
			}
		}
	}

	if expr.Type != "path" && expr.hasMember("group") {
		result, err = ev.evaluateGroupExpression(expr.Group, result, env)
		if err != nil {
			return nil, err
		}
	}

	if ev.exitHook != nil && !env.isParallelCall {
		if err := ev.exitHook(expr, input, env, result); err != nil {
			return nil, err
		}
	}

	if seq, ok := result.(*Array); ok && seq.Sequence && !seq.TupleStream {
		if expr.KeepArray {
			seq.KeepSingleton = true
		}
		switch {
		case seq.Len() == 0:
			result = Undefined{}
		case seq.Len() == 1 && !seq.KeepSingleton:
			result = seq.Items[0]
		}
	}

	ev.depth--
	return result, nil
}

// evaluatePath evaluates a path expression: the steps of the path are applied to
// the input in turn.
func (ev *evaluator) evaluatePath(expr *Node, input Value, env *Frame) (Value, error) {
	var inputSequence *Array
	if arr, ok := input.(*Array); ok && expr.Steps[0].Type != "variable" {
		inputSequence = arr
	} else {
		// if the input is not an array, make it so
		inputSequence = ev.createSequence(input)
	}

	var resultSequence Value
	isTupleStream := false
	tupleBindings := Value(Undefined{})

	for ii, step := range expr.Steps {
		if ii == 0 {
		}
		if step.Tuple {
			isTupleStream = true
		}

		var result Value
		var err error
		// the first step may be an explicit array constructor, which is
		// evaluated rather than applied to each item of the input
		switch {
		case ii == 0 && step.ConsArray:
			result, err = ev.evaluate(step, inputSequence, env)
		case isTupleStream:
			result, err = ev.evaluateTupleStep(step, inputSequence, tupleBindings, env)
			tupleBindings = result
		default:
			result, err = ev.evaluateStep(step, inputSequence, env, ii == len(expr.Steps)-1)
		}
		if err != nil {
			return nil, err
		}
		resultSequence = result

		if !isTupleStream {
			if resultSequence == nil || isUndefined(resultSequence) {
				break
			}
			if arr, ok := resultSequence.(*Array); ok && arr.Len() == 0 {
				break
			}
		}

		if step.Focus == "" {
			inputSequence, _ = resultSequence.(*Array)
		}
	}

	if isTupleStream {
		if expr.Tuple {
			// the tuple stream is carrying ancestry information - keep it
			resultSequence = tupleBindings
		} else {
			bindings, _ := tupleBindings.(*Array)
			result := ev.createSequence()
			if bindings != nil {
				for _, tuple := range bindings.Items {
					if obj, ok := tuple.(*Object); ok {
						if v, ok := obj.Get("@"); ok {
							if err := result.push(v); err != nil {
								return nil, err
							}
						}
					}
				}
			}
			resultSequence = result
		}
	}

	if expr.KeepSingletonArray {
		// the array is explicitly constructed in the expression and marked to
		// promote singleton sequences to arrays
		if arr, ok := resultSequence.(*Array); ok && arr.Cons && !arr.Sequence {
			resultSequence = ev.createSequence(arr)
		}
		if arr, ok := resultSequence.(*Array); ok {
			arr.KeepSingleton = true
		}
	}

	if expr.hasMember("group") {
		grouped := resultSequence
		if isTupleStream {
			grouped = tupleBindings
		}
		result, err := ev.evaluateGroupExpression(expr.Group, grouped, env)
		if err != nil {
			return nil, err
		}
		resultSequence = result
	}

	return resultSequence, nil
}

// createFrameFromTuple creates a frame that binds the members of a tuple.
func createFrameFromTuple(environment *Frame, tuple *Object) *Frame {
	frame := newFrame(environment)
	for _, k := range tuple.Keys() {
		if v, ok := tuple.Get(k); ok {
			frame.bind(k, v)
		}
	}
	return frame
}

// evaluateStep evaluates one step of a path against each item of the input.
func (ev *evaluator) evaluateStep(expr *Node, input *Array, env *Frame, lastStep bool) (Value, error) {
	if expr.Type == "sort" {
		result, err := ev.evaluateSortExpression(expr, input, env)
		if err != nil {
			return nil, err
		}
		if expr.hasMember("stages") {
			return ev.evaluateStages(expr.Stages, result, env)
		}
		return result, nil
	}

	result := ev.createSequence()
	for _, item := range input.Items {
		res, err := ev.evaluate(expr, item, env)
		if err != nil {
			return nil, err
		}
		if expr.hasMember("stages") {
			for _, stage := range expr.Stages {
				res, err = ev.evaluateFilter(stage.Expr, res, env)
				if err != nil {
					return nil, err
				}
			}
		}
		if !isUndefined(res) {
			if err := result.push(res); err != nil {
				return nil, err
			}
		}
	}

	// flatten the sequence
	resultSequence := ev.createSequence()
	if lastStep && result.Len() == 1 {
		if arr, ok := result.Items[0].(*Array); ok && !arr.Sequence {
			return arr, nil
		}
	}
	for _, res := range result.Items {
		arr, ok := res.(*Array)
		if !ok || arr.Cons {
			// it's not an array - just push it into the result sequence
			if err := resultSequence.push(res); err != nil {
				return nil, err
			}
			continue
		}
		// res is a sequence - flatten it into the parent sequence
		for _, val := range arr.Items {
			if err := resultSequence.push(val); err != nil {
				return nil, err
			}
		}
	}
	return resultSequence, nil
}

// evaluateStages applies the predicates and index bindings of a step.
func (ev *evaluator) evaluateStages(stages []*Node, input Value, env *Frame) (Value, error) {
	result := input
	for _, stage := range stages {
		switch stage.Type {
		case "filter":
			r, err := ev.evaluateFilter(stage.Expr, result, env)
			if err != nil {
				return nil, err
			}
			result = r
		case "index":
			if arr, ok := result.(*Array); ok {
				for ee, tuple := range arr.Items {
					if obj, ok := tuple.(*Object); ok {
						obj.Set(stage.Value.(string), float64(ee))
					}
				}
			}
		}
	}
	return result, nil
}

// evaluateTupleStep evaluates a step of a path that binds context, index or
// parent variables, producing a stream of tuples.
func (ev *evaluator) evaluateTupleStep(expr *Node, input *Array, tupleBindings Value, env *Frame) (Value, error) {
	if expr.Type == "sort" {
		var result Value
		if bindings, ok := tupleBindings.(*Array); ok {
			sorted, err := ev.evaluateSortExpression(expr, bindings, env)
			if err != nil {
				return nil, err
			}
			result = sorted
		} else {
			sorted, err := ev.evaluateSortExpression(expr, input, env)
			if err != nil {
				return nil, err
			}
			resultSeq := ev.createSequence()
			resultSeq.TupleStream = true
			if arr, ok := sorted.(*Array); ok {
				for ss, item := range arr.Items {
					tuple := NewObject()
					tuple.Set("@", item)
					if expr.Index != "" {
						tuple.Set(expr.Index, float64(ss))
					}
					if err := resultSeq.push(tuple); err != nil {
						return nil, err
					}
				}
			}
			result = resultSeq
		}
		if expr.hasMember("stages") {
			return ev.evaluateStages(expr.Stages, result, env)
		}
		return result, nil
	}

	result := ev.createSequence()
	result.TupleStream = true
	if isUndefined(tupleBindings) {
		tuples := &Array{}
		for _, item := range input.Items {
			tuple := NewObject()
			tuple.Set("@", item)
			tuples.Items = append(tuples.Items, tuple)
		}
		tupleBindings = tuples
	}
	bindings, _ := tupleBindings.(*Array)
	if bindings == nil {
		return result, nil
	}
	for _, binding := range bindings.Items {
		tupleBinding, _ := binding.(*Object)
		if tupleBinding == nil {
			continue
		}
		stepEnv := createFrameFromTuple(env, tupleBinding)
		focusValue, _ := tupleBinding.Get("@")
		res, err := ev.evaluate(expr, focusValue, stepEnv)
		if err != nil {
			return nil, err
		}
		// res is the binding sequence for the output tuple stream
		if isUndefined(res) {
			continue
		}
		resArray, ok := res.(*Array)
		if !ok {
			resArray = &Array{Items: []Value{res}}
		}
		for bb, resItem := range resArray.Items {
			tuple := NewObject()
			for _, k := range tupleBinding.Keys() {
				if v, ok := tupleBinding.Get(k); ok {
					tuple.Set(k, v)
				}
			}
			if resArray.TupleStream {
				if src, ok := resItem.(*Object); ok {
					for _, k := range src.Keys() {
						if v, ok := src.Get(k); ok {
							tuple.Set(k, v)
						}
					}
				}
			} else {
				if expr.Focus != "" {
					tuple.Set(expr.Focus, resItem)
					if v, ok := tupleBinding.Get("@"); ok {
						tuple.Set("@", v)
					}
				} else {
					tuple.Set("@", resItem)
				}
				if expr.Index != "" {
					tuple.Set(expr.Index, float64(bb))
				}
				if expr.Ancestor != nil {
					if v, ok := tupleBinding.Get("@"); ok {
						tuple.Set(expr.Ancestor.Label, v)
					}
				}
			}
			if err := result.push(tuple); err != nil {
				return nil, err
			}
		}
	}

	if expr.hasMember("stages") {
		return ev.evaluateStages(expr.Stages, result, env)
	}

	return result, nil
}

// evaluateFilter applies a filter predicate to the input.
func (ev *evaluator) evaluateFilter(predicate *Node, input Value, env *Frame) (Value, error) {
	results := ev.createSequence()
	if arr, ok := input.(*Array); ok && arr.TupleStream {
		results.TupleStream = true
	}
	if _, ok := input.(*Array); !ok {
		input = ev.createSequence(input)
	}
	arr, _ := input.(*Array)
	if predicate.Type == "number" {
		index := int(math.Floor(predicate.Value.(float64)))
		if index < 0 {
			// count in from the end of the array
			index = arr.Len() + index
		}
		if index >= 0 && index < arr.Len() {
			item := arr.Items[index]
			if isUndefined(item) {
				return results, nil
			}
			if itemArray, ok := item.(*Array); ok {
				return itemArray, nil
			}
			if err := results.push(item); err != nil {
				return nil, err
			}
		}
		return results, nil
	}
	for index := 0; index < arr.Len(); index++ {
		item := arr.Items[index]
		context := item
		stepEnv := env
		if arr.TupleStream {
			if tuple, ok := item.(*Object); ok {
				if v, ok := tuple.Get("@"); ok {
					context = v
				}
				stepEnv = createFrameFromTuple(env, tuple)
			}
		}
		res, err := ev.evaluate(predicate, context, stepEnv)
		if err != nil {
			return nil, err
		}
		if num, ok := res.(float64); ok {
			res = &Array{Items: []Value{num}}
		}
		if isArrayOfNumbers(res) {
			for _, ires := range res.(*Array).Items {
				// round it down
				ii := int(math.Floor(ires.(float64)))
				if ii < 0 {
					// count in from the end of the array
					ii = arr.Len() + ii
				}
				if ii == index {
					if err := results.push(item); err != nil {
						return nil, err
					}
				}
			}
		} else {
			truthy, err := boolize(res)
			if err != nil {
				return nil, err
			}
			if truthy {
				if err := results.push(item); err != nil {
					return nil, err
				}
			}
		}
	}
	return results, nil
}
