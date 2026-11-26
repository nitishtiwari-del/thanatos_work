// Helpers used by the template engine and the public API.
// Written for the Go implementation of Chameleon: 2026-11-01.

package py

// IsNone reports whether v is None.
func IsNone(v Value) bool {
	_, ok := v.(*noneType)
	return ok
}

// IsStr reports whether v is a str (and not a subclass).
func IsStr(v Value) bool {
	s, ok := v.(*Str)
	return ok && s.cls == nil
}

// AsStr returns the text of a str value.
func AsStr(v Value) (string, bool) {
	if s, ok := v.(*Str); ok {
		return s.s, true
	}
	return "", false
}

// IsExactInt reports whether type(v) is int.
func IsExactInt(v Value) bool {
	i, ok := v.(*Int)
	return ok && i.cls == nil
}

// IsExactFloat reports whether type(v) is float.
func IsExactFloat(v Value) bool {
	_, ok := v.(*Float)
	return ok
}

// IsExactBytes reports whether type(v) is bytes.
func IsExactBytes(v Value) bool {
	b, ok := v.(*Bytes)
	return ok && b.cls == nil
}

// AsBytes returns the bytes of a bytes value.
func AsBytes(v Value) ([]byte, bool) {
	if b, ok := v.(*Bytes); ok {
		return b.b, true
	}
	return nil, false
}

// AsInt returns the value of an int as a Go int.
func AsInt(v Value) (int, bool) {
	i, ok := asIntBig(v)
	if !ok || !i.IsInt64() {
		return 0, false
	}
	return int(i.Int64()), true
}

// IsNumberLike reports whether isinstance(v, (int, float)) holds.
func IsNumberLike(v Value) bool {
	switch v.(type) {
	case *Int, *Float, *boolVal:
		return true
	}
	return false
}

// DictItems returns the keys and values of a dict or scope.
func DictItems(v Value) (keys, values []Value, ok bool) {
	d, isDict := v.(*Dict)
	if !isDict {
		return nil, nil, false
	}
	if d.IsScope() {
		ks := d.ScopeKeys()
		vs := make([]Value, 0, len(ks))
		for _, k := range ks {
			s, isStr := k.(*Str)
			if isStr {
				if val, found := d.ScopeGet(s.s); found {
					vs = append(vs, val)
					continue
				}
			}
			val, _, _ := d.GetItem(k)
			if val == nil {
				val = None
			}
			vs = append(vs, val)
		}
		return ks, vs, true
	}
	return d.Keys(), d.Values(), true
}

// HasHTML reports whether the value has an __html__ attribute.
func HasHTML(v Value) (Value, bool) {
	m, err := GetAttr(v, "__html__")
	if err != nil {
		return nil, false
	}
	return m, true
}
