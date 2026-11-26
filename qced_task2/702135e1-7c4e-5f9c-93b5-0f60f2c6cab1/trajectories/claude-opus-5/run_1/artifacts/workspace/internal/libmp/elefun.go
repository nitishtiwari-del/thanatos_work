package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Tuning parameters, as the original's pure-Python backend uses them.
const (
	expCoshCutoff    = 600
	expSeriesUCutoff = 1500

	cosSinCachePrec = 400
	cosSinCacheStep = 8

	maxLogIntCache = 2000

	logTaylorPrec      = 2500
	logTaylorShift     = 9
	logAgmMagPrecRatio = 20

	atanTaylorPrec  = 3000
	atanTaylorShift = 7
)

var (
	cosSinCache     = map[int][2]*big.Int{}
	logIntCache     = map[int]cachedFixed{}
	logTaylorCache  = map[[2]int][2]*big.Int{}
	atanTaylorCache = map[[2]int][2]*big.Int{}
)

type cachedFixed struct {
	value *big.Int
	prec  int
}

// cachePrecSteps maps a working precision to the precision at which Taylor
// series values are cached: about the next power of two plus twenty.
var cachePrecSteps = buildCachePrecSteps()

func buildCachePrecSteps() []int {
	steps := []int{22, 22}
	for k := 1; k <= bl(iz(logTaylorPrec)); k++ {
		v := 1 << uint(k)
		if v > logTaylorPrec {
			v = logTaylorPrec
		}
		v += 20
		for i := 0; i < 1<<uint(k-1); i++ {
			steps = append(steps, v)
		}
	}
	return steps
}

// fixedConst caches the fixed-point value of a mathematical constant,
// reproducing the original's constant_memo decorator.
type fixedConst struct {
	f        func(prec int) *big.Int
	memoPrec int
	memoVal  *big.Int
}

func newFixedConst(f func(prec int) *big.Int) *fixedConst {
	return &fixedConst{f: f, memoPrec: -1}
}

func (c *fixedConst) get(prec int) *big.Int {
	if prec <= c.memoPrec {
		return shr(c.memoVal, c.memoPrec-prec)
	}
	newprec := int(float64(prec)*1.05 + 10)
	c.memoVal = c.f(newprec)
	c.memoPrec = newprec
	return shr(c.memoVal, newprec-prec)
}

// defMpfConstant turns a fixed-point constant into a rounded mpf value. The
// constant must be positive with magnitude about one and round to floor.
func defMpfConstant(c *fixedConst) func(prec int, rnd string) Mpf {
	return func(prec int, rnd string) Mpf {
		wp := prec + 20
		v := c.get(wp)
		if rnd == RoundUp || rnd == RoundCeiling {
			v = addi(v, 1)
		}
		return Normalize(0, v, -wp, bl(v), prec, rnd)
	}
}

func bspAcot(q *big.Int, a, b int, hyperbolic bool) (*big.Int, *big.Int, *big.Int) {
	if b-a == 1 {
		a1 := iz(int64(2*a + 3))
		if hyperbolic || a&1 != 0 {
			return ione, mul(a1, mul(q, q)), a1
		}
		return iz(-1), mul(a1, mul(q, q)), a1
	}
	m := (a + b) / 2
	p1, q1, r1 := bspAcot(q, a, m, hyperbolic)
	p2, q2, r2 := bspAcot(q, m, b, hyperbolic)
	return add(mul(q2, p1), mul(r1, p2)), mul(q1, q2), mul(r1, r2)
}

// acotFixed computes acot(a) or acoth(a) for an integer a by binary splitting.
func acotFixed(a *big.Int, prec int, hyperbolic bool) *big.Int {
	n := int(0.35*float64(prec)/mathLogInt(a) + 20)
	p, q, _ := bspAcot(a, 0, n, hyperbolic)
	return fdiv(shl(add(p, q), prec), mul(q, a))
}

type machinTerm struct {
	c, n int64
}

// machin evaluates a Machin-like linear combination of acot or acoth values.
func machin(coefs []machinTerm, prec int, hyperbolic bool) *big.Int {
	extraprec := 10
	s := izero
	for _, t := range coefs {
		s = add(s, muli(acotFixed(iz(t.n), prec+extraprec, hyperbolic), t.c))
	}
	return shr(s, extraprec)
}

var ln2Fixed = newFixedConst(func(prec int) *big.Int {
	return machin([]machinTerm{{18, 26}, {-2, 4801}, {8, 8749}}, prec, true)
})

var ln10Fixed = newFixedConst(func(prec int) *big.Int {
	return machin([]machinTerm{{46, 31}, {34, 49}, {20, 161}}, prec, true)
})

// Constants of Chudnovsky's series for pi.
var (
	chudA = iz(13591409)
	chudB = iz(545140134)
	chudC = iz(640320)
	chudD = iz(12)
)

func bsChudnovsky(a, b int) (*big.Int, *big.Int, *big.Int) {
	if b-a == 1 {
		bb := iz(int64(b))
		g := iz(int64((6*b - 5) * (2*b - 1) * (6*b - 1)))
		p := fdivi(mul(ipow(bb, 3), ipow(chudC, 3)), 24)
		q := mul(g, add(chudA, mul(chudB, bb)))
		if b&1 != 0 {
			q = neg(q)
		}
		return g, p, q
	}
	mid := (a + b) / 2
	g1, p1, q1 := bsChudnovsky(a, mid)
	g2, p2, q2 := bsChudnovsky(mid, b)
	return mul(g1, g2), mul(p1, p2), add(mul(q1, p2), mul(q2, g1))
}

var piFixed = newFixedConst(func(prec int) *big.Int {
	// Chudnovsky's series gives 14.18 digits per term.
	n := int(float64(prec)/3.3219280948/14.181647462 + 2)
	_, p, q := bsChudnovsky(0, n)
	sqrtC := isqrtFast(shl(chudC, 2*prec))
	return fdiv(mul(p, mul(chudC, sqrtC)), mul(add(q, mul(chudA, p)), chudD))
})

var degreeFixed = newFixedConst(func(prec int) *big.Int {
	return fdivi(piFixed.get(prec), 180)
})

