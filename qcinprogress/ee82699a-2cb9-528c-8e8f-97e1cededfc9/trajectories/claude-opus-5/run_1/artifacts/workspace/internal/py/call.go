// Calling Python values.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

// Call invokes a callable value.
func Call(fn Value, args []Value, kwargs []Keyword) (Value, error) {
	switch t := fn.(type) {
	case *Func:
		if t.Go != nil {
			if t.Self != nil {
				return t.Go(args, kwargs)
			}
			return t.Go(args, kwargs)
		}
		return callUser(t, args, kwargs)
	case *Type:
		return t.PyCall(args, kwargs)
	case *Object:
		if t.Call != nil {
			return t.Call(args, kwargs)
		}
		return nil, TypeErrorf("'%s' object is not callable", TypeName(fn))
	case *Str:
		// The repeat variables are instances of callablestr.
		if t.cls == CallableStrType {
			if err := noArgs("callablestr.__call__", args, kwargs); err != nil {
				return nil, err
			}
			return t, nil
		}
		return nil, TypeErrorf("'%s' object is not callable", TypeName(fn))
	case *Int:
		if t.cls == CallableIntType {
			if err := noArgs("callableint.__call__", args, kwargs); err != nil {
				return nil, err
			}
			return t, nil
		}
		return nil, TypeErrorf("'%s' object is not callable", TypeName(fn))
	case HostObject:
		return t.PyCall(args, kwargs)
	}
	return nil, TypeErrorf("'%s' object is not callable", TypeName(fn))
}

// IsCallable reports whether a value is callable.
func IsCallable(v Value) bool {
	switch t := v.(type) {
	case *Func, *Type:
		return true
	case *Object:
		return t.Call != nil
	case *Str:
		return t.cls == CallableStrType
	case *Int:
		return t.cls == CallableIntType
	case HostObject:
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// argument checking helpers for builtin methods

func noArgs(qual string, args []Value, kwargs []Keyword) error {
	if len(kwargs) > 0 {
		return TypeErrorf("%s() takes no keyword arguments", qual)
	}
	if len(args) > 0 {
		return TypeErrorf("%s() takes no arguments (%d given)", qual, len(args))
	}
	return nil
}

func posArgs(qual string, args []Value, kwargs []Keyword, min, max int) error {
	if len(kwargs) > 0 {
		return TypeErrorf("%s() takes no keyword arguments", qual)
	}
	if len(args) < min {
		return argCountErr(qual, len(args), min, max)
	}
	if max >= 0 && len(args) > max {
		return argCountErr(qual, len(args), min, max)
	}
	return nil
}

func argCountErr(qual string, got, min, max int) *Exc {
	var what string
	switch {
	case min == max:
		what = plural("exactly", min)
	case got < min:
		what = plural("at least", min)
	default:
		what = plural("at most", max)
	}
	return TypeErrorf("%s expected %s, got %d", qual, what, got)
}

func plural(prefix string, n int) string {
	s := "s"
	if n == 1 {
		s = ""
	}
	return prefix + " " + itoa(n) + " argument" + s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func argAt(args []Value, i int) Value {
	if i < len(args) {
		return args[i]
	}
	return nil
}
