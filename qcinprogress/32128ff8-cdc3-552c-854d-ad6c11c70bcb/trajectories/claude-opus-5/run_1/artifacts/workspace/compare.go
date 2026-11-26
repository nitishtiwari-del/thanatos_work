package jinja

import (
	"math"
	"math/big"
	"sort"
	"strings"
)

func numericEq(a, b Value) (bool, bool) {
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		return false, false
	}
	switch {
	case ak == kindComplex || bk == kindComplex:
		return ac == bc, true
	case ak == kindFloat || bk == kindFloat:
		if ak == kindInt {
			bigF := new(big.Float).SetInt(ai)
			return bigF.Cmp(big.NewFloat(bf)) == 0, true
		}
		if bk == kindInt {
			bigF := new(big.Float).SetInt(bi)
			return big.NewFloat(af).Cmp(bigF) == 0, true
		}
		return af == bf, true
	}
	return ai.Cmp(bi) == 0, true
}

// pyEq is Python's ==.
func pyEq(a, b Value) (bool, error) {
	if u, ok := a.(*undefinedVal); ok {
		if u.strict {
			return false, u.fail()
		}
		ub, ok := b.(*undefinedVal)
		return ok && ub.kind == u.kind, nil
	}
	if u, ok := b.(*undefinedVal); ok {
		if u.strict {
			return false, u.fail()
		}
		return false, nil
	}
	if eq, ok := numericEq(a, b); ok {
		return eq, nil
	}
	switch at := a.(type) {
	case strVal:
		bt, ok := b.(strVal)
		return ok && at.s == bt.s, nil
	case *listVal:
		bt, ok := b.(*listVal)
		if !ok {
			return false, nil
		}
		return seqEq(at.items, bt.items)
	case *tupleVal:
		bt, ok := b.(*tupleVal)
		if !ok {
			return false, nil
		}
		return seqEq(at.items, bt.items)
	case *Dict:
		bt, ok := b.(*Dict)
		if !ok || at.Len() != bt.Len() {
			return false, nil
		}
		for i, k := range at.keys {
			bv, found := bt.Get(k)
			if !found {
				return false, nil
			}
			eq, err := pyEq(at.values[i], bv)
			if err != nil || !eq {
				return false, err
			}
		}
		return true, nil
	case noneVal:
		_, ok := b.(noneVal)
		return ok, nil
	case *rangeVal:
		bt, ok := b.(*rangeVal)
		if !ok {
			return false, nil
		}
		return at.start == bt.start && at.stop == bt.stop && at.step == bt.step, nil
	case *viewVal:
		bt, ok := b.(*viewVal)
		if !ok {
			return false, nil
		}
		return seqEq(at.items, bt.items)
	}
	return a == b, nil
}

func seqEq(a, b []Value) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	for i := range a {
		eq, err := pyEq(a[i], b[i])
		if err != nil || !eq {
			return false, err
		}
	}
	return true, nil
}

func opSymbol(op string) string {
	switch op {
	case "lt":
		return "<"
	case "lteq":
		return "<="
	case "gt":
		return ">"
	case "gteq":
		return ">="
	}
	return op
}

// pyOrder returns -1, 0 or 1 comparing a and b, or an error if unorderable.
func pyOrder(a, b Value, op string) (int, error) {
	if u, ok := a.(*undefinedVal); ok {
		return 0, u.fail()
	}
	if u, ok := b.(*undefinedVal); ok {
		return 0, u.fail()
	}
	ak, ai, af, _ := numOf(a)
	bk, bi, bf, _ := numOf(b)
	if ak != notNumber && bk != notNumber {
		if ak == kindComplex || bk == kindComplex {
			return 0, typeErrorf("'%s' not supported between instances of '%s' and '%s'", opSymbol(op), TypeName(a), TypeName(b))
		}
		if ak == kindInt && bk == kindInt {
			return ai.Cmp(bi), nil
		}
		var x, y *big.Float
		if ak == kindInt {
			x = new(big.Float).SetInt(ai)
		} else {
			if math.IsNaN(af) {
				return 2, nil
			}
			x = big.NewFloat(af)
		}
		if bk == kindInt {
			y = new(big.Float).SetInt(bi)
		} else {
			if math.IsNaN(bf) {
				return 2, nil
			}
			y = big.NewFloat(bf)
		}
		return x.Cmp(y), nil
	}
	as, aok := a.(strVal)
	bs, bok := b.(strVal)
	if aok && bok {
		return strings.Compare(as.s, bs.s), nil
	}
	al, aok2 := a.(*listVal)
	bl, bok2 := b.(*listVal)
	if aok2 && bok2 {
		return seqOrder(al.items, bl.items, op)
	}
	at, aok3 := a.(*tupleVal)
	bt, bok3 := b.(*tupleVal)
	if aok3 && bok3 {
		return seqOrder(at.items, bt.items, op)
	}
	return 0, typeErrorf("'%s' not supported between instances of '%s' and '%s'", opSymbol(op), TypeName(a), TypeName(b))
}

