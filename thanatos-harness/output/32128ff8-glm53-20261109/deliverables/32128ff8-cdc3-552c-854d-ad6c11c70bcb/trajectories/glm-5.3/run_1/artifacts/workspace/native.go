package jinja

// nativeResult implements nativetypes.native_concat.
func nativeResult(items []Value) Value {
	if len(items) == 0 {
		return noneV
	}
	if len(items) == 1 {
		raw := items[0]
		if s, ok := raw.(strT); !ok {
			return raw
		} else {
			if v, ok2 := literalEval(s.s); ok2 {
				return v
			}
			return raw
		}
	}
	parts := make([]string, 0, len(items))
	for _, v := range items {
		s, err := strOfErr(v)
		if err != nil {
			// str() of a value that fails raises in the original too.
			return mkStr(concatOf(items))
		}
		parts = append(parts, s)
	}
	raw := concatStr(parts)
	if v, ok := literalEval(raw); ok {
		return v
	}
	return mkStr(raw)
}

func concatOf(items []Value) string {
	parts := make([]string, 0, len(items))
	for _, v := range items {
		parts = append(parts, strOf(v))
	}
	return concatStr(parts)
}

func concatStr(parts []string) string {
	out := ""
	for _, p := range parts {
		out += p
	}
	return out
}
