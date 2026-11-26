package jsonata

import (
	"math"
	"time"
)

// environment is a stack frame: a set of variable bindings and the frame
// that encloses it.
type environment struct {
	bindings  map[string]any
	enclosing *environment
	exec      *execution
}

func createFrame(enclosing *environment) *environment {
	frame := &environment{bindings: map[string]any{}, enclosing: enclosing}
	if enclosing != nil {
		frame.exec = enclosing.exec
	}
	return frame
}

func (e *environment) bind(name string, value any) {
	e.bindings[name] = value
}

func (e *environment) lookup(name string) any {
	for frame := e; frame != nil; frame = frame.enclosing {
		if value, ok := frame.bindings[name]; ok {
			return value
		}
	}
	return nil
}

// execution holds the state of one evaluation of an expression.
type execution struct {
	options   *Options
	depth     int
	started   time.Time
	timestamp time.Time
	engine    RegexEngine
}

// createSequence returns a new sequence holding the given items.
func (x *execution) createSequence(items ...any) *Array {
	seq := &Array{sequence: true}
	seq.Items = append(seq.Items, items...)
	return seq
}

// push appends to a sequence, respecting the maximum sequence length.
func (x *execution) push(seq *Array, items ...any) error {
	if max := x.maxSequence(); max > 0 && len(seq.Items)+len(items) > max {
		return newError("D2015").withValue(float64(max))
	}
	seq.Items = append(seq.Items, items...)
	return nil
}

func (x *execution) maxSequence() int {
	if x.options == nil {
		return 0
	}
	return x.options.MaxSequenceLength
}

// guardrails stops an evaluation that has run too deep or for too long.
func (x *execution) guardrails() error {
	if x.options == nil {
		return nil
	}
	if x.options.MaxDepth > 0 && x.depth > x.options.MaxDepth {
		return newError("D1011").withValue(float64(x.options.MaxDepth))
	}
	if x.options.Timeout > 0 && time.Since(x.started) > x.options.Timeout {
		return newError("D1012").withValue(float64(x.options.Timeout / time.Millisecond))
	}
	return nil
}

// evaluate evaluates an expression against the input data.
func (x *execution) evaluate(expr *Object, input any, env *environment) (any, error) {
	var result any
	var err error

	x.depth++
	defer func() { x.depth-- }()
	if err := x.guardrails(); err != nil {
		return nil, err
	}
	if x.options != nil && x.options.Callbacks.Enter != nil {
		if err := x.options.Callbacks.Enter(expr, input); err != nil {
			return nil, err
		}
	}

	switch nodeType(expr) {
	case "path":
		result, err = x.evaluatePath(expr, input, env)
	case "binary":
		result, err = x.evaluateBinary(expr, input, env)
	case "unary":
		result, err = x.evaluateUnary(expr, input, env)
	case "name":
		result = x.evaluateName(expr, input)
	case "string", "number", "value":
		result = expr.Lookup("value")
	case "wildcard":
		result = x.evaluateWildcard(expr, input)
	case "descendant":
		result = x.evaluateDescendants(expr, input)
	case "parent":
		label, _ := expr.Lookup("slot").(*Object).Lookup("label").(string)
		result = env.lookup(label)
	case "condition":
		result, err = x.evaluateCondition(expr, input, env)
	case "block":
		result, err = x.evaluateBlock(expr, input, env)
	case "bind":
		result, err = x.evaluateBindExpression(expr, input, env)
	case "regex":
		result = x.evaluateRegex(expr)
	case "function":
		result, err = x.evaluateFunction(expr, input, env, nil)
	case "variable":
		result = evaluateVariable(expr, input, env)
	case "lambda":
		result = evaluateLambda(expr, input, env)
	case "partial":
		result, err = x.evaluatePartialApplication(expr, input, env)
	case "apply":
		result, err = x.evaluateApplyExpression(expr, input, env)
	case "transform":
		result = x.evaluateTransformExpression(expr, env)
	}
	if err != nil {
		return nil, err
	}

	if expr.Has("predicate") {
		for _, item := range expr.Lookup("predicate").(*Array).Items {
			predicate := item.(*Object)
			result, err = x.evaluateFilter(predicate.Lookup("expr").(*Object), result, env)
			if err != nil {
				return nil, err
			}
		}
	}

	if nodeType(expr) != "path" && expr.Has("group") {
		result, err = x.evaluateGroupExpression(expr.Lookup("group").(*Object), result, env)
		if err != nil {
			return nil, err
		}
	}

	if x.options != nil && x.options.Callbacks.Exit != nil {
		if err := x.options.Callbacks.Exit(expr, input, result); err != nil {
			return nil, err
		}
	}

	if arr, ok := result.(*Array); ok && arr.sequence && !arr.tupleStream {
		if expr.Lookup("keepArray") == true {
			arr.keepSingleton = true
		}
		switch {
		case len(arr.Items) == 0:
			result = nil
		case len(arr.Items) == 1:
			if !arr.keepSingleton {
				result = arr.Items[0]
			}
		}
	}

	return result, nil
}

// evaluatePath evaluates a path expression against the input data.
func (x *execution) evaluatePath(expr *Object, input any, env *environment) (any, error) {
	steps := expr.Lookup("steps").(*Array)
	// If the first step is a variable reference ($...), including the root
	// reference ($$), then the path is absolute rather than relative.
	var inputSequence *Array
	if arr, ok := input.(*Array); ok && nodeType(steps.Items[0].(*Object)) != "variable" {
		inputSequence = arr
	} else {
		inputSequence = x.createSequence(input)
	}

	var resultSequence *Array
	isTupleStream := false
	var tupleBindings *Array

	for ii, item := range steps.Items {
		step := item.(*Object)
		if step.Lookup("tuple") == true {
			isTupleStream = true
		}
		// If the first step is an explicit array constructor, then just
		// evaluate that (i.e. don't iterate over a context array).
		if ii == 0 && step.Lookup("consarray") == true {
			value, err := x.evaluate(step, inputSequence, env)
			if err != nil {
				return nil, err
			}
			resultSequence, _ = value.(*Array)
			if resultSequence == nil && value != nil {
				resultSequence = NewArray(value)
			}
		} else if isTupleStream {
			var err error
			tupleBindings, err = x.evaluateTupleStep(step, inputSequence, tupleBindings, env)
			if err != nil {
				return nil, err
			}
		} else {
			var err error
			resultSequence, err = x.evaluateStep(step, inputSequence, env, ii == len(steps.Items)-1)
			if err != nil {
				return nil, err
			}
		}

		if !isTupleStream && (resultSequence == nil || len(resultSequence.Items) == 0) {
			break
		}

		if !step.Has("focus") {
			inputSequence = resultSequence
		}
	}

	if isTupleStream {
		if expr.Lookup("tuple") == true {
			// the tuple stream is carrying ancestry information - keep this
			resultSequence = tupleBindings
		} else {
			resultSequence = x.createSequence()
			for _, binding := range tupleBindings.Items {
				if err := x.push(resultSequence, binding.(*Object).Lookup("@")); err != nil {
					return nil, err
				}
			}
		}
	}

	if expr.Lookup("keepSingletonArray") == true {
		// If the array is explicitly constructed in the expression and
		// marked to promote singleton sequences to array.
		if resultSequence != nil && resultSequence.cons && !resultSequence.sequence {
			resultSequence = x.createSequence(resultSequence)
		}
		if resultSequence == nil {
			resultSequence = x.createSequence()
		}
		resultSequence.keepSingleton = true
	}

	if expr.Has("group") {
		var groupInput any = resultSequence
		if isTupleStream {
			groupInput = tupleBindings
		}
		return x.evaluateGroupExpression(expr.Lookup("group").(*Object), groupInput, env)
	}

	if resultSequence == nil {
		return nil, nil
	}
	return resultSequence, nil
}

