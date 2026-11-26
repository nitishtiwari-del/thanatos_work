package jsonata

// This file implements the higher order functions and the functions that work
// on the structure of objects and arrays.

// hofFuncArgs builds the argument list that the higher order functions pass to
// their function argument: the value always, the position and the whole
// structure only if the function can take them.
func hofFuncArgs(fn Value, arg1, arg2, arg3 Value) []Value {
	args := []Value{arg1}
	length := getFunctionArity(fn)
	if length >= 2 {
		args = append(args, arg2)
	}
	if length >= 3 {
		args = append(args, arg3)
	}
	return args
}

// fnMap implements $map.
func fnMap(focus *Focus, args []Value) (Value, *Error) {
	arr := args[0]
	if arr == nil {
		return nil, nil
	}
	result := focus.createSequence()
	items := arr.(*Sequence).Items
	for i, item := range items {
		res, err := applyFunction(focus.Env, args[1], hofFuncArgs(args[1], item, float64(i), arr), nil)
		if err != nil {
			return nil, err
		}
		if res != nil {
			result.Items = append(result.Items, res)
		}
	}
	return result, nil
}

// fnFilter implements $filter.
func fnFilter(focus *Focus, args []Value) (Value, *Error) {
	arr := args[0]
	if arr == nil {
		return nil, nil
	}
	result := focus.createSequence()
	items := arr.(*Sequence).Items
	for i, entry := range items {
		res, err := applyFunction(focus.Env, args[1], hofFuncArgs(args[1], entry, float64(i), arr), nil)
		if err != nil {
			return nil, err
		}
		if b := booleanValue(res); b != nil && b.(bool) {
			result.Items = append(result.Items, entry)
		}
	}
	return result, nil
}

// fnSingle implements $single.
func fnSingle(focus *Focus, args []Value) (Value, *Error) {
	arr := args[0]
	if arr == nil {
		return nil, nil
	}
	hasFoundMatch := false
	var result Value
	items := arr.(*Sequence).Items
	for i, entry := range items {
		positiveResult := true
		if args[1] != nil {
			res, err := applyFunction(focus.Env, args[1], hofFuncArgs(args[1], entry, float64(i), arr), nil)
			if err != nil {
				return nil, err
			}
			b := booleanValue(res)
			positiveResult = b != nil && b.(bool)
		}
		if positiveResult {
			if !hasFoundMatch {
				result = entry
				hasFoundMatch = true
			} else {
				return nil, newError("D3138").withIndex(i)
			}
		}
	}
	if !hasFoundMatch {
		return nil, newError("D3139")
	}
	return result, nil
}

// fnZip implements $zip.
func fnZip(focus *Focus, args []Value) (Value, *Error) {
	result := &Sequence{}
	length := -1
	for _, arg := range args {
		l := 0
		if seq, ok := arg.(*Sequence); ok {
			l = len(seq.Items)
		}
		if length == -1 || l < length {
			length = l
		}
	}
	if length <= 0 {
		return result, nil
	}
	for i := 0; i < length; i++ {
		tuple := &Sequence{}
		for _, arg := range args {
			tuple.Items = append(tuple.Items, arg.(*Sequence).Items[i])
		}
		result.Items = append(result.Items, tuple)
	}
	return result, nil
}

// fnFoldLeft implements $reduce.
func fnFoldLeft(focus *Focus, args []Value) (Value, *Error) {
	sequence := args[0]
	if sequence == nil {
		return nil, nil
	}
	fn := args[1]
	arity := getFunctionArity(fn)
	if arity < 2 {
		return nil, newError("D3050").withIndex(1)
	}
	items := sequence.(*Sequence).Items
	var result Value
	index := 0
	if args[2] == nil && len(items) > 0 {
		result = items[0]
		index = 1
	} else {
		result = args[2]
	}
	for index < len(items) {
		callArgs := []Value{result, items[index]}
		if arity >= 3 {
			callArgs = append(callArgs, float64(index))
		}
		if arity >= 4 {
			callArgs = append(callArgs, sequence)
		}
		var err *Error
		result, err = applyFunction(focus.Env, fn, callArgs, nil)
		if err != nil {
			return nil, err
		}
		index++
	}
	return result, nil
}

// fnSift implements $sift.
func fnSift(focus *Focus, args []Value) (Value, *Error) {
	result := NewObject()
	obj, _ := args[0].(*Object)
	if obj != nil {
		for _, key := range obj.Keys() {
			entry, _ := obj.Get(key)
			var res Value
			var err *Error
			if args[1] != nil {
				res, err = applyFunction(focus.Env, args[1], hofFuncArgs(args[1], entry, key, args[0]), nil)
				if err != nil {
					return nil, err
				}
			}
			if b := booleanValue(res); b != nil && b.(bool) {
				result.Set(key, entry)
			}
		}
	}
	if result.Len() == 0 {
		return nil, nil
	}
	return result, nil
}

