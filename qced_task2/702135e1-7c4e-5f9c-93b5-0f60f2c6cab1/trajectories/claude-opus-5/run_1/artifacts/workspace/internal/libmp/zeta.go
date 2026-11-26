package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Catalan's constant, from Lupas's rapidly convergent series.
var catalanFixed = newFixedConst(func(prec int) *big.Int {
	prec = prec + 20
	one := one1(prec)
	a := one
	s := izero
	t := ione
	n := int64(1)
	for t.Sign() != 0 {
		a = mul(a, iz(32*n*n*n*(2*n-1)))
		a = fdiv(a, ipow(iz(3-16*n+16*n*n), 2))
		num := muli(a, 40*n*n-24*n+3)
		if (n-1)&1 != 0 {
			num = neg(num)
		}
		t = fdiv(num, iz(n*n*n*(2*n-1)))
		s = add(s, t)
		n++
	}
	return shr(s, 20+6)
})

// Khinchin's constant, from a rational zeta series.
var khinchinFixed = newFixedConst(func(prec int) *big.Int {
	wp := int(float64(prec) + math.Sqrt(float64(prec)) + 15)
	s := izero
	fac := FromIntExact(4)
	one := one1(wp)
	t := one
	pi := MpfPi(wp, RoundFast)
	twopi2 := MpfShift(MpfMul(pi, pi, wp, RoundFast), 2)
	pipow := twopi2
	n := int64(1)
	for {
		zeta2n := MpfAbs(MpfBernoulli(int(2*n), wp, RoundFast, false), 0, RoundFast)
		zeta2n = MpfMul(zeta2n, pipow, wp, RoundFast)
		zeta2n = MpfDiv(zeta2n, fac, wp, RoundFast)
		z := ToFixed(zeta2n, wp)
		term := shr(fdivi(mul(sub(z, one), t), n), wp)
		if cmpi(term, 100) < 0 {
			break
		}
		s = add(s, term)
		t = add(t, sub(fdivi(one, 2*n+1), fdivi(one, 2*n)))
		n++
		fac = MpfMulIntSmall(fac, (2*n)*(2*n-1), wp, RoundFast)
		pipow = MpfMul(pipow, twopi2, wp, RoundFast)
	}
	s = fdiv(shl(s, wp), ln2Fixed.get(wp))
	k := MpfExp(FromManExp(s, -wp, 0, RoundFast), wp, RoundFast)
	return ToFixed(k, prec)
})

// Glaisher's constant, from A = exp(1/2 - zeta'(-1)).
var glaisherFixed = newFixedConst(func(prec int) *big.Int {
	wp := prec + 30
	n := int(0.33*float64(prec) + 5)
	one := one1(wp)
	s := izero
	for k := 2; k < n; k++ {
		s = add(s, fdiv(logIntFixed(k, wp, nil), ipowi(int64(k), 2)))
	}
	logN := logIntFixed(n, wp, nil)
	s = add(s, fdivi(add(one, logN), int64(n)))
	s = add(s, fdiv(logN, muli(ipowi(int64(n), 2), 2)))
	pN := ipowi(int64(n), 3)
	a := ione
	b := iz(-2)
	j := int64(3)
	fac := FromIntExact(2)
	k := int64(1)
	for {
		d := fdiv(add(shl(a, wp), mul(b, logN)), pN)
		dm := FromManExp(d, -wp, 0, RoundFast)
		bern := MpfBernoulli(int(2*k), wp, RoundFast, false)
		term := MpfMul(bern, dm, wp, RoundFast)
		term = MpfDiv(term, fac, wp, RoundFast)
		tf := ToFixed(term, wp)
		if cmpi(abs(tf), 100) < 0 {
			break
		}
		s = sub(s, tf)
		// Advance the derivative twice.
		a, b, pN, j = sub(b, muli(a, j)), muli(b, -j), muli(pN, int64(n)), j+1
		a, b, pN, j = sub(b, muli(a, j)), muli(b, -j), muli(pN, int64(n)), j+1
		k++
		fac = MpfMulIntSmall(fac, (2*k)*(2*k-1), wp, RoundFast)
	}
	pi := piFixed.get(wp)
	s = muli(s, 6)
	s = fdiv(shl(s, wp), shr(mul(pi, pi), wp))
	s = add(s, eulerFixed.get(wp))
	s = add(s, ToFixed(MpfLn(FromManExp(muli(pi, 2), -wp, 0, RoundFast), wp, RoundFast), wp))
	s = fdivi(s, 12)
	a2 := MpfExp(FromManExp(s, -wp, 0, RoundFast), wp, RoundFast)
	return ToFixed(a2, prec)
})