func createFrameFromTuple(env *environment, tuple *Object) *environment {
	frame := createFrame(env)
	if tuple != nil {
		for _, key := range tuple.Keys() {
			value, _ := tuple.Get(key)
			frame.bind(key, value)
		}
	}
	return frame
}

// evaluateStep evaluates a step within a path.
func (x *execution) evaluateStep(expr *Object, input *Array, env *environment, lastStep bool) (*Array, error) {
	if nodeType(expr) == "sort" {
		sorted, err := x.evaluateSortExpression(expr, input, env)
		if err != nil {
			return nil, err
		}
		if expr.Has("stages") {
			staged, err := x.evaluateStages(expr.Lookup("stages").(*Array), sorted, env)
			if err != nil {
				return nil, err
			}
			return staged, nil
		}
		return sorted, nil
	}

	result := x.createSequence()
	for _, item := range input.Items {
		res, err := x.evaluate(expr, item, env)
		if err != nil {
			return nil, err
		}
		if expr.Has("stages") {
			for _, stage := range expr.Lookup("stages").(*Array).Items {
				res, err = x.evaluateFilter(stage.(*Object).Lookup("expr").(*Object), res, env)
				if err != nil {
					return nil, err
				}
			}
		}
		if res != nil {
			if err := x.push(result, res); err != nil {
				return nil, err
			}
		}
	}

	resultSequence := x.createSequence()
	if first, ok := onlyItemAsArray(result); lastStep && ok && !first.sequence {
		resultSequence = first
	} else {
		// flatten the sequence
		for _, res := range result.Items {
			arr, ok := res.(*Array)
			if !ok || arr.cons {
				// it's not an array - just push into the result sequence
				if err := x.push(resultSequence, res); err != nil {
					return nil, err
				}
			} else {
				// res is a sequence - flatten it into the parent sequence
				for _, value := range arr.Items {
					if err := x.push(resultSequence, value); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return resultSequence, nil
}

// onlyItemAsArray returns the single item of a sequence when there is one
// and it is itself an array.
func onlyItemAsArray(result *Array) (*Array, bool) {
	if len(result.Items) != 1 {
		return nil, false
	}
	arr, ok := result.Items[0].(*Array)
	return arr, ok
}

func (x *execution) evaluateStages(stages *Array, input *Array, env *environment) (*Array, error) {
	result := input
	for _, item := range stages.Items {
		stage := item.(*Object)
		switch stage.Lookup("type") {
		case "filter":
			filtered, err := x.evaluateFilter(stage.Lookup("expr").(*Object), result, env)
			if err != nil {
				return nil, err
			}
			result = filtered
		case "index":
			name, _ := stage.Lookup("value").(string)
			for ee, item := range result.Items {
				tuple := item.(*Object)
				tuple.Set(name, float64(ee))
			}
		}
	}
	return result, nil
}

// evaluateTupleStep evaluates a step within a path that carries bindings.
func (x *execution) evaluateTupleStep(expr *Object, input *Array, tupleBindings *Array, env *environment) (*Array, error) {
	if nodeType(expr) == "sort" {
		var result *Array
		if tupleBindings != nil {
			sorted, err := x.evaluateSortExpression(expr, tupleBindings, env)
			if err != nil {
				return nil, err
			}
			result = sorted
		} else {
			sorted, err := x.evaluateSortExpression(expr, input, env)
			if err != nil {
				return nil, err
			}
			result = x.createSequence()
			result.tupleStream = true
			index := jsToString(expr.Lookup("index"))
			for ss, item := range sorted.Items {
				tuple := NewObject()
				tuple.Set("@", item)
				tuple.Set(index, float64(ss))
				if err := x.push(result, tuple); err != nil {
					return nil, err
				}
			}
		}
		if expr.Has("stages") {
			return x.evaluateStages(expr.Lookup("stages").(*Array), result, env)
		}
		return result, nil
	}

	result := x.createSequence()
	result.tupleStream = true
	if tupleBindings == nil {
		tupleBindings = NewArray()
		for _, item := range input.Items {
			tuple := NewObject()
			tuple.Set("@", item)
			tupleBindings.Items = append(tupleBindings.Items, tuple)
		}
	}

	// A step only binds a focus or an index variable when it names one.
	focus, _ := expr.Lookup("focus").(string)
	hasFocus := focus != ""
	index, _ := expr.Lookup("index").(string)
	hasIndex := index != ""
	var ancestorLabel string
	if ancestor, ok := expr.Lookup("ancestor").(*Object); ok {
		ancestorLabel, _ = ancestor.Lookup("label").(string)
	}

	for _, binding := range tupleBindings.Items {
		bindingTuple := binding.(*Object)
		stepEnv := createFrameFromTuple(env, bindingTuple)
		res, err := x.evaluate(expr, bindingTuple.Lookup("@"), stepEnv)
		if err != nil {
			return nil, err
		}
		if res == nil {
			continue
		}
		values, ok := res.(*Array)
		if !ok {
			values = NewArray(res)
		}
		for bb, value := range values.Items {
			tuple := NewObject()
			for _, key := range bindingTuple.Keys() {
				item, _ := bindingTuple.Get(key)
				tuple.Set(key, item)
			}
			if values.tupleStream {
				source := value.(*Object)
				for _, key := range source.Keys() {
					item, _ := source.Get(key)
					tuple.Set(key, item)
				}
			} else {
				if hasFocus {
					tuple.Set(focus, value)
					tuple.Set("@", bindingTuple.Lookup("@"))
				} else {
					tuple.Set("@", value)
				}
				if hasIndex {
					tuple.Set(index, float64(bb))
				}
				if ancestorLabel != "" {
					tuple.Set(ancestorLabel, bindingTuple.Lookup("@"))
				}
			}
			if err := x.push(result, tuple); err != nil {
				return nil, err
			}
		}
	}

	if expr.Has("stages") {
		return x.evaluateStages(expr.Lookup("stages").(*Array), result, env)
	}
	return result, nil
}

// evaluateFilter applies a filter predicate to the input data.
func (x *execution) evaluateFilter(predicate *Object, input any, env *environment) (*Array, error) {
	results := x.createSequence()
	inputArray, isArray := input.(*Array)
	if isArray && inputArray.tupleStream {
		results.tupleStream = true
	}
	if !isArray {
		inputArray = x.createSequence(input)
	}
	if nodeType(predicate) == "number" {
		index := int(math.Floor(predicate.Lookup("value").(float64))) // round it down
		if index < 0 {
			// count in from end of array
			index = len(inputArray.Items) + index
		}
		if index >= 0 && index < len(inputArray.Items) {
			item := inputArray.Items[index]
			if item != nil {
				if arr, ok := item.(*Array); ok {
					results = arr
				} else if err := x.push(results, item); err != nil {
					return nil, err
				}
			}
		}
		return results, nil
	}
	for index, item := range inputArray.Items {
		context := item
		itemEnv := env
		if inputArray.tupleStream {
			tuple := item.(*Object)
			context = tuple.Lookup("@")
			itemEnv = createFrameFromTuple(env, tuple)
		}
		res, err := x.evaluate(predicate, context, itemEnv)
		if err != nil {
			return nil, err
		}
		if numeric, err := isNumeric(res); err != nil {
			return nil, err
		} else if numeric {
			res = NewArray(res)
		}
		numbers, err := isArrayOfNumbers(res)
		if err != nil {
			return nil, err
		}
		if numbers {
			for _, ires := range res.(*Array).Items {
				// round it down
				ii := int(math.Floor(ires.(float64)))
				if ii < 0 {
					// count in from end of array
					ii = len(inputArray.Items) + ii
				}
				if ii == index {
					if err := x.push(results, item); err != nil {
						return nil, err
					}
				}
			}
			continue
		}
		truthy, err := functionBoolean(res)
		if err != nil {
			return nil, err
		}
		if truthy == true {
			if err := x.push(results, item); err != nil {
				return nil, err
			}
		}
	}
	return results, nil
}

// evaluateBinary evaluates a binary expression against the input data.
func (x *execution) evaluateBinary(expr *Object, input any, env *environment) (any, error) {
	lhs, err := x.evaluate(expr.Lookup("lhs").(*Object), input, env)
	if err != nil {
		return nil, err
	}
	op, _ := expr.Lookup("value").(string)

	// the right hand side is evaluated lazily to allow short-circuiting
	evalrhs := func() (any, error) {
		return x.evaluate(expr.Lookup("rhs").(*Object), input, env)
	}

	position := intValue(expr.Lookup("position"))
	fail := func(err error) error {
		if e := asError(err); e != nil {
			e.at(position).withToken(op)
		}
		return err
	}

	if op == "and" || op == "or" {
		result, err := evaluateBooleanExpression(lhs, evalrhs, op)
		if err != nil {
			return nil, fail(err)
		}
		return result, nil
	}

	rhs, err := evalrhs()
	if err != nil {
		return nil, err
	}

	var result any
	switch op {
	case "+", "-", "*", "/", "%":
		result, err = evaluateNumericExpression(lhs, rhs, op)
	case "=", "!=":
		result, err = evaluateEqualityExpression(lhs, rhs, op)
	case "<", "<=", ">", ">=":
		result, err = evaluateComparisonExpression(lhs, rhs, op)
	case "&":
		result, err = evaluateStringConcat(lhs, rhs)
	case "..":
		result, err = x.evaluateRangeExpression(lhs, rhs)
	case "in":
		result = evaluateIncludesExpression(lhs, rhs)
	}
	if err != nil {
		return nil, fail(err)
	}
	return result, nil
}

// evaluateUnary evaluates a unary expression against the input data.
func (x *execution) evaluateUnary(expr *Object, input any, env *environment) (any, error) {
	switch expr.Lookup("value") {
	case "-":
		result, err := x.evaluate(expr.Lookup("expression").(*Object), input, env)
		if err != nil {
			return nil, err
		}
		if result == nil {
			return nil, nil
		}
		numeric, err := isNumeric(result)
		if err != nil {
			return nil, err
		}
		if !numeric {
			return nil, newError("D1002").at(intValue(expr.Lookup("position"))).
				withToken(expr.Lookup("value")).withValue(result)
		}
		return -result.(float64), nil
	case "[":
		// array constructor - evaluate each item
		result := NewArray()
		for _, item := range expr.Lookup("expressions").(*Array).Items {
			node := item.(*Object)
			value, err := x.evaluate(node, input, env)
			if err != nil {
				return nil, err
			}
			if value == nil {
				continue
			}
			if node.Lookup("value") == "[" {
				result.Items = append(result.Items, value)
			} else {
				appended, err := x.functionAppend(result, value)
				if err != nil {
					return nil, err
				}
				result = appended.(*Array)
			}
		}
		if expr.Lookup("consarray") == true {
			result.cons = true
		}
		return result, nil
	case "{":
		// object constructor - apply grouping
		return x.evaluateGroupExpression(expr, input, env)
	}
	return nil, nil
}

// evaluateName looks up the name in the input data.
func (x *execution) evaluateName(expr *Object, input any) any {
	name, _ := expr.Lookup("value").(string)
	return x.functionLookup(input, name)
}

// evaluateWildcard returns the values of all the members of the input.
func (x *execution) evaluateWildcard(_ *Object, input any) any {
	results := x.createSequence()
	if arr, ok := input.(*Array); ok && arr.outerWrapper && len(arr.Items) > 0 {
		input = arr.Items[0]
	}
	// The members of an object, or the items of an array, which are the
	// keys that JavaScript enumerates for either kind of value.
	var values []any
	switch container := input.(type) {
	case *Object:
		for _, key := range container.Keys() {
			value, _ := container.Get(key)
			values = append(values, value)
		}
	case *Array:
		values = container.Items
	}
	for _, value := range values {
		if arr, ok := value.(*Array); ok {
			flattened := flatten(arr, nil)
			appended, err := x.functionAppend(results, flattened)
			if err != nil {
				return nil
			}
			if seq, ok := appended.(*Array); ok {
				results = seq
			}
		} else {
			results.Items = append(results.Items, value)
		}
	}
	return results
}

// flatten returns a flattened array.
func flatten(arg any, flattened *Array) *Array {
	if flattened == nil {
		flattened = NewArray()
	}
	if arr, ok := arg.(*Array); ok {
		for _, item := range arr.Items {
			flattened = flatten(item, flattened)
		}
	} else {
		flattened.Items = append(flattened.Items, arg)
	}
	return flattened
}

// evaluateDescendants returns all the descendants of the input.
func (x *execution) evaluateDescendants(_ *Object, input any) any {
	if input == nil {
		return nil
	}
	resultSequence := x.createSequence()
	recurseDescendants(input, resultSequence)
	if len(resultSequence.Items) == 1 {
		return resultSequence.Items[0]
	}
	return resultSequence
}

// recurseDescendants is the equivalent of //* in XPath.
func recurseDescendants(input any, results *Array) {
	arr, isArray := input.(*Array)
	if !isArray {
		results.Items = append(results.Items, input)
	}
	switch {
	case isArray:
		for _, member := range arr.Items {
			recurseDescendants(member, results)
		}
	default:
		if obj, ok := input.(*Object); ok {
			for _, key := range obj.Keys() {
				value, _ := obj.Get(key)
				recurseDescendants(value, results)
			}
		}
	}
}

func evaluateNumericExpression(lhs, rhs any, op string) (any, error) {
	if lhs != nil {
		numeric, err := isNumeric(lhs)
		if err != nil {
			return nil, err
		}
		if !numeric {
			return nil, newError("T2001").withValue(lhs)
		}
	}
	if rhs != nil {
		numeric, err := isNumeric(rhs)
		if err != nil {
			return nil, err
		}
		if !numeric {
			return nil, newError("T2002").withValue(rhs)
		}
	}
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is undefined
		return nil, nil
	}
	l := lhs.(float64)
	r := rhs.(float64)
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
	return nil, nil
}

func evaluateEqualityExpression(lhs, rhs any, op string) (any, error) {
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is false
		return false, nil
	}
	equal := deepEqual(lhs, rhs)
	if op == "!=" {
		return !equal, nil
	}
	return equal, nil
}

// isStringOrNumber reports whether a value is one of the two types that can
// be compared with the ordering operators.
func isStringOrNumber(value any) bool {
	switch value.(type) {
	case string, float64:
		return true
	}
	return false
}

func evaluateComparisonExpression(lhs, rhs any, op string) (any, error) {
	comparable := func(v any) bool {
		return v == nil || isStringOrNumber(v)
	}
	// if either side is not a comparable (string or numeric) value, then
	// throw an error
	if !comparable(lhs) || !comparable(rhs) {
		// the error reports the side that is not a string or a number,
		// which an undefined value is not either
		value := rhs
		if !isStringOrNumber(lhs) {
			value = lhs
		}
		return nil, newError("T2010").withValue(value)
	}
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is undefined
		return nil, nil
	}
	lstr, lIsString := lhs.(string)
	rstr, rIsString := rhs.(string)
	if lIsString != rIsString {
		// the values are not of the same type
		return nil, newError("T2009").withValue(lhs).withValue2(rhs)
	}
	if lIsString {
		switch op {
		case "<":
			return lstr < rstr, nil
		case "<=":
			return lstr <= rstr, nil
		case ">":
			return lstr > rstr, nil
		case ">=":
			return lstr >= rstr, nil
		}
		return nil, nil
	}
	lnum := lhs.(float64)
	rnum := rhs.(float64)
	switch op {
	case "<":
		return lnum < rnum, nil
	case "<=":
		return lnum <= rnum, nil
	case ">":
		return lnum > rnum, nil
	case ">=":
		return lnum >= rnum, nil
	}
	return nil, nil
}

// evaluateIncludesExpression is the inclusion operator, in.
func evaluateIncludesExpression(lhs, rhs any) any {
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is false
		return false
	}
	items := []any{rhs}
	if arr, ok := rhs.(*Array); ok {
		items = arr.Items
	}
	for _, item := range items {
		if strictEqual(item, lhs) {
			return true
		}
	}
	return false
}

