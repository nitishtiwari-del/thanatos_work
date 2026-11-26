package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Tuning parameters of the gamma function, as in the original.
const (
	maxGammaTaylorPrec = 5000
	gammaStirlingBeta  = 0.2

	smallFactorialCacheSize = 150
)

var (
	gammaTaylorCache     = map[int][]*big.Int{}
	gammaTaylorCacheKeys []int
	gammaStirlingCache   = map[int]stirlingCoef{}
	smallFactorialCache  = buildSmallFactorialCache()
)

type stirlingCoef struct {
	p, q   *big.Int
	pb, qb int
}

func buildSmallFactorialCache() []Mpf {
	c := make([]Mpf, smallFactorialCacheSize+1)
	for n := 0; n <= smallFactorialCacheSize; n++ {
		c[n] = FromInt(Ifac(n), 0, RoundFast)
	}
	return c
}

// zetaArray computes zeta(n) for n = 0..N+1 as fixed-point numbers.
func zetaArray(n, prec int) []*big.Int {
	extra := 30
	wp := prec + extra
	zetaValues := make([]*big.Int, n+2)
	for i := range zetaValues {
		zetaValues[i] = izero
	}
	pi := piFixed.get(wp)
	one := one1(wp)
	zetaValues[0] = fdivi(neg(one), 2)
	f2pi := MpfShift(MpfPi(wp, RoundFast), 1)
	exp2pi := MpfExp(f2pi, wp, RoundFast)
	exp2piK := exp2pi
	type pair struct{ q1, q2 *big.Int }
	var exps3 []pair
	for k := 1; ; k++ {
		tp := wp - 9*k
		if tp < 1 {
			break
		}
		q1 := MpfDiv(FOne, MpfSub(exp2piK, FOne, tp, RoundFast), tp, RoundFast)
		q2 := MpfMul(exp2piK, MpfMul(q1, q1, tp, RoundFast), tp, RoundFast)
		q1f := ToFixed(q1, wp)
		q2f := ToFixed(q2, wp)
		q2f = shr(mul(muli(q2f, int64(k)), pi), wp)
		exps3 = append(exps3, pair{q1f, q2f})
		exp2piK = MpfMul(exp2piK, exp2pi, wp, RoundFast)
	}
	for m := 3; m <= n; m += 2 {
		s := izero
		k := int64(1)
		for _, e := range exps3 {
			var t *big.Int
			if m%4 == 3 {
				t = fdiv(e.q1, ipowi(k, m))
			} else {
				u := int64((m - 1) / 4)
				t = fdiv(add(e.q1, fdiv(e.q2, iz(u))), ipowi(k, m))
			}
			if t.Sign() == 0 {
				break
			}
			s = add(s, t)
			k++
		}
		zetaValues[m] = muli(s, -2)
	}
	b := make([]Mpf, n+2)
	for k := 0; k <= n+1; k++ {
		b[k] = MpfAbs(MpfBernoulli(k, wp, RoundFast, false), 0, RoundFast)
	}
	fpi := MpfPowIntSmall(MpfShift(MpfPi(wp, RoundFast), 1), 2, wp, RoundFast)
	piPow := MpfDiv(fpi, FromIntExact(4), wp, RoundFast)
	for m := 2; m <= n+1; m += 2 {
		z := MpfMul(b[m], piPow, wp, RoundFast)
		zetaValues[m] = ToFixed(z, wp)
		piPow = MpfMul(piPow, fpi, wp, RoundFast)
		piPow = MpfDiv(piPow, FromIntExact(int64((m+1)*(m+2))), wp, RoundFast)
	}
	reciprocalPi := fdiv(shl(one, wp), pi)
	for m := 3; m <= n; m += 4 {
		u := (m - 3) / 4
		s := fdivi(muli(zetaValues[4*u+4], int64(4*u+7)), 4)
		for k := 1; k <= u; k++ {
			s = sub(s, shr(mul(zetaValues[4*k], zetaValues[4*u+4-4*k]), wp))
		}
		zetaValues[m] = add(zetaValues[m], shr(muli(mul(s, reciprocalPi), 2), wp))
	}
	for m := 5; m <= n; m += 4 {
		u := (m - 1) / 4
		s := muli(zetaValues[4*u+2], int64(2*u+1))
		for k := 1; k <= 2*u; k++ {
			p := muli(mul(zetaValues[2*k], zetaValues[4*u+2-2*k]), int64(2*k))
			if k&1 != 0 {
				p = neg(p)
			}
			s = add(s, shr(p, wp))
		}
		zetaValues[m] = add(zetaValues[m], fdivi(shr(mul(s, reciprocalPi), wp), int64(2*u)))
	}
	out := make([]*big.Int, len(zetaValues))
	for i, v := range zetaValues {
		out[i] = shr(v, extra)
	}
	return out
}