func seqOrder(a, b []Value, op string) (int, error) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		eq, err := pyEq(a[i], b[i])
		if err != nil {
			return 0, err
		}
		if !eq {
			return pyOrder(a[i], b[i], op)
		}
	}
	switch {
	case len(a) < len(b):
		return -1, nil
	case len(a) > len(b):
		return 1, nil
	}
	return 0, nil
}

func compareOp(op string, a, b Value) (Value, error) {
	switch op {
	case "eq":
		eq, err := pyEq(a, b)
		if err != nil {
			return nil, err
		}
		return Bool(eq), nil
	case "ne":
		eq, err := pyEq(a, b)
		if err != nil {
			return nil, err
		}
		return Bool(!eq), nil
	case "in":
		ok, err := containsValue(b, a)
		if err != nil {
			return nil, err
		}
		return Bool(ok), nil
	case "notin":
		ok, err := containsValue(b, a)
		if err != nil {
			return nil, err
		}
		return Bool(!ok), nil
	}
	c, err := pyOrder(a, b, op)
	if err != nil {
		return nil, err
	}
	if c == 2 { // NaN involved
		return Bool(false), nil
	}
	switch op {
	case "lt":
		return Bool(c < 0), nil
	case "lteq":
		return Bool(c <= 0), nil
	case "gt":
		return Bool(c > 0), nil
	case "gteq":
		return Bool(c >= 0), nil
	}
	return nil, typeErrorf("unknown operator %s", op)
}

// containsValue implements “item in container“.
func containsValue(container, item Value) (bool, error) {
	switch t := container.(type) {
	case strVal:
		s, ok := asString(item)
		if !ok {
			if u, isU := item.(*undefinedVal); isU {
				return false, u.fail()
			}
			return false, typeErrorf("'in <string>' requires string as left operand, not %s", TypeName(item))
		}
		return strings.Contains(t.s, s), nil
	case *listVal:
		return seqContains(t.items, item)
	case *tupleVal:
		return seqContains(t.items, item)
	case *viewVal:
		return seqContains(t.items, item)
	case *genVal:
		return seqContains(t.items, item)
	case *Dict:
		if _, err := hashKey(item); err != nil {
			return false, err
		}
		_, ok := t.Get(item)
		return ok, nil
	case *rangeVal:
		return seqContains(t.values(), item)
	case *nsVal:
		return false, typeErrorf("argument of type 'Namespace' is not iterable")
	case *undefinedVal:
		if t.strict {
			return false, t.fail()
		}
		return false, nil
	case *loopVal:
		items, err := t.remaining()
		if err != nil {
			return false, err
		}
		return seqContains(items, item)
	}
	return false, typeErrorf("argument of type '%s' is not iterable", TypeName(container))
}

func seqContains(items []Value, item Value) (bool, error) {
	for _, it := range items {
		eq, err := pyEq(it, item)
		if err != nil {
			return false, err
		}
		if eq {
			return true, nil
		}
	}
	return false, nil
}

// sortValues sorts a slice with Python's stable sort semantics, propagating the
// first comparison error.
func sortValues(items []Value, key func(Value) (Value, error), reverse bool) error {
	type pair struct {
		k Value
		v Value
	}
	pairs := make([]pair, len(items))
	for i, v := range items {
		k := v
		if key != nil {
			kk, err := key(v)
			if err != nil {
				return err
			}
			k = kk
		}
		pairs[i] = pair{k, v}
	}
	var sortErr error
	sort.SliceStable(pairs, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		c, err := pyOrder(pairs[i].k, pairs[j].k, "lt")
		if err != nil {
			sortErr = err
			return false
		}
		if reverse {
			return c > 0
		}
		return c < 0
	})
	if sortErr != nil {
		return sortErr
	}
	for i := range pairs {
		items[i] = pairs[i].v
	}
	return nil
}

// minMax implements the builtins min() and max() over a sequence.
func minMax(items []Value, key func(Value) (Value, error), wantMax bool, funcName string) (Value, bool, error) {
	var best Value
	var bestKey Value
	for _, v := range items {
		k := v
		if key != nil {
			kk, err := key(v)
			if err != nil {
				return nil, false, err
			}
			k = kk
		}
		if best == nil {
			best, bestKey = v, k
			continue
		}
		op := "lt"
		if wantMax {
			op = "gt"
		}
		c, err := pyOrder(k, bestKey, op)
		if err != nil {
			return nil, false, err
		}
		if (wantMax && c > 0) || (!wantMax && c < 0) {
			best, bestKey = v, k
		}
	}
	if best == nil {
		return nil, false, nil
	}
	return best, true, nil
}