func bspe(a, b int) (*big.Int, *big.Int) {
	if b-a == 1 {
		return ione, iz(int64(b))
	}
	m := (a + b) / 2
	p1, q1 := bspe(a, m)
	p2, q2 := bspe(m, b)
	return add(mul(p1, q2), p2), mul(q1, q2)
}

var eFixed = newFixedConst(func(prec int) *big.Int {
	n := int(1.1*float64(prec)/math.Log(float64(prec)) + 20)
	p, q := bspe(0, n)
	return fdiv(shl(add(p, q), prec), q)
})

var phiFixed = newFixedConst(func(prec int) *big.Int {
	prec += 10
	a := add(isqrtFast(shl(ifive, 2*prec)), one1(prec))
	return shr(a, 11)
})

// The elementary constants as mpf values.
var (
	MpfPhi    = defMpfConstant(phiFixed)
	MpfPi     = defMpfConstant(piFixed)
	MpfE      = defMpfConstant(eFixed)
	MpfDegree = defMpfConstant(degreeFixed)
	MpfLn2    = defMpfConstant(ln2Fixed)
	MpfLn10   = defMpfConstant(ln10Fixed)
)

var lnSqrt2piFixed = newFixedConst(func(prec int) *big.Int {
	wp := prec + 10
	return ToFixed(MpfLn(MpfShift(MpfPi(wp, RoundFast), 1), wp, RoundFast), prec-1)
})

var sqrtpiFixed = newFixedConst(func(prec int) *big.Int {
	return sqrtFixed(piFixed.get(prec), prec)
})

// More constants built on the above.
var (
	MpfSqrtpi    = defMpfConstant(sqrtpiFixed)
	MpfLnSqrt2pi = defMpfConstant(lnSqrt2piFixed)
)

// MpfPow computes s**t, raising ComplexResult for a negative s with a
// fractional t.
func MpfPow(s, t Mpf, prec int, rnd string) Mpf {
	ssign := s.Sign
	tsign, tman, texp := t.Sign, t.Man, t.Exp
	if ssign != 0 && texp < 0 {
		pyerr.ComplexResult("negative number raised to a fractional power")
	}
	if texp >= 0 {
		n := shl(tman, texp)
		if tsign != 0 {
			n = neg(n)
		}
		return MpfPowInt(s, n, prec, rnd)
	}
	if texp == -1 {
		if tman.Cmp(ione) == 0 {
			if tsign != 0 {
				return MpfDiv(FOne, MpfSqrt(s, prec+10, reciprocalRnd(rnd)), prec, rnd)
			}
			return MpfSqrt(s, prec, rnd)
		}
		if tsign != 0 {
			return MpfPowInt(MpfSqrt(s, prec+10, reciprocalRnd(rnd)), neg(tman), prec, rnd)
		}
		return MpfPowInt(MpfSqrt(s, prec+10, rnd), tman, prec, rnd)
	}
	if s.Eq(FOne) {
		return FOne
	}
	c := MpfLn(s, prec+10, rnd)
	return MpfExp(MpfMul(t, c, 0, RoundFast), prec, rnd)
}

// intPowFixed computes the n-th power of a fixed-point number, returning a
// mantissa and exponent with man * 2**exp approximating y**n.
func intPowFixed(y *big.Int, n, prec int) (*big.Int, int) {
	if n == 2 {
		return mul(y, y), 0
	}
	bc := bl(y)
	exp := 0
	workprec := 2 * (prec + 4*bl(iz(int64(n))) + 4)
	pm, pe, pbc := ione, 0, 1
	for {
		if n&1 != 0 {
			pm = mul(pm, y)
			pe = pe + exp
			pbc += bc - 2
			pbc = pbc + bl(shr(pm, pbc))
			if pbc > workprec {
				pm = shr(pm, pbc-workprec)
				pe += pbc - workprec
				pbc = workprec
			}
			n--
			if n == 0 {
				break
			}
		}
		y = mul(y, y)
		exp = exp + exp
		bc = bc + bc - 2
		bc = bc + bl(shr(y, bc))
		if bc > workprec {
			y = shr(y, bc-workprec)
			exp += bc - workprec
			bc = workprec
		}
		n = n / 2
	}
	return pm, pe
}

// nthrootFixed refines a 50-bit estimate of the n-th root with Newton's
// method.
func nthrootFixed(y *big.Int, n, prec, exp1 int) *big.Int {
	start := 50
	y1 := shr(y, prec-n*start)
	var r *big.Int
	if f := toFloat(y1); math.IsInf(f, 0) {
		// The float estimate overflows; fall back to x**(1/n).
		f1 := FromInt(y1, start, RoundFast)
		fn := FromIntExact(int64(n))
		fr := MpfRdivInt(1, fn, start, RoundFast)
		r = ToIntFast(MpfPow(f1, fr, start, RoundFast))
	} else {
		r = floatToBig(math.Pow(f, 1.0/float64(n)))
	}
	extra := 10
	extra1 := n
	prevp := start
	for _, p := range giantSteps(start, prec+extra, 2) {
		pm, pe := intPowFixed(r, n-1, prevp)
		r2 := shr(pm, (n-1)*prevp-p-pe-extra1)
		b := fdiv(shl(y, 2*p-prec+extra1), r2)
		r = fdivi(add(b, muli(shl(r, p-prevp), int64(n-1))), int64(n))
		prevp = p
	}
	return r
}