// gammaTaylorCoefficients returns the Taylor coefficients of 1/gamma(1+x) as
// fixed-point numbers, together with their precision.
func gammaTaylorCoefficients(inprec int) ([]*big.Int, int) {
	var prec int
	if inprec < 400 {
		prec = inprec + (10 - inprec%10)
	} else if inprec < 1000 {
		prec = inprec + (30 - inprec%30)
	} else {
		prec = inprec
	}
	if v, ok := gammaTaylorCache[prec]; ok {
		return v, prec
	}

	var n int
	if prec < 1000 {
		n = int(math.Pow(float64(prec), 0.76) + 2)
	} else {
		n = int(math.Pow(float64(prec), 0.787) + 2)
	}

	// Reuse higher precision values, in insertion order as the original's
	// dictionary iteration does.
	for _, cprec := range gammaTaylorCacheKeys {
		if cprec > prec {
			cached := gammaTaylorCache[cprec]
			tail := cached
			if len(cached) > n {
				tail = cached[len(cached)-n:]
			}
			coeffs := make([]*big.Int, len(tail))
			for i, x := range tail {
				coeffs[i] = shr(x, cprec-prec)
			}
			if inprec < 1000 {
				setGammaTaylorCache(prec, coeffs)
			}
			return coeffs, prec
		}
	}

	if prec > 1000 {
		prec = int(float64(prec) * 1.2)
	}

	wp := prec + 20
	a := make([]*big.Int, n)
	for i := range a {
		a[i] = izero
	}
	if n > 1 {
		a[1] = one1(wp)
	}
	if n > 2 {
		a[2] = eulerFixed.get(wp)
	}
	zetaValues := zetaArray(n, wp)
	for k := 3; k < n; k++ {
		v := shr(neg(mul(a[2], a[k-1])), wp)
		for j := 2; j < k; j++ {
			p := mul(zetaValues[j], a[k-j])
			if j&1 != 0 {
				p = neg(p)
			}
			v = add(v, shr(p, wp))
		}
		v = fdivi(v, int64(1-k))
		a[k] = v
	}
	out := make([]*big.Int, 0, n)
	for i := len(a) - 1; i >= 1; i-- {
		out = append(out, shr(a[i], 20))
	}
	setGammaTaylorCache(prec, out)
	return gammaTaylorCoefficients(inprec)
}

func setGammaTaylorCache(prec int, coeffs []*big.Int) {
	if _, ok := gammaTaylorCache[prec]; !ok {
		gammaTaylorCacheKeys = append(gammaTaylorCacheKeys, prec)
	}
	gammaTaylorCache[prec] = coeffs
}

// gammaFixedTaylor evaluates the gamma function from the Taylor series of
// 1/gamma. typ selects gamma, the reciprocal or the logarithm.
func gammaFixedTaylor(xmpf Mpf, x *big.Int, wp, prec int, rnd string, typ int) Mpf {
	nearestInt := shr(addi(shr(x, wp-1), 1), 1)
	one := one1(wp)
	coeffs, cwp := gammaTaylorCoefficients(wp)
	if nearestInt.Sign() > 0 {
		ni := toIntExact(nearestInt)
		r := one
		for i := 0; i < ni-1; i++ {
			x = sub(x, one)
			r = mulShr(r, x, wp)
		}
		x = sub(x, one)
		p := izero
		for _, c := range coeffs {
			p = add(c, shr(mul(x, p), wp))
		}
		p = shr(p, cwp-wp)
		switch typ {
		case 0:
			return FromManExp(fdiv(shl(r, wp), p), -wp, prec, rnd)
		case 2:
			return MpfShift(FromRational(p, shl(r, wp), prec, rnd), wp)
		case 3:
			return MpfLn(MpfAbs(FromManExp(fdiv(shl(r, wp), p), -wp, 0, RoundFast), 0, RoundFast), prec, rnd)
		}
		return FZero
	}
	ni := toIntExact(neg(nearestInt))
	r := one
	for i := 0; i < ni; i++ {
		r = mulShr(r, x, wp)
		x = add(x, one)
	}
	p := izero
	for _, c := range coeffs {
		p = add(c, shr(mul(x, p), wp))
	}
	p = shr(p, cwp-wp)
	if wp-bl(x) > 10 {
		// The argument passes very close to zero; use a floating-point
		// multiply to keep the accuracy.
		g := MpfAdd(xmpf, FromIntExact(int64(ni)), 0, RoundFast)
		rr := FromManExp(mul(p, r), -wp-wp, 0, RoundFast)
		rr = MpfMul(rr, g, wp, RoundFast)
		switch typ {
		case 0:
			return MpfDiv(FOne, rr, prec, rnd)
		case 2:
			return MpfPos(rr, prec, rnd)
		case 3:
			return MpfLn(MpfAbs(MpfDiv(FOne, rr, wp, RoundFast), 0, RoundFast), prec, rnd)
		}
		return FZero
	}
	rr := FromManExp(mul(mul(x, p), r), -3*wp, 0, RoundFast)
	switch typ {
	case 0:
		return MpfDiv(FOne, rr, prec, rnd)
	case 2:
		return MpfPos(rr, prec, rnd)
	case 3:
		return MpfNeg(MpfLn(MpfAbs(rr, 0, RoundFast), prec, rnd), 0, RoundFast)
	}
	return FZero
}

