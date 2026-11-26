package jsonata

import (
	"math"
	"strings"
	"time"
)

// This file evaluates the syntax tree. It is a translation of the reference
// implementation's evaluator: values flow through environments that bind
// variables, and sequences are represented as arrays flagged as sequences, in
// the same way that the reference implementation marks its arrays.

// execEnv is the root of the environment chain for one evaluation. It stands
// in for the execution environment object that the reference implementation
// refers to as environment.base.
type execEnv struct {
	depth     int
	options   *Options
	seqLimit  float64
	timestamp time.Time
}

// Frame is a lexical environment frame.
type Frame struct {
	bindings  map[string]Value
	enclosing *Frame
	base      *execEnv
}

// createFrame builds a frame that inherits from the enclosing one.
func createFrame(enclosing *Frame) *Frame {
	f := &Frame{bindings: map[string]Value{}, enclosing: enclosing}
	if enclosing != nil {
		f.base = enclosing.base
	}
	return f
}

// bind adds a binding to the frame.
func (f *Frame) bind(name string, value Value) {
	f.bindings[name] = value
}

// lookup finds a binding, walking up the environment chain.
func (f *Frame) lookup(name string) Value {
	if v, ok := f.bindings[name]; ok {
		return v
	}
	if f.enclosing != nil {
		return f.enclosing.lookup(name)
	}
	return Undefined()
}

// has reports whether a binding is visible, even if it holds undefined.
func (f *Frame) has(name string) bool {
	if _, ok := f.bindings[name]; ok {
		return true
	}
	if f.enclosing != nil {
		return f.enclosing.has(name)
	}
	return false
}

// Focus is the value that the reference implementation passes as `this` to a
// built-in function: the input value, the environment and the evaluation
// options.
type Focus struct {
	Environment *Frame
	Input       Value
	Options     *Options
	base        *execEnv
}

// invoke describes a function invocation, carrying the token and position that
// errors raised inside the function report. The reference implementation sets
// these on the function value itself; passing them explicitly is equivalent
// because they are set immediately before every call.
type invoke struct {
	token    Value
	hasToken bool
	position int
	hasPos   bool
	// stamp reports whether the reference implementation sets the token and
	// the position on the procedure; it does so for object values, which is
	// how the reference implementation's lambdas are represented.
	stamp bool
}

// createSequence makes a new sequence, wrapping a single value when given.
func (e *execEnv) createSequence(arg Value, hasArg bool) *Array {
	seq := &Array{Sequence: true, Limit: e.seqLimit}
	if hasArg {
		seq.Items = append(seq.Items, arg)
	}
	return seq
}

// guardrails checks the depth and time limits on entry to evaluate.
func (e *execEnv) guardrails() error {
	e.depth++
	if e.options != nil {
		if e.options.Stack > 0 && e.depth > e.options.Stack {
			return &Error{Code: "D1011", Value: Num(float64(e.options.Stack))}
		}
		if e.options.Timeout > 0 && time.Since(e.timestamp).Milliseconds() > int64(e.options.Timeout) {
			return &Error{Code: "D1012", Value: Num(float64(e.options.Timeout))}
		}
	}
	return nil
}

// release decrements the evaluation depth on exit from evaluate.
func (e *execEnv) release() {
	e.depth--
}

// isNumeric implements the reference implementation's check: it reports
// whether the value is a number, and raises D1001 for values that are not
// finite.
func isNumeric(v Value) (bool, error) {
	if v.Kind != KindNumber {
		return false, nil
	}
	if math.IsNaN(v.N) {
		return false, nil
	}
	if math.IsInf(v.N, 0) {
		return false, &Error{Code: "D1001", Value: v}
	}
	return true, nil
}

// isArrayOfStrings reports whether every item of the array is a string.
func isArrayOfStrings(arg Value) bool {
	if arg.Kind != KindArray {
		return false
	}
	for _, item := range arg.A.Items {
		if item.Kind != KindString {
			return false
		}
	}
	return true
}