// Apery's constant, zeta(3).
var aperyFixed = newFixedConst(func(prec int) *big.Int {
	prec += 20
	d := one1(prec)
	term := shl(iz(77), prec)
	n := int64(1)
	s := izero
	for term.Sign() != 0 {
		s = add(s, term)
		d = mul(d, ipowi(n, 10))
		d = fdiv(d, mul(ipow(iz(2*n+1), 5), ipow(iz(2*n), 5)))
		term = mul(iz(205*n*n+250*n+77), d)
		if n&1 != 0 {
			term = neg(term)
		}
		n++
	}
	return shr(s, 20+6)
})

// Euler's constant, from the Brent-McMillan formula.
var eulerFixed = newFixedConst(func(prec int) *big.Int {
	extra := 30
	prec += extra
	p := int(math.Log((float64(prec)/4)*math.Log(2))/math.Log(2)) + 1
	n := iz(int64(1) << uint(p))
	a := muli(ln2Fixed.get(prec), int64(-p))
	u := a
	b := one1(prec)
	v := b
	k := int64(1)
	for {
		b = fdiv(mul(b, mul(n, n)), iz(k*k))
		a = fdiv(add(fdiv(mul(a, mul(n, n)), iz(k)), b), iz(k))
		u = add(u, a)
		v = add(v, b)
		m := abs(a)
		if abs(b).Cmp(m) > 0 {
			m = abs(b)
		}
		if cmpi(m, 100) < 0 {
			break
		}
		k++
	}
	return fdiv(shl(u, prec-extra), v)
})

// Mertens' constant.
var mertensFixed = newFixedConst(func(prec int) *big.Int {
	wp := prec + 20
	m := 2
	s := MpfEuler(wp, RoundFast)
	for {
		t := MpfZetaInt(m, wp, RoundFast)
		if t.Eq(FOne) {
			break
		}
		t = MpfLn(t, wp, RoundFast)
		t = MpfMulIntSmall(t, int64(Moebius(m)), wp, RoundFast)
		t = MpfDiv(t, FromIntExact(int64(m)), wp, RoundFast)
		s = MpfAdd(s, t, 0, RoundFast)
		m++
	}
	return ToFixed(s, prec)
})

// The twin prime constant.
var twinprimeFixed = newFixedConst(func(prec int) *big.Int {
	bigI := func(n int) *big.Int {
		s := izero
		for d := 1; d <= n; d++ {
			if n%d == 0 {
				s = add(s, shl(iz(int64(Moebius(d))), n/d))
			}
		}
		return fdivi(s, int64(n))
	}
	wp := 2*prec + 30
	res := FOne
	primes := []Mpf{}
	for _, p := range []int64{2, 3, 5, 7} {
		primes = append(primes, FromRationalInt(1, p, wp, RoundFast))
	}
	ppowers := []Mpf{}
	for _, p := range primes {
		ppowers = append(ppowers, MpfMul(p, p, wp, RoundFast))
	}
	n := 2
	for {
		a := MpfZetaInt(n, wp, RoundFast)
		for i := 0; i < 4; i++ {
			a = MpfMul(a, MpfSub(FOne, ppowers[i], wp, RoundFast), wp, RoundFast)
			ppowers[i] = MpfMul(ppowers[i], primes[i], wp, RoundFast)
		}
		a = MpfPowInt(a, neg(bigI(n)), wp, RoundFast)
		if MpfPos(a, prec+10, RoundNearest).Eq(FOne) {
			break
		}
		res = MpfMul(res, a, wp, RoundFast)
		n++
	}
	res = MpfMul(res, FromIntExact(3*15*35), wp, RoundFast)
	res = MpfDiv(res, FromIntExact(4*16*36), wp, RoundFast)
	return ToFixed(res, prec)
})

// The constants defined in this file as mpf values.
var (
	MpfEuler     = defMpfConstant(eulerFixed)
	MpfApery     = defMpfConstant(aperyFixed)
	MpfKhinchin  = defMpfConstant(khinchinFixed)
	MpfGlaisher  = defMpfConstant(glaisherFixed)
	MpfCatalan   = defMpfConstant(catalanFixed)
	MpfMertens   = defMpfConstant(mertensFixed)
	MpfTwinprime = defMpfConstant(twinprimeFixed)
)