func stirlingCoefficient(n int) stirlingCoef {
	if c, ok := gammaStirlingCache[n]; ok {
		return c
	}
	p, q := Bernfrac(n, false)
	q = mul(q, iz(int64(n*(n-1))))
	c := stirlingCoef{p, q, bl(p), bl(q)}
	gammaStirlingCache[n] = c
	return c
}

// realStirlingSeries sums the rational part of Stirling's expansion.
func realStirlingSeries(x *big.Int, prec int) *big.Int {
	t := fdiv(one1(prec+prec), x)
	u := mulShr(t, t, prec)
	s := sub(lnSqrt2piFixed.get(prec), x)
	s = add(s, fdivi(t, 12))
	t = mulShr(t, u, prec)
	s = sub(s, fdivi(t, 360))
	t = mulShr(t, u, prec)
	s = add(s, fdivi(t, 1260))
	t = mulShr(t, u, prec)
	s = sub(s, fdivi(t, 1680))
	t = mulShr(t, u, prec)
	if t.Sign() == 0 {
		return s
	}
	s = add(s, fdivi(t, 1188))
	t = mulShr(t, u, prec)
	s = sub(s, fdivi(muli(t, 691), 360360))
	t = mulShr(t, u, prec)
	s = add(s, fdivi(t, 156))
	t = mulShr(t, u, prec)
	if t.Sign() == 0 {
		return s
	}
	s = sub(s, fdivi(muli(t, 3617), 122400))
	t = mulShr(t, u, prec)
	s = add(s, fdivi(muli(t, 43867), 244188))
	t = mulShr(t, u, prec)
	s = sub(s, fdivi(muli(t, 174611), 125400))
	t = mulShr(t, u, prec)
	if t.Sign() == 0 {
		return s
	}
	k := 22
	usize := bl(u)
	tsize := bl(t)
	texp := 0
	for {
		c := stirlingCoefficient(k)
		p := c.p
		termMag := tsize + c.pb + texp
		shift := -texp
		if m := c.pb - termMag; m > 0 && shift < m {
			p = shr(p, m)
			shift -= m
		}
		if m := tsize - termMag; m > 0 && shift < m {
			shift -= m
		}
		term := shr(fdiv(mul(t, p), c.q), shift)
		if term.Sign() == 0 {
			break
		}
		s = add(s, term)
		t = shr(mul(t, u), usize)
		texp -= prec - usize
		k += 2
	}
	return s
}

// complexStirlingSeries sums the rational part of Stirling's expansion for a
// complex argument.
func complexStirlingSeries(x, y *big.Int, prec int) (*big.Int, *big.Int) {
	m := shr(add(mul(x, x), mul(y, y)), prec)
	tre := fdiv(shl(x, prec), m)
	tim := fdiv(shl(neg(y), prec), m)
	ure := shr(sub(mul(tre, tre), mul(tim, tim)), prec)
	uim := shr(mul(tim, tre), prec-1)
	sre := sub(lnSqrt2piFixed.get(prec), x)
	sim := neg(y)

	advance := func() {
		tre, tim = shr(sub(mul(tre, ure), mul(tim, uim)), prec),
			shr(add(mul(tre, uim), mul(tim, ure)), prec)
	}
	addTerm := func(num int64, den int64, sign int) {
		a := fdivi(muli(tre, num), den)
		b := fdivi(muli(tim, num), den)
		if sign < 0 {
			sre = sub(sre, a)
			sim = sub(sim, b)
		} else {
			sre = add(sre, a)
			sim = add(sim, b)
		}
	}
	small := func() bool {
		return cmpi(add(abs(tre), abs(tim)), 5) < 0
	}

	addTerm(1, 12, 1)
	advance()
	addTerm(1, 360, -1)
	advance()
	addTerm(1, 1260, 1)
	advance()
	addTerm(1, 1680, -1)
	advance()
	if small() {
		return sre, sim
	}
	addTerm(1, 1188, 1)
	advance()
	addTerm(691, 360360, -1)
	advance()
	addTerm(1, 156, 1)
	advance()
	if small() {
		return sre, sim
	}
	addTerm(3617, 122400, -1)
	advance()
	addTerm(43867, 244188, 1)
	advance()
	addTerm(174611, 125400, -1)
	advance()
	if small() {
		return sre, sim
	}

	k := 22
	usize := bl(abs(ure))
	if b := bl(abs(uim)); b > usize {
		usize = b
	}
	tsize := bl(abs(tre))
	if b := bl(abs(tim)); b > tsize {
		tsize = b
	}
	texp := 0
	for {
		c := stirlingCoefficient(k)
		p := c.p
		termMag := tsize + c.pb + texp
		shift := -texp
		if m := c.pb - termMag; m > 0 && shift < m {
			p = shr(p, m)
			shift -= m
		}
		if m := tsize - termMag; m > 0 && shift < m {
			shift -= m
		}
		termre := shr(fdiv(mul(tre, p), c.q), shift)
		termim := shr(fdiv(mul(tim, p), c.q), shift)
		if cmpi(add(abs(termre), abs(termim)), 5) < 0 {
			break
		}
		sre = add(sre, termre)
		sim = add(sim, termim)
		tre, tim = shr(sub(mul(tre, ure), mul(tim, uim)), usize),
			shr(add(mul(tre, uim), mul(tim, ure)), usize)
		texp -= prec - usize
		k += 2
	}
	return sre, sim
}

