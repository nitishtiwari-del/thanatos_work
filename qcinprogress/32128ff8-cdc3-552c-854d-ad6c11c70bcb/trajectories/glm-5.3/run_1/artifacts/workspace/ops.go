package jinja

import (
	"math"
	"math/big"
	"strings"
)

// eqValues implements Python == for builtin types.  It never raises.
func eqValues(a, b Value) bool {
	switch x := a.(type) {
	case noneT:
		_, ok := b.(noneT)
		return ok
	case boolT:
		switch y := b.(type) {
		case boolT:
			return x == y
		case intT:
			// int == bool handled by the int case through symmetry
			return y.n.Int64() == b2i(bool(x)) && y.n.IsInt64()
		case floatT:
			c, ok := cmpIntFloat(big.NewInt(b2i(bool(x))), float64(y))
			return ok && c == 0
		}
		return false
	case intT:
		return eqInt(x, b)
	case floatT:
		return eqFloat(x, b)
	case complexT:
		return eqComplex(x, b)
	case strT:
		y, ok := b.(strT)
		return ok && x.s == y.s
	case *listT:
		y, ok := b.(*listT)
		return ok && seqEq(x.items, y.items)
	case tupleT:
		switch y := b.(type) {
		case tupleT:
			return seqEq(x.items, y.items)
		}
		return false
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for _, e := range x.entries {
			if v, found := y.get(e.key); found && eqValues(v, e.val) {
				continue
			}
			return false
		}
		return true
	case rangeT:
		y, ok := b.(rangeT)
		if !ok {
			return false
		}
		return rangeEq(x, y)
	case *undefinedT:
		y, ok := b.(*undefinedT)
		if !ok {
			return false
		}
		return x.cls == y.cls
	}
	return a == b
}

func seqEq(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !eqValues(a[i], b[i]) {
			return false
		}
	}
	return true
}

func eqInt(x intT, b Value) bool {
	switch y := b.(type) {
	case boolT:
		return x.n.Int64() == b2i(bool(y)) && x.n.IsInt64()
	case intT:
		return x.n.Cmp(y.n) == 0
	case floatT:
		c, ok := cmpIntFloat(x.n, float64(y))
		return ok && c == 0
	case complexT:
		return eqComplex(complexT{re: bigFloatOf(x.n)}, b)
	}
	return false
}

func eqFloat(x floatT, b Value) bool {
	switch y := b.(type) {
	case boolT:
		c, ok := cmpIntFloat(big.NewInt(b2i(bool(y))), float64(x))
		return ok && c == 0
	case intT:
		c, ok := cmpIntFloat(y.n, float64(x))
		return ok && c == 0
	case floatT:
		return float64(x) == float64(y)
	case complexT:
		return eqComplex(complexT{re: float64(x)}, b)
	}
	return false
}

func eqComplex(x complexT, b Value) bool {
	if !isNumber(b) {
		return false
	}
	y := toComplex(b)
	return x.re == y.re && x.im == y.im
}

func bigFloatOf(n *big.Int) float64 {
	f, _ := big.NewFloat(0).SetInt(n).Float64()
	return f
}

