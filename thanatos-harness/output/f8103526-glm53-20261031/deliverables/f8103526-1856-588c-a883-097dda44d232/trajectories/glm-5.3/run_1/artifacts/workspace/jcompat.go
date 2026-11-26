package nunjucks

// jinjaArrayMember returns the Python style array member bound to an array,
// which the compatibility layer installs.
func jinjaArrayMember(a *Arr, key string) (Value, bool) {
	member, ok := jinjaArrayMembers[key]
	if !ok {
		return nil, false
	}
	return newFunc(key, func(args []Value) (Value, *jsError) {
		return member(a, args)
	}), true
}

// jinjaObjectMember returns the Python style object member bound to an object,
// which the compatibility layer installs.
func jinjaObjectMember(o *Obj, key string) (Value, bool) {
	member, ok := jinjaObjectMembers[key]
	if !ok {
		return nil, false
	}
	return newFunc(key, func(args []Value) (Value, *jsError) {
		return member(o, args)
	}), true
}

// jinjaArrayMembers are the array methods Python provides.
var jinjaArrayMembers = map[string]func(*Arr, []Value) (Value, *jsError){
	"pop":    jinjaArrPop,
	"append": jinjaArrAppend,
	"remove": jinjaArrRemove,
	"count":  jinjaArrCount,
	"index":  jinjaArrIndex,
	"find":   jinjaArrFind,
	"insert": jinjaArrInsert,
}

// jinjaObjectMembers are the object methods Python provides.
var jinjaObjectMembers = map[string]func(*Obj, []Value) (Value, *jsError){
	"items":      jinjaObjItems,
	"values":     jinjaObjValues,
	"keys":       jinjaObjKeys,
	"iteritems":  jinjaObjItems,
	"itervalues": jinjaObjValues,
	"iterkeys":   jinjaObjKeys,
	"get":        jinjaObjGet,
	"has_key":    jinjaObjHasKey,
	"pop":        jinjaObjPop,
	"popitem":    jinjaObjPopItem,
	"setdefault": jinjaObjSetDefault,
	"update":     jinjaObjUpdate,
}

// jinjaContextLookup implements the patched context lookup, which resolves the
// Python constants True, False and None.
func jinjaContextLookup(ctx *Context, frame *Frame, name string) Value {
	val := contextOrFrameLookup(ctx, frame, name)
	if !isUndefined(val) {
		return val
	}
	switch name {
	case "True":
		return Bool(true)
	case "False":
		return Bool(false)
	case "None":
		return Null{}
	}
	return Undefined{}
}

// jinjaArrPop removes and returns an element.
func jinjaArrPop(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 || isUndefined(args[0]) {
		if len(a.Items) == 0 {
			return Undefined{}, nil
		}
		v := a.Items[len(a.Items)-1]
		a.Items = a.Items[:len(a.Items)-1]
		return v, nil
	}
	idx := int(toNumeric(args[0]))
	if idx >= len(a.Items) || idx < 0 {
		return nil, newJSError("Error", "KeyError")
	}
	v := a.Items[idx]
	a.Items = append(a.Items[:idx], a.Items[idx+1:]...)
	// The original returns the result of splice, which is an array.
	return &Arr{Items: []Value{v}}, nil
}

func jinjaArrAppend(a *Arr, args []Value) (Value, *jsError) {
	a.Items = append(a.Items, args...)
	return Num(float64(len(a.Items))), nil
}

func jinjaArrRemove(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return nil, newJSError("Error", "ValueError")
	}
	for i, item := range a.Items {
		if strictEqual(item, args[0]) {
			v := a.Items[i]
			a.Items = append(a.Items[:i], a.Items[i+1:]...)
			return &Arr{Items: []Value{v}}, nil
		}
	}
	return nil, newJSError("Error", "ValueError")
}

func jinjaArrCount(a *Arr, args []Value) (Value, *jsError) {
	count := 0
	if len(args) == 0 {
		return Num(0), nil
	}
	for _, item := range a.Items {
		if strictEqual(item, args[0]) {
			count++
		}
	}
	return Num(float64(count)), nil
}

func jinjaArrIndex(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return nil, newJSError("Error", "ValueError")
	}
	for i, item := range a.Items {
		if strictEqual(item, args[0]) {
			return Num(float64(i)), nil
		}
	}
	return nil, newJSError("Error", "ValueError")
}

func jinjaArrFind(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Num(-1), nil
	}
	for i, item := range a.Items {
		if strictEqual(item, args[0]) {
			return Num(float64(i)), nil
		}
	}
	return Num(-1), nil
}

func jinjaArrInsert(a *Arr, args []Value) (Value, *jsError) {
	idx := 0
	if len(args) > 0 {
		idx = int(toNumeric(args[0]))
		if idx < 0 {
			idx = 0
		}
		if idx > len(a.Items) {
			idx = len(a.Items)
		}
	}
	var elem Value = Undefined{}
	if len(args) > 1 {
		elem = args[1]
	}
	tail := append([]Value{}, a.Items[idx:]...)
	a.Items = append(a.Items[:idx], elem)
	a.Items = append(a.Items, tail...)
	return &Arr{}, nil
}

func jinjaObjItems(o *Obj, args []Value) (Value, *jsError) {
	out := &Arr{}
	for _, k := range o.Keys() {
		v, _ := o.Get(k)
		out.Items = append(out.Items, &Arr{Items: []Value{Str(k), v}})
	}
	return out, nil
}

func jinjaObjValues(o *Obj, args []Value) (Value, *jsError) {
	out := &Arr{}
	for _, k := range o.Keys() {
		v, _ := o.Get(k)
		out.Items = append(out.Items, v)
	}
	return out, nil
}

func jinjaObjKeys(o *Obj, args []Value) (Value, *jsError) {
	out := &Arr{}
	for _, k := range o.Keys() {
		out.Items = append(out.Items, Str(k))
	}
	return out, nil
}

func jinjaObjGet(o *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	if v, ok := o.Get(keyOf(args[0])); ok {
		return v, nil
	}
	if len(args) > 1 {
		return args[1], nil
	}
	return Undefined{}, nil
}

func jinjaObjHasKey(o *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Bool(false), nil
	}
	return Bool(o.Has(keyOf(args[0]))), nil
}

func jinjaObjPop(o *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return nil, newJSError("Error", "KeyError")
	}
	key := keyOf(args[0])
	if v, ok := o.Get(key); ok {
		o.Delete(key)
		return v, nil
	}
	if len(args) > 1 {
		return args[1], nil
	}
	return nil, newJSError("Error", "KeyError")
}

func jinjaObjPopItem(o *Obj, args []Value) (Value, *jsError) {
	keys := o.Keys()
	if len(keys) == 0 {
		return nil, newJSError("Error", "KeyError")
	}
	k := keys[0]
	v, _ := o.Get(k)
	o.Delete(k)
	return &Arr{Items: []Value{Str(k), v}}, nil
}

func jinjaObjSetDefault(o *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	key := keyOf(args[0])
	if v, ok := o.Get(key); ok {
		return v, nil
	}
	var def Value = Null{}
	if len(args) > 1 {
		def = args[1]
	}
	o.Set(key, def)
	return def, nil
}

func jinjaObjUpdate(o *Obj, args []Value) (Value, *jsError) {
	if len(args) > 0 {
		if other, ok := args[0].(*Obj); ok {
			for _, k := range other.Keys() {
				v, _ := other.Get(k)
				o.Set(k, v)
			}
		}
	}
	return Null{}, nil
}
