package glom

import (
	"math"
	"math/big"
)

// ---------------------------------------------------------------- hashing

const hashModulus = (uint64(1) << 61) - 1

func hashBig(i *big.Int) int64 {
	m := new(big.Int).Mod(new(big.Int).Abs(i), new(big.Int).SetUint64(hashModulus))
	h := int64(m.Uint64())
	if i.Sign() < 0 {
		h = -h
	}
	if h == -1 {
		h = -2
	}
	return h
}

func hashFloat(f float64) int64 {
	if math.IsInf(f, 1) {
		return 314159
	}
	if math.IsInf(f, -1) {
		return -314159
	}
	if math.IsNaN(f) {
		return 0
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e18 {
		return hashBig(big.NewInt(int64(f)))
	}
	// CPython's _Py_HashDouble for non-integral values.
	frac, expo := math.Frexp(f)
	sign := int64(1)
	if frac < 0 {
		sign = -1
		frac = -frac
	}
	var x uint64
	for frac != 0 {
		x = ((x << 28) & hashModulus) | x>>33
		frac *= 268435456.0 // 2**28
		expo -= 28
		fl := math.Floor(frac)
		frac -= fl
		x += uint64(int64(fl))
		if x >= hashModulus {
			x -= hashModulus
		}
	}
	if expo >= 0 {
		expo = expo % 61
	} else {
		expo = 61 - ((-expo) % 61)
	}
	x = ((x << uint(expo)) & hashModulus) | x>>uint(61-expo)
	h := int64(x) * sign
	if h == -1 {
		h = -2
	}
	return h
}

func hashString(s string) int64 {
	// Deterministic stand-in for CPython's randomised siphash.
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h &= hashModulus
	if int64(h) == -1 {
		return -2
	}
	return int64(h)
}

const (
	xxPrime1 uint64 = 11400714785074694791
	xxPrime2 uint64 = 14029467366897019727
	xxPrime5 uint64 = 2870177450012600261
)

func hashTuple(items []Value) int64 {
	acc := xxPrime5
	for _, it := range items {
		lane := uint64(pyHash(it))
		acc += lane * xxPrime2
		acc = (acc << 31) | (acc >> 33)
		acc *= xxPrime1
	}
	acc += uint64(len(items)) ^ (xxPrime5 ^ 3527539)
	if acc == ^uint64(0) {
		return 1546275796
	}
	return int64(acc)
}

func shuffleBits(h uint64) uint64 {
	return ((h ^ 89869747) ^ (h << 16)) * 3644798167
}

func hashFrozenSet(s *pySet) int64 {
	var hash uint64
	for _, e := range s.table {
		if e.used {
			hash ^= shuffleBits(uint64(e.hash))
		}
	}
	hash ^= (uint64(s.used) + 1) * 1927868237
	hash ^= (hash >> 11) ^ (hash >> 25)
	hash = hash*69069 + 907133923
	if hash == ^uint64(0) {
		return 590923713
	}
	return int64(hash)
}

func hashPointer(v Value) int64 {
	y := uint64(objID(v))
	y = (y >> 4) | (y << 60)
	return int64(y)
}

// pyHash is hash(v); it raises TypeError for unhashable values.
func pyHash(v Value) int64 {
	switch t := v.(type) {
	case *pyNone:
		return int64(0xFCA86420)
	case *pyBool:
		if t.b {
			return 1
		}
		return 0
	case *pyInt:
		return hashBig(t.v)
	case *pyFloat:
		return hashFloat(t.v)
	case *pyStr:
		return hashString(t.s)
	case *pyBytes:
		return hashString(string(t.b))
	case *pyTuple:
		return hashTuple(t.items)
	case *pySet:
		if !t.frozen {
			raiseExc(typeErr("unhashable type: 'set'"))
		}
		return hashFrozenSet(t)
	case *pySlice:
		return hashTuple([]Value{t.start, t.stop, t.step})
	case *pyList:
		raiseExc(typeErr("unhashable type: 'list'"))
	case *pyDict:
		raiseExc(typeErr("unhashable type: 'dict'"))
	case *pyDictView:
		if t.kind == 0 || t.kind == 2 {
			raiseExc(typeErr("unhashable type: '%s'", t.typ().Name))
		}
	}
	return hashPointer(v)
}

// ---------------------------------------------------------------- equality

func asBig(v Value) (*big.Int, bool) {
	switch t := v.(type) {
	case *pyInt:
		return t.v, true
	case *pyBool:
		if t.b {
			return big.NewInt(1), true
		}
		return big.NewInt(0), true
	}
	return nil, false
}

func isNumber(v Value) bool {
	switch v.(type) {
	case *pyInt, *pyBool, *pyFloat:
		return true
	}
	return false
}

func numCmp(a, b Value) int {
	af, aIsF := a.(*pyFloat)
	bf, bIsF := b.(*pyFloat)
	if aIsF && bIsF {
		return floatCmp(af.v, bf.v)
	}
	if aIsF {
		bi, _ := asBig(b)
		return -bigFloatCmp(bi, af.v)
	}
	if bIsF {
		ai, _ := asBig(a)
		return bigFloatCmp(ai, bf.v)
	}
	ai, _ := asBig(a)
	bi, _ := asBig(b)
	return ai.Cmp(bi)
}

func floatCmp(a, b float64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	if a == b {
		return 0
	}
	return 2 // unordered (NaN)
}

func bigFloatCmp(i *big.Int, f float64) int {
	if math.IsNaN(f) {
		return 2
	}
	if math.IsInf(f, 1) {
		return -1
	}
	if math.IsInf(f, -1) {
		return 1
	}
	bf := new(big.Float).SetInt(i)
	return bf.Cmp(big.NewFloat(f))
}

// pyEqRich is the == operator; it can return a non-bool for M expressions.
func pyEqRich(a, b Value) Value {
	if c, ok := a.(customEq); ok {
		return c.eqOp(b)
	}
	if c, ok := b.(customEq); ok {
		return c.eqOp(a)
	}
	return Bool(pyEq(a, b))
}

type customEq interface {
	eqOp(other Value) Value
}

// pyEq is == coerced to bool.
func pyEq(a, b Value) bool {
	if a == b {
		switch t := a.(type) {
		case *pyFloat:
			if math.IsNaN(t.v) {
				return false
			}
		}
		if _, ok := a.(customEq); !ok {
			return true
		}
	}
	if c, ok := a.(customEq); ok {
		return pyTruth(c.eqOp(b))
	}
	if c, ok := b.(customEq); ok {
		return pyTruth(c.eqOp(a))
	}
	if isNumber(a) && isNumber(b) {
		return numCmp(a, b) == 0
	}
	switch x := a.(type) {
	case *pyNone:
		_, ok := b.(*pyNone)
		return ok
	case *pyStr:
		y, ok := b.(*pyStr)
		return ok && x.s == y.s
	case *pyBytes:
		y, ok := b.(*pyBytes)
		return ok && string(x.b) == string(y.b)
	case *pyList:
		y, ok := b.(*pyList)
		return ok && seqEq(x.items, y.items)
	case *pyTuple:
		y, ok := b.(*pyTuple)
		return ok && seqEq(x.items, y.items)
	case *pyDict:
		y, ok := b.(*pyDict)
		if !ok || x.len() != y.len() {
			return false
		}
		for _, e := range x.items() {
			v, found := y.getItemOK(e.key)
			if !found || !eqOrIdentical(e.val, v) {
				return false
			}
		}
		return true
	case *pySet:
		y, ok := b.(*pySet)
		if !ok || x.used != y.used {
			return false
		}
		for _, e := range x.elems() {
			if !y.contains(e) {
				return false
			}
		}
		return true
	case *pySlice:
		y, ok := b.(*pySlice)
		return ok && eqOrIdentical(x.start, y.start) && eqOrIdentical(x.stop, y.stop) && eqOrIdentical(x.step, y.step)
	case *pyDictView:
		y, ok := b.(*pyDictView)
		if ok && x.kind == y.kind && x.kind != 1 {
			return seqEq(x.list(), y.list())
		}
		return false
	case *pyScope:
		// ChainMap inherits Mapping.__eq__: dict(self) == dict(other)
		y, ok := b.(*pyScope)
		return ok && pyEq(x.flatten(), y.flatten())
	}
	return false
}

// eqOrIdentical is how containers compare their items: identity, then ==.
func eqOrIdentical(a, b Value) bool {
	if a == b {
		return true
	}
	return pyEq(a, b)
}

func seqEq(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !eqOrIdentical(a[i], b[i]) {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- ordering

// pyCmp returns -1, 0, 1 for a<b, a==b, a>b, raising TypeError when the
// values are not ordered. op is used for the error message.
func pyCmp(a, b Value, op string) int {
	if isNumber(a) && isNumber(b) {
		c := numCmp(a, b)
		if c == 2 {
			return 2
		}
		return c
	}
	switch x := a.(type) {
	case *pyStr:
		if y, ok := b.(*pyStr); ok {
			return strCmp(x.s, y.s)
		}
	case *pyBytes:
		if y, ok := b.(*pyBytes); ok {
			return strCmp(string(x.b), string(y.b))
		}
	case *pyList:
		if y, ok := b.(*pyList); ok {
			return seqCmp(x.items, y.items, op)
		}
	case *pyTuple:
		if y, ok := b.(*pyTuple); ok {
			return seqCmp(x.items, y.items, op)
		}
	case *pySet:
		if y, ok := b.(*pySet); ok {
			return setCmp(x, y)
		}
	}
	raiseExc(typeErr("'%s' not supported between instances of '%s' and '%s'",
		op, a.typ().Name, b.typ().Name))
	return 0
}

func strCmp(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func seqCmp(a, b []Value, op string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if eqOrIdentical(a[i], b[i]) {
			continue
		}
		return pyCmp(a[i], b[i], op)
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	}
	return 0
}

// setCmp implements the subset partial order; 2 means "not comparable".
func setCmp(a, b *pySet) int {
	aSub, bSub := true, true
	for _, e := range a.elems() {
		if !b.contains(e) {
			aSub = false
			break
		}
	}
	for _, e := range b.elems() {
		if !a.contains(e) {
			bSub = false
			break
		}
	}
	switch {
	case aSub && bSub:
		return 0
	case aSub:
		return -1
	case bSub:
		return 1
	}
	return 2
}

func pyLess(a, b Value) bool {
	switch x := a.(type) {
	case *pySet:
		if y, ok := b.(*pySet); ok {
			return x.used < y.used && setCmp(x, y) == -1
		}
	}
	return pyCmp(a, b, "<") == -1
}

func pyGreater(a, b Value) bool {
	switch x := a.(type) {
	case *pySet:
		if y, ok := b.(*pySet); ok {
			return x.used > y.used && setCmp(x, y) == 1
		}
	}
	return pyCmp(a, b, ">") == 1
}

func pyLessEq(a, b Value) bool {
	switch x := a.(type) {
	case *pySet:
		if y, ok := b.(*pySet); ok {
			c := setCmp(x, y)
			return c == -1 || c == 0
		}
	}
	c := pyCmp(a, b, "<=")
	return c == -1 || c == 0
}

func pyGreaterEq(a, b Value) bool {
	switch x := a.(type) {
	case *pySet:
		if y, ok := b.(*pySet); ok {
			c := setCmp(x, y)
			return c == 1 || c == 0
		}
	}
	c := pyCmp(a, b, ">=")
	return c == 1 || c == 0
}

// pySort is sorted(): a stable sort using only the < operator.
func pySort(items []Value) []Value {
	return sortBy(items, func(v Value) Value { return v })
}

// sortBy is a stable merge sort which compares keys with <, like CPython's
// list.sort().
func sortBy(items []Value, keyOf func(Value) Value) []Value {
	n := len(items)
	if n < 2 {
		return append([]Value(nil), items...)
	}
	keys := make([]Value, n)
	for i, it := range items {
		keys[i] = keyOf(it)
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	buf := make([]int, n)
	for width := 1; width < n; width *= 2 {
		for i := 0; i < n; i += 2 * width {
			mid := min(i+width, n)
			end := min(i+2*width, n)
			l, r, k := i, mid, i
			for l < mid && r < end {
				if pyLess(keys[idx[r]], keys[idx[l]]) {
					buf[k] = idx[r]
					r++
				} else {
					buf[k] = idx[l]
					l++
				}
				k++
			}
			for l < mid {
				buf[k] = idx[l]
				l++
				k++
			}
			for r < end {
				buf[k] = idx[r]
				r++
				k++
			}
		}
		copy(idx, buf)
	}
	out := make([]Value, n)
	for i, j := range idx {
		out[i] = items[j]
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// possiblySorted is reprlib._possibly_sorted.
func possiblySorted(items []Value) []Value {
	var out []Value
	err := catchPy(func() { out = pySort(items) })
	if err != nil {
		return items
	}
	return out
}