func bigFloatOfBool(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// pyEq evaluates a == b, raising for StrictUndefined.
func pyEq(a, b Value) (Value, *Error) {
	if err := strictOp(a, b); err != nil {
		return nil, err
	}
	return boolT(eqValues(a, b)), nil
}

func pyNe(a, b Value) (Value, *Error) {
	if err := strictOp(a, b); err != nil {
		return nil, err
	}
	return boolT(!eqValues(a, b)), nil
}

func strictOp(vals ...Value) *Error {
	for _, v := range vals {
		if u, ok := v.(*undefinedT); ok {
			if err := u.failIfStrict(); err != nil {
				return err
			}
		}
	}
	return nil
}

// pyCmp implements the six comparison operators.
func pyCmp(op string, a, b Value) (Value, *Error) {
	if err := strictOp(a, b); err != nil {
		return nil, err
	}
	if op == "in" || op == "notin" {
		// membership compares with ==, so a strict undefined item
		// raises while a lenient one is simply not in the container
		if u, ok := a.(*undefinedT); ok {
			if err := u.failIfStrict(); err != nil {
				return nil, err
			}
		}
		has, err := pyContains(a, b)
		if err != nil {
			return nil, err
		}
		return boolT(has == (op == "in")), nil
	}
	ua, aUndef := a.(*undefinedT)
	ub, bUndef := b.(*undefinedT)
	if aUndef || bUndef {
		if op == "eq" || op == "ne" {
			// Undefined.__eq__ compares the types, so two undefined
			// values of one class are equal and an undefined never
			// equals anything else; StrictUndefined.__eq__ raises.
			var eq bool
			if aUndef && bUndef {
				if ua.strict() || ub.strict() {
					return nil, ua.fail(nil)
				}
				eq = ua.cls == ub.cls
			} else {
				u := ua
				if !aUndef {
					u = ub
				}
				if u.strict() {
					return nil, u.fail(nil)
				}
				eq = false
			}
			return boolT(eq == (op == "eq")), nil
		}
		if aUndef {
			return nil, ua.fail(nil)
		}
		return nil, ub.fail(nil)
	}
	if op == "eq" || op == "ne" {
		// Python's == and != never raise on the builtin types;
		// they are False across types.
		return boolT(eqValues(a, b) == (op == "eq")), nil
	}
	c, ok, err := cmpValues(a, b)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, typeError("'%s' not supported between instances of '%s' and '%s'",
			opSym(op), TypeName(a), TypeName(b))
	}
	return boolT(cmpResult(op, c)), nil
}

func opSym(op string) string {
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

func cmpResult(op string, c int) bool {
	switch op {
	case "lt":
		return c < 0
	case "lteq":
		return c <= 0
	case "gt":
		return c > 0
	case "gteq":
		return c >= 0
	}
	return false
}

// cmpValues compares two values, returning (result, comparable, error).
func cmpValues(a, b Value) (int, bool, *Error) {
	switch x := a.(type) {
	case boolT, intT, floatT:
		return cmpNumber(a, b)
	case complexT:
		if _, ok := b.(complexT); !ok {
			return 0, false, nil
		}
		return 0, false, nil
	case strT:
		y, ok := b.(strT)
		if !ok {
			return 0, false, nil
		}
		return cmpStrings(x.s, y.s), true, nil
	case *listT:
		y, ok := b.(*listT)
		if !ok {
			return 0, false, nil
		}
		return cmpSeq(x.items, y.items)
	case tupleT:
		y, ok := b.(tupleT)
		if !ok {
			return 0, false, nil
		}
		return cmpSeq(x.items, y.items)
	}
	return 0, false, nil
}

func cmpNumber(a, b Value) (int, bool, *Error) {
	ab, aIsInt := asIntBig(a)
	bb, bIsInt := asIntBig(b)
	if aIsInt && bIsInt {
		return ab.Cmp(bb), true, nil
	}
	if aIsInt && !bIsInt {
		if bf, ok := b.(floatT); ok {
			c, ok2 := cmpIntFloat(ab, float64(bf))
			return c, ok2, nil
		}
		return 0, false, nil
	}
	if bIsInt && !aIsInt {
		if af, ok := a.(floatT); ok {
			// sign of bb versus af, so the result must be negated
			c, ok2 := cmpIntFloat(bb, float64(af))
			return -c, ok2, nil
		}
		return 0, false, nil
	}
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	if !aok || !bok {
		return 0, false, nil
	}
	if math.IsNaN(af) || math.IsNaN(bf) {
		return 0, true, nil
	}
	if af < bf {
		return -1, true, nil
	}
	if af > bf {
		return 1, true, nil
	}
	return 0, true, nil
}

func cmpSeq(a, b []Value) (int, bool, *Error) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if !eqValues(a[i], b[i]) {
			return cmpValues(a[i], b[i])
		}
	}
	switch {
	case len(a) < len(b):
		return -1, true, nil
	case len(a) > len(b):
		return 1, true, nil
	}
	return 0, true, nil
}