// maxBernoulliCache bounds sequential computation of Bernoulli numbers.
const maxBernoulliCache = 3000

type bernoulliState struct {
	numbers map[int]Mpf
	m       int
	bin     *big.Int
	bin1    *big.Int
}

var bernoulliCache = map[int]*bernoulliState{}

var (
	f3 = FromIntExact(3)
	f6 = FromIntExact(6)
)

// bernoulliSize estimates the size of B_n in bits, for even n > 2.
func bernoulliSize(n int) int {
	lgn := mathLog2Int(iz(int64(n)))
	return int(2.326 + 0.5*lgn + float64(n)*(lgn-4.094))
}

var bernoulliPrecCutoff = bernoulliSize(maxBernoulliCache)

// MpfBernoulli computes the n-th Bernoulli number numerically. The plus flag
// selects the sign convention of B_1.
func MpfBernoulli(n, prec int, rnd string, plus bool) Mpf {
	if n < 2 {
		if n < 0 {
			pyerr.Value("Bernoulli numbers only defined for n >= 0")
		}
		if n == 0 {
			return FOne
		}
		if plus {
			return FHalf
		}
		return MpfNeg(FHalf, 0, RoundFast)
	}
	if n&1 != 0 {
		return FZero
	}
	if prec > bernoulliPrecCutoff && float64(prec) > float64(bernoulliSize(n))*1.1+1000 {
		p, q := Bernfrac(n, false)
		return FromRational(p, q, prec, rnd)
	}
	if n > maxBernoulliCache {
		return mpfBernoulliHuge(n, prec, rnd)
	}
	wp := prec + 30
	wp += 32 - (prec & 31)
	state, cached := bernoulliCache[wp]
	if cached {
		if v, ok := state.numbers[n]; ok {
			return MpfPos(v, prec, rnd)
		}
		if n-state.m > 10 {
			return mpfBernoulliHuge(n, prec, rnd)
		}
	} else {
		if n > 10 {
			return mpfBernoulliHuge(n, prec, rnd)
		}
		state = &bernoulliState{
			numbers: map[int]Mpf{0: FOne},
			m:       2,
			bin:     iz(10),
			bin1:    ione,
		}
		bernoulliCache[wp] = state
	}
	m := state.m
	for m <= n {
		cs := m % 6
		szbm := bernoulliSize(m)
		s := izero
		sexp := szbm
		if sexp < 0 {
			sexp = 0
		}
		sexp -= wp
		a := izero
		if m >= 6 {
			a = state.bin1
		}
		for j := 1; j <= m/6; j++ {
			u := state.numbers[m-6*j]
			uman := u.Man
			if u.Sign != 0 {
				uman = neg(uman)
			}
			s = add(s, shl(mul(a, uman), u.Exp-sexp))
			j6 := int64(6 * j)
			mm := int64(m)
			a = mul(a, iz((mm-5-j6)*(mm-4-j6)*(mm-3-j6)))
			a = mul(a, iz((mm-2-j6)*(mm-1-j6)*(mm-j6)))
			a = fdiv(a, iz((4+j6)*(5+j6)*(6+j6)))
			a = fdiv(a, iz((7+j6)*(8+j6)*(9+j6)))
		}
		var b Mpf
		switch cs {
		case 0, 2:
			b = MpfRdivInt(int64(m+3), f3, wp, RoundFast)
		case 4:
			b = MpfRdivInt(int64(-m-3), f6, wp, RoundFast)
		}
		sm := FromManExp(s, sexp, wp, RoundFast)
		b = MpfDiv(MpfSub(b, sm, wp, RoundFast), FromInt(state.bin, 0, RoundFast), wp, RoundFast)
		state.numbers[m] = b
		m += 2
		state.bin = fdiv(mul(state.bin, iz(int64((m+2)*(m+3)))), iz(int64(m*(m-1))))
		if m > 6 {
			state.bin1 = fdiv(mul(state.bin1, iz(int64((2+m)*(3+m)))), iz(int64((m-7)*(m-6))))
		}
		state.m = m
	}
	return MpfPos(state.numbers[n], prec, rnd)
}