// MpfGamma evaluates the gamma function and its variants for a real
// argument. typ = 0 gives gamma, 1 the factorial, 2 the reciprocal and 3 the
// logarithm of the absolute value.
func MpfGamma(x Mpf, prec int, rnd string, typ int) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			if typ == 1 {
				return FOne
			}
			if typ == 2 {
				return FZero
			}
			pyerr.Value("gamma function pole")
		}
		if x.IsInf() {
			if typ == 2 {
				return FZero
			}
			return FInf
		}
		return FNan
	}

	// Huge log-gamma values must be handled before converting to fixed point.
	if typ == 3 {
		wp := prec + 20
		if exp+bc > wp && sign == 0 {
			return MpfSub(MpfMul(x, MpfLn(x, wp, RoundFast), wp, RoundFast), x, prec, rnd)
		}
	}

	isInteger := exp >= 0
	var n *big.Int
	if isInteger {
		if sign != 0 {
			if typ == 2 {
				return FZero
			}
			pyerr.Value("gamma function pole")
		}
		n = shl(man, exp)
		if cmpi(n, smallFactorialCacheSize) < 0 {
			ni := toIntExact(n)
			switch typ {
			case 0:
				return MpfPos(smallFactorialCache[ni-1], prec, rnd)
			case 1:
				return MpfPos(smallFactorialCache[ni], prec, rnd)
			case 2:
				return MpfDiv(FOne, smallFactorialCache[ni-1], prec, rnd)
			case 3:
				return MpfLn(smallFactorialCache[ni-1], prec, rnd)
			}
		}
	} else {
		n = shr(man, -exp)
	}

	// Estimate the size and the precision needed.
	mag := exp + bc
	gammaSize := muli(n, int64(mag))

	var wp int
	if typ == 3 {
		wp = prec + 20
	} else {
		wp = prec + bl(gammaSize) + 20
	}

	// Very close to zero, a pole.
	if mag < -wp {
		switch typ {
		case 0:
			return MpfSub(MpfDiv(FOne, x, wp, RoundFast), MpfShift(FOne, -wp), prec, rnd)
		case 1:
			return MpfSub(FOne, x, prec, rnd)
		case 2:
			return MpfAdd(x, MpfShift(FOne, mag-wp), prec, rnd)
		case 3:
			return MpfNeg(MpfLn(MpfAbs(x, 0, RoundFast), prec, rnd), 0, RoundFast)
		}
	}

	if typ == 1 {
		return MpfGamma(MpfAdd(x, FOne, 0, RoundFast), prec, rnd, 0)
	}

	// Integers and half-integers that are small enough for an exact
	// factorial to be faster.
	if exp >= -1 {
		nSmall := n.BitLen() < 40
		if isInteger && nSmall {
			ni := toIntExact(n)
			if cmpi(gammaSize, int64(10*wp)) < 0 {
				switch typ {
				case 0:
					return FromInt(Ifac(ni-1), prec, rnd)
				case 2:
					return FromRational(ione, Ifac(ni-1), prec, rnd)
				case 3:
					return MpfLn(FromInt(Ifac(ni-1), 0, RoundFast), prec, rnd)
				}
			}
		}
		if nSmall && (cmpi(n, 100) < 0 || cmpi(gammaSize, int64(10*wp)) < 0) {
			ni := toIntExact(n)
			if sign != 0 {
				w := sqrtpiFixed.get(wp)
				f := Ifac2(2*ni + 1)
				if ni%2 == 0 {
					f = neg(f)
				}
				switch typ {
				case 0:
					return MpfShift(FromRational(w, f, prec, rnd), -wp+ni+1)
				case 2:
					return MpfShift(FromRational(f, w, prec, rnd), wp-ni-1)
				case 3:
					return MpfLn(MpfShift(FromRational(w, abs(f), prec, rnd), -wp+ni+1), prec, rnd)
				}
			} else if ni == 0 {
				switch typ {
				case 0:
					return MpfSqrtpi(prec, rnd)
				case 2:
					return MpfDiv(FOne, MpfSqrtpi(wp, RoundFast), prec, rnd)
				case 3:
					return MpfLn(MpfSqrtpi(wp, RoundFast), prec, rnd)
				}
			} else {
				w := sqrtpiFixed.get(wp)
				wm := FromManExp(mul(w, Ifac2(2*ni-1)), -wp-ni, 0, RoundFast)
				switch typ {
				case 0:
					return MpfPos(wm, prec, rnd)
				case 2:
					return MpfDiv(FOne, wm, prec, rnd)
				case 3:
					return MpfLn(MpfAbs(wm, 0, RoundFast), prec, rnd)
				}
			}
		}
	}

	// Convert to fixed point.
	offset := exp + wp
	absxman := shl(man, offset)

	// For log-gamma, provide an accurate evaluation at x = 1+eps and 2+eps.
	if typ == 3 && sign == 0 {
		one := one1(wp)
		oneDist := abs(sub(absxman, one))
		twoDist := abs(sub(absxman, muli(one, 2)))
		mn := oneDist
		if twoDist.Cmp(mn) < 0 {
			mn = twoDist
		}
		cancellation := wp - bl(mn)
		if cancellation > 10 {
			xsub1 := MpfSub(FOne, x, 0, RoundFast)
			xsub2 := MpfSub(FTwo, x, 0, RoundFast)
			xsub1mag := xsub1.Exp + xsub1.BC
			xsub2mag := xsub2.Exp + xsub2.BC
			if xsub1mag < -wp {
				return MpfMul(MpfEuler(wp, RoundFast), MpfSub(FOne, x, 0, RoundFast), prec, rnd)
			}
			if xsub2mag < -wp {
				return MpfMul(MpfSub(FOne, MpfEuler(wp, RoundFast), 0, RoundFast),
					MpfSub(x, FTwo, 0, RoundFast), prec, rnd)
			}
			extra := -xsub1mag
			if -xsub2mag > extra {
				extra = -xsub2mag
			}
			wp += extra
			offset = exp + wp
			absxman = shl(man, offset)
		}
	}

	// Use the Taylor series when appropriate.
	nForStirling := int(gammaStirlingBeta * float64(wp))
	limit := 100
	if nForStirling > limit {
		limit = nForStirling
	}
	if cmpi(n, int64(limit)) < 0 && wp < maxGammaTaylorPrec {
		if sign != 0 {
			absxman = neg(absxman)
		}
		return gammaFixedTaylor(x, absxman, wp, prec, rnd, typ)
	}

	// Use Stirling's series, after an argument reduction that makes the
	// argument large enough for rapid convergence.
	xorig := x
	var r *big.Int
	var xabs Mpf
	if cmpi(n, int64(nForStirling)) < 0 {
		one := one1(wp)
		r = one
		d := nForStirling - toIntExact(n)
		for k := 0; k < d; k++ {
			r = mulShr(r, absxman, wp)
			absxman = add(absxman, one)
		}
		xabs = FromManExp(absxman, -wp, 0, RoundFast)
		x = xabs
		if sign != 0 {
			x = MpfNeg(x, 0, RoundFast)
		}
	} else {
		xabs = MpfAbs(x, 0, RoundFast)
	}

	// The asymptotic series.
	y := realStirlingSeries(absxman, wp)
	u := ToFixed(MpfLn(xabs, wp, RoundFast), wp)
	u = shr(mul(sub(absxman, one1(wp-1)), u), wp)
	y = add(y, u)
	w := FromManExp(y, -wp, 0, RoundFast)

	if sign != 0 {
		// The reflection formula.
		a := MpfMul(MpfSinPi(xorig, wp, RoundFast), xorig, wp, RoundFast)
		b := MpfNeg(MpfPi(wp, RoundFast), 0, RoundFast)
		if typ == 0 || typ == 2 {
			a = MpfMul(a, MpfExp(w, wp, RoundFast), 0, RoundFast)
			if r != nil {
				b = MpfMul(b, FromManExp(r, -wp, 0, RoundFast), wp, RoundFast)
			}
			if typ == 0 {
				return MpfDiv(b, a, prec, rnd)
			}
			return MpfDiv(a, b, prec, rnd)
		}
		if r != nil {
			b = MpfMul(b, FromManExp(r, -wp, 0, RoundFast), wp, RoundFast)
		}
		a = MpfAdd(MpfLn(MpfAbs(a, 0, RoundFast), wp, RoundFast), w, wp, RoundFast)
		return MpfSub(MpfLn(MpfAbs(b, 0, RoundFast), wp, RoundFast), a, prec, rnd)
	}
	switch typ {
	case 0:
		if r != nil {
			return MpfDiv(MpfExp(w, wp, RoundFast), FromManExp(r, -wp, 0, RoundFast), prec, rnd)
		}
		return MpfExp(w, prec, rnd)
	case 2:
		if r != nil {
			return MpfDiv(FromManExp(r, -wp, 0, RoundFast), MpfExp(w, wp, RoundFast), prec, rnd)
		}
		return MpfExp(MpfNeg(w, 0, RoundFast), prec, rnd)
	case 3:
		if r != nil {
			return MpfSub(w, MpfLn(FromManExp(r, -wp, 0, RoundFast), wp, RoundFast), prec, rnd)
		}
		return MpfPos(w, prec, rnd)
	}
	return FZero
}