// MpfNthroot computes the n-th root of a nonnegative value.
func MpfNthroot(s Mpf, n, prec int, rnd string) Mpf {
	sign, man, exp, bc := s.Sign, s.Man, s.Exp, s.BC
	if sign != 0 {
		pyerr.ComplexResult("nth root of a negative number")
	}
	if man.Sign() == 0 {
		if s.IsNan() {
			return FNan
		}
		if s.IsZero() {
			if n > 0 {
				return FZero
			}
			if n == 0 {
				return FOne
			}
			return FInf
		}
		if n == 0 {
			return FNan
		}
		if n < 0 {
			return FZero
		}
		return FInf
	}
	flagInverse := false
	extraInverse := 0
	if n < 2 {
		if n == 0 {
			return FOne
		}
		if n == 1 {
			return MpfPos(s, prec, rnd)
		}
		if n == -1 {
			return MpfDiv(FOne, s, prec, rnd)
		}
		rnd = reciprocalRnd(rnd)
		flagInverse = true
		extraInverse = 5
		prec += extraInverse
		n = -n
	}
	if n > 20 && (n >= 20000 || float64(prec) < 233+28.3*math.Pow(float64(n), 0.62)) {
		prec2 := prec + 10
		fn := FromIntExact(int64(n))
		nth := MpfRdivInt(1, fn, prec2, RoundFast)
		r := MpfPow(s, nth, prec2, rnd)
		v := Normalize(r.Sign, r.Man, r.Exp, r.BC, prec, rnd)
		if flagInverse {
			return MpfDiv(FOne, v, prec-extraInverse, rnd)
		}
		return v
	}
	prec2 := prec + 2*n - (prec % n)
	if n > 10 {
		prec2 += prec2 / 10
		prec2 = prec2 - prec2%n
	}
	shift := bc - prec2
	sign1 := 0
	es := exp + shift
	if es < 0 {
		sign1 = 1
		es = -es
	}
	if sign1 != 0 {
		shift += es % n
	} else {
		shift -= es % n
	}
	man = shr(man, shift)
	extra := 10
	exp1 := floorDivInt(exp+shift-(n-1)*prec2, n) - extra
	rndShift := int64(0)
	if flagInverse {
		if rnd == RoundUp || rnd == RoundCeiling {
			rndShift = 1
		}
	} else {
		if rnd == RoundDown || rnd == RoundFloor {
			rndShift = 1
		}
	}
	man = nthrootFixed(addi(man, rndShift), n, prec2, exp1)
	v := FromManExp(man, exp1, prec, rnd)
	if flagInverse {
		return MpfDiv(FOne, v, prec-extraInverse, rnd)
	}
	return v
}

// MpfCbrt computes the cube root of a nonnegative value.
func MpfCbrt(s Mpf, prec int, rnd string) Mpf {
	return MpfNthroot(s, 3, prec, rnd)
}

// logIntFixed computes log(n) for a small integer, caching the value.
func logIntFixed(n, prec int, ln2 *big.Int) *big.Int {
	if c, ok := logIntCache[n]; ok {
		if c.prec >= prec {
			return shr(c.value, c.prec-prec)
		}
	}
	wp := prec + 10
	v := ToFixed(MpfLn(FromIntExact(int64(n)), wp+5, RoundFast), wp)
	if n < maxLogIntCache {
		logIntCache[n] = cachedFixed{v, wp}
	}
	return shr(v, wp-prec)
}

// agmFixed computes agm(a, b) for values of about unit magnitude.
func agmFixed(a, b *big.Int, prec int) *big.Int {
	i := 0
	for {
		anew := shr(add(a, b), 1)
		if i > 4 && cmpi(abs(sub(a, anew)), 8) < 0 {
			return a
		}
		b = isqrtFast(mul(a, b))
		a = anew
		i++
	}
}

// logAgm computes -log(x) for 0 < x < 1 with the Sasaki-Kanada formula.
func logAgm(x *big.Int, prec int) *big.Int {
	x2 := mulShr(x, x, prec)
	s, a, b := x2, x2, x2
	for a.Sign() != 0 {
		b = mulShr(b, x2, prec)
		a = mulShr(a, b, prec)
		s = add(s, a)
	}
	s = add(s, one1(prec))
	s = mulShr(s, s, prec-2)
	s = mulShr(s, isqrtFast(shl(x, prec)), prec)
	t, a2, b2 := x, x, x
	for a2.Sign() != 0 {
		b2 = mulShr(b2, x2, prec)
		a2 = mulShr(a2, b2, prec)
		t = add(t, a2)
	}
	t = add(one1(prec), shl(t, 1))
	t = mulShr(t, t, prec)
	p := agmFixed(s, t, prec)
	return fdiv(shl(piFixed.get(prec), prec), p)
}

// logTaylor computes log(x) for x close to one; r square roots improve the
// convergence.
func logTaylor(x *big.Int, prec, r int) *big.Int {
	for i := 0; i < r; i++ {
		x = isqrtFast(shl(x, prec))
	}
	one := one1(prec)
	v := fdiv(shl(sub(x, one), prec), add(x, one))
	sign := v.Sign() < 0
	if sign {
		v = neg(v)
	}
	v2 := mulShr(v, v, prec)
	v4 := mulShr(v2, v2, prec)
	s0 := v
	s1 := fdivi(v, 3)
	v = mulShr(v, v4, prec)
	k := int64(5)
	for v.Sign() != 0 {
		s0 = add(s0, fdivi(v, k))
		k += 2
		s1 = add(s1, fdivi(v, k))
		v = mulShr(v, v4, prec)
		k += 2
	}
	s1 = mulShr(s1, v2, prec)
	s := shl(add(s0, s1), 1+r)
	if sign {
		return neg(s)
	}
	return s
}

// logTaylorCached computes log(x) for x in (0.5, 2) using cached values.
func logTaylorCached(x *big.Int, prec int) *big.Int {
	n := toIntExact(shr(x, prec-logTaylorShift))
	cachedPrec := cachePrecSteps[prec]
	dprec := cachedPrec - prec
	key := [2]int{n, cachedPrec}
	var a, logA *big.Int
	if v, ok := logTaylorCache[key]; ok {
		a, logA = v[0], v[1]
	} else {
		a = shl(iz(int64(n)), cachedPrec-logTaylorShift)
		logA = logTaylor(a, cachedPrec, 8)
		logTaylorCache[key] = [2]*big.Int{a, logA}
	}
	a = shr(a, dprec)
	logA = shr(logA, dprec)
	u := fdiv(shl(sub(x, a), prec), a)
	v := fdiv(shl(u, prec), add(shl(itwo, prec), u))
	v2 := mulShr(v, v, prec)
	v4 := mulShr(v2, v2, prec)
	s0 := v
	s1 := fdivi(v, 3)
	v = mulShr(v, v4, prec)
	k := int64(5)
	for v.Sign() != 0 {
		s0 = add(s0, fdivi(v, k))
		k += 2
		s1 = add(s1, fdivi(v, k))
		v = mulShr(v, v4, prec)
		k += 2
	}
	s1 = mulShr(s1, v2, prec)
	s := shl(add(s0, s1), 1)
	return add(logA, s)
}