func mpfBernoulliHuge(n, prec int, rnd string) Mpf {
	wp := prec + 10
	piprec := wp + int(mathLog2Int(iz(int64(n))))
	v := MpfGammaInt(n+1, wp, RoundFast)
	v = MpfMul(v, MpfZetaInt(n, wp, RoundFast), wp, RoundFast)
	v = MpfMul(v, MpfPowIntSmall(MpfPi(piprec, RoundFast), int64(-n), wp, RoundFast), 0, RoundFast)
	v = MpfShift(v, 1-n)
	if n&3 == 0 {
		v = MpfNeg(v, 0, RoundFast)
	}
	return MpfPos(v, prec, rnd)
}

// Bernfrac returns integers p, q with p/q equal to the n-th Bernoulli
// number exactly, in lowest terms.
func Bernfrac(n int, plus bool) (*big.Int, *big.Int) {
	small := [3][2]int64{{1, 1}, {-1, 2}, {1, 6}}
	if plus {
		small[1][0] = 1
	}
	if n < 3 {
		// Python indexes the table from the end for a negative n.
		i := n
		if i < 0 {
			i += 3
		}
		if i < 0 {
			pyerr.Raise("IndexError", "list index out of range")
		}
		return iz(small[i][0]), iz(small[i][1])
	}
	if n&1 != 0 {
		return izero, ione
	}
	q := ione
	for _, k := range ListPrimes(n + 1) {
		if n%(k-1) == 0 {
			q = muli(q, int64(k))
		}
	}
	prec := bernoulliSize(n) + int(mathLog2Int(q)) + 20
	b := MpfBernoulli(n, prec, RoundFast, false)
	p := MpfMul(b, FromInt(q, 0, RoundFast), 0, RoundFast)
	return ToInt(p, RoundNearest), q
}

// MpfHarmonic computes the harmonic number of a real argument.
func MpfHarmonic(x Mpf, prec int, rnd string) Mpf {
	if x.IsZero() || x.IsNan() || x.IsInf() {
		return x
	}
	a := MpfPsi0(MpfAdd(FOne, x, prec+5, RoundFast), prec, RoundFast)
	return MpfAdd(a, MpfEuler(prec+5, rnd), prec, rnd)
}

// McHarmonic computes the harmonic number of a complex argument.
func McHarmonic(z Mpc, prec int, rnd string) Mpc {
	if z.Im.Eq(FZero) {
		return Mpc{MpfHarmonic(z.Re, prec, rnd), FZero}
	}
	a := McPsi0(McAddMpf(z, FOne, prec+5, RoundFast), prec, RoundFast)
	return McAddMpf(a, MpfEuler(prec+5, rnd), prec, rnd)
}

// MpfPsi0 computes the digamma function of a real argument.
func MpfPsi0(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	wp := prec + 10
	if man.Sign() == 0 {
		if x.IsInf() {
			return x
		}
		if x.IsNinf() || x.IsNan() {
			return FNan
		}
	}
	if x.IsZero() || (exp >= 0 && sign != 0) {
		pyerr.Value("polygamma pole")
	}
	if exp+bc < -5 {
		v := MpfPsi0(MpfAdd(x, FOne, prec, rnd), prec, rnd)
		return MpfSub(v, MpfDiv(FOne, x, wp, rnd), prec, rnd)
	}
	if sign != 0 && exp+bc > 3 {
		c, s := MpfCosSinPi(x, wp, RoundFast)
		q := MpfMul(MpfDiv(c, s, wp, RoundFast), MpfPi(wp, RoundFast), wp, RoundFast)
		p := MpfPsi0(MpfSub(FOne, x, wp, RoundFast), wp, RoundFast)
		return MpfSub(p, q, prec, rnd)
	}
	if sign == 0 && bc+exp > wp {
		return MpfLn(MpfSub(x, FOne, wp, RoundFast), prec, rnd)
	}
	m := toIntSmall(x)
	n := int(0.11*float64(wp)) + 2
	s := izero
	xf := ToFixed(x, wp)
	one := one1(wp)
	if m < n {
		for k := m; k < n; k++ {
			s = sub(s, fdiv(shl(one, wp), xf))
			xf = add(xf, one)
		}
	}
	xf = sub(xf, one)
	s = add(s, ToFixed(MpfLn(FromManExp(xf, -wp, wp, RoundFast), wp, RoundFast), wp))
	s = add(s, fdiv(shl(one, wp), muli(xf, 2)))
	x2 := mulShr(xf, xf, wp)
	t := one
	prev := izero
	k := 1
	for {
		t = mulShr(t, x2, wp)
		b := MpfBernoulli(2*k, wp, RoundFast, false)
		// The alternation below supplies the sign, so the magnitude of the
		// Bernoulli number is what is needed here.
		offset := b.Exp + 2*wp
		term := fdiv(shl(b.Man, offset), muli(t, int64(2*k)))
		if k&1 != 0 {
			s = sub(s, term)
		} else {
			s = add(s, term)
		}
		if k > 2 && term.Cmp(prev) >= 0 {
			break
		}
		prev = term
		k++
	}
	return FromManExp(s, -wp, wp, rnd)
}