// strictEqual compares two values as JavaScript's === operator does.
func strictEqual(lhs, rhs any) bool {
	switch l := lhs.(type) {
	case string:
		r, ok := rhs.(string)
		return ok && l == r
	case float64:
		r, ok := rhs.(float64)
		return ok && l == r
	case bool:
		r, ok := rhs.(bool)
		return ok && l == r
	case nullValue:
		_, ok := rhs.(nullValue)
		return ok
	default:
		return lhs == rhs
	}
}

func evaluateBooleanExpression(lhs any, evalrhs func() (any, error), op string) (any, error) {
	boolize := func(value any) (bool, error) {
		booled, err := functionBoolean(value)
		if err != nil {
			return false, err
		}
		result, ok := booled.(bool)
		return ok && result, nil
	}
	lBool, err := boolize(lhs)
	if err != nil {
		return nil, err
	}
	switch op {
	case "and":
		if !lBool {
			return false, nil
		}
		rhs, err := evalrhs()
		if err != nil {
			return nil, err
		}
		return boolize(rhs)
	case "or":
		if lBool {
			return true, nil
		}
		rhs, err := evalrhs()
		if err != nil {
			return nil, err
		}
		return boolize(rhs)
	}
	return nil, nil
}

func evaluateStringConcat(lhs, rhs any) (any, error) {
	lstr := ""
	rstr := ""
	if lhs != nil {
		value, err := functionString(lhs, false)
		if err != nil {
			return nil, err
		}
		lstr, _ = value.(string)
	}
	if rhs != nil {
		value, err := functionString(rhs, false)
		if err != nil {
			return nil, err
		}
		rstr, _ = value.(string)
	}
	return lstr + rstr, nil
}