// MpfLn computes the natural logarithm, raising ComplexResult for a negative
// argument.
func MpfLn(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			return FNinf
		}
		if x.IsInf() {
			return FInf
		}
		if x.IsNan() {
			return FNan
		}
	}
	if sign != 0 {
		pyerr.ComplexResult("logarithm of a negative number")
	}
	wp := prec + 20
	if man.Cmp(ione) == 0 {
		if exp == 0 {
			return FZero
		}
		return FromManExp(muli(ln2Fixed.get(wp), int64(exp)), -wp, prec, rnd)
	}
	mag := exp + bc
	absMag := iabs(mag)
	if absMag <= 1 {
		tsign := 1 - absMag
		var tman *big.Int
		if tsign != 0 {
			tman = sub(one1(bc), man)
		} else {
			tman = sub(man, one1(bc-1))
		}
		tbc := bl(tman)
		cancellation := bc - tbc
		if cancellation > wp {
			t := Normalize(tsign, tman, absMag-bc, tbc, tbc, RoundNearest)
			return MpfPerturb(t, tsign, prec, rnd)
		}
		wp += cancellation
		wpb := bl(iz(int64(wp)))
		if wpb <= cancellation {
			a := ToFixed(x, wp)
			s := logTaylor(a, wp, 0)
			return FromManExp(s, -wp, prec, rnd)
		}
	}
	if absMag > 10000 {
		if bl(iz(int64(absMag))) > wp {
			return FromManExp(muli(ln2Fixed.get(wp), int64(exp)), -wp, prec, rnd)
		}
	}
	var m *big.Int
	if wp <= logTaylorPrec {
		m = logTaylorCached(shl(man, wp-bc), wp)
		if mag != 0 {
			m = add(m, muli(ln2Fixed.get(wp), int64(mag)))
		}
	} else {
		optimalMag := -wp / logAgmMagPrecRatio
		n := optimalMag - mag
		x = MpfShift(x, n)
		wp += -optimalMag
		m = neg(logAgm(ToFixed(x, wp), wp))
		m = sub(m, muli(ln2Fixed.get(wp), int64(n)))
	}
	return FromManExp(m, -wp, prec, rnd)
}

// MpfLog1p computes log(1+x) accurately.
func MpfLog1p(x Mpf, prec int, rnd string) Mpf {
	wp := prec + 20
	wp2 := wp * 2
	if x.Exp+x.BC < -wp && (x.Man.Sign() != 0 || x.Exp != 0) {
		x2 := MpfSub(FOne, MpfShift(x, -1), wp2, rnd)
		return MpfMul(x, x2, wp, rnd)
	}
	return MpfLn(MpfAdd(FOne, x, wp2, rnd), wp, rnd)
}

// MpfLogHypot computes log(sqrt(a**2+b**2)) accurately.
func MpfLogHypot(a, b Mpf, prec int, rnd string) Mpf {
	if b.Man.Sign() == 0 {
		a, b = b, a
	}
	if a.Man.Sign() == 0 {
		if b.Man.Sign() == 0 {
			if a.IsZero() && b.IsZero() {
				return FNinf
			}
			if a.IsNan() || b.IsNan() {
				return FNan
			}
			return FInf
		}
		if a.IsZero() {
			return MpfLn(MpfAbs(b, 0, RoundFast), prec, rnd)
		}
		if a.IsNan() {
			return FNan
		}
		return FInf
	}
	a2 := MpfMul(a, a, 0, RoundFast)
	b2 := MpfMul(b, b, 0, RoundFast)
	extra := 20
	h2 := MpfAdd(a2, b2, prec+extra, RoundFast)
	cancelled := MpfAdd(h2, FNone, 10, RoundFast)
	magCancelled := cancelled.Exp + cancelled.BC
	if cancelled.IsZero() || magCancelled < -floorDivInt(extra, 2) {
		m := a2.Exp
		if b2.Exp < m {
			m = b2.Exp
		}
		h2 = MpfAdd(a2, b2, prec+extra-m, RoundFast)
	}
	return MpfShift(MpfLn(h2, prec, rnd), -1)
}

func atanNewton(x *big.Int, prec int) *big.Int {
	var r float64
	if prec >= 100 {
		r = math.Atan(toFloat(shr(x, prec-53)) / math.Pow(2, 53))
	} else {
		r = math.Atan(toFloat(x) / math.Pow(2, float64(prec)))
	}
	prevp := 50
	rr := shr(floatToBig(r*math.Pow(2, 53)), 53-prevp)
	extraP := 50
	for _, wp := range giantSteps(prevp, prec, 2) {
		wp += extraP
		rr = shl(rr, wp-prevp)
		cos, sin := cosSinFixed(rr, wp, nil)
		tan := fdiv(shl(sin, wp), cos)
		a := fdiv(shl(sub(tan, shr(x, prec-wp)), wp), add(one1(wp), shr(mul(tan, tan), wp)))
		rr = sub(rr, a)
		prevp = wp
	}
	return shr(rr, prevp-prec)
}

func atanTaylorGetCached(n, prec int) (*big.Int, *big.Int) {
	prec2 := (1 << uint(bl(iz(int64(prec-1))))) + 20
	dprec := prec2 - prec
	key := [2]int{n, prec2}
	var a, atanA *big.Int
	if v, ok := atanTaylorCache[key]; ok {
		a, atanA = v[0], v[1]
	} else {
		a = shl(iz(int64(n)), prec2-atanTaylorShift)
		atanA = atanNewton(a, prec2)
		atanTaylorCache[key] = [2]*big.Int{a, atanA}
	}
	return shr(a, dprec), shr(atanA, dprec)
}