// McPsi0 computes the digamma function of a complex argument.
func McPsi0(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		return Mpc{MpfPsi0(re, prec, rnd), FZero}
	}
	wp := prec + 20
	sign, exp, bc := re.Sign, re.Exp, re.BC
	if sign != 0 && exp+bc > 3 {
		c := McCosPi(z, wp, RoundFast)
		s := McSinPi(z, wp, RoundFast)
		q := McMulMpf(McDiv(c, s, wp, RoundFast), MpfPi(wp, RoundFast), wp, RoundFast)
		p := McPsi0(McSub(McOne, z, wp, RoundFast), wp, RoundFast)
		return McSub(p, q, prec, rnd)
	}
	if sign == 0 && bc+exp > wp {
		return McLn(McSub(z, McOne, wp, RoundFast), prec, rnd)
	}
	w := toIntSmall(re)
	n := int(0.11*float64(wp)) + 2
	s := McZero
	if w < n {
		for k := w; k < n; k++ {
			s = McSub(s, McReciprocal(z, wp, RoundFast), wp, RoundFast)
			z = McAddMpf(z, FOne, wp, RoundFast)
		}
	}
	z = McSub(z, McOne, wp, RoundFast)
	s = McAdd(s, McLn(z, wp, RoundFast), wp, RoundFast)
	s = McAdd(s, McDiv(McHalf, z, wp, RoundFast), wp, RoundFast)
	z2 := McSquare(z, wp, RoundFast)
	t := McOne
	szprev := FZero
	k := 1
	eps := MpfShift(FOne, -wp+2)
	for {
		t = McMul(t, z2, wp, RoundFast)
		bern := MpfBernoulli(2*k, wp, RoundFast, false)
		term := McMpfDiv(bern, McMulIntSmall(t, int64(2*k), wp, RoundFast), wp, RoundFast)
		s = McSub(s, term, wp, RoundFast)
		szterm := McAbs(term, 10, RoundFast)
		if k > 2 && (MpfLe(szterm, eps) || MpfLe(szprev, szterm)) {
			break
		}
		szprev = szterm
		k++
	}
	return s
}

// MpfPsi computes the polygamma function of order m of a real argument.
func MpfPsi(m int, x Mpf, prec int, rnd string) Mpf {
	if m == 0 {
		return MpfPsi0(x, prec, RoundFast)
	}
	return McPsi(m, Mpc{x, FZero}, prec, rnd).Re
}

// McPsi computes the polygamma function of order m of a complex argument.
func McPsi(m int, z Mpc, prec int, rnd string) Mpc {
	if m == 0 {
		return McPsi0(z, prec, rnd)
	}
	re, im := z.Re, z.Im
	wp := prec + 20
	if im.Man.Sign() == 0 {
		if im.IsInf() || im.IsNinf() || im.IsNan() {
			return Mpc{FNan, FNan}
		}
	}
	if re.Man.Sign() == 0 {
		if re.IsInf() && im.Eq(FZero) {
			return McZero
		}
		if re.IsNan() {
			return Mpc{FNan, FNan}
		}
	}
	w := toIntSmall(re)
	n := int(0.4*float64(wp) + 4*float64(m))
	s := McZero
	if w < n {
		for k := w; k < n; k++ {
			t := McPowInt(z, iz(int64(-m-1)), wp, RoundFast)
			s = McAdd(s, t, wp, RoundFast)
			z = McAddMpf(z, FOne, wp, RoundFast)
		}
	}
	zm := McPowInt(z, iz(int64(-m)), wp, RoundFast)
	z2 := McPowInt(z, iz(-2), wp, RoundFast)
	integralTerm := McDivMpf(zm, FromIntExact(int64(m)), wp, RoundFast)
	s = McAdd(s, integralTerm, wp, RoundFast)
	s = McAdd(s, McMulMpf(McDiv(zm, z, wp, RoundFast), FHalf, wp, RoundFast), wp, RoundFast)
	a := iz(int64(m + 1))
	b := iz(2)
	k := 1
	magn := McAbs(s, 10, RoundFast)
	mg := magn.Exp + magn.BC
	eps := MpfShift(FOne, mg-wp+2)
	for {
		zm = McMul(zm, z2, wp, RoundFast)
		bern := MpfBernoulli(2*k, wp, RoundFast, false)
		scal := MpfMulInt(bern, a, wp, RoundFast)
		scal = MpfDiv(scal, FromInt(b, 0, RoundFast), wp, RoundFast)
		term := McMulMpf(zm, scal, wp, RoundFast)
		s = McAdd(s, term, wp, RoundFast)
		szterm := McAbs(term, 10, RoundFast)
		if k > 2 && MpfLe(szterm, eps) {
			break
		}
		a = mul(a, iz(int64((m+2*k)*(m+2*k+1))))
		b = mul(b, iz(int64((2*k+1)*(2*k+2))))
		k++
	}
	v := McMulMpf(s, MpfGamma(FromIntExact(int64(m+1)), wp, RoundFast, 0), prec, rnd)
	if m&1 == 0 {
		v = Mpc{MpfNeg(v.Re, 0, RoundFast), MpfNeg(v.Im, 0, RoundFast)}
	}
	return v
}

