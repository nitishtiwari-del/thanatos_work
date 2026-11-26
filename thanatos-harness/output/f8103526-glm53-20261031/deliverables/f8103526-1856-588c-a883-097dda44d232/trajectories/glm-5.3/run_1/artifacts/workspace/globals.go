package nunjucks

// builtinGlobals returns the global functions of the original: range, cycler
// and joiner.
func builtinGlobals() map[string]Value {
	globals := map[string]Value{}

	globals["range"] = newFunc("range", func(args []Value) (Value, *jsError) {
		start := 0.0
		stop := 0.0
		step := 1.0
		if len(args) == 0 || isUndefined(args[0]) {
			return &Arr{}, nil
		}
		if len(args) == 1 {
			stop = toNumeric(args[0])
		} else {
			start = toNumeric(args[0])
			stop = toNumeric(args[1])
			if len(args) > 2 && !isUndefined(args[2]) {
				step = toNumeric(args[2])
			}
			if step == 0 {
				step = 1
			}
		}
		arr := &Arr{}
		if step > 0 {
			for i := start; i < stop; i += step {
				arr.Items = append(arr.Items, Num(i))
			}
		} else {
			for i := start; i > stop; i += step {
				arr.Items = append(arr.Items, Num(i))
			}
		}
		return arr, nil
	})

	globals["cycler"] = newFunc("cycler", func(args []Value) (Value, *jsError) {
		return newCycler(args), nil
	})

	globals["joiner"] = newFunc("joiner", func(args []Value) (Value, *jsError) {
		sep := ","
		if len(args) > 0 && !isUndefined(args[0]) {
			sep = toString(args[0])
		}
		first := true
		return newFunc("joiner", func(args []Value) (Value, *jsError) {
			if first {
				first = false
				return Str(""), nil
			}
			return Str(sep), nil
		}), nil
	})

	return globals
}

// newCycler builds a cycler object, whose next and reset methods mutate the
// current value the templates read.
func newCycler(items []Value) Value {
	state := &cyclerState{items: items, index: -1, current: Null{}}
	obj := NewObj()
	obj.Set("current", Null{})
	obj.Set("next", newFunc("next", func(args []Value) (Value, *jsError) {
		state.index++
		if state.index >= len(items) {
			state.index = 0
		}
		if state.index < len(items) {
			state.current = items[state.index]
		}
		obj.Set("current", state.current)
		return state.current, nil
	}))
	obj.Set("reset", newFunc("reset", func(args []Value) (Value, *jsError) {
		state.index = -1
		state.current = Null{}
		obj.Set("current", Null{})
		return Undefined{}, nil
	}))
	return obj
}

// cyclerState holds the mutable state of a cycler.
type cyclerState struct {
	items   []Value
	index   int
	current Value
}