func cmpStrings(a, b string) int {
	// Compare by code point, matching Python's str comparison.
	ar, br := []rune(a), []rune(b)
	for i := 0; i < len(ar) && i < len(br); i++ {
		if ar[i] != br[i] {
			if ar[i] < br[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(ar) < len(br):
		return -1
	case len(ar) > len(br):
		return 1
	}
	return 0
}

// pyContains implements `a in b`.
func pyContains(item, container Value) (bool, *Error) {
	switch c := container.(type) {
	case strT:
		s, ok := item.(strT)
		if !ok {
			return false, typeError("'in <string>' requires string as left operand, not %s", TypeName(item))
		}
		return strings.Contains(c.s, s.s), nil
	case *listT:
		return seqContains(c.items, item), nil
	case tupleT:
		return seqContains(c.items, item), nil
	case *Dict:
		if err := c.checkHashable(item); err != nil {
			return false, err
		}
		_, ok := c.get(item)
		return ok, nil
	case rangeT:
		return rangeContains(c, item), nil
	case *groupTupleT:
		return seqContains([]Value{c.grouper, c.list}, item), nil
	case viewT:
		return seqContains(c.items(), item), nil
	case *genT:
		for {
			nv, done, err := c.next()
			if err != nil {
				return false, err
			}
			if done {
				return false, nil
			}
			if eqValues(nv, item) {
				return true, nil
			}
		}
	case *undefinedT:
		if err := c.failIfStrict(); err != nil {
			return false, err
		}
		return false, nil
	case *loopT:
		for {
			nv, done, err2 := c.nextItem()
			if err2 != nil {
				return false, err2
			}
			if done {
				return false, nil
			}
			pair := tupleT{items: []Value{nv, c}}
			if eqValues(pair, item) {
				return true, nil
			}
		}
	}
	// Fall back to iteration.
	it, err := iterOf(container)
	if err != nil {
		return false, err
	}
	for {
		nv, done, err2 := it()
		if err2 != nil {
			return false, err2
		}
		if done {
			return false, nil
		}
		if eqValues(nv, item) {
			return true, nil
		}
	}
}

func seqContains(items []Value, item Value) bool {
	for _, v := range items {
		if eqValues(v, item) {
			return true
		}
	}
	return false
}

// binOp implements the arithmetic binary operators.
func binOp(op string, a, b Value) (Value, *Error) {
	if err := strictOp(a, b); err != nil {
		return nil, err
	}
	if u, ok := a.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	if u, ok := b.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	switch op {
	case "add":
		return addOp(a, b)
	case "sub":
		return subOp(a, b)
	case "mul":
		return mulOp(a, b)
	case "div":
		return divOp(a, b)
	case "floordiv":
		return floordivOp(a, b)
	case "mod":
		return modOp(a, b)
	case "pow":
		return powOp(a, b)
	}
	return nil, typeError("unsupported operator")
}

func addOp(a, b Value) (Value, *Error) {
	switch x := a.(type) {
	case boolT, intT, floatT:
		return numOp("+", a, b, func(af, bf float64) float64 { return af + bf },
			func(ab, bb *big.Int) *big.Int { return new(big.Int).Add(ab, bb) })
	case complexT:
		if y, ok := b.(complexT); ok {
			return complexT{re: x.re + y.re, im: x.im + y.im}, nil
		}
		if isNumber(b) {
			return complexAdd(complexT{re: x.re, im: x.im}, b), nil
		}
	case strT:
		if y, ok := b.(strT); ok {
			if x.esc {
				// Markup + str: escape the plain side, keep Markup.
				if y.esc {
					return mkMk(x.s + y.s), nil
				}
				return mkMk(x.s + escapeHTML(y.s)), nil
			}
			// plain str + any str subclass yields a plain str
			return mkStr(x.s + y.s), nil
		}
		return nil, typeError("can only concatenate str (not \"%s\") to str", TypeName(b))
	case *listT:
		if y, ok := b.(*listT); ok {
			items := make([]Value, 0, len(x.items)+len(y.items))
			items = append(items, x.items...)
			items = append(items, y.items...)
			return &listT{items: items}, nil
		}
		return nil, typeError("can only concatenate list (not \"%s\") to list", TypeName(b))
	case tupleT:
		if y, ok := b.(tupleT); ok {
			items := make([]Value, 0, len(x.items)+len(y.items))
			items = append(items, x.items...)
			items = append(items, y.items...)
			return tupleT{items: items}, nil
		}
		return nil, typeError("can only concatenate tuple (not \"%s\") to tuple", TypeName(b))
	}
	if isStr(b) && !isStr(a) {
		// str.__add__ returns NotImplemented, then __radd__ of the left type.
		return nil, addTypeError(a, b)
	}
	return nil, unsupportedOp("+", a, b)
}

func addTypeError(a, b Value) *Error {
	return typeError("unsupported operand type(s) for +: '%s' and '%s'", TypeName(a), TypeName(b))
}

func unsupportedOp(op string, a, b Value) *Error {
	return typeError("unsupported operand type(s) for %s: '%s' and '%s'", op, TypeName(a), TypeName(b))
}

func complexAdd(c complexT, b Value) Value {
	bc := toComplex(b)
	return complexT{re: c.re + bc.re, im: c.im + bc.im}
}

func toComplex(v Value) complexT {
	switch x := v.(type) {
	case boolT:
		return complexT{re: bigFloatOfBool(bool(x))}
	case intT:
		return complexT{re: bigFloatOf(x.n)}
	case floatT:
		return complexT{re: float64(x)}
	case complexT:
		return x
	}
	return complexT{}
}

func numOp(op string, a, b Value, fop func(x, y float64) float64,
	iop func(x, y *big.Int) *big.Int) (Value, *Error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOp(op, a, b)
	}
	if isComplex(a) || isComplex(b) {
		return complexBin(op, a, b)
	}
	ab, aIsInt := asIntBig(a)
	bb, bIsInt := asIntBig(b)
	if aIsInt && bIsInt {
		if op == "/" {
			return trueDivBig(ab, bb)
		}
		return mkInt(iop(ab, bb)), nil
	}
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	if !aok {
		return nil, overflowError("int too large to convert to float")
	}
	if !bok {
		return nil, overflowError("int too large to convert to float")
	}
	switch op {
	case "/":
		if bf == 0 {
			return nil, zeroDiv("float division by zero")
		}
		return floatT(af / bf), nil
	case "//":
		if bf == 0 {
			return nil, zeroDiv("float floor division by zero")
		}
		return floatT(math.Floor(af / bf)), nil
	case "%":
		if bf == 0 {
			return nil, zeroDiv("float modulo")
		}
		return floatT(pyFmod(af, bf)), nil
	}
	if math.IsInf(af, 0) || math.IsInf(bf, 0) {
		// IEEE semantics like Python.
	}
	return floatT(fop(af, bf)), nil
}

func isComplex(v Value) bool {
	_, ok := v.(complexT)
	return ok
}

func complexBin(op string, a, b Value) (Value, *Error) {
	switch op {
	case "+", "-", "*", "/":
	default:
		return nil, unsupportedOp(op, a, b)
	}
	ac, bc := toComplex(a), toComplex(b)
	switch op {
	case "+":
		return complexT{re: ac.re + bc.re, im: ac.im + bc.im}, nil
	case "-":
		return complexT{re: ac.re - bc.re, im: ac.im - bc.im}, nil
	case "*":
		return complexT{re: ac.re*bc.re - ac.im*bc.im, im: ac.re*bc.im + ac.im*bc.re}, nil
	case "/":
		den := bc.re*bc.re + bc.im*bc.im
		if den == 0 {
			return nil, zeroDiv("complex division by zero")
		}
		return complexT{re: (ac.re*bc.re + ac.im*bc.im) / den, im: (ac.im*bc.re - ac.re*bc.im) / den}, nil
	}
	return nil, unsupportedOp(op, a, b)
}

func subOp(a, b Value) (Value, *Error) {
	if sa, ok := a.(strT); ok {
		_ = sa
		return nil, unsupportedOp("-", a, b)
	}
	return numOp("-", a, b, func(x, y float64) float64 { return x - y },
		func(x, y *big.Int) *big.Int { return new(big.Int).Sub(x, y) })
}

func mulOp(a, b Value) (Value, *Error) {
	if s, ok := a.(strT); ok {
		if n, isInt := asIntBig(b); isInt {
			return strMul(s.s, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(b))
	}
	if s, ok := b.(strT); ok {
		if n, isInt := asIntBig(a); isInt {
			return strMul(s.s, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(a))
	}
	if l, ok := a.(*listT); ok {
		if n, isInt := asIntBig(b); isInt {
			return listMul(l.items, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(b))
	}
	if l, ok := b.(*listT); ok {
		if n, isInt := asIntBig(a); isInt {
			return listMul(l.items, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(a))
	}
	if l, ok := a.(tupleT); ok {
		if n, isInt := asIntBig(b); isInt {
			return tupleMul(l.items, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(b))
	}
	if l, ok := b.(tupleT); ok {
		if n, isInt := asIntBig(a); isInt {
			return tupleMul(l.items, n)
		}
		return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(a))
	}
	return numOp("*", a, b, func(x, y float64) float64 { return x * y },
		func(x, y *big.Int) *big.Int { return new(big.Int).Mul(x, y) })
}

// repeatCount validates the repetition count and returns it, or raises
// MemoryError the way a huge allocation would.
func repeatCount(n *big.Int) (int, *Error) {
	if n.Sign() <= 0 {
		return 0, nil
	}
	if !n.IsInt64() || n.Int64() > 1<<28 {
		return 0, memoryError()
	}
	return int(n.Int64()), nil
}

func strMul(s string, n *big.Int) (Value, *Error) {
	c, err := repeatCount(n)
	if err != nil {
		return nil, err
	}
	if c == 0 {
		return mkStr(""), nil
	}
	return mkStr(strings.Repeat(s, c)), nil
}

func listMul(items []Value, n *big.Int) (Value, *Error) {
	c, err := repeatCount(n)
	if err != nil {
		return nil, err
	}
	out := make([]Value, 0, len(items)*c)
	for i := 0; i < c; i++ {
		out = append(out, items...)
	}
	return &listT{items: out}, nil
}

func tupleMul(items []Value, n *big.Int) (Value, *Error) {
	c, err := repeatCount(n)
	if err != nil {
		return nil, err
	}
	out := make([]Value, 0, len(items)*c)
	for i := 0; i < c; i++ {
		out = append(out, items...)
	}
	return tupleT{items: out}, nil
}

func trueDivBig(a, b *big.Int) (Value, *Error) {
	if b.Sign() == 0 {
		return nil, zeroDiv("division by zero")
	}
	af, aok := bigToFloat(a)
	bf, bok := bigToFloat(b)
	if !aok || !bok {
		return nil, overflowError("integer division result too large for a float")
	}
	if bf == 0 {
		return nil, zeroDiv("division by zero")
	}
	return floatT(af / bf), nil
}

func divOp(a, b Value) (Value, *Error) {
	return numOp("/", a, b, nil, nil)
}

func floordivOp(a, b Value) (Value, *Error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOp("//", a, b)
	}
	ab, aIsInt := asIntBig(a)
	bb, bIsInt := asIntBig(b)
	if aIsInt && bIsInt {
		if bb.Sign() == 0 {
			return nil, zeroDiv("integer division or modulo by zero")
		}
		return mkInt(floorDivBig(ab, bb)), nil
	}
	return numOp("//", a, b, func(x, y float64) float64 { return math.Floor(x / y) }, nil)
}

func floorDivBig(a, b *big.Int) *big.Int {
	q := new(big.Int)
	r := new(big.Int)
	q.QuoRem(a, b, r)
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, big.NewInt(1))
	}
	return q
}

func modOp(a, b Value) (Value, *Error) {
	if s, ok := a.(strT); ok {
		return strMod(s, b)
	}
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOp("%", a, b)
	}
	ab, aIsInt := asIntBig(a)
	bb, bIsInt := asIntBig(b)
	if aIsInt && bIsInt {
		if bb.Sign() == 0 {
			return nil, zeroDiv("integer division or modulo by zero")
		}
		return mkInt(modBig(ab, bb)), nil
	}
	return numOp("%", a, b, pyFmod, nil)
}

func modBig(a, b *big.Int) *big.Int {
	r := new(big.Int)
	r.Mod(a, b)
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		r.Add(r, b)
	}
	return r
}