func atanTaylor(x *big.Int, prec int) *big.Int {
	n := toIntExact(shr(x, prec-atanTaylorShift))
	a, atanA := atanTaylorGetCached(n, prec)
	d := sub(x, a)
	den := add(add(shr(mul(a, a), prec), shr(mul(a, d), prec)), one1(prec))
	v := fdiv(shl(d, prec), den)
	s0 := v
	v2 := shr(mul(v, v), prec)
	v4 := mulShr(v2, v2, prec)
	s1 := fdivi(v, 3)
	v = mulShr(v, v4, prec)
	k := int64(5)
	for v.Sign() != 0 {
		s0 = add(s0, fdivi(v, k))
		k += 2
		s1 = add(s1, fdivi(v, k))
		v = mulShr(v, v4, prec)
		k += 2
	}
	s1 = mulShr(s1, v2, prec)
	s := sub(s0, s1)
	return add(atanA, s)
}

func atanInf(sign, prec int, rnd string) Mpf {
	if sign == 0 {
		return MpfShift(MpfPi(prec, rnd), -1)
	}
	return MpfNeg(MpfShift(MpfPi(prec, negativeRnd(rnd)), -1), 0, RoundFast)
}

// MpfAtan computes the inverse tangent.
func MpfAtan(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			return FZero
		}
		if x.IsInf() {
			return atanInf(0, prec, rnd)
		}
		if x.IsNinf() {
			return atanInf(1, prec, rnd)
		}
		return FNan
	}
	mag := exp + bc
	if mag > prec+20 {
		return atanInf(sign, prec, rnd)
	}
	if -mag > prec+20 {
		return MpfPerturb(x, 1-sign, prec, rnd)
	}
	wp := prec + 30 + iabs(mag)
	reciprocal := false
	if mag >= 2 {
		x = MpfRdivInt(1, x, wp, RoundFast)
		reciprocal = true
	}
	t := ToFixed(x, wp)
	if sign != 0 {
		t = neg(t)
	}
	var a *big.Int
	if wp < atanTaylorPrec {
		a = atanTaylor(t, wp)
	} else {
		a = atanNewton(t, wp)
	}
	if reciprocal {
		a = sub(addi(shr(piFixed.get(wp), 1), 1), a)
	}
	if sign != 0 {
		a = neg(a)
	}
	return FromManExp(a, -wp, prec, rnd)
}

// MpfAtan2 computes the two-argument inverse tangent.
func MpfAtan2(y, x Mpf, prec int, rnd string) Mpf {
	if y.Man.Sign() == 0 {
		if y.IsZero() && !x.IsNan() {
			if MpfSign(x) >= 0 {
				return FZero
			}
			return MpfPi(prec, rnd)
		}
		if y.IsInf() || y.IsNinf() {
			if x.IsInf() {
				if y.IsInf() {
					return MpfShift(MpfPi(prec, rnd), -2)
				}
				r := negativeRnd(rnd)
				return MpfNeg(MpfShift(MpfPi(prec, r), -2), 0, RoundFast)
			}
			if x.IsNinf() {
				if y.IsInf() {
					return MpfShift(MpfMulIntSmall(MpfPi(prec, rnd), 3, prec, rnd), -2)
				}
				r := negativeRnd(rnd)
				return MpfNeg(MpfShift(MpfMulIntSmall(MpfPi(prec, r), 3, prec, r), -2), 0, RoundFast)
			}
			if y.IsInf() {
				return MpfShift(MpfPi(prec, rnd), -1)
			}
			return MpfNeg(MpfShift(MpfPi(prec, negativeRnd(rnd)), -1), 0, RoundFast)
		}
		return FNan
	}
	if y.Sign != 0 {
		return MpfNeg(MpfAtan2(MpfNeg(y, 0, RoundFast), x, prec, negativeRnd(rnd)), 0, RoundFast)
	}
	if x.Man.Sign() == 0 {
		if x.IsNan() {
			return FNan
		}
		if x.IsInf() {
			return FZero
		}
		if x.IsNinf() {
			return MpfPi(prec, rnd)
		}
		if y.IsZero() {
			return FZero
		}
		return MpfShift(MpfPi(prec, rnd), -1)
	}
	tquo := MpfAtan(MpfDiv(y, x, prec+4, RoundFast), prec+4, RoundFast)
	if x.Sign != 0 {
		return MpfAdd(MpfPi(prec+4, RoundFast), tquo, prec, rnd)
	}
	return MpfPos(tquo, prec, rnd)
}

// MpfAsin computes the inverse sine.
func MpfAsin(x Mpf, prec int, rnd string) Mpf {
	if x.BC+x.Exp > 0 && !x.Eq(FOne) && !x.Eq(FNone) {
		pyerr.ComplexResult("asin(x) is real only for -1 <= x <= 1")
	}
	wp := prec + 15
	a := MpfMul(x, x, 0, RoundFast)
	b := MpfAdd(FOne, MpfSqrt(MpfSub(FOne, a, wp, RoundFast), wp, RoundFast), wp, RoundFast)
	c := MpfDiv(x, b, wp, RoundFast)
	return MpfShift(MpfAtan(c, prec, rnd), 1)
}

// MpfAcos computes the inverse cosine.
func MpfAcos(x Mpf, prec int, rnd string) Mpf {
	if x.BC+x.Exp > 0 {
		if !x.Eq(FOne) && !x.Eq(FNone) {
			pyerr.ComplexResult("acos(x) is real only for -1 <= x <= 1")
		}
		if x.Eq(FNone) {
			return MpfPi(prec, rnd)
		}
	}
	wp := prec + 15
	a := MpfMul(x, x, 0, RoundFast)
	b := MpfSqrt(MpfSub(FOne, a, wp, RoundFast), wp, RoundFast)
	c := MpfDiv(b, MpfAdd(FOne, x, wp, RoundFast), wp, RoundFast)
	return MpfShift(MpfAtan(c, prec, rnd), 1)
}

// MpfAsinh computes the inverse hyperbolic sine.
func MpfAsinh(x Mpf, prec int, rnd string) Mpf {
	wp := prec + 20
	sign := x.Sign
	mag := x.Exp + x.BC
	if mag < -8 {
		if mag < -wp {
			return MpfPerturb(x, 1-sign, prec, rnd)
		}
		wp += -mag
	}
	q := MpfSqrt(MpfAdd(MpfMul(x, x, 0, RoundFast), FOne, wp, RoundFast), wp, RoundFast)
	q = MpfAdd(MpfAbs(x, 0, RoundFast), q, wp, RoundFast)
	if sign != 0 {
		return MpfNeg(MpfLn(q, prec, negativeRnd(rnd)), 0, RoundFast)
	}
	return MpfLn(q, prec, rnd)
}

