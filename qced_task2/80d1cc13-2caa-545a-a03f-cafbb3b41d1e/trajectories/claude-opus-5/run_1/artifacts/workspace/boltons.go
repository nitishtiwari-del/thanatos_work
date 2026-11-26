package glom

import "math/big"

// isScalar is boltons.iterutils.is_scalar.
func isScalar(v Value) bool {
	if !isIterable(v) {
		return true
	}
	switch v.(type) {
	case *pyStr, *pyBytes:
		return true
	}
	return false
}

// splitIter is boltons.iterutils.split_iter.
func splitIter(src *pyIter, sep Value, maxsplit Value) *pyIter {
	hasMax := false
	maxN := 0
	if maxsplit != nil {
		if _, isNone := maxsplit.(*pyNone); !isNone {
			b, ok := asBig(toInt(maxsplit))
			if !ok {
				raiseExc(typeErr("int() argument must be a string, a bytes-like object or a real number, not '%s'", maxsplit.typ().Name))
			}
			maxN = int(b.Int64())
			hasMax = true
		}
	}
	sepIsNone := false
	if sep == nil {
		sep = None()
	}
	if _, isNone := sep.(*pyNone); isNone {
		sepIsNone = true
	}
	if hasMax && maxN == 0 {
		yielded := false
		return newIter(func() (Value, bool) {
			if yielded {
				return nil, false
			}
			yielded = true
			return newList([]Value{src}), true
		})
	}
	var sepFunc func(Value) bool
	switch {
	case pyCallable(sep):
		sepFunc = func(v Value) bool { return pyTruth(pyCall(sep, []Value{v}, nil)) }
	case !isScalar(sep):
		fs := setFromValue(sep, true)
		sepFunc = func(v Value) bool { return fs.contains(v) }
	default:
		sepFunc = func(v Value) bool { return pyEq(v, sep) }
	}
	curGroup := []Value{}
	splitCount := 0
	done := false
	return newIter(func() (Value, bool) {
		for {
			if done {
				return nil, false
			}
			s, ok := src.next()
			if !ok {
				done = true
				if len(curGroup) > 0 || !sepIsNone {
					g := newList(curGroup)
					curGroup = nil
					return g, true
				}
				return nil, false
			}
			isSep := false
			if !(hasMax && splitCount >= maxN) {
				isSep = sepFunc(s)
			}
			if isSep {
				if sepIsNone && len(curGroup) == 0 {
					continue
				}
				splitCount++
				g := newList(curGroup)
				curGroup = []Value{}
				return g, true
			}
			curGroup = append(curGroup, s)
		}
	})
}

// chunkedIter is boltons.iterutils.chunked_iter.
func chunkedIter(src *pyIter, size Value, fill Value, hasFill bool) *pyIter {
	b, _ := asBig(toInt(size))
	n := int(b.Int64())
	if n <= 0 {
		raiseExc(valueErr("expected a positive integer chunk size"))
	}
	return newIter(func() (Value, bool) {
		chunk := []Value{}
		for len(chunk) < n {
			v, ok := src.next()
			if !ok {
				break
			}
			chunk = append(chunk, v)
		}
		if len(chunk) == 0 {
			return nil, false
		}
		if len(chunk) < n && hasFill {
			for len(chunk) < n {
				chunk = append(chunk, fill)
			}
		}
		return newList(chunk), true
	})
}

// teeIters is itertools.tee.
func teeIters(src *pyIter, n int) []*pyIter {
	buf := []Value{}
	exhausted := false
	pos := make([]int, n)
	out := make([]*pyIter, n)
	for i := 0; i < n; i++ {
		idx := i
		out[idx] = newIter(func() (Value, bool) {
			if pos[idx] < len(buf) {
				v := buf[pos[idx]]
				pos[idx]++
				return v, true
			}
			if exhausted {
				return nil, false
			}
			v, ok := src.next()
			if !ok {
				exhausted = true
				return nil, false
			}
			buf = append(buf, v)
			pos[idx]++
			return v, true
		})
	}
	return out
}

// windowedIter is boltons.iterutils.windowed_iter.
func windowedIter(src *pyIter, size Value) *pyIter {
	b, ok := asBig(size)
	if !ok {
		raiseExc(typeErr("'%s' object cannot be interpreted as an integer", size.typ().Name))
	}
	n := int(b.Int64())
	if n < 0 {
		raiseExc(valueErr("tee() argument must be non-negative"))
	}
	tees := teeIters(src, n)
	for i, t := range tees {
		for k := 0; k < i; k++ {
			if _, ok := t.next(); !ok {
				return iterOf(nil)
			}
		}
	}
	if n == 0 {
		return iterOf(nil)
	}
	return newIter(func() (Value, bool) {
		out := make([]Value, 0, n)
		for _, t := range tees {
			v, ok := t.next()
			if !ok {
				return nil, false
			}
			out = append(out, v)
		}
		return newTuple(out), true
	})
}