var borweinCache = map[int][]*big.Int{}

func borweinCoefficients(n int) []*big.Int {
	if v, ok := borweinCache[n]; ok {
		return v
	}
	ds := make([]*big.Int, n+1)
	d := ione
	s := ione
	ds[0] = ione
	for i := 1; i <= n; i++ {
		d = mul(d, iz(int64(4*(n+i-1)*(n-i+1))))
		d = fdiv(d, iz(int64((2*i)*(2*i-1))))
		s = add(s, d)
		ds[i] = s
	}
	borweinCache[n] = ds
	return ds
}

type cachedZeta struct {
	prec  int
	value Mpf
}

var zetaIntCache = map[int]cachedZeta{}

// MpfZetaInt computes zeta(s) for an integer s.
func MpfZetaInt(s, prec int, rnd string) Mpf {
	wp := prec + 20
	if c, ok := zetaIntCache[s]; ok && c.prec >= wp {
		return MpfPos(c.value, prec, rnd)
	}
	if s < 2 {
		if s == 1 {
			pyerr.Value("zeta(1) pole")
		}
		if s == 0 {
			return MpfNeg(FHalf, 0, RoundFast)
		}
		return MpfDiv(MpfBernoulli(-s+1, wp, RoundFast, false), FromIntExact(int64(s-1)), prec, rnd)
	}
	// Does the 2**-s term vanish?
	if s >= wp {
		return MpfPerturb(FOne, 0, prec, rnd)
	} else if float64(s) >= float64(wp)*0.431 {
		// Does the 5**-s term vanish?
		t := one1(wp)
		t = add(t, one1(wp-s))
		t = add(t, fdiv(one1(wp), ipow(ithree, s)))
		e := wp - s*2
		if e < 0 {
			e = 0
		}
		t = add(t, one1(e))
		return FromManExp(t, -wp, prec, rnd)
	} else {
		// Use the Euler product when few terms are needed.
		m := float64(wp)/float64(s-1) + 1
		if m < 30 {
			neededTerms := int(math.Pow(2.0, m) + 1)
			if float64(neededTerms) < float64(int(float64(wp)/2.54+5))/10 {
				t := FOne
				for _, k := range ListPrimes(neededTerms) {
					powprec := int(float64(wp) - float64(s)*mathLog2Int(iz(int64(k))))
					if powprec < 2 {
						break
					}
					a := MpfSub(FOne, MpfPowIntSmall(FromIntExact(int64(k)), int64(-s), powprec, RoundFast), wp, RoundFast)
					t = MpfMul(t, a, wp, RoundFast)
				}
				return MpfDiv(FOne, t, wp, RoundFast)
			}
		}
	}
	// Borwein's algorithm.
	n := int(float64(wp)/2.54 + 5)
	d := borweinCoefficients(n)
	t := izero
	for k := 0; k < n; k++ {
		num := sub(d[k], d[n])
		if k&1 != 0 {
			num = neg(num)
		}
		t = add(t, fdiv(shl(num, wp), ipow(iz(int64(k+1)), s)))
	}
	t = fdiv(shl(t, wp), neg(d[n]))
	t = fdiv(shl(t, wp), sub(one1(wp), one1(wp+1-s)))
	if c, ok := zetaIntCache[s]; !ok || c.prec < wp {
		zetaIntCache[s] = cachedZeta{wp, FromManExp(t, -wp-wp, 0, RoundFast)}
	}
	return FromManExp(t, -wp-wp, prec, rnd)
}