// MpfAcosh computes the inverse hyperbolic cosine.
func MpfAcosh(x Mpf, prec int, rnd string) Mpf {
	wp := prec + 15
	if MpfCmp(x, FOne) == -1 {
		pyerr.ComplexResult("acosh(x) is real only for x >= 1")
	}
	q := MpfSqrt(MpfAdd(MpfMul(x, x, 0, RoundFast), FNone, wp, RoundFast), wp, RoundFast)
	return MpfLn(MpfAdd(x, q, wp, RoundFast), prec, rnd)
}

// MpfAtanh computes the inverse hyperbolic tangent.
func MpfAtanh(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 && exp != 0 {
		if x.IsZero() || x.IsNan() {
			return x
		}
		pyerr.ComplexResult("atanh(x) is real only for -1 <= x <= 1")
	}
	mag := bc + exp
	if mag > 0 {
		if mag == 1 && man.Cmp(ione) == 0 {
			if sign != 0 {
				return FNinf
			}
			return FInf
		}
		pyerr.ComplexResult("atanh(x) is real only for -1 <= x <= 1")
	}
	wp := prec + 15
	if mag < -8 {
		if mag < -wp {
			return MpfPerturb(x, sign, prec, rnd)
		}
		wp += -mag
	}
	a := MpfAdd(x, FOne, wp, RoundFast)
	b := MpfSub(FOne, x, wp, RoundFast)
	return MpfShift(MpfLn(MpfDiv(a, b, wp, RoundFast), prec, rnd), -1)
}

// MpfFibonacci computes the Fibonacci function.
func MpfFibonacci(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsNinf() {
			return FNan
		}
		return x
	}
	size := iabs(exp + bc)
	if exp >= 0 && sign == 0 {
		if size < 10 || size <= bl(iz(int64(prec))) {
			return FromInt(Ifib(ToIntFast(x)), prec, rnd)
		}
	}
	wp := prec + size + 20
	a := MpfPhi(wp, RoundFast)
	b := MpfAdd(MpfShift(a, 1), FNone, wp, RoundFast)
	u := MpfPow(a, x, wp, RoundFast)
	v := MpfCosPi(x, wp, RoundFast)
	v = MpfDiv(v, u, wp, RoundFast)
	u = MpfSub(u, v, wp, RoundFast)
	return MpfDiv(u, b, prec, rnd)
}

// exponentialSeries sums the Taylor series for exp, cosh/sinh or cos/sin.
// typ = 0 returns exp(x), typ = 1 returns (cosh(x), sinh(x)) and typ = 2
// returns (cos(x), sin(x)).
func exponentialSeries(x *big.Int, prec, typ int) (*big.Int, *big.Int) {
	sign := 0
	if x.Sign() < 0 {
		x = neg(x)
		sign = 1
	}
	r := int(0.5 * math.Sqrt(float64(prec)))
	xmag := bl(x) - prec
	if xmag+r > 0 {
		r = xmag + r
	} else {
		r = 0
	}
	m := r
	if -xmag > m {
		m = -xmag
	}
	extra := 10 + 2*m
	wp := prec + extra
	x = shl(x, extra-r)
	one := one1(wp)
	alt := typ == 2
	var c *big.Int
	if prec < expSeriesUCutoff {
		x2 := mulShr(x, x, wp)
		a := x2
		x4 := mulShr(x2, x2, wp)
		s0, s1 := izero, izero
		k := int64(2)
		for a.Sign() != 0 {
			a = fdivi(a, (k-1)*k)
			s0 = add(s0, a)
			k += 2
			a = fdivi(a, (k-1)*k)
			s1 = add(s1, a)
			k += 2
			a = mulShr(a, x4, wp)
		}
		s1 = mulShr(x2, s1, wp)
		if alt {
			c = add(sub(s1, s0), one)
		} else {
			c = add(add(s1, s0), one)
		}
	} else {
		u := int(0.3 * math.Pow(float64(prec), 0.35))
		x2 := mulShr(x, x, wp)
		a := x2
		xpowers := []*big.Int{one, x2}
		for i := 1; i < u; i++ {
			xpowers = append(xpowers, mulShr(xpowers[len(xpowers)-1], x2, wp))
		}
		sums := make([]*big.Int, u)
		for i := range sums {
			sums[i] = izero
		}
		k := int64(2)
		for a.Sign() != 0 {
			for i := 0; i < u; i++ {
				a = fdivi(a, (k-1)*k)
				if alt && k&2 != 0 {
					sums[i] = sub(sums[i], a)
				} else {
					sums[i] = add(sums[i], a)
				}
				k += 2
			}
			a = mulShr(a, xpowers[len(xpowers)-1], wp)
		}
		for i := 1; i < u; i++ {
			sums[i] = mulShr(sums[i], xpowers[i], wp)
		}
		c = one
		for _, v := range sums {
			c = add(c, v)
		}
	}
	if typ == 0 {
		s := isqrtFast(sub(mul(c, c), shl(one, wp)))
		var v *big.Int
		if sign != 0 {
			v = sub(c, s)
		} else {
			v = add(c, s)
		}
		for i := 0; i < r; i++ {
			v = mulShr(v, v, wp)
		}
		return shr(v, extra), nil
	}
	pshift := wp - 1
	for i := 0; i < r; i++ {
		c = sub(shr(mul(c, c), pshift), one)
	}
	s := isqrtFast(abs(sub(shl(one, wp), mul(c, c))))
	if sign != 0 {
		s = neg(s)
	}
	return shr(c, extra), shr(s, extra)
}

// expBasecase computes exp(x) as a fixed-point number.
func expBasecase(x *big.Int, prec int) *big.Int {
	if prec > expCoshCutoff {
		v, _ := exponentialSeries(x, prec, 0)
		return v
	}
	r := int(math.Sqrt(float64(prec)))
	prec += r
	one := one1(prec)
	s0, s1 := one, one
	k := int64(2)
	x2 := mulShr(x, x, prec)
	a := x2
	for a.Sign() != 0 {
		a = fdivi(a, k)
		s0 = add(s0, a)
		k++
		a = fdivi(a, k)
		s1 = add(s1, a)
		k++
		a = mulShr(a, x2, prec)
	}
	s1 = mulShr(s1, x, prec)
	s := add(s0, s1)
	u := r
	for r != 0 {
		s = mulShr(s, s, prec)
		r--
	}
	return shr(s, u)
}