// McGamma evaluates the gamma function and its variants for a complex
// argument.
func McGamma(z Mpc, prec int, rnd string, typ int) Mpc {
	a, b := z.Re, z.Im
	asign, aman, aexp, abc := a.Sign, a.Man, a.Exp, a.BC
	bman, bexp, bbc := b.Man, b.Exp, b.BC

	if b.Eq(FZero) {
		// The imaginary part on the negative half-axis for log-gamma.
		if typ == 3 && asign != 0 {
			re := MpfGamma(a, prec, rnd, 3)
			n := shr(neg(aman), -aexp)
			im := MpfMulInt(MpfPi(prec+10, RoundFast), n, prec, rnd)
			return Mpc{re, im}
		}
		return Mpc{MpfGamma(a, prec, rnd, typ), FZero}
	}

	if (aman.Sign() == 0 && aexp != 0) || (bman.Sign() == 0 && bexp != 0) {
		return Mpc{FNan, FNan}
	}

	wp := prec + 20

	amag := aexp + abc
	bmag := bexp + bbc
	mag := bmag
	if aman.Sign() != 0 && amag > bmag {
		mag = amag
	}

	// Close to zero.
	if mag < -8 {
		if mag < -wp {
			v := McAdd(z, McMulMpf(McMul(z, z, wp, RoundFast), MpfEuler(wp, RoundFast), wp, RoundFast), wp, RoundFast)
			switch typ {
			case 0:
				return McReciprocal(v, prec, rnd)
			case 1:
				return McDiv(z, v, prec, rnd)
			case 2:
				return McPos(v, prec, rnd)
			case 3:
				return McLn(McReciprocal(v, prec, RoundFast), prec, rnd)
			}
		} else if typ != 1 {
			wp += -mag
		}
	}

	// Huge log-gamma values.
	if typ == 3 && mag > wp && (asign == 0 || bmag >= amag) {
		return McSub(McMul(z, McLn(z, wp, RoundFast), wp, RoundFast), z, prec, rnd)
	}

	if typ == 1 {
		return McGamma(Mpc{MpfAdd(a, FOne, 0, RoundFast), b}, prec, rnd, 0)
	}

	an := abs(ToIntFast(a))
	bn := abs(ToIntFast(b))
	absn := an
	if bn.Cmp(absn) > 0 {
		absn = bn
	}
	gammaSize := muli(absn, int64(mag))
	if typ != 3 {
		wp += bl(gammaSize)
	}

	// Reflect to the right half-plane.
	needReflection := asign != 0
	zorig := z
	if needReflection {
		z = McNeg(z, 0, RoundFast)
		a, b = z.Re, z.Im
		asign, aman, aexp, abc = a.Sign, a.Man, a.Exp, a.BC
		bman, bexp, bbc = b.Man, b.Exp, b.BC
	}

	var yfinal Mpc
	haveYfinal := false
	balancePrec := 0
	if bmag < -10 {
		// Check z ~= 1 and z ~= 2 for log-gamma.
		if typ == 3 {
			zsub1 := McSubMpf(z, FOne, 0, RoundFast)
			var cancel1 int
			if zsub1.Re.Eq(FZero) {
				cancel1 = -bmag
			} else {
				m := zsub1.Re.Exp + zsub1.Re.BC
				if bmag > m {
					m = bmag
				}
				cancel1 = -m
			}
			if cancel1 > wp {
				pi := MpfPi(wp, RoundFast)
				x := McMulMpf(zsub1, pi, wp, RoundFast)
				x = McMul(x, x, wp, RoundFast)
				x = McDivMpf(x, FromIntExact(12), wp, RoundFast)
				y := McMulMpf(zsub1, MpfNeg(MpfEuler(wp, RoundFast), 0, RoundFast), wp, RoundFast)
				yfinal = McAdd(x, y, wp, RoundFast)
				haveYfinal = true
				if !needReflection {
					return McPos(yfinal, prec, rnd)
				}
			} else if cancel1 > 0 {
				wp += cancel1
			}
			zsub2 := McSubMpf(z, FTwo, 0, RoundFast)
			var cancel2 int
			if zsub2.Re.Eq(FZero) {
				cancel2 = -bmag
			} else {
				m := zsub2.Re.Exp + zsub2.Re.BC
				if bmag > m {
					m = bmag
				}
				cancel2 = -m
			}
			if cancel2 > wp {
				pi := MpfPi(wp, RoundFast)
				t := MpfSub(MpfMul(pi, pi, 0, RoundFast), FromIntExact(6), 0, RoundFast)
				x := McMulMpf(McMul(zsub2, zsub2, wp, RoundFast), t, wp, RoundFast)
				x = McDivMpf(x, FromIntExact(12), wp, RoundFast)
				y := McMulMpf(zsub2, MpfSub(FOne, MpfEuler(wp, RoundFast), 0, RoundFast), wp, RoundFast)
				yfinal = McAdd(x, y, wp, RoundFast)
				haveYfinal = true
				if !needReflection {
					return McPos(yfinal, prec, rnd)
				}
			} else if cancel2 > 0 {
				wp += cancel2
			}
		}
		if bmag < -wp {
			// Compute directly from the real gamma function.
			pp := 2 * (wp + 10)
			aabs := MpfAbs(a, 0, RoundFast)
			eps := MpfShift(FOne, amag-wp)
			x1 := MpfGamma(aabs, pp, RoundFast, typ)
			x2 := MpfGamma(MpfAdd(aabs, eps, 0, RoundFast), pp, RoundFast, typ)
			xprime := MpfDiv(MpfSub(x2, x1, pp, RoundFast), eps, pp, RoundFast)
			y := MpfMul(b, xprime, prec, rnd)
			yfinal = Mpc{x1, y}
			haveYfinal = true
			if !needReflection {
				return McPos(yfinal, prec, rnd)
			}
		} else {
			balancePrec += -bmag
		}
	}

	wp += balancePrec
	nForStirling := int(gammaStirlingBeta * float64(wp))

	afix := ToFixed(a, wp)
	bfix := ToFixed(b, wp)

	var r Mpc
	haveR := false
	var y Mpc
	if !haveYfinal {
		zprered := z
		// Argument reduction.
		if absn.Cmp(iz(int64(nForStirling))) < 0 {
			anf := toFloat(an)
			bnf := toFloat(bn)
			d := int(math.Sqrt(1+float64(nForStirling)*float64(nForStirling)-bnf*bnf) - anf)
			one := one1(wp)
			rre := one
			rim := izero
			for k := 0; k < d; k++ {
				rre, rim = shr(sub(mul(afix, rre), mul(bfix, rim)), wp),
					shr(add(mul(afix, rim), mul(bfix, rre)), wp)
				afix = add(afix, one)
			}
			r = Mpc{FromManExp(rre, -wp, 0, RoundFast), FromManExp(rim, -wp, 0, RoundFast)}
			haveR = true
			a = FromManExp(afix, -wp, 0, RoundFast)
			z = Mpc{a, b}
		}

		yre, yim := complexStirlingSeries(afix, bfix, wp)
		l := McLn(z, wp, RoundFast)
		lre := ToFixed(l.Re, wp)
		lim := ToFixed(l.Im, wp)
		yre = add(sub(shr(sub(mul(lre, afix), mul(lim, bfix)), wp), shr(lre, 1)), yre)
		yim = add(sub(shr(add(mul(lre, bfix), mul(lim, afix)), wp), shr(lim, 1)), yim)
		y = Mpc{FromManExp(yre, -wp, 0, RoundFast), FromManExp(yim, -wp, 0, RoundFast)}

		if haveR && typ == 3 {
			// Use the zeroth order Stirling expansion to pick the correct
			// branch of the imaginary part.
			y = McSub(y, McLn(r, wp, RoundFast), wp, RoundFast)
			zfa := ToFloat(zprered.Re, RoundFast)
			zfb := ToFloat(zprered.Im, RoundFast)
			zfabs := math.Hypot(zfa, zfb)
			yfb := ToFloat(y.Im, RoundFast)
			u := math.Atan2(zfb, zfa)
			var gi float64
			if zfabs <= 0.5 {
				gi = 0.577216*zfb - u
			} else {
				gi = -zfb - 0.5*u + zfa*u + zfb*math.Log(zfabs)
			}
			nn := int64(math.Floor((gi-yfb)/(2*math.Pi) + 0.5))
			y = Mpc{y.Re, MpfAdd(y.Im, MpfMulIntSmall(MpfPi(wp, RoundFast), 2*nn, wp, RoundFast), wp, RoundFast)}
		}
	}

	if needReflection {
		if typ == 0 || typ == 2 {
			a2 := McMul(McSinPi(zorig, wp, RoundFast), zorig, wp, RoundFast)
			b2 := Mpc{MpfNeg(MpfPi(wp, RoundFast), 0, RoundFast), FZero}
			if haveYfinal {
				if typ == 2 {
					a2 = McDiv(a2, yfinal, wp, RoundFast)
				} else {
					a2 = McMul(a2, yfinal, wp, RoundFast)
				}
			} else {
				a2 = McMul(a2, McExp(y, wp, RoundFast), wp, RoundFast)
			}
			if haveR {
				b2 = McMul(b2, r, wp, RoundFast)
			}
			if typ == 0 {
				return McDiv(b2, a2, prec, rnd)
			}
			return McDiv(a2, b2, prec, rnd)
		}
		if typ == 3 {
			var s1 Mpc
			if haveYfinal {
				s1 = McNeg(yfinal, 0, RoundFast)
			} else {
				s1 = McNeg(y, 0, RoundFast)
			}
			s1 = McSub(s1, McLn(McNeg(zorig, 0, RoundFast), wp, RoundFast), wp, RoundFast)
			rezfloor := MpfFloor(zorig.Re, 0, RoundFast)
			imzsign := MpfSign(zorig.Im)
			pi := MpfPi(wp, RoundFast)
			t := MpfMul(pi, rezfloor, 0, RoundFast)
			t = MpfMulIntSmall(t, int64(imzsign), wp, RoundFast)
			s1 = Mpc{s1.Re, MpfAdd(s1.Im, t, wp, RoundFast)}
			s1 = McAddMpf(s1, MpfLn(pi, wp, RoundFast), wp, RoundFast)
			t2 := McSinPi(McSubMpf(zorig, rezfloor, 0, RoundFast), wp, RoundFast)
			t2 = McLn(t2, wp, RoundFast)
			s1 = McSub(s1, t2, wp, RoundFast)
			if imzsign == 0 {
				t = MpfMul(pi, MpfFloor(rezfloor, 0, RoundFast), wp, RoundFast)
				s1 = Mpc{s1.Re, MpfSub(s1.Im, t, wp, RoundFast)}
			}
			return McPos(s1, prec, rnd)
		}
	}
	switch typ {
	case 0:
		if haveR {
			return McDiv(McExp(y, wp, RoundFast), r, prec, rnd)
		}
		return McExp(y, prec, rnd)
	case 2:
		if haveR {
			return McDiv(r, McExp(y, wp, RoundFast), prec, rnd)
		}
		return McExp(McNeg(y, 0, RoundFast), prec, rnd)
	case 3:
		return McPos(y, prec, rnd)
	}
	return McZero
}