// MpfZeta computes the Riemann zeta function of a real argument; with alt
// set it computes the Dirichlet eta function.
func MpfZeta(s Mpf, prec int, rnd string, alt int) Mpf {
	sign, man, exp, bc := s.Sign, s.Man, s.Exp, s.BC
	if man.Sign() == 0 {
		if s.IsZero() {
			if alt != 0 {
				return FHalf
			}
			return MpfNeg(FHalf, 0, RoundFast)
		}
		if s.IsInf() {
			return FOne
		}
		return FNan
	}
	wp := prec + 20
	// Does the first term vanish?
	if sign == 0 && float64(exp+bc) > mathLog2Int(iz(int64(wp)))+2 {
		return MpfPerturb(FOne, alt, prec, rnd)
	} else if exp >= 0 {
		// Optimize for integer arguments.
		if alt != 0 {
			if s.Eq(FOne) {
				return MpfLn2(prec, rnd)
			}
			z := MpfZetaInt(toIntSmall(s), wp, negativeRnd(rnd))
			q := MpfSub(FOne, MpfPow(FTwo, MpfSub(FOne, s, wp, RoundFast), wp, RoundFast), wp, RoundFast)
			return MpfMul(z, q, prec, rnd)
		}
		return MpfZetaInt(toIntSmall(s), prec, rnd)
	}
	if sign != 0 {
		// Use the reflection formula.
		if alt != 0 {
			q := MpfSub(FOne, MpfPow(FTwo, MpfSub(FOne, s, wp, RoundFast), wp, RoundFast), wp, RoundFast)
			return MpfMul(MpfZeta(s, wp, RoundFast, 0), q, prec, rnd)
		}
		y := MpfSub(FOne, s, 10*wp, RoundFast)
		a := MpfGamma(y, wp, RoundFast, 0)
		b := MpfZeta(y, wp, RoundFast, 0)
		c := MpfSinPi(MpfShift(s, -1), wp, RoundFast)
		wp2 := wp
		if exp+bc > 0 {
			wp2 += exp + bc
		}
		pi := MpfPi(wp+wp2, RoundFast)
		d := MpfDiv(MpfPow(MpfShift(pi, 1), s, wp2, RoundFast), pi, wp2, RoundFast)
		return MpfMul(a, MpfMul(b, MpfMul(c, d, wp, RoundFast), wp, RoundFast), prec, rnd)
	}
	// Near the pole.
	r := MpfSub(FOne, s, wp, RoundFast)
	ra := MpfAbs(r, 0, RoundFast)
	poleDist := -2 * (ra.Exp + ra.BC)
	if poleDist > wp {
		if alt != 0 {
			return MpfLn2(prec, rnd)
		}
		q := MpfNeg(MpfDiv(FOne, r, wp, RoundFast), 0, RoundFast)
		return MpfAdd(q, MpfEuler(wp, RoundFast), prec, rnd)
	}
	if poleDist > 0 {
		wp += poleDist
	}
	n := int(float64(wp)/2.54 + 5)
	d := borweinCoefficients(n)
	t := izero
	sf := ToFixed(s, wp)
	ln2 := ln2Fixed.get(wp)
	for k := 0; k < n; k++ {
		u := shr(mul(neg(sf), logIntFixed(k+1, wp, ln2)), wp)
		eman := expFixed(u, wp, ln2)
		w := mul(sub(d[k], d[n]), eman)
		if k&1 != 0 {
			t = sub(t, w)
		} else {
			t = add(t, w)
		}
	}
	t = fdiv(t, neg(d[n]))
	tm := FromManExp(t, -wp, wp, RoundFast)
	if alt != 0 {
		return MpfPos(tm, prec, rnd)
	}
	q := MpfSub(FOne, MpfPow(FTwo, MpfSub(FOne, s, wp, RoundFast), wp, RoundFast), wp, RoundFast)
	return MpfDiv(tm, q, prec, rnd)
}

