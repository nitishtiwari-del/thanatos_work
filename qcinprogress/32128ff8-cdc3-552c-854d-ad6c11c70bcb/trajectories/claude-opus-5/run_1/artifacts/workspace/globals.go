package jinja

func installBuiltins(e *Environment) {
	installFilters(e)
	installTests(e)
	e.AddGlobal("range", &typeVal{name: "range", qualname: "range", fn: builtinRange})
	e.AddGlobal("dict", &typeVal{name: "dict", qualname: "dict", fn: builtinDict})
	e.AddGlobal("cycler", &typeVal{name: "Cycler", qualname: "jinja2.utils.Cycler", fn: builtinCycler})
	e.AddGlobal("joiner", &typeVal{name: "Joiner", qualname: "jinja2.utils.Joiner", fn: builtinJoiner})
	e.AddGlobal("namespace", &typeVal{name: "Namespace", qualname: "jinja2.utils.Namespace", fn: builtinNamespace})
}

func builtinRange(args []Value, kwargs *Dict) (Value, error) {
	if kwargs != nil && kwargs.Len() > 0 {
		return nil, typeErrorf("range() takes no keyword arguments")
	}
	if len(args) == 0 {
		return nil, typeErrorf("range expected at least 1 argument, got 0")
	}
	if len(args) > 3 {
		return nil, typeErrorf("range expected at most 3 arguments, got %d", len(args))
	}
	nums := make([]int64, 0, 3)
	for _, a := range args {
		switch t := a.(type) {
		case boolVal:
			if t {
				nums = append(nums, 1)
			} else {
				nums = append(nums, 0)
			}
		case intVal:
			if !t.i.IsInt64() {
				return nil, overflowErrorf("Python int too large to convert to C ssize_t")
			}
			nums = append(nums, t.i.Int64())
		case *undefinedVal:
			return nil, t.fail()
		default:
			return nil, typeErrorf("'%s' object cannot be interpreted as an integer", TypeName(a))
		}
	}
	start, stop, step := int64(0), int64(0), int64(1)
	switch len(nums) {
	case 1:
		stop = nums[0]
	case 2:
		start, stop = nums[0], nums[1]
	case 3:
		start, stop, step = nums[0], nums[1], nums[2]
	}
	if step == 0 {
		return nil, valueErrorf("range() arg 3 must not be zero")
	}
	return &rangeVal{start: start, stop: stop, step: step}, nil
}

func builtinDict(args []Value, kwargs *Dict) (Value, error) {
	d := NewDict()
	if len(args) > 1 {
		return nil, typeErrorf("dict expected at most 1 argument, got %d", len(args))
	}
	if len(args) == 1 {
		switch src := args[0].(type) {
		case *Dict:
			for i, k := range src.keys {
				if err := d.Set(k, src.values[i]); err != nil {
					return nil, err
				}
			}
		default:
			items, err := iterate(args[0])
			if err != nil {
				return nil, typeErrorf("'%s' object is not iterable", TypeName(args[0]))
			}
			for i, item := range items {
				pair, err := iterate(item)
				if err != nil {
					return nil, typeErrorf("cannot convert dictionary update sequence element #%d to a sequence", i)
				}
				if len(pair) != 2 {
					return nil, valueErrorf("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
				}
				if err := d.Set(pair[0], pair[1]); err != nil {
					return nil, err
				}
			}
		}
	}
	if kwargs != nil {
		for i, k := range kwargs.keys {
			if err := d.Set(k, kwargs.values[i]); err != nil {
				return nil, err
			}
		}
	}
	return d, nil
}

func builtinCycler(args []Value, kwargs *Dict) (Value, error) {
	if kwargs != nil && kwargs.Len() > 0 {
		key, _ := asString(kwargs.keys[0])
		return nil, typeErrorf("Cycler.__init__() got an unexpected keyword argument %s", reprStr(key))
	}
	if len(args) == 0 {
		return nil, NewError("RuntimeError", "at least one item has to be provided")
	}
	return &cyclerVal{items: append([]Value{}, args...)}, nil
}

func builtinJoiner(args []Value, kwargs *Dict) (Value, error) {
	b, err := params{fname: "Joiner.__init__", names: []string{"sep"}, required: 0}.bind(args, kwargs)
	if err != nil {
		return nil, err
	}
	sep := ", "
	if b.has(0) {
		s, err := argString(b.get(0), ", ")
		if err != nil {
			return nil, err
		}
		sep = s
	}
	return &joinerVal{sep: sep}, nil
}

func builtinNamespace(args []Value, kwargs *Dict) (Value, error) {
	v, err := builtinDict(args, kwargs)
	if err != nil {
		return nil, err
	}
	src := v.(*Dict)
	attrs := NewDict()
	for i, k := range src.keys {
		s, ok := asString(k)
		if !ok {
			return nil, typeErrorf("attribute name must be string, not '%s'", TypeName(k))
		}
		attrs.setStr(s, src.values[i])
	}
	return &nsVal{attrs: attrs}, nil
}