// MpfFactorial computes x!.
func MpfFactorial(x Mpf, prec int, rnd string) Mpf { return MpfGamma(x, prec, rnd, 1) }

// McFactorial computes z!.
func McFactorial(z Mpc, prec int, rnd string) Mpc { return McGamma(z, prec, rnd, 1) }

// MpfRgamma computes 1/gamma(x).
func MpfRgamma(x Mpf, prec int, rnd string) Mpf { return MpfGamma(x, prec, rnd, 2) }

// McRgamma computes 1/gamma(z).
func McRgamma(z Mpc, prec int, rnd string) Mpc { return McGamma(z, prec, rnd, 2) }

// MpfLoggamma computes log(gamma(x)), which is real only for x > 0.
func MpfLoggamma(x Mpf, prec int, rnd string) Mpf {
	if x.Sign != 0 {
		pyerr.ComplexResult("")
	}
	return MpfGamma(x, prec, rnd, 3)
}

// McLoggamma computes log(gamma(z)).
func McLoggamma(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) && a.Sign != 0 {
		re := MpfGamma(a, prec, rnd, 3)
		n := shr(neg(a.Man), -a.Exp)
		im := MpfMulInt(MpfPi(prec+10, RoundFast), n, prec, rnd)
		return Mpc{re, im}
	}
	return McGamma(z, prec, rnd, 3)
}

// MpfGammaInt computes gamma(n) for an integer n.
func MpfGammaInt(n, prec int, rnd string) Mpf {
	if n < smallFactorialCacheSize {
		return MpfPos(smallFactorialCache[n-1], prec, rnd)
	}
	return MpfGamma(FromIntExact(int64(n)), prec, rnd, 0)
}