// McZeta computes the Riemann zeta function of a complex argument.
func McZeta(s Mpc, prec int, rnd string, alt int, force bool) Mpc {
	re, im := s.Re, s.Im
	if im.Eq(FZero) {
		return Mpc{MpfZeta(re, prec, rnd, alt), FZero}
	}
	if !force && MpfGt(McAbs(s, 10, RoundFast), FromIntExact(int64(prec))) {
		pyerr.NotImplemented("")
	}
	wp := prec + 20
	// Near the pole.
	r := McSub(McOne, s, wp, RoundFast)
	ra := McAbs(r, 10, RoundFast)
	poleDist := -2 * (ra.Exp + ra.BC)
	if poleDist > wp {
		if alt != 0 {
			q := MpfLn2(wp, RoundFast)
			y := MpfMul(q, MpfEuler(wp, RoundFast), wp, RoundFast)
			g := MpfShift(MpfMul(q, q, wp, RoundFast), -1)
			g = MpfSub(y, g, 0, RoundFast)
			z := McMulMpf(r, MpfNeg(g, 0, RoundFast), wp, RoundFast)
			z = McAddMpf(z, q, wp, RoundFast)
			return McPos(z, prec, rnd)
		}
		q := McNeg(McDiv(McOne, r, wp, RoundFast), 0, RoundFast)
		q = McAddMpf(q, MpfEuler(wp, RoundFast), wp, RoundFast)
		return McPos(q, prec, rnd)
	}
	if poleDist > 0 {
		wp += poleDist
	}
	// Reflection formula.
	if MpfLt(re, FZero) {
		if alt != 0 {
			q := McSub(McOne, McPow(McTwo, McSub(McOne, s, wp, RoundFast), wp, RoundFast), wp, RoundFast)
			return McMul(McZeta(s, wp, RoundFast, 0, false), q, prec, rnd)
		}
		y := McSub(McOne, s, 10*wp, RoundFast)
		a := McGamma(y, wp, RoundFast, 0)
		b := McZeta(y, wp, RoundFast, 0, false)
		c := McSinPi(McShift(s, -1), wp, RoundFast)
		mag := re.Exp + re.BC
		if m := im.Exp + im.BC; m > mag {
			mag = m
		}
		wp2 := wp
		if mag > 0 {
			wp2 += mag
		}
		pi := MpfPi(wp+wp2, RoundFast)
		pi2 := Mpc{MpfShift(pi, 1), FZero}
		d := McDivMpf(McPow(pi2, s, wp2, RoundFast), pi, wp2, RoundFast)
		return McMul(a, McMul(b, McMul(c, d, wp, RoundFast), wp, RoundFast), prec, rnd)
	}
	n := int(float64(wp)/2.54 + 5)
	n += int(0.9 * math.Abs(float64(toIntSmall(im))))
	d := borweinCoefficients(n)
	ref := ToFixed(re, wp)
	imf := ToFixed(im, wp)
	tre := izero
	tim := izero
	one2wp := one1(2 * wp)
	criticalLine := re.Eq(FHalf)
	ln2 := ln2Fixed.get(wp)
	pi2 := piFixed.get(wp - 1)
	wp2 := wp + wp
	for k := 0; k < n; k++ {
		logv := logIntFixed(k+1, wp, ln2)
		var w *big.Int
		if criticalLine {
			w = fdiv(one2wp, isqrtFast(shl(iz(int64(k+1)), wp2)))
		} else {
			w = expFixed(shr(mul(neg(ref), logv), wp), wp, ln2)
		}
		if k&1 != 0 {
			w = mul(w, sub(d[n], d[k]))
		} else {
			w = mul(w, sub(d[k], d[n]))
		}
		wre, wim := cosSinFixed(shr(mul(neg(imf), logv), wp), wp, pi2)
		tre = add(tre, shr(mul(w, wre), wp))
		tim = add(tim, shr(mul(w, wim), wp))
	}
	tre = fdiv(tre, neg(d[n]))
	tim = fdiv(tim, neg(d[n]))
	trem := FromManExp(tre, -wp, wp, RoundFast)
	timm := FromManExp(tim, -wp, wp, RoundFast)
	if alt != 0 {
		return McPos(Mpc{trem, timm}, prec, rnd)
	}
	q := McSub(McOne, McPow(McTwo, r, wp, RoundFast), wp, RoundFast)
	return McDiv(Mpc{trem, timm}, q, prec, rnd)
}

// MpfAltzeta computes the Dirichlet eta function of a real argument.
func MpfAltzeta(s Mpf, prec int, rnd string) Mpf {
	return MpfZeta(s, prec, rnd, 1)
}

// McAltzeta computes the Dirichlet eta function of a complex argument.
func McAltzeta(s Mpc, prec int, rnd string) Mpc {
	return McZeta(s, prec, rnd, 1, false)
}