// pyFmod implements Python's float modulo.
func pyFmod(a, b float64) float64 {
	r := math.Mod(a, b)
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

func powOp(a, b Value) (Value, *Error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOp("** or pow()", a, b)
	}
	ab, aIsInt := asIntBig(a)
	bb, bIsInt := asIntBig(b)
	if aIsInt && bIsInt {
		if bb.Sign() >= 0 {
			// Guard the result size the way a real allocation would.
			if bb.IsInt64() && int64(ab.BitLen()+1)*bb.Int64() > 1<<28 {
				return nil, memoryError()
			}
			return mkInt(new(big.Int).Exp(ab, bb, nil)), nil
		}
		// Negative exponent: float result.
		if ab.Sign() == 0 {
			return nil, zeroDiv("0.0 cannot be raised to a negative power")
		}
		af, err := intToFloat(ab)
		if err != nil {
			return nil, err
		}
		bf, err := intToFloat(bb)
		if err != nil {
			return nil, err
		}
		return floatPower(af, bf)
	}
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	if !aok {
		return nil, overflowError("int too large to convert to float")
	}
	if !bok {
		return nil, overflowError("int too large to convert to float")
	}
	if bf == 0 {
		return floatT(1), nil
	}
	return floatPower(af, bf)
}

// floatPower raises a float to a float, producing a complex when the
// base is negative and the exponent is fractional.
func floatPower(af, bf float64) (Value, *Error) {
	if af == 0 && bf < 0 {
		return nil, zeroDiv("0.0 cannot be raised to a negative power")
	}
	if af < 0 && !floatIsInt(bf) {
		// complex result
		re, im := cmplxPow(af, bf)
		return complexT{re: re, im: im}, nil
	}
	r := math.Pow(af, bf)
	if math.IsInf(r, 0) {
		return floatT(r), nil
	}
	return floatT(r), nil
}