// isArrayOfNumbers reports whether every item of the array is a finite number,
// raising D1001 when an item is not finite.
func isArrayOfNumbers(arg Value) (bool, error) {
	if arg.Kind != KindArray {
		return false, nil
	}
	for _, item := range arg.A.Items {
		ok, err := isNumeric(item)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}

// evaluateNode evaluates one node of the syntax tree against the input.
func evaluateNode(expr *Node, input Value, env *Frame) (Value, error) {
	if expr == nil {
		return Undefined(), nil
	}
	var result Value
	var err error
	if err := env.base.guardrails(); err != nil {
		return Undefined(), err
	}
	defer env.base.release()
	switch expr.Type() {
	case "path":
		result, err = evaluatePath(expr, input, env)
	case "binary":
		result, err = evaluateBinary(expr, input, env)
	case "unary":
		result, err = evaluateUnary(expr, input, env)
	case "name":
		result, err = evaluateName(expr, input, env)
	case "string", "number", "value":
		result = expr.Value()
	case "wildcard":
		result, err = evaluateWildcard(expr, input, env)
	case "descendant":
		result, err = evaluateDescendants(expr, input, env)
	case "parent":
		result = env.lookup(expr.Child("slot").Str("label"))
	case "condition":
		result, err = evaluateCondition(expr, input, env)
	case "block":
		result, err = evaluateBlock(expr, input, env)
	case "bind":
		result, err = evaluateBindExpression(expr, input, env)
	case "regex":
		result = evaluateRegex(expr, env)
	case "function":
		result, err = evaluateFunction(expr, input, env, nil)
	case "variable":
		result = evaluateVariable(expr, input, env)
	case "lambda":
		result = evaluateLambda(expr, input, env)
	case "partial":
		result, err = evaluatePartialApplication(expr, input, env)
	case "apply":
		result, err = evaluateApplyExpression(expr, input, env)
	case "transform":
		result = evaluateTransformExpression(expr, env)
	}
	if err != nil {
		return Undefined(), err
	}
	// predicates can be applied to any expression
	if expr.Has("predicate") {
		for _, stage := range expr.Children("predicate") {
			result, err = evaluateFilter(stage.Child("expr"), result, env)
			if err != nil {
				return Undefined(), err
			}
		}
	}
	if expr.Type() != "path" && expr.Has("group") {
		result, err = evaluateGroupExpression(expr.Child("group"), result, env)
		if err != nil {
			return Undefined(), err
		}
	}
	// normalize sequences
	if isSequence(result) && !result.A.TupleStream {
		if expr.Bool("keepArray") {
			result.A.KeepSingleton = true
		}
		if len(result.A.Items) == 0 {
			result = Undefined()
		} else if len(result.A.Items) == 1 {
			if !result.A.KeepSingleton {
				result = result.A.Items[0]
			}
		}
	}
	return result, nil
}

// evaluatePath evaluates a path expression.
func evaluatePath(expr *Node, input Value, env *Frame) (Value, error) {
	steps := expr.Children("steps")
	var inputSequence Value
	// if the first step is a variable reference ($...), including the root
	// reference ($$), then the path is absolute rather than relative
	if input.IsArray() && len(steps) > 0 && steps[0].Type() != "variable" {
		inputSequence = input
	} else {
		inputSequence = Arr(env.base.createSequence(input, true))
	}
	var resultSequence Value
	isTupleStream := false
	var tupleBindings Value
	// evaluate each step in turn
	for ii, step := range steps {
		if step.Bool("tuple") {
			isTupleStream = true
		}
		// if the first step is an explicit array constructor, then just
		// evaluate that (i.e. don't iterate over a context array)
		if ii == 0 && step.Bool("consarray") {
			res, err := evaluateNode(step, inputSequence, env)
			if err != nil {
				return Undefined(), err
			}
			resultSequence = res
		} else if isTupleStream {
			tb, err := evaluateTupleStep(step, inputSequence, tupleBindings, env)
			if err != nil {
				return Undefined(), err
			}
			tupleBindings = tb
		} else {
			res, err := evaluateStep(step, inputSequence, env, ii == len(steps)-1)
			if err != nil {
				return Undefined(), err
			}
			resultSequence = res
		}
		if !isTupleStream && (resultSequence.IsUndefined() || resultSequence.IsArray() && len(resultSequence.A.Items) == 0) {
			break
		}
		if !step.Has("focus") {
			inputSequence = resultSequence
		}
	}
	if isTupleStream {
		if expr.Bool("tuple") {
			// tuple stream is carrying ancestry information - keep this
			resultSequence = tupleBindings
		} else {
			seq := env.base.createSequence(Undefined(), false)
			for _, tb := range tupleBindings.A.Items {
				if err := seq.Push(tb.O.Get("@")); err != nil {
					return Undefined(), err
				}
			}
			resultSequence = Arr(seq)
		}
	}
	if expr.Bool("keepSingletonArray") {
		// if the array is explicitly constructed in the expression and marked
		// to promote singleton sequences to array
		if resultSequence.IsArray() && resultSequence.A.Cons && !resultSequence.A.Sequence {
			resultSequence = Arr(env.base.createSequence(resultSequence, true))
		}
		resultSequence.A.KeepSingleton = true
	}
	if expr.Has("group") {
		groupInput := resultSequence
		if isTupleStream {
			groupInput = tupleBindings
		}
		res, err := evaluateGroupExpression(expr.Child("group"), groupInput, env)
		if err != nil {
			return Undefined(), err
		}
		resultSequence = res
	}
	return resultSequence, nil
}

// createFrameFromTuple builds a frame with the tuple's bindings.
func createFrameFromTuple(environment *Frame, tuple Value) *Frame {
	frame := createFrame(environment)
	for _, prop := range valueKeys(tuple) {
		frame.bind(prop, tuple.O.Get(prop))
	}
	return frame
}

// valueKeys lists the own property names of a value, in the order that
// JavaScript enumerates them. Arrays enumerate their indices.
func valueKeys(v Value) []string {
	switch v.Kind {
	case KindObject:
		return v.O.Keys()
	case KindArray:
		keys := make([]string, len(v.A.Items))
		for i := range v.A.Items {
			keys[i] = itoa(i)
		}
		return keys
	}
	return nil
}

// isJSObject reports whether JavaScript's typeof would report "object" for the
// value, excluding null.
func isJSObject(v Value) bool {
	switch v.Kind {
	case KindObject, KindArray, KindRegex:
		return true
	}
	return false
}

// evaluateStep evaluates one step of a path.
func evaluateStep(expr *Node, input Value, env *Frame, lastStep bool) (Value, error) {
	var result Value
	if expr.Type() == "sort" {
		res, err := evaluateSortExpression(expr, input, env)
		if err != nil {
			return Undefined(), err
		}
		result = res
		if expr.Has("stages") {
			res, err = evaluateStages(expr, res, env)
			if err != nil {
				return Undefined(), err
			}
			result = res
		}
		return result, nil
	}
	results := env.base.createSequence(Undefined(), false)
	for _, item := range input.A.Items {
		res, err := evaluateNode(expr, item, env)
		if err != nil {
			return Undefined(), err
		}
		if expr.Has("stages") {
			for _, stage := range expr.Children("stages") {
				res, err = evaluateFilter(stage.Child("expr"), res, env)
				if err != nil {
					return Undefined(), err
				}
			}
		}
		if !res.IsUndefined() {
			if err := results.Push(res); err != nil {
				return Undefined(), err
			}
		}
	}
	var resultSequence *Array
	if lastStep && len(results.Items) == 1 && results.Items[0].IsArray() && !isSequence(results.Items[0]) {
		resultSequence = results.Items[0].A
	} else {
		// flatten the sequence
		resultSequence = env.base.createSequence(Undefined(), false)
		for _, res := range results.Items {
			if !res.IsArray() || res.A.Cons {
				// it's not an array - just push into the result sequence
				if err := resultSequence.Push(res); err != nil {
					return Undefined(), err
				}
			} else {
				// res is a sequence - flatten it into the parent sequence
				for _, val := range res.A.Items {
					if err := resultSequence.Push(val); err != nil {
						return Undefined(), err
					}
				}
			}
		}
	}
	return Arr(resultSequence), nil
}

// evaluateStages applies the stages of a sort step to a tuple stream.
func evaluateStages(expr *Node, input Value, env *Frame) (Value, error) {
	result := input
	for _, stage := range expr.Children("stages") {
		switch stage.Type() {
		case "filter":
			res, err := evaluateFilter(stage.Child("expr"), result, env)
			if err != nil {
				return Undefined(), err
			}
			result = res
		case "index":
			for ee, tuple := range result.A.Items {
				tuple.O.Set(stage.Str("value"), Num(float64(ee)))
			}
		}
	}
	return result, nil
}

// evaluateTupleStep evaluates a step of a path that carries tuple bindings.
func evaluateTupleStep(expr *Node, input Value, tupleBindings Value, env *Frame) (Value, error) {
	var result Value
	if expr.Type() == "sort" {
		if !tupleBindings.IsUndefined() {
			res, err := evaluateSortExpression(expr, tupleBindings, env)
			if err != nil {
				return Undefined(), err
			}
			result = res
		} else {
			sorted, err := evaluateSortExpression(expr, input, env)
			if err != nil {
				return Undefined(), err
			}
			seq := env.base.createSequence(Undefined(), false)
			seq.TupleStream = true
			for ss, item := range sorted.A.Items {
				tuple := NewObject()
				tuple.Set("@", item)
				tuple.Set(expr.Str("index"), Num(float64(ss)))
				if err := seq.Push(Obj(tuple)); err != nil {
					return Undefined(), err
				}
			}
			result = Arr(seq)
		}
		if expr.Has("stages") {
			res, err := evaluateStages(expr, result, env)
			if err != nil {
				return Undefined(), err
			}
			result = res
		}
		return result, nil
	}
	seq := env.base.createSequence(Undefined(), false)
	seq.TupleStream = true
	result = Arr(seq)
	if tupleBindings.IsUndefined() {
		tbs := env.base.createSequence(Undefined(), false)
		for _, item := range input.A.Items {
			tuple := NewObject()
			tuple.Set("@", item)
			if err := tbs.Push(Obj(tuple)); err != nil {
				return Undefined(), err
			}
		}
		tupleBindings = Arr(tbs)
	}
	for ee := 0; ee < len(tupleBindings.A.Items); ee++ {
		stepEnv := createFrameFromTuple(env, tupleBindings.A.Items[ee])
		res, err := evaluateNode(expr, tupleBindings.A.Items[ee].O.Get("@"), stepEnv)
		if err != nil {
			return Undefined(), err
		}
		// res is the binding sequence for the output tuple stream
		if !res.IsUndefined() {
			if !res.IsArray() {
				res = Arr(&Array{Items: []Value{res}})
			}
			for bb := 0; bb < len(res.A.Items); bb++ {
				tuple := NewObject()
				for _, prop := range tupleBindings.A.Items[ee].O.Keys() {
					tuple.Set(prop, tupleBindings.A.Items[ee].O.Get(prop))
				}
				if res.A.TupleStream {
					for _, prop := range res.A.Items[bb].O.Keys() {
						tuple.Set(prop, res.A.Items[bb].O.Get(prop))
					}
				} else {
					if expr.Has("focus") {
						tuple.Set(expr.Str("focus"), res.A.Items[bb])
						tuple.Set("@", tupleBindings.A.Items[ee].O.Get("@"))
					} else {
						tuple.Set("@", res.A.Items[bb])
					}
					if expr.Has("index") {
						tuple.Set(expr.Str("index"), Num(float64(bb)))
					}
					if expr.Has("ancestor") {
						tuple.Set(expr.Child("ancestor").Str("label"), tupleBindings.A.Items[ee].O.Get("@"))
					}
				}
				if err := seq.Push(Obj(tuple)); err != nil {
					return Undefined(), err
				}
			}
		}
	}
	if expr.Has("stages") {
		res, err := evaluateStages(expr, result, env)
		if err != nil {
			return Undefined(), err
		}
		result = res
	}
	return result, nil
}

// evaluateFilter applies a filter predicate to input data.
func evaluateFilter(predicate *Node, input Value, env *Frame) (Value, error) {
	results := env.base.createSequence(Undefined(), false)
	if input.IsArray() && input.A.TupleStream {
		results.TupleStream = true
	}
	if !input.IsArray() {
		input = Arr(env.base.createSequence(input, true))
	}
	if predicate.Type() == "number" {
		// round it down
		index := int(math.Floor(predicate.Value().N))
		if index < 0 {
			// count in from end of array
			index = len(input.A.Items) + index
		}
		item := input.A.Get(index)
		if !item.IsUndefined() {
			if item.IsArray() {
				results = item.A
			} else {
				if err := results.Push(item); err != nil {
					return Undefined(), err
				}
			}
		}
		return Arr(results), nil
	}
	for index, item := range input.A.Items {
		context := item
		env2 := env
		if input.A.TupleStream {
			context = item.O.Get("@")
			env2 = createFrameFromTuple(env, item)
		}
		res, err := evaluateNode(predicate, context, env2)
		if err != nil {
			return Undefined(), err
		}
		if ok, err := isNumeric(res); err != nil {
			return Undefined(), err
		} else if ok {
			res = Arr(&Array{Items: []Value{res}})
		}
		isArrNums, err := isArrayOfNumbers(res)
		if err != nil {
			return Undefined(), err
		}
		if isArrNums {
			for _, ires := range res.A.Items {
				// round it down
				ii := int(math.Floor(ires.N))
				if ii < 0 {
					// count in from end of array
					ii = len(input.A.Items) + ii
				}
				if ii == index {
					if err := results.Push(item); err != nil {
						return Undefined(), err
					}
				}
			}
		} else {
			b, err := fnBoolean(res)
			if err != nil {
				return Undefined(), err
			}
			if b {
				if err := results.Push(item); err != nil {
					return Undefined(), err
				}
			}
		}
	}
	return Arr(results), nil
}

// evaluateBinary evaluates a binary operator expression.
func evaluateBinary(expr *Node, input Value, env *Frame) (Value, error) {
	lhs, err := evaluateNode(expr.Child("lhs"), input, env)
	if err != nil {
		return Undefined(), err
	}
	op := expr.Str("value")
	if op == "and" || op == "or" {
		result, berr := evaluateBooleanExpression(lhs, expr.Child("rhs"), input, env, op)
		if berr != nil {
			if jerr, ok := berr.(*Error); ok {
				p := expr.Position()
				jerr.Position = &p
				jerr.Token = Str(op)
			}
			return Undefined(), berr
		}
		return result, nil
	}
	rhs, err := evaluateNode(expr.Child("rhs"), input, env)
	if err != nil {
		return Undefined(), err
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
		result, err = evaluateRangeExpression(lhs, rhs, env)
	case "in":
		result = evaluateIncludesExpression(lhs, rhs)
	}
	if err != nil {
		if jerr, ok := err.(*Error); ok {
			p := expr.Position()
			jerr.Position = &p
			jerr.Token = Str(op)
		}
		return Undefined(), err
	}
	return result, nil
}

// evaluateUnary evaluates a unary operator expression.
func evaluateUnary(expr *Node, input Value, env *Frame) (Value, error) {
	switch expr.Str("value") {
	case "-":
		result, err := evaluateNode(expr.Child("expression"), input, env)
		if err != nil {
			return Undefined(), err
		}
		if result.IsUndefined() {
			return Undefined(), nil
		}
		if ok, _ := isNumeric(result); ok {
			return Num(-result.N), nil
		}
		return Undefined(), &Error{Code: "D1002", Position: posPtr(expr.Position()), Token: Str(expr.Str("value")), Value: result}
	case "[":
		// array constructor - evaluate each item
		result := &Array{}
		for _, item := range expr.Children("expressions") {
			value, err := evaluateNode(item, input, env)
			if err != nil {
				return Undefined(), err
			}
			if !value.IsUndefined() {
				if item.Str("value") == "[" {
					result.Items = append(result.Items, value)
				} else {
					res, err := fnAppend(&Focus{base: env.base}, Arr(result), value)
					if err != nil {
						return Undefined(), err
					}
					result = res.A
				}
			}
		}
		if expr.Bool("consarray") {
			result.Cons = true
		}
		return Arr(result), nil
	case "{":
		// object constructor - apply grouping
		return evaluateGroupExpression(expr, input, env)
	}
	return Undefined(), nil
}

// evaluateName evaluates a name step against the input.
func evaluateName(expr *Node, input Value, env *Frame) (Value, error) {
	// lookup the 'name' item in the input
	return fnLookup(&Focus{base: env.base}, input, expr.Value())
}

// evaluateWildcard evaluates a wildcard step against the input.
func evaluateWildcard(expr *Node, input Value, env *Frame) (Value, error) {
	results := env.base.createSequence(Undefined(), false)
	if input.IsArray() && input.A.OuterWrapper && len(input.A.Items) > 0 {
		input = input.A.Items[0]
	}
	if !input.IsNull() && isJSObject(input) && !isFunction(input) {
		for _, key := range valueKeys(input) {
			var value Value
			if input.Kind == KindObject {
				value = input.O.Get(key)
			} else {
				value = input.A.Get(atoiSafe(key))
			}
			if value.IsArray() {
				value = Arr(flattenArray(value.A))
				res, err := fnAppend(&Focus{base: env.base}, Arr(results), value)
				if err != nil {
					return Undefined(), err
				}
				results = res.A
			} else {
				if err := results.Push(value); err != nil {
					return Undefined(), err
				}
			}
		}
	}
	return Arr(results), nil
}

// atoiSafe parses a decimal index name.
func atoiSafe(s string) int {
	v, _ := atoi(s)
	return v
}

// flattenArray returns a flattened array.
func flattenArray(arg *Array) *Array {
	flattened := &Array{}
	for _, item := range arg.Items {
		if item.IsArray() {
			flattened.Items = append(flattened.Items, flattenArray(item.A).Items...)
		} else {
			flattened.Items = append(flattened.Items, item)
		}
	}
	return flattened
}

// evaluateDescendants evaluates a descendant step against the input.
func evaluateDescendants(expr *Node, input Value, env *Frame) (Value, error) {
	var result Value
	resultSequence := env.base.createSequence(Undefined(), false)
	if !input.IsUndefined() {
		// traverse all descendants of this object/array
		recurseDescendants(input, resultSequence)
		if len(resultSequence.Items) == 1 {
			result = resultSequence.Items[0]
		} else {
			result = Arr(resultSequence)
		}
	}
	return result, nil
}

// recurseDescendants collects every descendant of the input.
func recurseDescendants(input Value, results *Array) {
	// this is the equivalent of //* in XPath
	if !input.IsArray() {
		results.Push(input)
	}
	if input.IsArray() {
		for _, member := range input.A.Items {
			recurseDescendants(member, results)
		}
	} else if !input.IsNull() && input.IsObject() && !isFunction(input) {
		for _, key := range valueKeys(input) {
			recurseDescendants(input.O.Get(key), results)
		}
	}
}

// evaluateNumericExpression evaluates an arithmetic operator.
func evaluateNumericExpression(lhs, rhs Value, op string) (Value, error) {
	var result Value
	if !lhs.IsUndefined() {
		ok, err := isNumeric(lhs)
		if err != nil {
			return Undefined(), err
		}
		if !ok {
			return Undefined(), &Error{Code: "T2001", Value: lhs}
		}
	}
	if !rhs.IsUndefined() {
		ok, err := isNumeric(rhs)
		if err != nil {
			return Undefined(), err
		}
		if !ok {
			return Undefined(), &Error{Code: "T2002", Value: rhs}
		}
	}
	if lhs.IsUndefined() || rhs.IsUndefined() {
		// if either side is undefined, the result is undefined
		return Undefined(), nil
	}
	switch op {
	case "+":
		result = Num(lhs.N + rhs.N)
	case "-":
		result = Num(lhs.N - rhs.N)
	case "*":
		result = Num(lhs.N * rhs.N)
	case "/":
		result = Num(lhs.N / rhs.N)
	case "%":
		result = Num(jsRemainder(lhs.N, rhs.N))
	}
	return result, nil
}

// jsRemainder implements JavaScript's % operator.
func jsRemainder(a, b float64) float64 {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || b == 0 {
		return math.NaN()
	}
	if math.IsInf(b, 0) {
		return a
	}
	return math.Mod(a, b)
}

// evaluateEqualityExpression evaluates = and !=.
func evaluateEqualityExpression(lhs, rhs Value, op string) Value {
	if lhs.IsUndefined() || rhs.IsUndefined() {
		// if either side is undefined, the result is false
		return Bool(false)
	}
	if op == "=" {
		return Bool(isDeepEqual(lhs, rhs))
	}
	return Bool(!isDeepEqual(lhs, rhs))
}

// evaluateComparisonExpression evaluates <, <=, > and >=.
func evaluateComparisonExpression(lhs, rhs Value, op string) (Value, error) {
	ltype := jsTypeOf(lhs)
	rtype := jsTypeOf(rhs)
	lcomparable := ltype == "undefined" || ltype == "string" || ltype == "number"
	rcomparable := rtype == "undefined" || rtype == "string" || rtype == "number"
	// if either side is not a comparable (string or numeric) value, then
	// throw an error
	if !lcomparable || !rcomparable {
		value := rhs
		if !(ltype == "string" || ltype == "number") {
			value = lhs
		}
		return Undefined(), &Error{Code: "T2010", Value: value}
	}
	// if either side is undefined, the result is undefined
	if ltype == "undefined" || rtype == "undefined" {
		return Undefined(), nil
	}
	// if the two values are not of the same type
	if ltype != rtype {
		return Undefined(), &Error{Code: "T2009", Value: lhs, Value2: rhs}
	}
	switch op {
	case "<":
		return Bool(jsLessThan(lhs, rhs)), nil
	case "<=":
		return Bool(!jsLessThan(rhs, lhs)), nil
	case ">":
		return Bool(jsLessThan(rhs, lhs)), nil
	case ">=":
		return Bool(!jsLessThan(lhs, rhs)), nil
	}
	return Undefined(), nil
}

// jsLessThan compares two values of the same type the way JavaScript's <
// does.
func jsLessThan(a, b Value) bool {
	switch a.Kind {
	case KindNumber:
		return a.N < b.N
	case KindString:
		return jsCompareStrings(a.S, b.S) < 0
	}
	return false
}

// jsCompareStrings compares two strings by UTF-16 code unit.
func jsCompareStrings(a, b string) int {
	au := toUnits(a)
	bu := toUnits(b)
	for i := 0; i < len(au) && i < len(bu); i++ {
		if au[i] != bu[i] {
			if au[i] < bu[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(au) < len(bu):
		return -1
	case len(au) > len(bu):
		return 1
	}
	return 0
}

// jsTypeOf returns JavaScript's typeof for a value.
func jsTypeOf(v Value) string {
	switch v.Kind {
	case KindUndefined:
		return "undefined"
	case KindBool:
		return "boolean"
	case KindNumber:
		return "number"
	case KindString:
		return "string"
	case KindFunc, KindRegex:
		return "function"
	}
	return "object"
}

// evaluateIncludesExpression evaluates the in operator.
func evaluateIncludesExpression(lhs, rhs Value) Value {
	if lhs.IsUndefined() || rhs.IsUndefined() {
		// if either side is undefined, the result is false
		return Bool(false)
	}
	if !rhs.IsArray() {
		rhs = Arr(&Array{Items: []Value{rhs}})
	}
	for _, item := range rhs.A.Items {
		if jsStrictEqual(item, lhs) {
			return Bool(true)
		}
	}
	return Bool(false)
}

// jsStrictEqual implements JavaScript's === for values.
func jsStrictEqual(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindNumber:
		return a.N == b.N
	case KindString:
		return a.S == b.S
	case KindBool:
		return a.B == b.B
	case KindObject:
		return a.O == b.O
	case KindArray:
		return a.A == b.A
	}
	return true
}

// evaluateBooleanExpression evaluates and/or with short circuiting.
func evaluateBooleanExpression(lhs Value, rhsExpr *Node, input Value, env *Frame, op string) (Value, error) {
	lBool, err := boolize(lhs)
	if err != nil {
		return Undefined(), err
	}
	switch op {
	case "and":
		if !lBool {
			return Bool(false), nil
		}
	case "or":
		if lBool {
			return Bool(true), nil
		}
	}
	rhs, err := evaluateNode(rhsExpr, input, env)
	if err != nil {
		return Undefined(), err
	}
	rBool, err := boolize(rhs)
	if err != nil {
		return Undefined(), err
	}
	switch op {
	case "and":
		return Bool(lBool && rBool), nil
	case "or":
		return Bool(lBool || rBool), nil
	}
	return Bool(rBool), nil
}

// boolize converts a value to a boolean, mapping undefined to false.
func boolize(value Value) (bool, error) {
	b, err := fnBoolean(value)
	if err != nil {
		return false, err
	}
	return b, nil
}

// evaluateStringConcat evaluates the string concatenation operator.
func evaluateStringConcat(lhs, rhs Value) Value {
	lstr := ""
	rstr := ""
	if !lhs.IsUndefined() {
		lstr = fnString(lhs)
	}
	if !rhs.IsUndefined() {
		rstr = fnString(rhs)
	}
	return Str(lstr + rstr)
}

// evaluateGroupExpression evaluates an object constructor or grouping step.
func evaluateGroupExpression(expr *Node, input Value, env *Frame) (Value, error) {
	result := NewObject()
	type groupEntry struct {
		data      Value
		exprIndex int
	}
	groups := map[string]*groupEntry{}
	groupOrder := []string{}
	reduce := input.IsArray() && input.A.TupleStream
	// group the input sequence by 'key' expression
	if !input.IsArray() {
		input = Arr(env.base.createSequence(input, true))
	}
	// if the array is empty, add an undefined entry to enable literal JSON
	// object to be generated
	if len(input.A.Items) == 0 && !reduce {
		if err := input.A.Push(Undefined()); err != nil {
			return Undefined(), err
		}
	}
	pairs := expr.Pairs("lhs")
	for _, item := range input.A.Items {
		env2 := env
		if reduce {
			env2 = createFrameFromTuple(env, item)
		}
		for pairIndex, pair := range pairs {
			keyCtx := item
			if reduce {
				keyCtx = item.O.Get("@")
			}
			key, err := evaluateNode(pair[0], keyCtx, env2)
			if err != nil {
				return Undefined(), err
			}
			// key has to be a string
			if !key.IsString() && !key.IsUndefined() {
				return Undefined(), &Error{Code: "T1003", Position: posPtr(expr.Position()), Value: key}
			}
			if !key.IsUndefined() {
				// reject any attempts to set the internal JSONata flags
				if key.S == "_jsonata_lambda" || key.S == "_jsonata_function" {
					// this is a restriction of this implementation rather
					// than JSONata itself
					return Undefined(), &Error{Code: "D1013", Position: posPtr(expr.Position()), Value: key}
				}
				if entry, ok := groups[key.S]; ok {
					// a value already exists in this slot
					if entry.exprIndex != pairIndex {
						// this key has been generated by another expression in
						// this group; when multiple key expressions evaluate
						// to the same key, then error D1009 must be thrown
						return Undefined(), &Error{Code: "D1009", Position: posPtr(expr.Position()), Value: key}
					}
					// append it as an array
					appended, err := fnAppend(&Focus{base: env.base}, entry.data, item)
					if err != nil {
						return Undefined(), err
					}
					entry.data = appended
				} else {
					groups[key.S] = &groupEntry{data: item, exprIndex: pairIndex}
					groupOrder = append(groupOrder, key.S)
				}
			}
		}
	}
	// iterate over the groups to evaluate the 'value' expression
	for _, key := range groupOrder {
		entry := groups[key]
		context := entry.data
		env2 := env
		if reduce {
			tuple := reduceTupleStream(entry.data, env)
			context = tuple.O.Get("@")
			tuple.O.Delete("@")
			env2 = createFrameFromTuple(env, tuple)
		}
		value, err := evaluateNode(pairs[entry.exprIndex][1], context, env2)
		if err != nil {
			return Undefined(), err
		}
		if !value.IsUndefined() {
			result.Set(key, value)
		}
	}
	return Obj(result), nil
}

// reduceTupleStream merges the tuples of a tuple stream into one tuple.
func reduceTupleStream(tupleStream Value, env *Frame) Value {
	if !tupleStream.IsArray() {
		return tupleStream
	}
	result := NewObject()
	for _, prop := range tupleStream.A.Items[0].O.Keys() {
		result.Set(prop, tupleStream.A.Items[0].O.Get(prop))
	}
	for ii := 1; ii < len(tupleStream.A.Items); ii++ {
		for _, prop := range valueKeys(tupleStream.A.Items[ii]) {
			appended, err := fnAppend(&Focus{base: env.base}, result.Get(prop), tupleStream.A.Items[ii].O.Get(prop))
			if err != nil {
				continue
			}
			result.Set(prop, appended)
		}
	}
	return Obj(result)
}

// evaluateRangeExpression evaluates the range operator.
func evaluateRangeExpression(lhs, rhs Value, env *Frame) (Value, error) {
	if !lhs.IsUndefined() && (!lhs.IsNumber() || !jsIsInteger(lhs.N)) {
		return Undefined(), &Error{Code: "T2003", Value: lhs}
	}
	if !rhs.IsUndefined() && (!rhs.IsNumber() || !jsIsInteger(rhs.N)) {
		return Undefined(), &Error{Code: "T2004", Value: rhs}
	}
	if lhs.IsUndefined() || rhs.IsUndefined() {
		// if either side is undefined, the result is undefined
		return Undefined(), nil
	}
	if lhs.N > rhs.N {
		// if the lhs is greater than the rhs, return undefined
		return Undefined(), nil
	}
	// limit the size of the array to ten million entries (1e7)
	// this is an implementation defined limit to protect against memory and
	// performance issues.  This value may increase in the future.
	size := rhs.N - lhs.N + 1
	if size > 1e7 {
		return Undefined(), &Error{Code: "D2014", Value: Num(size)}
	}
	if env.base.options != nil && size > float64(env.base.options.Sequence) {
		return Undefined(), &Error{Code: "D2015", Value: Num(size)}
	}
	items := make([]Value, 0, int(size))
	for item := lhs.N; item <= rhs.N; item++ {
		items = append(items, Num(item))
	}
	result := &Array{Items: items, Sequence: true}
	return Arr(result), nil
}

// evaluateBindExpression evaluates a variable binding.
func evaluateBindExpression(expr *Node, input Value, env *Frame) (Value, error) {
	// The RHS is the expression to evaluate; the LHS is the name of the
	// variable to bind to - should be a VARIABLE token (enforced by parser)
	value, err := evaluateNode(expr.Child("rhs"), input, env)
	if err != nil {
		return Undefined(), err
	}
	env.bind(expr.Child("lhs").Value().S, value)
	return value, nil
}

// evaluateCondition evaluates a conditional expression.
func evaluateCondition(expr *Node, input Value, env *Frame) (Value, error) {
	condition, err := evaluateNode(expr.Child("condition"), input, env)
	if err != nil {
		return Undefined(), err
	}
	b, err := fnBoolean(condition)
	if err != nil {
		return Undefined(), err
	}
	if b {
		return evaluateNode(expr.Child("then"), input, env)
	} else if expr.Has("else") {
		return evaluateNode(expr.Child("else"), input, env)
	}
	return Undefined(), nil
}

// evaluateBlock evaluates a block expression.
func evaluateBlock(expr *Node, input Value, env *Frame) (Value, error) {
	var result Value
	// create a new frame to limit the scope of variable assignments
	frame := createFrame(env)
	// invoke each expression in turn; only return the result of the last one
	for _, item := range expr.Children("expressions") {
		res, err := evaluateNode(item, input, frame)
		if err != nil {
			return Undefined(), err
		}
		result = res
	}
	return result, nil
}

// evaluateRegex prepares a regex value: a function that matches a string and
// returns the match information, together with a next() function that reports
// the following match.
func evaluateRegex(expr *Node, env *Frame) Value {
	// the closure shares the last index between invocations, the way the
	// reference implementation's regular expression object does
	state := &regexState{re: expr.Value().R, lastIndex: 0}
	pos := expr.Position()
	source := expr.Value().R.Source
	var closure func(str string, fromIndex Value) Value
	closure = func(str string, fromIndex Value) Value {
		from := 0
		if !fromIndex.IsUndefined() {
			from = int(fromIndex.N)
		}
		state.lastIndex = from
		match, ok := state.re.Exec(str, state.lastIndex)
		if !ok {
			// a failed match resets the index
			state.lastIndex = 0
			return Undefined()
		}
		state.lastIndex = match.End
		result := NewObject()
		result.Set("match", Str(match.Text))
		result.Set("start", Num(float64(match.Start)))
		result.Set("end", Num(float64(match.End)))
		groups := &Array{}
		for _, g := range match.Groups {
			groups.Items = append(groups.Items, g)
		}
		result.Set("groups", Arr(groups))
		next := func() (Value, error) {
			if state.lastIndex >= jsLength(str) {
				return Undefined(), nil
			}
			next := closure(str, Num(float64(state.lastIndex)))
			if !next.IsUndefined() && next.O.Get("match").S == "" {
				// matches zero length string; this will never progress
				return Undefined(), &Error{Code: "D1004", Position: posPtr(pos), Value: Str(source)}
			}
			return next, nil
		}
		result.Set("next", FuncVal(&Func{Matcher: true, Native: &NativeFunc{Name: "next", Params: []string{}, Arity: 0, Impl: func(focus *Focus, args []Value) (Value, error) {
			return next()
		}}}))
		return Obj(result)
	}
	return FuncVal(&Func{Matcher: true, Native: &NativeFunc{Name: "match", Params: []string{"str", "fromIndex"}, Arity: 2, Impl: func(focus *Focus, args []Value) (Value, error) {
		if len(args) < 1 || args[0].IsUndefined() {
			return Undefined(), nil
		}
		from := Undefined()
		if len(args) > 1 {
			from = args[1]
		}
		return closure(args[0].S, from), nil
	}}})
}

// regexState carries the regular expression and its last index between the
// invocations of one regex matcher.
type regexState struct {
	re        *Regex
	lastIndex int
}

// evaluateVariable evaluates a variable reference.
func evaluateVariable(expr *Node, input Value, env *Frame) Value {
	// if the variable name is empty string, then it refers to context value
	if expr.Value().S == "" {
		if input.IsArray() && input.A.OuterWrapper {
			return input.A.Get(0)
		}
		return input
	}
	return env.lookup(expr.Value().S)
}

// evaluateSortExpression evaluates an order-by clause.
func evaluateSortExpression(expr *Node, input Value, env *Frame) (Value, error) {
	isTupleSort := input.IsArray() && input.A.TupleStream
	// sort the input array using the comparator
	compare := func(a, b Value) (int, error) {
		// expr.terms is an array of order-by in priority order
		comp := 0
		for index := 0; comp == 0 && index < len(expr.Children("terms")); index++ {
			term := expr.Children("terms")[index]
			// evaluate the sort term in the context of a
			context := a
			env2 := env
			if isTupleSort {
				context = a.O.Get("@")
				env2 = createFrameFromTuple(env, a)
			}
			aa, err := evaluateNode(term.Child("expression"), context, env2)
			if err != nil {
				return 0, err
			}
			// evaluate the sort term in the context of b
			context = b
			env2 = env
			if isTupleSort {
				context = b.O.Get("@")
				env2 = createFrameFromTuple(env, b)
			}
			bb, err := evaluateNode(term.Child("expression"), context, env2)
			if err != nil {
				return 0, err
			}
			atype := jsTypeOf(aa)
			btype := jsTypeOf(bb)
			// undefined should be last in sort order
			if atype == "undefined" {
				// swap them, unless btype is also undefined
				if btype == "undefined" {
					comp = 0
				} else {
					comp = 1
				}
				continue
			}
			if btype == "undefined" {
				comp = -1
				continue
			}
			// if aa or bb are not string or numeric values, then throw an error
			if (atype != "string" && atype != "number") || (btype != "string" && btype != "number") {
				value := bb
				if atype != "string" && atype != "number" {
					value = aa
				}
				return 0, &Error{Code: "T2008", Position: posPtr(expr.Position()), Value: value}
			}
			// if aa and bb are not of the same type
			if atype != btype {
				return 0, &Error{Code: "T2007", Position: posPtr(expr.Position()), Value: aa, Value2: bb}
			}
			if jsStrictEqual(aa, bb) {
				// both the same - move on to next term
				continue
			} else if jsLessThan(aa, bb) {
				comp = -1
			} else {
				comp = 1
			}
			if term.Bool("descending") {
				comp = -comp
			}
		}
		// only swap a & b if comp equals 1
		return comp, nil
	}
	items := input
	if !items.IsArray() {
		items = Arr(&Array{Items: []Value{items}})
	}
	focus := &Focus{Environment: env, Input: input, base: env.base}
	sorted, err := fnSort(focus, items, func(a, b Value) (bool, error) {
		comp, err := compare(a, b)
		if err != nil {
			return false, err
		}
		// only swap a & b if comp equals 1
		return comp == 1, nil
	})
	if err != nil {
		return Undefined(), err
	}
	return sorted, nil
}

// fnSort sorts an array with a comparator, as the $sort() function does. The
// comparator reports whether the two items should swap.
func fnSort(focus *Focus, arr Value, comparator func(a, b Value) (bool, error)) (Value, error) {
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	if len(arr.A.Items) <= 1 {
		return arr, nil
	}
	sorted, err := mergeSortWithError(arr.A.Items, comparator)
	if err != nil {
		return Undefined(), err
	}
	return Arr(&Array{Items: sorted}), nil
}

// mergeSortWithError is mergeSort reporting the comparator's errors.
func mergeSortWithError(items []Value, comp func(a, b Value) (bool, error)) ([]Value, error) {
	if len(items) <= 1 {
		return items, nil
	}
	middle := len(items) / 2
	left, err := mergeSortWithError(items[:middle], comp)
	if err != nil {
		return nil, err
	}
	right, err := mergeSortWithError(items[middle:], comp)
	if err != nil {
		return nil, err
	}
	merged := make([]Value, 0, len(items))
	li, ri := 0, 0
	for li < len(left) || ri < len(right) {
		if li >= len(left) {
			merged = append(merged, right[ri])
			ri++
			continue
		}
		if ri >= len(right) {
			merged = append(merged, left[li])
			li++
			continue
		}
		// invoke the comparator function
		swap, err := comp(left[li], right[ri])
		if err != nil {
			return nil, err
		}
		if swap {
			// if it returns true - take the right item first
			merged = append(merged, right[ri])
			ri++
		} else {
			// otherwise keep the same order
			merged = append(merged, left[li])
			li++
		}
	}
	return merged, nil
}

// evaluateTransformExpression creates a transformer function.
func evaluateTransformExpression(expr *Node, env *Frame) Value {
	// create a function to implement the transform definition
	transformer := func(focus *Focus, args []Value) (Value, error) {
		// undefined inputs always return undefined
		if len(args) == 0 || args[0].IsUndefined() {
			return Undefined(), nil
		}
		obj := args[0]
		// this function returns a copy of obj with changes specified by the
		// pattern/operation
		cloneFunction := env.lookup("clone")
		if !isFunction(cloneFunction) {
			// throw type error
			return Undefined(), &Error{Code: "T2013", Position: posPtr(expr.Position())}
		}
		result, err := applyProc(cloneFunction, nil, []Value{obj}, Undefined(), env, &invoke{token: Str("clone"), hasToken: true, position: expr.Position(), hasPos: true})
		if err != nil {
			return Undefined(), err
		}
		matches, err := evaluateNode(expr.Child("pattern"), result, env)
		if err != nil {
			return Undefined(), err
		}
		if !matches.IsUndefined() {
			if !matches.IsArray() {
				matches = Arr(&Array{Items: []Value{matches}})
			}
			for _, match := range matches.A.Items {
				// evaluate the update value for each match
				update, err := evaluateNode(expr.Child("update"), match, env)
				if err != nil {
					return Undefined(), err
				}
				// update must be an object
				if !update.IsUndefined() {
					if !update.IsObject() || update.IsNull() || update.IsArray() {
						// throw type error
						return Undefined(), &Error{Code: "T2011", Position: posPtr(expr.Child("update").Position()), Value: update}
					}
					// merge the update
					for _, prop := range valueKeys(update) {
						match.O.Set(prop, update.O.Get(prop))
					}
				}
				// delete, if specified, must be an array of strings (or
				// single string)
				if expr.Has("delete") {
					deletions, err := evaluateNode(expr.Child("delete"), match, env)
					if err != nil {
						return Undefined(), err
					}
					if !deletions.IsUndefined() {
						val := deletions
						if !deletions.IsArray() {
							deletions = Arr(&Array{Items: []Value{deletions}})
						}
						if !isArrayOfStrings(deletions) {
							// throw type error
							return Undefined(), &Error{Code: "T2012", Position: posPtr(expr.Child("delete").Position()), Value: val}
						}
						for _, del := range deletions.A.Items {
							if match.Kind == KindObject && !match.IsNull() {
								match.O.Delete(del.S)
							}
						}
					}
				}
			}
		}
		return result, nil
	}
	sig, _ := parseSignature("<(oa):o>")
	return FuncVal(&Func{Native: &NativeFunc{Name: "transformer", Params: []string{"obj"}, Arity: 1, Sig: sig, Impl: transformer}})
}

// chainAST is the parsed form of the function chaining lambda.
var chainAST = func() *Node {
	expr, _, err := parse("function($f, $g) { function($x){ $g($f($x)) } }", false)
	if err != nil {
		panic(err)
	}
	return expr
}()

// evaluateApplyExpression applies the function on the RHS using the sequence
// on the LHS as the first argument.
func evaluateApplyExpression(expr *Node, input Value, env *Frame) (Value, error) {
	lhs, err := evaluateNode(expr.Child("lhs"), input, env)
	if err != nil {
		return Undefined(), err
	}
	if expr.Child("rhs").Type() == "function" {
		// this is a function _invocation_; invoke it with lhs expression as
		// the first argument
		return evaluateFunction(expr.Child("rhs"), input, env, &lhs)
	}
	fn, err := evaluateNode(expr.Child("rhs"), input, env)
	if err != nil {
		return Undefined(), err
	}
	if !isFunction(fn) {
		return Undefined(), &Error{Code: "T2006", Position: posPtr(expr.Position()), Value: fn}
	}
	if isFunction(lhs) {
		// this is function chaining (func1 ~> func2)
		// λ($f, $g) { λ($x){ $g($f($x)) } }
		chain, err := evaluateNode(chainAST, Null(), env)
		if err != nil {
			return Undefined(), err
		}
		return applyProc(chain, nil, []Value{lhs, fn}, Null(), env, &invoke{})
	}
	return applyProc(fn, nil, []Value{lhs}, Null(), env, &invoke{})
}

// evaluateFunction evaluates a function invocation.
func evaluateFunction(expr *Node, input Value, env *Frame, applyto *Value) (Value, error) {
	// create the procedure; can't assume that expr.procedure is a lambda type
	// directly; could be an expression that evaluates to a function (e.g.
	// variable reference, parens expr etc.); evaluate it generically first,
	// then check that it is a function.  Throw error if not.
	proc, err := evaluateNode(expr.Child("procedure"), input, env)
	if err != nil {
		return Undefined(), err
	}
	if proc.IsUndefined() && expr.Child("procedure").Type() == "path" && !env.lookup(expr.Child("procedure").Children("steps")[0].Value().S).IsUndefined() {
		// help the user out here if they simply forgot the leading $
		return Undefined(), &Error{Code: "T1005", Position: posPtr(expr.Position()), Token: Str(expr.Child("procedure").Children("steps")[0].Value().S)}
	}
	var evaluatedArgs []Value
	if applyto != nil {
		evaluatedArgs = append(evaluatedArgs, *applyto)
	}
	// eager evaluation - evaluate the arguments
	for _, argExpr := range expr.Children("arguments") {
		arg, err := evaluateNode(argExpr, input, env)
		if err != nil {
			return Undefined(), err
		}
		if isFunction(arg) {
			// wrap this in a closure
			closure := &Func{Closure: true, Arity: getFunctionArity(arg), Target: arg.F, Env: env}
			evaluatedArgs = append(evaluatedArgs, FuncVal(closure))
		} else {
			evaluatedArgs = append(evaluatedArgs, arg)
		}
	}
	// apply the procedure
	procName := expr.Child("procedure").Value()
	if expr.Child("procedure").Type() == "path" {
		procName = expr.Child("procedure").Children("steps")[0].Value()
	}
	hasProcName := !procName.IsUndefined()
	inv := &invoke{token: procName, hasToken: hasProcName, position: expr.Position(), hasPos: true, stamp: jsTypeofObject(proc)}
	if inv.stamp && proc.Kind == KindFunc && proc.F != nil && proc.F.Stampable {
		// the reference implementation records the name and position of the
		// call on the procedure, and a procedure that calls itself keeps the
		// stamp of its deepest call
		proc.F.stamp(procName, hasProcName, expr.Position())
	}
	result, err := applyProc(proc, nil, evaluatedArgs, input, env, inv)
	if err != nil {
		if jerr, ok := err.(*Error); ok {
			if jerr.Position == nil {
				p := expr.Position()
				jerr.Position = &p
			}
			if jerr.Token.IsUndefined() && hasProcName {
				jerr.Token = procName
			}
		}
		return Undefined(), err
	}
	return result, nil
}

// jsTypeofObject reports whether JavaScript's typeof operator reports 'object'
// for the value, which decides whether the reference implementation stamps the
// token and position on the procedure. Arrays and null are objects too.
func jsTypeofObject(v Value) bool {
	switch {
	case isLambda(v):
		return true
	case v.Kind == KindFunc && v.F != nil && v.F.Stampable:
		return true
	case v.Kind == KindObject, v.Kind == KindArray, v.Kind == KindNull:
		return true
	}
	return false
}

// applyProc applies a procedure or function, including the trampoline loop
// that unpacks tail call thunks.
func applyProc(proc Value, sig *Signature, args []Value, input Value, env *Frame, inv *invoke) (Value, error) {
	result, err := applyInner(proc, sig, args, input, env, inv)
	if err != nil {
		return Undefined(), err
	}
	for isLambda(result) && result.F.Lambda.Thunk {
		// trampoline loop - this gets invoked as a result of tail-call
		// optimization; the function returned a tail-call thunk; unpack it,
		// evaluate its arguments, and apply the tail call
		lambda := result.F.Lambda
		next, err := evaluateNode(lambda.Body.Child("procedure"), lambda.Input, lambda.Env)
		if err != nil {
			return Undefined(), err
		}
		nextInv := &invoke{position: lambda.Body.Child("procedure").Position(), hasPos: true, stamp: true}
		if lambda.Body.Child("procedure").Type() == "variable" {
			nextInv.token = lambda.Body.Child("procedure").Value()
			nextInv.hasToken = true
		}
		if next.Kind == KindFunc && next.F != nil && next.F.Stampable {
			// the trampoline records the position of the tail call on the
			// procedure, and its name when the procedure is a variable
			next.F.stamp(nextInv.token, nextInv.hasToken, nextInv.position)
		}
		var evaluatedArgs []Value
		for _, argExpr := range lambda.Body.Children("arguments") {
			arg, err := evaluateNode(argExpr, lambda.Input, lambda.Env)
			if err != nil {
				return Undefined(), err
			}
			evaluatedArgs = append(evaluatedArgs, arg)
		}
		result, err = applyInner(next, nil, evaluatedArgs, input, env, nextInv)
		if err != nil {
			return Undefined(), err
		}
	}
	return result, nil
}

// applyInner applies a procedure or function once.
func applyInner(proc Value, sig *Signature, args []Value, input Value, env *Frame, inv *invoke) (Value, error) {
	var result Value
	var err error
	validatedArgs := args
	if !proc.IsUndefined() {
		if s := funcSignature(proc, sig); s != nil {
			validatedArgs, err = s.validateArgs(args, input)
			if err != nil {
				return Undefined(), applyErr(err, proc, inv)
			}
		}
	}
	if isLambda(proc) {
		result, err = applyProcedure(proc.F.Lambda, validatedArgs)
		if err != nil {
			return Undefined(), applyErr(err, proc, inv)
		}
	} else if proc.Kind == KindFunc && proc.F.Native != nil {
		// the focus is passed in as the `this` for the invoked function
		focus := &Focus{Environment: env, Input: input, Options: env.base.options, base: env.base}
		result, err = proc.F.Native.Impl(focus, validatedArgs)
		if err != nil {
			return Undefined(), applyErr(err, proc, inv)
		}
	} else if proc.Kind == KindFunc {
		// a closure that wraps a function passed as an argument
		result, err = applyProc(FuncVal(proc.F.Target), nil, args, input, proc.F.Env, inv)
		if err != nil {
			return Undefined(), applyErr(err, proc, inv)
		}
	} else {
		return Undefined(), applyErr(&Error{Code: "T1006"}, proc, inv)
	}
	return result, nil
}

// applyErr adds the token and position of the invocation to an error raised
// while applying a function, in the way that the reference implementation
// does with the token and position that it stores on the procedure.
func applyErr(err error, proc Value, inv *invoke) error {
	jerr, ok := err.(*Error)
	if !ok {
		return err
	}
	if !jsTruthy(proc) {
		return jerr
	}
	var token Value
	var hasToken bool
	var position int
	if proc.Kind == KindFunc && proc.F != nil && proc.F.Stampable {
		// the procedure carries the stamp of its most recent call, which is the
		// call that an error unwinds from
		token, hasToken, position = proc.F.stamped()
	} else if inv != nil && inv.stamp {
		token, hasToken, position = inv.token, inv.hasToken, inv.position
	}
	if jerr.Token.IsUndefined() && hasToken && !token.IsUndefined() {
		jerr.Token = token
	}
	if position != 0 {
		p := position
		jerr.Position = &p
	}
	return jerr
}

// funcSignature returns the signature of a procedure.
func funcSignature(proc Value, fallback *Signature) *Signature {
	if fallback != nil {
		return fallback
	}
	switch {
	case proc.Kind == KindFunc && proc.F.Native != nil:
		return proc.F.Native.Sig
	case proc.Kind == KindFunc && proc.F.Lambda != nil:
		return proc.F.Lambda.Sig
	case proc.Kind == KindRegex:
		return nil
	}
	return nil
}

// applyProcedure applies a lambda function.
func applyProcedure(proc *Lambda, args []Value) (Value, error) {
	env := createFrame(proc.Env)
	for index, param := range proc.Params {
		var arg Value
		if index < len(args) {
			arg = args[index]
		}
		env.bind(param.Value().S, arg)
	}
	if proc.BodyFunc != nil {
		// this is a lambda that wraps a native function - generated by
		// partially evaluating a native
		return applyNativeFunction(proc.BodyFunc, env, proc.Input)
	}
	return evaluateNode(proc.Body, proc.Input, env)
}

// applyNativeFunction applies a native function that a partially applied
// lambda wraps, looking up its arguments in the environment.
func applyNativeFunction(fn *NativeFunc, env *Frame, input Value) (Value, error) {
	args := make([]Value, len(fn.Params))
	for i, param := range fn.Params {
		args[i] = env.lookup(param)
	}
	focus := &Focus{Environment: env, Input: input, Options: env.base.options, base: env.base}
	return fn.Impl(focus, args)
}

// evaluateLambda evaluates a lambda expression to a closure.
func evaluateLambda(expr *Node, input Value, env *Frame) Value {
	// make a function (closure)
	procedure := &Lambda{
		Input:  input,
		Env:    env,
		Params: expr.Children("arguments"),
		Sig:    signatureOfNode(expr),
		Body:   expr.Child("body"),
	}
	if expr.Bool("thunk") {
		procedure.Thunk = true
	}
	return FuncVal(&Func{Lambda: procedure, Stampable: true})
}

// signatureOfNode returns the parsed signature attached to a lambda node.
func signatureOfNode(expr *Node) *Signature {
	if sigNode := expr.Child("signature"); sigNode != nil {
		return sigNode.sig
	}
	return nil
}

// evaluatePartialApplication evaluates a partial application.
func evaluatePartialApplication(expr *Node, input Value, env *Frame) (Value, error) {
	// evaluate the arguments
	var evaluatedArgs []Value
	for _, argExpr := range expr.Children("arguments") {
		if argExpr.Type() == "operator" && argExpr.Str("value") == "?" {
			evaluatedArgs = append(evaluatedArgs, nodePlaceholder(argExpr))
		} else {
			arg, err := evaluateNode(argExpr, input, env)
			if err != nil {
				return Undefined(), err
			}
			evaluatedArgs = append(evaluatedArgs, arg)
		}
	}
	// lookup the procedure
	proc, err := evaluateNode(expr.Child("procedure"), input, env)
	if err != nil {
		return Undefined(), err
	}
	if proc.IsUndefined() && expr.Child("procedure").Type() == "path" && !env.lookup(expr.Child("procedure").Children("steps")[0].Value().S).IsUndefined() {
		// help the user out here if they simply forgot the leading $
		return Undefined(), &Error{Code: "T1007", Position: posPtr(expr.Position()), Token: Str(expr.Child("procedure").Children("steps")[0].Value().S)}
	}
	if isLambda(proc) {
		return partialApplyProcedure(proc.F.Lambda, evaluatedArgs, env, expr), nil
	} else if proc.Kind == KindFunc && proc.F.Native != nil {
		return partialApplyNativeFunction(proc.F.Native, evaluatedArgs, env, expr), nil
	} else if proc.Kind == KindFunc {
		return partialApplyNativeFunction(proc.F.Target.Native, evaluatedArgs, env, expr), nil
	}
	token := expr.Child("procedure").Value()
	if expr.Child("procedure").Type() == "path" {
		token = expr.Child("procedure").Children("steps")[0].Value()
	}
	return Undefined(), &Error{Code: "T1008", Position: posPtr(expr.Position()), Token: token}
}

// nodePlaceholder marks an unbound argument of a partial application.
func nodePlaceholder(n *Node) Value {
	return Str("\x00placeholder:" + n.Type() + ":" + n.Str("value"))
}

// isPlaceholder reports whether a value is an unbound argument marker.
func isPlaceholder(v Value) bool {
	return v.Kind == KindString && strings.HasPrefix(v.S, "\x00placeholder:")
}

// partialApplyProcedure partially applies a lambda function.
func partialApplyProcedure(proc *Lambda, args []Value, env *Frame, expr *Node) Value {
	// create a closure, bind the supplied parameters and return a function
	// that takes the remaining (?) parameters
	newEnv := createFrame(proc.Env)
	if newEnv.base == nil && env != nil {
		newEnv.base = env.base
	}
	var unboundArgs []*Node
	for index, param := range proc.Params {
		var arg Value
		if index < len(args) {
			arg = args[index]
		}
		if isPlaceholder(arg) {
			unboundArgs = append(unboundArgs, param)
		} else {
			newEnv.bind(param.Value().S, arg)
		}
	}
	procedure := &Lambda{
		Input:    proc.Input,
		Env:      newEnv,
		Params:   unboundArgs,
		Body:     proc.Body,
		BodyFunc: proc.BodyFunc,
		Sig:      proc.Sig,
		Thunk:    proc.Thunk,
	}
	return FuncVal(&Func{Lambda: procedure, Stampable: true})
}

// partialApplyNativeFunction partially applies a native function.
func partialApplyNativeFunction(native *NativeFunc, args []Value, env *Frame, expr *Node) Value {
	// create a lambda function that wraps and invokes the native function,
	// with the declared arguments of the native as its parameters
	sigArgs := make([]*Node, 0, len(native.Params))
	for _, param := range native.Params {
		p := &Node{}
		p.SetStr("type", "variable")
		p.SetValue(Str(param))
		sigArgs = append(sigArgs, p)
	}
	body := &Node{}
	body.SetStr("type", "lambda")
	body.SetNodes("arguments", sigArgs)
	body.SetNode("body", &Node{})
	// the body is the native function itself
	lambda := &Lambda{
		Input:    Undefined(),
		Env:      env,
		Params:   sigArgs,
		Body:     nil,
		BodyFunc: native,
	}
	_ = body
	return partialApplyProcedure(lambda, args, env, expr)
}

// posPtr returns a pointer to an int.
func posPtr(i int) *int { return &i }