// fnEach implements $each.
func fnEach(focus *Focus, args []Value) (Value, *Error) {
	result := focus.createSequence()
	obj, _ := args[0].(*Object)
	if obj != nil {
		for _, key := range obj.Keys() {
			entry, _ := obj.Get(key)
			val, err := applyFunction(focus.Env, args[1], hofFuncArgs(args[1], entry, key, args[0]), nil)
			if err != nil {
				return nil, err
			}
			if val != nil {
				result.Items = append(result.Items, val)
			}
		}
	}
	return result, nil
}

// fnKeys implements $keys.
func fnKeys(focus *Focus, args []Value) (Value, *Error) {
	result := focus.createSequence()
	arg := args[0]
	switch v := arg.(type) {
	case *Sequence:
		merged := NewObject()
		for _, item := range v.Items {
			keys, err := fnKeys(focus, []Value{item})
			if err != nil {
				return nil, err
			}
			for _, key := range keys.(*Sequence).Items {
				merged.Set(key.(string), true)
			}
		}
		return fnKeys(focus, []Value{merged})
	case *Object:
		for _, key := range v.Keys() {
			result.Items = append(result.Items, key)
		}
	}
	return result, nil
}

// fnLookup implements $lookup.
func fnLookup(focus *Focus, args []Value) (Value, *Error) {
	input := args[0]
	key := argString(args[1])
	switch v := input.(type) {
	case *Sequence:
		result := focus.createSequence()
		for _, item := range v.Items {
			res, err := fnLookup(focus, []Value{item, key})
			if err != nil {
				return nil, err
			}
			if res != nil {
				if seq, ok := res.(*Sequence); ok {
					result.Items = append(result.Items, seq.Items...)
				} else {
					result.Items = append(result.Items, res)
				}
			}
		}
		return result, nil
	case *Object:
		if value, ok := v.Get(key); ok {
			return value, nil
		}
	}
	return nil, nil
}

// fnAppend implements $append.
func fnAppend(focus *Focus, args []Value) (Value, *Error) {
	arg1 := args[0]
	arg2 := args[1]
	if arg1 == nil {
		return arg2, nil
	}
	if arg2 == nil {
		return arg1, nil
	}
	var seq1 *Sequence
	if s, ok := arg1.(*Sequence); ok {
		seq1 = s
	} else {
		seq1 = focus.createSequence(arg1)
	}
	var seq2 *Sequence
	if s, ok := arg2.(*Sequence); ok {
		seq2 = s
	} else {
		seq2 = &Sequence{Items: []Value{arg2}}
	}
	size := len(seq1.Items) + len(seq2.Items)
	if err := focus.Env.base.sequenceLimit(len(seq1.Items), len(seq2.Items)); err != nil {
		return nil, err
	}
	_ = size
	items := make([]Value, 0, size)
	items = append(items, seq1.Items...)
	items = append(items, seq2.Items...)
	return &Sequence{Items: items}, nil
}

// fnExists implements $exists.
func fnExists(focus *Focus, args []Value) (Value, *Error) {
	return args[0] != nil, nil
}

// fnSpread implements $spread.
func fnSpread(focus *Focus, args []Value) (Value, *Error) {
	result := focus.createSequence()
	switch v := args[0].(type) {
	case *Sequence:
		for _, item := range v.Items {
			spread, err := fnSpread(focus, []Value{item})
			if err != nil {
				return nil, err
			}
			appended, err := fnAppend(focus, []Value{result, spread})
			if err != nil {
				return nil, err
			}
			result = appended.(*Sequence)
		}
	case *Object:
		for _, key := range v.Keys() {
			value, _ := v.Get(key)
			obj := NewObject()
			obj.Set(key, value)
			result.Items = append(result.Items, obj)
		}
	default:
		return args[0], nil
	}
	return result, nil
}

// fnMerge implements $merge.
func fnMerge(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	result := NewObject()
	for _, item := range args[0].(*Sequence).Items {
		obj, _ := item.(*Object)
		if obj != nil {
			for _, prop := range obj.Keys() {
				value, _ := obj.Get(prop)
				result.Set(prop, value)
			}
		}
	}
	return result, nil
}