// expExpnegBasecase computes exp(x) and exp(-x).
func expExpnegBasecase(x *big.Int, prec int) (*big.Int, *big.Int) {
	if prec > expCoshCutoff {
		cosh, sinh := exponentialSeries(x, prec, 1)
		return add(cosh, sinh), sub(cosh, sinh)
	}
	a := expBasecase(x, prec)
	b := fdiv(one1(prec+prec), a)
	return a, b
}

// cosSinBasecase computes cos(x), sin(x) for x in [0, pi/2).
func cosSinBasecase(x *big.Int, prec int) (*big.Int, *big.Int) {
	if prec > cosSinCachePrec {
		return exponentialSeries(x, prec, 2)
	}
	precs := prec - cosSinCacheStep
	t := shr(x, precs)
	n := toIntExact(t)
	if _, ok := cosSinCache[n]; !ok {
		w := shl(t, 10+cosSinCachePrec-cosSinCacheStep)
		cosT, sinT := exponentialSeries(w, 10+cosSinCachePrec, 2)
		cosSinCache[n] = [2]*big.Int{shr(cosT, 10), shr(sinT, 10)}
	}
	cached := cosSinCache[n]
	offset := cosSinCachePrec - prec
	cosT := shr(cached[0], offset)
	sinT := shr(cached[1], offset)
	x = sub(x, shl(t, precs))
	cos := one1(prec)
	sin := x
	k := int64(2)
	a := neg(mulShr(x, x, prec))
	for a.Sign() != 0 {
		a = fdivi(a, k)
		cos = add(cos, a)
		k++
		a = mulShr(a, x, prec)
		a = fdivi(a, k)
		sin = add(sin, a)
		k++
		a = neg(mulShr(a, x, prec))
	}
	return shr(sub(mul(cos, cosT), mul(sin, sinT)), prec),
		shr(add(mul(sin, cosT), mul(cos, sinT)), prec)
}

// MpfExp computes the exponential function.
func MpfExp(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() != 0 {
		mag := bc + exp
		wp := prec + 14
		if sign != 0 {
			man = neg(man)
		}
		if prec > 600 && exp >= 0 {
			e := MpfE(wp+int(1.45*float64(mag)), RoundFast)
			return MpfPowInt(e, shl(man, exp), prec, rnd)
		}
		if mag < -wp {
			return MpfPerturb(FOne, sign, prec, rnd)
		}
		var t *big.Int
		n := 0
		if mag > 1 {
			wpmod := wp + mag
			offset := exp + wpmod
			t = shl(man, offset)
			lg2 := ln2Fixed.get(wpmod)
			var q *big.Int
			q, t = fdivmod(t, lg2)
			n = toIntExact(q)
			t = shr(t, mag)
		} else {
			offset := exp + wp
			t = shl(man, offset)
		}
		m := expBasecase(t, wp)
		return FromManExp(m, n-wp, prec, rnd)
	}
	if exp == 0 {
		return FOne
	}
	if x.IsNinf() {
		return FZero
	}
	return x
}

// MpfCoshSinh computes cosh(x) and sinh(x), or tanh(x) when tanh is set.
func MpfCoshSinh(x Mpf, prec int, rnd string, tanh bool) (Mpf, Mpf) {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 && exp != 0 {
		if tanh {
			if x.IsInf() {
				return FOne, FZero
			}
			if x.IsNinf() {
				return FNone, FZero
			}
			return FNan, FZero
		}
		if x.IsInf() {
			return FInf, FInf
		}
		if x.IsNinf() {
			return FInf, FNinf
		}
		return FNan, FNan
	}
	mag := exp + bc
	wp := prec + 14
	if mag < -4 {
		if mag < -wp {
			if tanh {
				return MpfPerturb(x, 1-sign, prec, rnd), FZero
			}
			cosh := MpfPerturb(FOne, 0, prec, rnd)
			sinh := MpfPerturb(x, sign, prec, rnd)
			return cosh, sinh
		}
		wp += -mag
	}
	if mag > 10 {
		if mag-1 >= 62 || 3*(int64(1)<<uint(mag-1)) > int64(wp) {
			if tanh {
				v := FOne
				if sign != 0 {
					v = FNone
				}
				return MpfPerturb(v, 1-sign, prec, rnd), FZero
			}
			c := MpfShift(MpfExp(MpfAbs(x, 0, RoundFast), prec, rnd), -1)
			s := c
			if sign != 0 {
				s = MpfNeg(s, 0, RoundFast)
			}
			return c, s
		}
	}
	var t *big.Int
	n := 0
	if mag > 1 {
		wpmod := wp + mag
		offset := exp + wpmod
		t = shl(man, offset)
		lg2 := ln2Fixed.get(wpmod)
		var q *big.Int
		q, t = fdivmod(t, lg2)
		n = toIntExact(q)
		t = shr(t, mag)
	} else {
		offset := exp + wp
		t = shl(man, offset)
	}
	a, b := expExpnegBasecase(t, wp)
	cosh := add(a, shr(b, 2*n))
	sinh := sub(a, shr(b, 2*n))
	if sign != 0 {
		sinh = neg(sinh)
	}
	if tanh {
		m := fdiv(shl(sinh, wp), cosh)
		return FromManExp(m, -wp, prec, rnd), FZero
	}
	return FromManExp(cosh, n-wp-1, prec, rnd), FromManExp(sinh, n-wp-1, prec, rnd)
}