type groupEntry struct {
	data      any
	exprIndex int
}

// evaluateGroupExpression evaluates a group expression against the input.
func (x *execution) evaluateGroupExpression(expr *Object, input any, env *environment) (any, error) {
	result := NewObject()
	groups := NewObject()
	inputArray, isArray := input.(*Array)
	reduce := isArray && inputArray.tupleStream
	if !isArray {
		inputArray = x.createSequence(input)
	}
	// if the array is empty, add an undefined entry to enable a literal JSON
	// object to be generated
	if len(inputArray.Items) == 0 && !reduce {
		inputArray.Items = append(inputArray.Items, nil)
	}

	pairs := expr.Lookup("lhs").(*Array)
	position := intValue(expr.Lookup("position"))

	for _, item := range inputArray.Items {
		itemEnv := env
		if reduce {
			itemEnv = createFrameFromTuple(env, item.(*Object))
		}
		for pairIndex, pairItem := range pairs.Items {
			pair := pairItem.(*Array)
			context := item
			if reduce {
				context = item.(*Object).Lookup("@")
			}
			key, err := x.evaluate(pair.Items[0].(*Object), context, itemEnv)
			if err != nil {
				return nil, err
			}
			if key == nil {
				continue
			}
			// the key has to be a string
			name, ok := key.(string)
			if !ok {
				return nil, newError("T1003").at(position).withValue(key)
			}
			// reject any attempts to set the internal JSONata flags
			if name == "_jsonata_lambda" || name == "_jsonata_function" {
				// this is a restriction of this implementation rather than
				// JSONata itself
				return nil, newError("D1013").at(position).withValue(name)
			}
			if existing, found := groups.Get(name); found {
				entry := existing.(*groupEntry)
				if entry.exprIndex != pairIndex {
					// this key has been generated by another expression in
					// this group - when multiple key expressions evaluate to
					// the same key, then error D1009 must be thrown
					return nil, newError("D1009").at(position).withValue(name)
				}
				// append it as an array
				appended, err := x.functionAppend(entry.data, item)
				if err != nil {
					return nil, err
				}
				entry.data = appended
			} else {
				groups.Set(name, &groupEntry{data: item, exprIndex: pairIndex})
			}
		}
	}

	// iterate over the groups to evaluate the 'value' expression
	for _, key := range groups.Keys() {
		value, _ := groups.Get(key)
		entry := value.(*groupEntry)
		context := entry.data
		groupEnv := env
		if reduce {
			tuple := x.reduceTupleStream(entry.data)
			context = tuple.Lookup("@")
			tuple.Delete("@")
			groupEnv = createFrameFromTuple(env, tuple)
		}
		pair := pairs.Items[entry.exprIndex].(*Array)
		evaluated, err := x.evaluate(pair.Items[1].(*Object), context, groupEnv)
		if err != nil {
			return nil, err
		}
		if evaluated != nil {
			result.Set(key, evaluated)
		}
	}

	return result, nil
}