func cmplxPow(a, b float64) (float64, float64) {
	// a^b = exp(b * ln(a)); for a < 0, ln(a) = ln|a| + i*pi
	mag := math.Pow(math.Abs(a), b)
	theta := math.Atan2(0, -1) // pi
	angle := b * theta
	return mag * math.Cos(angle), mag * math.Sin(angle)
}

// unaryOp implements unary +, - and ~.
func unaryOp(op string, a Value) (Value, *Error) {
	if u, ok := a.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	switch op {
	case "not":
		t, err := Truthy(a)
		if err != nil {
			return nil, typeErrOf(err)
		}
		return boolT(!t), nil
	case "add":
		switch a.(type) {
		case boolT, intT, floatT, complexT:
			ab, isInt := asBig(a)
			if isInt {
				return mkInt(new(big.Int).Set(ab)), nil
			}
			return a, nil
		}
		return nil, typeError("bad operand type for unary +: '%s'", TypeName(a))
	case "sub":
		switch x := a.(type) {
		case boolT:
			return intFromBool(!bool(x)), nil
		case intT:
			return mkInt(new(big.Int).Neg(x.n)), nil
		case floatT:
			return floatT(-float64(x)), nil
		case complexT:
			return complexT{re: -x.re, im: -x.im}, nil
		}
		return nil, typeError("bad operand type for unary -: '%s'", TypeName(a))
	case "invert":
		if ab, ok := asBig(a); ok {
			return mkInt(new(big.Int).Not(ab)), nil
		}
		return nil, typeError("bad operand type for unary ~: '%s'", TypeName(a))
	}
	return nil, typeError("bad operator")
}

// typeErrOf converts any error to an *Error.
func typeErrOf(err error) *Error {
	if e, ok := err.(*Error); ok {
		return e
	}
	return exc("RuntimeError", "%s", err.Error())
}