// uniqueIter is boltons.iterutils.unique_iter.
func uniqueIter(src *pyIter, key func(Value) Value) *pyIter {
	seen := newSet(false)
	return newIter(func() (Value, bool) {
		for {
			v, ok := src.next()
			if !ok {
				return nil, false
			}
			k := v
			if key != nil {
				k = key(v)
			}
			if !seen.contains(k) {
				seen.add(k)
				return v, true
			}
		}
	})
}

// firstOf is boltons.iterutils.first: next(filter(key, iterable), default).
func firstOf(src *pyIter, def Value, key Value) Value {
	for {
		v, ok := src.next()
		if !ok {
			return def
		}
		if key == nil {
			if pyTruth(v) {
				return v
			}
			continue
		}
		if _, isNone := key.(*pyNone); isNone {
			if pyTruth(v) {
				return v
			}
			continue
		}
		if pyTruth(pyCall(key, []Value{v}, nil)) {
			return v
		}
	}
}

// isliceIter is itertools.islice.
func isliceIter(src *pyIter, args []Value) *pyIter {
	start, stop, step := isliceArgs(args)
	i := 0
	nextIdx := start
	return newIter(func() (Value, bool) {
		for {
			if stop >= 0 && nextIdx >= stop {
				return nil, false
			}
			v, ok := src.next()
			if !ok {
				return nil, false
			}
			cur := i
			i++
			if cur < start {
				continue
			}
			if cur == nextIdx {
				nextIdx += step
				return v, true
			}
		}
	})
}

// isliceArgs validates islice()'s arguments, with CPython's messages.
func isliceArgs(args []Value) (start, stop, step int) {
	if len(args) == 0 {
		raiseExc(typeErr("islice expected at least 1 argument, got 0"))
	}
	if len(args) > 3 {
		raiseExc(typeErr("islice expected at most 4 arguments, got %d", len(args)+1))
	}
	asIdx := func(v Value, msg string) int {
		if _, isNone := v.(*pyNone); isNone {
			return -1
		}
		b, ok := asBig(v)
		if !ok {
			raiseExc(valueErr("%s", msg))
		}
		if b.Sign() < 0 || !b.IsInt64() {
			raiseExc(valueErr("%s", msg))
		}
		return int(b.Int64())
	}
	stopMsg := "Stop argument for islice() must be None or an integer: 0 <= x <= sys.maxsize."
	startMsg := "Indices for islice() must be None or an integer: 0 <= x <= sys.maxsize."
	stepMsg := "Step for islice() must be a positive integer or None."
	if len(args) == 1 {
		return 0, asIdx(args[0], stopMsg), 1
	}
	start = asIdx(args[0], startMsg)
	if start < 0 {
		start = 0
	}
	stop = asIdx(args[1], stopMsg)
	step = 1
	if len(args) == 3 {
		if _, isNone := args[2].(*pyNone); !isNone {
			b, ok := asBig(args[2])
			if !ok || b.Sign() <= 0 || !b.IsInt64() {
				raiseExc(valueErr("%s", stepMsg))
			}
			step = int(b.Int64())
		}
	}
	return start, stop, step
}

func bigIntOf(v Value) *big.Int {
	b, ok := asBig(v)
	if !ok {
		raiseExc(typeErr("'%s' object cannot be interpreted as an integer", v.typ().Name))
	}
	return b
}

// chainFromIterable is itertools.chain.from_iterable.
func chainFromIterable(src *pyIter) *pyIter {
	var cur *pyIter
	return newIter(func() (Value, bool) {
		for {
			if cur != nil {
				if v, ok := cur.next(); ok {
					return v, true
				}
				cur = nil
			}
			nxt, ok := src.next()
			if !ok {
				return nil, false
			}
			cur = pyIterate(nxt)
		}
	})
}

// takeWhileIter is itertools.takewhile.
func takeWhileIter(src *pyIter, pred func(Value) bool) *pyIter {
	stopped := false
	return newIter(func() (Value, bool) {
		if stopped {
			return nil, false
		}
		v, ok := src.next()
		if !ok {
			return nil, false
		}
		if !pred(v) {
			stopped = true
			return nil, false
		}
		return v, true
	})
}

// dropWhileIter is itertools.dropwhile.
func dropWhileIter(src *pyIter, pred func(Value) bool) *pyIter {
	dropping := true
	return newIter(func() (Value, bool) {
		for {
			v, ok := src.next()
			if !ok {
				return nil, false
			}
			if dropping {
				if pred(v) {
					continue
				}
				dropping = false
			}
			return v, true
		}
	})
}

// mapIter is map().
func mapIter(src *pyIter, fn func(Value) Value) *pyIter {
	return newIter(func() (Value, bool) {
		v, ok := src.next()
		if !ok {
			return nil, false
		}
		return fn(v), true
	})
}

// filterIter is filter().
func filterIter(src *pyIter, keep func(Value) bool) *pyIter {
	return newIter(func() (Value, bool) {
		for {
			v, ok := src.next()
			if !ok {
				return nil, false
			}
			if keep(v) {
				return v, true
			}
		}
	})
}