func (x *execution) reduceTupleStream(tupleStream any) *Object {
	stream, ok := tupleStream.(*Array)
	if !ok {
		if obj, ok := tupleStream.(*Object); ok {
			return obj
		}
		return NewObject()
	}
	result := NewObject()
	if len(stream.Items) == 0 {
		return result
	}
	first := stream.Items[0].(*Object)
	for _, key := range first.Keys() {
		value, _ := first.Get(key)
		result.Set(key, value)
	}
	for _, item := range stream.Items[1:] {
		tuple := item.(*Object)
		for _, key := range tuple.Keys() {
			value, _ := tuple.Get(key)
			appended, err := x.functionAppend(result.Lookup(key), value)
			if err != nil {
				return result
			}
			result.Set(key, appended)
		}
	}
	return result
}

func (x *execution) evaluateRangeExpression(lhs, rhs any) (any, error) {
	if lhs != nil && !isInteger(lhs) {
		return nil, newError("T2003").withValue(lhs)
	}
	if rhs != nil && !isInteger(rhs) {
		return nil, newError("T2004").withValue(rhs)
	}
	if lhs == nil || rhs == nil {
		// if either side is undefined, the result is undefined
		return nil, nil
	}
	start := lhs.(float64)
	end := rhs.(float64)
	if start > end {
		// if the lhs is greater than the rhs, return undefined
		return nil, nil
	}
	// Limit the size of the array to ten million entries (1e7). This is an
	// implementation defined limit to protect against memory and performance
	// issues.
	size := end - start + 1
	if size > 1e7 {
		return nil, newError("D2014").withValue(size)
	}
	if max := x.maxSequence(); max > 0 && int(size) > max {
		return nil, newError("D2015").withValue(size)
	}
	result := &Array{Items: make([]any, 0, int(size)), sequence: true}
	for item := start; item <= end; item++ {
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func isInteger(v any) bool {
	n, ok := v.(float64)
	return ok && !math.IsNaN(n) && !math.IsInf(n, 0) && n == math.Trunc(n)
}

func (x *execution) evaluateBindExpression(expr *Object, input any, env *environment) (any, error) {
	// The RHS is the expression to evaluate.
	// The LHS is the name of the variable to bind to - should be a VARIABLE
	// token (enforced by the parser).
	value, err := x.evaluate(expr.Lookup("rhs").(*Object), input, env)
	if err != nil {
		return nil, err
	}
	name, _ := expr.Lookup("lhs").(*Object).Lookup("value").(string)
	env.bind(name, value)
	return value, nil
}

func (x *execution) evaluateCondition(expr *Object, input any, env *environment) (any, error) {
	condition, err := x.evaluate(expr.Lookup("condition").(*Object), input, env)
	if err != nil {
		return nil, err
	}
	truthy, err := functionBoolean(condition)
	if err != nil {
		return nil, err
	}
	if truthy == true {
		return x.evaluate(expr.Lookup("then").(*Object), input, env)
	}
	if expr.Has("else") {
		return x.evaluate(expr.Lookup("else").(*Object), input, env)
	}
	return nil, nil
}

func (x *execution) evaluateBlock(expr *Object, input any, env *environment) (any, error) {
	// create a new frame to limit the scope of variable assignments
	frame := createFrame(env)
	var result any
	var err error
	// invoke each expression in turn; only the result of the last one is
	// returned
	for _, item := range expr.Lookup("expressions").(*Array).Items {
		result, err = x.evaluate(item.(*Object), input, frame)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// evaluateRegex prepares a regular expression: the value of a regex literal
// is a function that matches a string.
func (x *execution) evaluateRegex(expr *Object) any {
	literal := expr.Lookup("value").(*regexLiteral)
	position := intValue(expr.Lookup("position"))
	var closure func(str string, fromIndex int) *Object
	closure = func(str string, fromIndex int) *Object {
		match := literal.regexp.Exec(str, fromIndex)
		if match == nil {
			return nil
		}
		result := NewObject()
		result.Set("match", match.Text)
		result.Set("start", float64(match.Start))
		result.Set("end", float64(match.End))
		groups := NewArray()
		groups.Items = append(groups.Items, match.Groups...)
		result.Set("groups", groups)
		lastIndex := match.End
		result.Set("next", &nativeFn{
			name:  "next",
			arity: 0,
			plain: true,
			impl: func(_ *callContext, _ []any) (any, error) {
				if lastIndex >= utf16Length(str) {
					return nil, nil
				}
				next := closure(str, lastIndex)
				if next == nil {
					return nil, nil
				}
				if next.Lookup("match") == "" {
					// matches zero length string; this will never progress
					return nil, newError("D1004").at(position).withValue(literal.source)
				}
				return next, nil
			},
		})
		return result
	}
	return &nativeFn{
		name:   "regex",
		arity:  2,
		plain:  true,
		params: []string{"str", "fromIndex"},
		impl: func(_ *callContext, args []any) (any, error) {
			str, _ := arg(args, 0).(string)
			fromIndex := 0
			if index, ok := arg(args, 1).(float64); ok {
				fromIndex = int(index)
			}
			result := closure(str, fromIndex)
			if result == nil {
				return nil, nil
			}
			return result, nil
		},
	}
}

func arg(args []any, index int) any {
	if index < len(args) {
		return args[index]
	}
	return nil
}

func evaluateVariable(expr *Object, input any, env *environment) any {
	name, _ := expr.Lookup("value").(string)
	// if the variable name is empty string, then it refers to context value
	if name == "" {
		if arr, ok := input.(*Array); ok && arr.outerWrapper {
			return arr.Items[0]
		}
		return input
	}
	return env.lookup(name)
}

// evaluateSortExpression implements the sort / order-by operator.
func (x *execution) evaluateSortExpression(expr *Object, input *Array, env *environment) (*Array, error) {
	isTupleSort := input.tupleStream
	terms := expr.Lookup("terms").(*Array)
	position := intValue(expr.Lookup("position"))

	comparator := func(a, b any) (bool, error) {
		// expr.terms is an array of order-by in priority order
		comp := 0
		for _, item := range terms.Items {
			if comp != 0 {
				break
			}
			term := item.(*Object)
			expression := term.Lookup("expression").(*Object)
			evaluateTerm := func(value any) (any, error) {
				context := value
				termEnv := env
				if isTupleSort {
					tuple := value.(*Object)
					context = tuple.Lookup("@")
					termEnv = createFrameFromTuple(env, tuple)
				}
				return x.evaluate(expression, context, termEnv)
			}
			aa, err := evaluateTerm(a)
			if err != nil {
				return false, err
			}
			bb, err := evaluateTerm(b)
			if err != nil {
				return false, err
			}
			// undefined should be last in sort order
			if aa == nil {
				if bb != nil {
					comp = 1
				}
				continue
			}
			if bb == nil {
				comp = -1
				continue
			}
			// if aa or bb are not string or numeric values, then throw an error
			sortable := func(v any) bool {
				switch v.(type) {
				case string, float64:
					return true
				}
				return false
			}
			if !sortable(aa) || !sortable(bb) {
				value := bb
				if !sortable(aa) {
					value = aa
				}
				return false, newError("T2008").at(position).withValue(value)
			}
			_, aIsString := aa.(string)
			_, bIsString := bb.(string)
			if aIsString != bIsString {
				return false, newError("T2007").at(position).withValue(aa).withValue2(bb)
			}
			switch {
			case strictEqual(aa, bb):
				// both the same - move on to the next term
				continue
			case lessThan(aa, bb):
				comp = -1
			default:
				comp = 1
			}
			if term.Lookup("descending") == true {
				comp = -comp
			}
		}
		// only swap a & b if comp equals 1
		return comp == 1, nil
	}

	return sortItems(input, comparator)
}

func lessThan(a, b any) bool {
	if as, ok := a.(string); ok {
		bs, _ := b.(string)
		return as < bs
	}
	an, _ := a.(float64)
	bn, _ := b.(float64)
	return an < bn
}

// evaluateTransformExpression creates a transformer function.
func (x *execution) evaluateTransformExpression(expr *Object, env *environment) any {
	position := intValue(expr.Lookup("position"))
	transformer := func(ctx *callContext, args []any) (any, error) {
		obj := arg(args, 0)
		// undefined inputs always return undefined
		if obj == nil {
			return nil, nil
		}
		// this function returns a copy of obj with changes specified by the
		// pattern/operation
		cloneFunction := env.lookup("clone")
		if !isFunction(cloneFunction) {
			return nil, newError("T2013").at(position)
		}
		result, err := x.apply(cloneFunction, []any{obj}, Null, env)
		if err != nil {
			return nil, err
		}
		matches, err := x.evaluate(expr.Lookup("pattern").(*Object), result, env)
		if err != nil {
			return nil, err
		}
		if matches != nil {
			items, ok := matches.(*Array)
			if !ok {
				items = NewArray(matches)
			}
			for _, item := range items.Items {
				match := item
				// evaluate the update value for each match
				update, err := x.evaluate(expr.Lookup("update").(*Object), match, env)
				if err != nil {
					return nil, err
				}
				if update != nil {
					updateObj, ok := update.(*Object)
					if !ok {
						return nil, newError("T2011").
							at(intValue(expr.Lookup("update").(*Object).Lookup("position"))).
							withValue(update)
					}
					// merge the update
					if matchObj, ok := match.(*Object); ok {
						for _, key := range updateObj.Keys() {
							value, _ := updateObj.Get(key)
							matchObj.Set(key, value)
						}
					}
				}
				// delete, if specified, must be an array of strings (or a
				// single string)
				if expr.Has("delete") {
					deleteExpr := expr.Lookup("delete").(*Object)
					deletions, err := x.evaluate(deleteExpr, match, env)
					if err != nil {
						return nil, err
					}
					if deletions != nil {
						value := deletions
						items, ok := deletions.(*Array)
						if !ok {
							items = NewArray(deletions)
						}
						if !isArrayOfStrings(items) {
							return nil, newError("T2012").
								at(intValue(deleteExpr.Lookup("position"))).withValue(value)
						}
						if matchObj, ok := match.(*Object); ok {
							for _, name := range items.Items {
								matchObj.Delete(name.(string))
							}
						}
					}
				}
			}
		}
		return result, nil
	}
	fn := &nativeFn{name: "transform", arity: 1, params: []string{"obj"}, impl: transformer}
	fn.signature, _ = parseSignature("<(oa):o>")
	return fn
}

// chainSource is the function used to chain two functions together with the
// ~> operator.
const chainSource = "function($f, $g) { function($x){ $g($f($x)) } }"

// evaluateApplyExpression applies the function on the right hand side using
// the value of the left hand side as its first argument.
func (x *execution) evaluateApplyExpression(expr *Object, input any, env *environment) (any, error) {
	lhs, err := x.evaluate(expr.Lookup("lhs").(*Object), input, env)
	if err != nil {
		return nil, err
	}
	rhs := expr.Lookup("rhs").(*Object)
	if nodeType(rhs) == "function" {
		// this is a function invocation; invoke it with the lhs expression
		// as the first argument
		return x.evaluateFunction(rhs, input, env, &applyTo{context: lhs})
	}
	fn, err := x.evaluate(rhs, input, env)
	if err != nil {
		return nil, err
	}
	if !isFunction(fn) {
		return nil, newError("T2006").at(intValue(expr.Lookup("position"))).withValue(fn)
	}
	if isFunction(lhs) {
		// this is function chaining (func1 ~> func2)
		chainAST, err := parse(chainSource, false, x.engine)
		if err != nil {
			return nil, err
		}
		chain, err := x.evaluate(chainAST, nil, env)
		if err != nil {
			return nil, err
		}
		return x.apply(chain, []any{lhs, fn}, Null, env)
	}
	return x.apply(fn, []any{lhs}, Null, env)
}

type applyTo struct {
	context any
}

// evaluateFunction evaluates a function invocation against the input data.
func (x *execution) evaluateFunction(expr *Object, input any, env *environment, applyto *applyTo) (any, error) {
	// Create the procedure. We can't assume that expr.procedure is a lambda
	// type directly: it could be an expression that evaluates to a function
	// (e.g. a variable reference or a parenthesised expression), so evaluate
	// it generically first, then check that it is a function.
	procedureNode := expr.Lookup("procedure").(*Object)
	proc, err := x.evaluate(procedureNode, input, env)
	if err != nil {
		return nil, err
	}

	position := intValue(expr.Lookup("position"))
	var procName any
	if nodeType(procedureNode) == "path" {
		procName = procedureNode.Lookup("steps").(*Array).Items[0].(*Object).Lookup("value")
	} else {
		procName = procedureNode.Lookup("value")
	}

	if proc == nil && nodeType(procedureNode) == "path" {
		name, _ := procName.(string)
		if jsTruthy(env.lookup(name)) {
			// help the user out here if they simply forgot the leading $
			return nil, newError("T1005").at(position).withToken(procName)
		}
	}

	var evaluatedArgs []any
	if applyto != nil {
		evaluatedArgs = append(evaluatedArgs, applyto.context)
	}
	// eager evaluation - evaluate the arguments
	for _, item := range expr.Lookup("arguments").(*Array).Items {
		value, err := x.evaluate(item.(*Object), input, env)
		if err != nil {
			return nil, err
		}
		if isFunction(value) {
			// wrap this in a closure
			wrapped := value
			closure := &nativeFn{
				name:  "closure",
				arity: arity(value),
				plain: true,
				impl: func(_ *callContext, params []any) (any, error) {
					return x.apply(wrapped, params, Null, env)
				},
			}
			evaluatedArgs = append(evaluatedArgs, closure)
		} else {
			evaluatedArgs = append(evaluatedArgs, value)
		}
	}
	// apply the procedure
	setCallSite(proc, procName, position)
	result, err := x.apply(proc, evaluatedArgs, input, env)
	if err != nil {
		if e := asError(err); e != nil {
			e.atIfUnset(position)
			e.withTokenIfUnset(procName)
		}
		return nil, err
	}
	return result, nil
}

// setCallSite records the name and position of a call on the function value,
// so that errors raised by the function can report where it was called. Only
// the function objects of the language carry a call site; the plain function
// values that the evaluator creates internally do not.
func setCallSite(proc any, token any, position int) {
	switch fn := proc.(type) {
	case *lambda:
		fn.token = token
		fn.position = position
	case *nativeFn:
		if !fn.plain {
			fn.token = token
			fn.position = position
		}
	}
}

// setCallPosition records only the position of a call.
func setCallPosition(proc any, position int) {
	switch fn := proc.(type) {
	case *lambda:
		fn.position = position
	case *nativeFn:
		if !fn.plain {
			fn.position = position
		}
	}
}

func callSite(proc any) (token any, position int, ok bool) {
	switch fn := proc.(type) {
	case *lambda:
		return fn.token, fn.position, true
	case *nativeFn:
		if fn.plain {
			return nil, 0, false
		}
		return fn.token, fn.position, true
	}
	return nil, 0, false
}

// apply invokes a function, unwinding any tail calls it makes.
func (x *execution) apply(proc any, args []any, input any, env *environment) (any, error) {
	result, err := x.applyInner(proc, args, input, env)
	if err != nil {
		return nil, err
	}
	for {
		fn, ok := result.(*lambda)
		if !ok || !fn.thunk {
			break
		}
		// trampoline loop - this gets invoked as a result of tail-call
		// optimization. The function returned a tail-call thunk: unpack it,
		// evaluate its arguments, and apply the tail call.
		body := fn.body.(*Object)
		procedureNode := body.Lookup("procedure").(*Object)
		next, err := x.evaluate(procedureNode, fn.input, fn.environment)
		if err != nil {
			return nil, err
		}
		if nodeType(procedureNode) == "variable" {
			setCallSite(next, procedureNode.Lookup("value"), intValue(procedureNode.Lookup("position")))
		} else {
			setCallPosition(next, intValue(procedureNode.Lookup("position")))
		}
		var evaluatedArgs []any
		for _, item := range body.Lookup("arguments").(*Array).Items {
			value, err := x.evaluate(item.(*Object), fn.input, fn.environment)
			if err != nil {
				return nil, err
			}
			evaluatedArgs = append(evaluatedArgs, value)
		}
		result, err = x.applyInner(next, evaluatedArgs, input, env)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// applyInner invokes a function with the given arguments.
func (x *execution) applyInner(proc any, args []any, input any, env *environment) (any, error) {
	result, err := x.applyInnerUnchecked(proc, args, input, env)
	if err != nil {
		if e := asError(err); e != nil {
			if token, position, ok := callSite(proc); ok {
				e.withTokenIfUnset(token)
				if position != 0 {
					e.at(position)
				}
			}
		}
		return nil, err
	}
	return result, nil
}

func (x *execution) applyInnerUnchecked(proc any, args []any, input any, env *environment) (any, error) {
	validatedArgs := args
	switch fn := proc.(type) {
	case *lambda:
		if fn.signature != nil {
			var err error
			validatedArgs, err = fn.signature.validate(args, input)
			if err != nil {
				return nil, err
			}
		}
		return x.applyProcedure(fn, validatedArgs)
	case *nativeFn:
		if fn.signature != nil {
			var err error
			validatedArgs, err = fn.signature.validate(args, input)
			if err != nil {
				return nil, err
			}
		}
		ctx := &callContext{exec: x, env: env, input: input}
		return fn.impl(ctx, validatedArgs)
	default:
		return nil, newError("T1006")
	}
}

// applyProcedure invokes a lambda with the given arguments.
func (x *execution) applyProcedure(proc *lambda, args []any) (any, error) {
	env := createFrame(proc.environment)
	for index, param := range proc.arguments {
		name, _ := param.Lookup("value").(string)
		env.bind(name, arg(args, index))
	}
	if native, ok := proc.body.(*nativeFn); ok {
		// this is a lambda that wraps a native function - generated by
		// partially applying a native
		return x.applyNativeFunction(native, env)
	}
	return x.evaluate(proc.body.(*Object), proc.input, env)
}

// partialApplyProcedure binds the supplied parameters of a lambda and
// returns a function that takes the remaining (?) parameters.
func partialApplyProcedure(proc *lambda, args []any, env *environment) *lambda {
	enclosing := proc.environment
	if enclosing == nil {
		enclosing = env
	}
	frame := createFrame(enclosing)
	var unboundArgs []*Object
	for index, param := range proc.arguments {
		value := arg(args, index)
		if node, ok := value.(*Object); ok && nodeType(node) == "operator" && node.Lookup("value") == "?" {
			unboundArgs = append(unboundArgs, param)
		} else {
			name, _ := param.Lookup("value").(string)
			frame.bind(name, value)
		}
	}
	return &lambda{
		input:       proc.input,
		environment: frame,
		arguments:   unboundArgs,
		body:        proc.body,
	}
}

// partialApplyNativeFunction creates a lambda function that wraps and
// invokes a native function.
func (x *execution) partialApplyNativeFunction(native *nativeFn, args []any, env *environment) (any, error) {
	// Get the list of declared arguments from the native function and build
	// a lambda around it.
	sigArgs := make([]string, 0, len(native.params))
	for _, param := range native.params {
		sigArgs = append(sigArgs, "$"+param)
	}
	body := "function(" + joinStrings(sigArgs, ", ") + "){ _ }"
	bodyAST, err := parse(body, false, x.engine)
	if err != nil {
		return nil, err
	}
	var params []*Object
	for _, item := range bodyAST.Lookup("arguments").(*Array).Items {
		params = append(params, item.(*Object))
	}
	proc := &lambda{arguments: params, body: native}
	return partialApplyProcedure(proc, args, env), nil
}

// applyNativeFunction invokes a native function, taking its arguments from
// the environment.
func (x *execution) applyNativeFunction(native *nativeFn, env *environment) (any, error) {
	args := make([]any, 0, len(native.params))
	for _, param := range native.params {
		args = append(args, env.lookup(param))
	}
	ctx := &callContext{exec: x, env: env}
	return native.impl(ctx, args)
}

func joinStrings(parts []string, sep string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += sep
		}
		result += part
	}
	return result
}

// evaluateLambda makes a closure for a lambda definition.
func evaluateLambda(expr *Object, input any, env *environment) any {
	var args []*Object
	if list, ok := expr.Lookup("arguments").(*Array); ok {
		for _, item := range list.Items {
			args = append(args, item.(*Object))
		}
	}
	sig, _ := expr.Lookup("signature").(*signature)
	procedure := &lambda{
		input:       input,
		environment: env,
		arguments:   args,
		signature:   sig,
		body:        expr.Lookup("body"),
	}
	if expr.Lookup("thunk") == true {
		procedure.thunk = true
	}
	return procedure
}

// evaluatePartialApplication evaluates a partial function application.
func (x *execution) evaluatePartialApplication(expr *Object, input any, env *environment) (any, error) {
	// evaluate the arguments
	var evaluatedArgs []any
	for _, item := range expr.Lookup("arguments").(*Array).Items {
		argNode := item.(*Object)
		if nodeType(argNode) == "operator" && argNode.Lookup("value") == "?" {
			evaluatedArgs = append(evaluatedArgs, argNode)
			continue
		}
		value, err := x.evaluate(argNode, input, env)
		if err != nil {
			return nil, err
		}
		evaluatedArgs = append(evaluatedArgs, value)
	}
	// look up the procedure
	procedureNode := expr.Lookup("procedure").(*Object)
	proc, err := x.evaluate(procedureNode, input, env)
	if err != nil {
		return nil, err
	}
	position := intValue(expr.Lookup("position"))
	var procName any
	if nodeType(procedureNode) == "path" {
		procName = procedureNode.Lookup("steps").(*Array).Items[0].(*Object).Lookup("value")
	} else {
		procName = procedureNode.Lookup("value")
	}
	if proc == nil && nodeType(procedureNode) == "path" {
		name, _ := procName.(string)
		if jsTruthy(env.lookup(name)) {
			// help the user out here if they simply forgot the leading $
			return nil, newError("T1007").at(position).withToken(procName)
		}
	}
	switch fn := proc.(type) {
	case *lambda:
		return partialApplyProcedure(fn, evaluatedArgs, env), nil
	case *nativeFn:
		return x.partialApplyNativeFunction(fn, evaluatedArgs, env)
	default:
		return nil, newError("T1008").at(position).withToken(procName)
	}
}

// lambda is a function defined by an expression.
type lambda struct {
	input       any
	environment *environment
	arguments   []*Object
	signature   *signature
	body        any
	thunk       bool
	token       any
	position    int
}

// Arity reports the number of arguments the lambda declares.
func (l *lambda) Arity() int { return len(l.arguments) }

// callContext is passed to the implementation of a function written in Go.
type callContext struct {
	exec  *execution
	env   *environment
	input any
}

// nativeFn is a function implemented in Go. It stands both for the built-in
// functions of the language and for the plain function values that the
// evaluator creates, which carry no call site.
type nativeFn struct {
	name      string
	params    []string
	arity     int
	signature *signature
	impl      func(ctx *callContext, args []any) (any, error)
	plain     bool
	token     any
	position  int
}

// Arity reports the number of arguments the function declares.
func (f *nativeFn) Arity() int { return f.arity }

// jsTruthy reports whether a value is truthy in the JavaScript sense, which
// is how the reference implementation tests a few values.
func jsTruthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case nullValue:
		return false
	case bool:
		return v
	case float64:
		return v != 0 && !math.IsNaN(v)
	case string:
		return v != ""
	default:
		return true
	}
}