// modPi2 reduces a fixed-point argument to the standard interval.
func modPi2(man *big.Int, exp, mag, wp int) (*big.Int, int, int) {
	var t *big.Int
	n := 0
	if mag > 0 {
		i := 0
		for {
			cancellationPrec := 20 << uint(i)
			wpmod := wp + mag + cancellationPrec
			pi2 := piFixed.get(wpmod - 1)
			pi4 := shr(pi2, 1)
			offset := wpmod + exp
			t = shl(man, offset)
			q, y := fdivmod(t, pi2)
			var small *big.Int
			if y.Cmp(pi4) > 0 {
				small = sub(pi2, y)
			} else {
				small = y
			}
			if shr(small, wp+mag-10).Sign() != 0 {
				n = toIntExact(q)
				t = shr(y, mag)
				wp = wpmod - mag
				break
			}
			i++
		}
	} else {
		wp += -mag
		offset := exp + wp
		t = shl(man, offset)
	}
	return t, n, wp
}

// MpfCosSin computes cos and sin. which selects the result: 0 for both,
// 1 for cos, 2 for sin and 3 for tan. With pi set, the argument is scaled
// by pi.
func MpfCosSin(x Mpf, prec int, rnd string, which int, pi bool) (Mpf, Mpf) {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		var c, s Mpf
		if exp != 0 {
			c, s = FNan, FNan
		} else {
			c, s = FOne, FZero
		}
		switch which {
		case 0:
			return c, s
		case 1:
			return c, FZero
		case 2, 3:
			return s, FZero
		}
	}

	mag := bc + exp
	wp := prec + 10

	if mag < 0 && mag < -wp {
		if pi {
			x = MpfMul(x, MpfPi(wp, RoundFast), 0, RoundFast)
		}
		c := MpfPerturb(FOne, 1, prec, rnd)
		s := MpfPerturb(x, 1-sign, prec, rnd)
		switch which {
		case 0:
			return c, s
		case 1:
			return c, FZero
		case 2:
			return s, FZero
		case 3:
			return MpfPerturb(x, sign, prec, rnd), FZero
		}
	}
	var t *big.Int
	n := 0
	if pi {
		if exp >= -1 {
			var c, s Mpf
			if exp == -1 {
				c = FZero
				if (man.Bit(1) == 1) != (sign != 0) {
					s = FNone
				} else {
					s = FOne
				}
			} else if exp == 0 {
				c, s = FNone, FZero
			} else {
				c, s = FOne, FZero
			}
			switch which {
			case 0:
				return c, s
			case 1:
				return c, FZero
			case 2:
				return s, FZero
			case 3:
				return MpfDiv(s, c, prec, rnd), FZero
			}
		}
		// Subtract the nearest half-integer.
		nb := shr(addi(shr(man, -exp-2), 1), 1)
		man = sub(man, shl(nb, -exp-1))
		n = toIntExact(nb)
		mag2 := bl(man) + exp
		wp = prec + 10 - mag2
		offset := exp + wp
		t = shl(man, offset)
		t = mulShr(t, piFixed.get(wp), wp)
	} else {
		t, n, wp = modPi2(man, exp, mag, wp)
	}
	c, s := cosSinBasecase(t, wp)
	switch n & 3 {
	case 1:
		c, s = neg(s), c
	case 2:
		c, s = neg(c), neg(s)
	case 3:
		c, s = s, neg(c)
	}
	if sign != 0 {
		s = neg(s)
	}
	switch which {
	case 0:
		return FromManExp(c, -wp, prec, rnd), FromManExp(s, -wp, prec, rnd)
	case 1:
		return FromManExp(c, -wp, prec, rnd), FZero
	case 2:
		return FromManExp(s, -wp, prec, rnd), FZero
	}
	return FromRational(s, c, prec, rnd), FZero
}

// MpfCos computes the cosine.
func MpfCos(x Mpf, prec int, rnd string) Mpf {
	c, _ := MpfCosSin(x, prec, rnd, 1, false)
	return c
}

// MpfSin computes the sine.
func MpfSin(x Mpf, prec int, rnd string) Mpf {
	s, _ := MpfCosSin(x, prec, rnd, 2, false)
	return s
}

// MpfTan computes the tangent.
func MpfTan(x Mpf, prec int, rnd string) Mpf {
	t, _ := MpfCosSin(x, prec, rnd, 3, false)
	return t
}

// MpfCosSinPi computes cos(pi*x) and sin(pi*x).
func MpfCosSinPi(x Mpf, prec int, rnd string) (Mpf, Mpf) {
	return MpfCosSin(x, prec, rnd, 0, true)
}

// MpfCosPi computes cos(pi*x).
func MpfCosPi(x Mpf, prec int, rnd string) Mpf {
	c, _ := MpfCosSin(x, prec, rnd, 1, true)
	return c
}

// MpfSinPi computes sin(pi*x).
func MpfSinPi(x Mpf, prec int, rnd string) Mpf {
	s, _ := MpfCosSin(x, prec, rnd, 2, true)
	return s
}

// MpfCosh computes the hyperbolic cosine.
func MpfCosh(x Mpf, prec int, rnd string) Mpf {
	c, _ := MpfCoshSinh(x, prec, rnd, false)
	return c
}

// MpfSinh computes the hyperbolic sine.
func MpfSinh(x Mpf, prec int, rnd string) Mpf {
	_, s := MpfCoshSinh(x, prec, rnd, false)
	return s
}

// MpfTanh computes the hyperbolic tangent.
func MpfTanh(x Mpf, prec int, rnd string) Mpf {
	t, _ := MpfCoshSinh(x, prec, rnd, true)
	return t
}

// cosSinFixed computes cos and sin of a fixed-point number.
func cosSinFixed(x *big.Int, prec int, pi2 *big.Int) (*big.Int, *big.Int) {
	if pi2 == nil {
		pi2 = piFixed.get(prec - 1)
	}
	q, t := fdivmod(x, pi2)
	n := toIntExact(q)
	c, s := cosSinBasecase(t, prec)
	switch n & 3 {
	case 0:
		return c, s
	case 1:
		return neg(s), c
	case 2:
		return neg(c), neg(s)
	}
	return s, neg(c)
}

// expFixed computes exp of a fixed-point number.
func expFixed(x *big.Int, prec int, ln2 *big.Int) *big.Int {
	if ln2 == nil {
		ln2 = ln2Fixed.get(prec)
	}
	q, t := fdivmod(x, ln2)
	n := toIntExact(q)
	v := expBasecase(t, prec)
	if n >= 0 {
		return shl(v, n)
	}
	return shr(v, -n)
}