// fnReverse implements $reverse.
func fnReverse(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	seq := args[0].(*Sequence)
	if len(seq.Items) <= 1 {
		return seq, nil
	}
	items := make([]Value, len(seq.Items))
	for i, item := range seq.Items {
		items[len(seq.Items)-i-1] = item
	}
	return &Sequence{Items: items, Sequence: seq.Sequence, Cons: seq.Cons,
		OuterWrapper: seq.OuterWrapper, TupleStream: seq.TupleStream, KeepSingleton: seq.KeepSingleton}, nil
}

// fnError implements $error.
func fnError(focus *Focus, args []Value) (Value, *Error) {
	message := "$error() function evaluated"
	if args[0] != nil {
		message = argString(args[0])
	}
	return nil, newError("D3137").withMessage(message)
}

// fnAssert implements $assert.
func fnAssert(focus *Focus, args []Value) (Value, *Error) {
	if b := booleanValue(args[0]); b == nil || !b.(bool) {
		message := "$assert() statement failed"
		if len(args) > 1 && args[1] != nil {
			message = argString(args[1])
		}
		return nil, newError("D3141").withMessage(message)
	}
	return nil, nil
}

// fnSort implements $sort, and the merge sort that the order-by operator uses.
func fnSort(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	arr := args[0].(*Sequence)
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	if len(args) == 1 || args[1] == nil {
		if !isArrayOfNumbers(arr) && !isArrayOfStrings(arr) {
			return nil, newError("D3070").withIndex(1)
		}
		items, err := msort(arr.Items, defaultComparator)
		if err != nil {
			return nil, err
		}
		return &Sequence{Items: items}, nil
	}
	comparator := args[1]
	items, err := msort(arr.Items, func(a, b Value) (bool, *Error) {
		res, err := applyFunction(focus.Env, comparator, []Value{a, b}, nil)
		if err != nil {
			return false, err
		}
		return booleanTrue(res), nil
	})
	if err != nil {
		return nil, err
	}
	return &Sequence{Items: items}, nil
}

// defaultComparator orders numbers and strings ascending.
func defaultComparator(a, b Value) (bool, *Error) {
	return valueGreaterThan(a, b), nil
}

// booleanTrue reports whether a value is the boolean true.
func booleanTrue(v Value) bool {
	b, ok := v.(bool)
	return ok && b
}

// valueGreaterThan compares two values of the same type as JavaScript's >
// operator does.
func valueGreaterThan(a, b Value) bool {
	switch l := a.(type) {
	case float64:
		if r, ok := b.(float64); ok {
			return l > r
		}
	case string:
		if r, ok := b.(string); ok {
			return l > r
		}
	}
	return false
}

// msort implements the reference implementation's stable merge sort.  The
// comparator reports whether its first argument should come after its second.
func msort(items []Value, comp func(a, b Value) (bool, *Error)) ([]Value, *Error) {
	if len(items) <= 1 {
		return items, nil
	}
	middle := len(items) / 2
	left, err := msort(items[:middle], comp)
	if err != nil {
		return nil, err
	}
	right, err := msort(items[middle:], comp)
	if err != nil {
		return nil, err
	}
	var merged []Value
	i, j := 0, 0
	for i < len(left) || j < len(right) {
		if i >= len(left) {
			merged = append(merged, right[j])
			j++
			continue
		}
		if j >= len(right) {
			merged = append(merged, left[i])
			i++
			continue
		}
		greater, err := comp(left[i], right[j])
		if err != nil {
			return nil, err
		}
		if greater {
			// the comparator returned true - swap left and right
			merged = append(merged, right[j])
			j++
		} else {
			merged = append(merged, left[i])
			i++
		}
	}
	return merged, nil
}

// fnShuffle implements $shuffle.
func fnShuffle(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	arr := args[0].(*Sequence)
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	result := make([]Value, len(arr.Items))
	for i := 0; i < len(arr.Items); i++ {
		j := randomInt(i + 1)
		if i != j {
			result[i] = result[j]
		}
		result[j] = arr.Items[i]
	}
	return &Sequence{Items: result}, nil
}

// fnDistinct implements $distinct.
func fnDistinct(focus *Focus, args []Value) (Value, *Error) {
	arr := args[0]
	if arr == nil {
		return nil, nil
	}
	seq, ok := arr.(*Sequence)
	if !ok || len(seq.Items) <= 1 {
		return arr, nil
	}
	var results *Sequence
	if IsSequence(arr) {
		results = focus.createSequence()
	} else {
		results = &Sequence{}
	}
	for _, value := range seq.Items {
		includes := false
		for _, existing := range results.Items {
			if isDeepEqual(value, existing) {
				includes = true
				break
			}
		}
		if !includes {
			results.Items = append(results.Items, value)
		}
	}
	return results, nil
}
