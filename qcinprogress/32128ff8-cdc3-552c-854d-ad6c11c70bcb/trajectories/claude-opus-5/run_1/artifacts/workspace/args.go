package jinja

import "strings"

// params describes a Python function signature for argument binding and the
// error messages CPython produces.
type params struct {
	fname    string
	inject   int // arguments injected by Jinja and counted in messages
	names    []string
	required int
	varargs  bool
	varkw    bool
}

type boundArgs struct {
	values []Value
	extra  []Value
	kw     *Dict
}

func (b boundArgs) get(i int) Value {
	if i < len(b.values) {
		return b.values[i]
	}
	return nil
}

func (b boundArgs) has(i int) bool { return i < len(b.values) && b.values[i] != nil }

func quoteNames(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = reprStr(n)
	}
	switch len(quoted) {
	case 1:
		return quoted[0]
	case 2:
		return quoted[0] + " and " + quoted[1]
	default:
		return strings.Join(quoted[:len(quoted)-1], ", ") + ", and " + quoted[len(quoted)-1]
	}
}

func (p params) bind(args []Value, kwargs *Dict) (boundArgs, error) {
	var b boundArgs
	b.values = make([]Value, len(p.names))
	b.kw = NewDict()
	if !p.varargs && len(args) > len(p.names) {
		given := len(args) + p.inject
		maxp := len(p.names) + p.inject
		minp := p.required + p.inject
		if minp == maxp {
			plural := "s"
			if maxp == 1 {
				plural = ""
			}
			return b, typeErrorf("%s() takes %d positional argument%s but %d were given",
				p.fname, maxp, plural, given)
		}
		return b, typeErrorf("%s() takes from %d to %d positional arguments but %d were given",
			p.fname, minp, maxp, given)
	}
	n := len(args)
	if n > len(p.names) {
		n = len(p.names)
	}
	for i := 0; i < n; i++ {
		b.values[i] = args[i]
	}
	if p.varargs && len(args) > len(p.names) {
		b.extra = args[len(p.names):]
	}
	if kwargs != nil {
		for i, k := range kwargs.keys {
			key, _ := asString(k)
			idx := -1
			for j, name := range p.names {
				if name == key {
					idx = j
					break
				}
			}
			if idx < 0 {
				if p.varkw {
					b.kw.setStr(key, kwargs.values[i])
					continue
				}
				return b, typeErrorf("%s() got an unexpected keyword argument %s", p.fname, reprStr(key))
			}
			if idx < n {
				return b, typeErrorf("%s() got multiple values for argument %s", p.fname, reprStr(key))
			}
			b.values[idx] = kwargs.values[i]
		}
	}
	var missing []string
	for i := 0; i < p.required; i++ {
		if b.values[i] == nil {
			missing = append(missing, p.names[i])
		}
	}
	if len(missing) > 0 {
		plural := ""
		if len(missing) > 1 {
			plural = "s"
		}
		return b, typeErrorf("%s() missing %d required positional argument%s: %s",
			p.fname, len(missing), plural, quoteNames(missing))
	}
	return b, nil
}

// argIndex converts an argument to an int the way CPython does for sizes.
func argIndex(v Value, def int) (int, error) {
	if v == nil {
		return def, nil
	}
	switch v.(type) {
	case boolVal, intVal:
		return pyIndex(v, "list")
	case *undefinedVal:
		return 0, v.(*undefinedVal).fail()
	}
	return 0, typeErrorf("'%s' object cannot be interpreted as an integer", TypeName(v))
}

func argTruthy(v Value, def bool) (bool, error) {
	if v == nil {
		return def, nil
	}
	return Truthy(v)
}

func argString(v Value, def string) (string, error) {
	if v == nil {
		return def, nil
	}
	if s, ok := asString(v); ok {
		return s, nil
	}
	if u, ok := v.(*undefinedVal); ok {
		return "", u.fail()
	}
	return "", typeErrorf("expected str, got %s", TypeName(v))
}

// argSoftStr converts an argument with str() as soft_str would.
func argSoftStr(v Value, def string) (Value, error) {
	if v == nil {
		return Str(def), nil
	}
	return softStr(v)
}
