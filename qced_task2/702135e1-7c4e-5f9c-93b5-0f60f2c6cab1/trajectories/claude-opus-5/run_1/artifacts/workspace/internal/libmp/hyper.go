package libmp

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// MpfErf computes the error function of a real argument.
func MpfErf(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			return FZero
		}
		if x.IsInf() {
			return FOne
		}
		if x.IsNinf() {
			return FNone
		}
		return FNan
	}
	size := exp + bc
	// The approximation erf(x) = 1 is accurate to more than x**2*log(e,2) bits.
	if size > 3 && 2*float64(size-1)+0.528766 > mathLog2Int(iz(int64(prec))) {
		if sign != 0 {
			return MpfPerturb(FNone, 0, prec, rnd)
		}
		return MpfPerturb(FOne, 1, prec, rnd)
	}
	// erf(x) ~ 2*x/sqrt(pi) close to zero.
	if size < -prec {
		x = MpfShift(x, 1)
		c := MpfSqrt(MpfPi(prec+20, RoundFast), prec+20, RoundFast)
		return MpfDiv(x, c, prec, rnd)
	}
	wp := prec + iabs(size) + 25
	t := abs(ToFixed(x, wp))
	t2 := mulShr(t, t, wp)
	s := t
	term := ione
	k := int64(1)
	for term.Sign() != 0 {
		t = fdivi(mulShr(t, t2, wp), k)
		term = fdivi(t, 2*k+1)
		if k&1 != 0 {
			s = sub(s, term)
		} else {
			s = add(s, term)
		}
		k++
	}
	s = fdiv(shl(s, wp+1), sqrtFixed(piFixed.get(wp), wp))
	if sign != 0 {
		s = neg(s)
	}
	return FromManExp(s, -wp, prec, rnd)
}

// erfcCheckSeries reports whether the asymptotic series for erfc converges
// well enough at the given precision.
func erfcCheckSeries(x Mpf, prec int) bool {
	n := ToIntFast(x)
	nf := toFloat(n)
	return nf*nf*1.44 > float64(prec)
}

// MpfErfc computes the complementary error function of a real argument.
func MpfErfc(x Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			return FOne
		}
		if x.IsInf() {
			return FZero
		}
		if x.IsNinf() {
			return FTwo
		}
		return FNan
	}
	wp := prec + 20
	mag := bc + exp
	if 2*mag > 0 {
		wp += 2 * mag
	}
	regularErf := sign != 0 || mag < 2
	if regularErf || !erfcCheckSeries(x, wp) {
		if regularErf {
			return MpfSub(FOne, MpfErf(x, prec+10, negativeRnd(rnd)), prec, rnd)
		}
		// 1-erf(x) ~ exp(-x**2), so more precision is needed.
		n := toIntSmall(x) + 1
		return MpfSub(FOne, MpfErf(x, prec+int(float64(n*n)*1.44)+10, RoundFast), prec, rnd)
	}
	s := one1(wp)
	term := s
	termPrev := izero
	t := shr(muli(ipow(ToFixed(x, wp), 2), 2), wp)
	k := int64(1)
	for {
		term = fdiv(shl(muli(term, 2*k-1), wp), t)
		if k > 4 && term.Cmp(termPrev) > 0 || term.Sign() == 0 {
			break
		}
		if k&1 != 0 {
			s = sub(s, term)
		} else {
			s = add(s, term)
		}
		termPrev = term
		k++
	}
	s = fdiv(shl(s, wp), sqrtFixed(piFixed.get(wp), wp))
	sm := FromManExp(s, -wp, wp, RoundFast)
	z := MpfExp(MpfNeg(MpfMul(x, x, wp, RoundFast), 0, RoundFast), wp, RoundFast)
	return MpfDiv(MpfMul(z, sm, wp, RoundFast), x, prec, rnd)
}

func eiTaylor(x *big.Int, prec int) *big.Int {
	s := x
	t := x
	k := int64(2)
	for t.Sign() != 0 {
		t = fdivi(mulShr(t, x, prec), k)
		s = add(s, fdivi(t, k))
		k++
	}
	return s
}

func complexEiTaylor(zre, zim *big.Int, prec int) (*big.Int, *big.Int) {
	sre, tre := zre, zre
	sim, tim := zim, zim
	k := int64(2)
	for cmpi(add(abs(tre), abs(tim)), 5) > 0 {
		tre, tim = shr(fdivi(sub(mul(tre, zre), mul(tim, zim)), k), prec),
			shr(fdivi(add(mul(tre, zim), mul(tim, zre)), k), prec)
		sre = add(sre, fdivi(tre, k))
		sim = add(sim, fdivi(tim, k))
		k++
	}
	return sre, sim
}

func eiAsymptotic(x *big.Int, prec int) *big.Int {
	one := one1(prec)
	x = fdiv(shl(one, prec), x)
	t := x
	s := add(one, x)
	k := int64(2)
	for t.Sign() != 0 {
		t = shr(mul(muli(t, k), x), prec)
		s = add(s, t)
		k++
	}
	return s
}

func complexEiAsymptotic(zre, zim *big.Int, prec int) (*big.Int, *big.Int) {
	one := one1(prec)
	m := shr(add(mul(zim, zim), mul(zre, zre)), prec)
	xre := fdiv(shl(zre, prec), m)
	xim := fdiv(shl(neg(zim), prec), m)
	tre, tim := xre, xim
	sre := add(one, xre)
	sim := xim
	k := int64(2)
	for cmpi(add(abs(tre), abs(tim)), 1000) > 0 {
		tre, tim = shr(muli(sub(mul(tre, xre), mul(tim, xim)), k), prec),
			shr(muli(add(mul(tre, xim), mul(tim, xre)), k), prec)
		sre = add(sre, tre)
		sim = add(sim, tim)
		k++
		if k > int64(prec) {
			pyerr.NoConvergence("")
		}
	}
	return sre, sim
}

// MpfEi computes the exponential integral of a real argument; with e1 set it
// computes E_1.
func MpfEi(x Mpf, prec int, rnd string, e1 bool) Mpf {
	if e1 {
		x = MpfNeg(x, 0, RoundFast)
	}
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if e1 && sign == 0 {
		if x.IsZero() {
			return FInf
		}
		pyerr.ComplexResult("E1(x) for x < 0")
	}
	var v Mpf
	if man.Sign() != 0 {
		xabs := Mpf{0, man, exp, bc}
		xmag := exp + bc
		wp := prec + 20
		canUseAsymp := xmag > wp
		if !canUseAsymp {
			xabsint := shl(man, exp)
			canUseAsymp = xabsint.Cmp(iz(int64(float64(wp)*0.693)+10)) > 0
		}
		if canUseAsymp {
			if xmag > wp {
				v = FOne
			} else {
				v = FromManExp(eiAsymptotic(ToFixed(x, wp), wp), -wp, 0, RoundFast)
			}
			v = MpfMul(v, MpfExp(x, wp, RoundFast), wp, RoundFast)
			v = MpfDiv(v, x, prec, rnd)
		} else {
			wp += 2 * toIntSmall(xabs)
			u := ToFixed(x, wp)
			vf := add(eiTaylor(u, wp), eulerFixed.get(wp))
			t1 := FromManExp(vf, -wp, 0, RoundFast)
			t2 := MpfLn(xabs, wp, RoundFast)
			v = MpfAdd(t1, t2, prec, rnd)
		}
	} else {
		switch {
		case x.IsZero():
			v = FNinf
		case x.IsInf():
			v = FInf
		case x.IsNinf():
			v = FZero
		default:
			v = FNan
		}
	}
	if e1 {
		v = MpfNeg(v, 0, RoundFast)
	}
	return v
}

// McEi computes the exponential integral of a complex argument.
func McEi(z Mpc, prec int, rnd string, e1 bool) Mpc {
	if e1 {
		z = McNeg(z, 0, RoundFast)
	}
	a, b := z.Re, z.Im
	asign := a.Sign
	bsign := b.Sign
	if b.Eq(FZero) {
		if e1 {
			x := MpfNeg(MpfEi(a, prec, rnd, false), 0, RoundFast)
			y := FZero
			if asign == 0 {
				y = MpfNeg(MpfPi(prec, rnd), 0, RoundFast)
			}
			return Mpc{x, y}
		}
		return Mpc{MpfEi(a, prec, rnd, false), FZero}
	}
	if !a.Eq(FZero) {
		if a.Man.Sign() == 0 || b.Man.Sign() == 0 {
			return Mpc{FNan, FNan}
		}
	}
	wp := prec + 40
	amag := a.Exp + a.BC
	bmag := b.Exp + b.BC
	zmag := amag
	if bmag > zmag {
		zmag = bmag
	}
	canUseAsymp := zmag > wp
	if !canUseAsymp {
		zabsint := add(abs(ToIntFast(a)), abs(ToIntFast(b)))
		canUseAsymp = zabsint.Cmp(iz(int64(float64(wp)*0.693)+20)) > 0
	}
	done := false
	var result Mpc
	if canUseAsymp {
		e := pyerr.Catch(func() {
			var v Mpc
			if zmag > wp {
				v = Mpc{FOne, FZero}
			} else {
				zre := ToFixed(a, wp)
				zim := ToFixed(b, wp)
				vre, vim := complexEiAsymptotic(zre, zim, wp)
				v = Mpc{FromManExp(vre, -wp, 0, RoundFast), FromManExp(vim, -wp, 0, RoundFast)}
			}
			v = McMul(v, McExp(z, wp, RoundFast), wp, RoundFast)
			v = McDiv(v, z, wp, RoundFast)
			if e1 {
				v = McNeg(v, prec, rnd)
			} else {
				x, y := v.Re, v.Im
				if bsign != 0 {
					v = Mpc{MpfPos(x, prec, rnd), MpfSub(y, MpfPi(wp, RoundFast), prec, rnd)}
				} else {
					v = Mpc{MpfPos(x, prec, rnd), MpfAdd(y, MpfPi(wp, RoundFast), prec, rnd)}
				}
			}
			result = v
			done = true
		})
		if e != nil && e.Class != "NoConvergence" {
			pyerr.Reraise(e)
		}
	}
	if done {
		return result
	}
	wp += 2 * toIntSmall(McAbs(z, 5, RoundFast))
	zre := ToFixed(a, wp)
	zim := ToFixed(b, wp)
	vre, vim := complexEiTaylor(zre, zim, wp)
	vre = add(vre, eulerFixed.get(wp))
	v := Mpc{FromManExp(vre, -wp, 0, RoundFast), FromManExp(vim, -wp, 0, RoundFast)}
	var u Mpc
	if e1 {
		u = McLn(McNeg(z, 0, RoundFast), wp, RoundFast)
	} else {
		u = McLn(z, wp, RoundFast)
	}
	v = McAdd(v, u, prec, rnd)
	if e1 {
		v = McNeg(v, 0, RoundFast)
	}
	return v
}

// MpfE1 computes E_1 of a real argument.
func MpfE1(x Mpf, prec int, rnd string) Mpf { return MpfEi(x, prec, rnd, true) }

// McE1 computes E_1 of a complex argument.
func McE1(z Mpc, prec int, rnd string) Mpc { return McEi(z, prec, rnd, true) }

// mpfCiSiTaylor computes Ci(x) - (euler+log(x)) for which == 0 and Si(x) for
// which == 1.
func mpfCiSiTaylor(x Mpf, wp, which int) Mpf {
	xf := ToFixed(x, wp)
	x2 := neg(mulShr(xf, xf, wp))
	var s, t *big.Int
	var k int64
	if which == 0 {
		s, t, k = izero, one1(wp), 2
	} else {
		s, t, k = xf, xf, 3
	}
	for t.Sign() != 0 {
		t = shr(fdiv(mul(t, x2), iz(k*(k-1))), wp)
		s = add(s, fdivi(t, k))
		k += 2
	}
	return FromManExp(s, -wp, 0, RoundFast)
}

func mcCiSiTaylor(re, im Mpf, wp, which int) Mpc {
	mag := 0
	if re.Man.Sign() != 0 {
		mag = re.Exp + re.BC
	} else if im.Man.Sign() != 0 {
		mag = im.Exp + im.BC
	}
	if im.Man.Sign() != 0 {
		if m := im.Exp + im.BC; m > mag {
			mag = m
		}
	}
	if mag > 2 || mag < -wp {
		pyerr.NotImplemented("")
	}
	wp += 2 - mag
	zre := ToFixed(re, wp)
	zim := ToFixed(im, wp)
	z2re := shr(sub(mul(zim, zim), mul(zre, zre)), wp)
	z2im := shr(muli(mul(zre, zim), -2), wp)
	var sre, sim, tre, tim *big.Int
	var k int64
	if which == 0 {
		sre, sim, tre, tim, k = izero, izero, one1(wp), izero, 2
	} else {
		sre, sim, tre, tim, k = zre, zim, zre, zim, 3
	}
	for {
		m := abs(tre)
		if abs(tim).Cmp(m) > 0 {
			m = abs(tim)
		}
		if cmpi(m, 2) <= 0 {
			break
		}
		f := iz(k * (k - 1))
		tre, tim = shr(fdiv(sub(mul(tre, z2re), mul(tim, z2im)), f), wp),
			shr(fdiv(add(mul(tre, z2im), mul(tim, z2re)), f), wp)
		sre = add(sre, fdivi(tre, k))
		sim = add(sim, fdivi(tim, k))
		k += 2
	}
	return Mpc{FromManExp(sre, -wp, 0, RoundFast), FromManExp(sim, -wp, 0, RoundFast)}
}

// MpfCiSi computes Ci(x) and Si(x). which = 0 returns Ci only, 1 returns Si
// only and 2 returns both.
func MpfCiSi(x Mpf, prec int, rnd string, which int) (Mpf, Mpf) {
	wp := prec + 20
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	var ci, si Mpf
	if man.Sign() == 0 {
		if x.IsZero() {
			return FNinf, FZero
		}
		if x.IsNan() {
			return x, x
		}
		ci = FZero
		if which != 0 {
			if x.IsInf() {
				si = MpfShift(MpfPi(prec, rnd), -1)
			}
			if x.IsNinf() {
				si = MpfNeg(MpfShift(MpfPi(prec, negativeRnd(rnd)), -1), 0, RoundFast)
			}
		}
		return ci, si
	}
	mag := exp + bc
	if mag < -wp {
		// Ci(x) ~ euler + log(x) and Si(x) ~ x for small x.
		if which != 0 {
			si = MpfPerturb(x, 1-sign, prec, rnd)
		}
		if which != 1 {
			y := MpfEuler(wp, RoundFast)
			xabs := MpfAbs(x, 0, RoundFast)
			ci = MpfAdd(y, MpfLn(xabs, wp, RoundFast), prec, rnd)
		}
		return ci, si
	} else if mag > wp {
		// Ci(x) ~ sin(x)/x and Si(x) ~ pi/2 for huge x.
		if which != 0 {
			if sign != 0 {
				si = MpfNeg(MpfPi(prec, negativeRnd(rnd)), 0, RoundFast)
			} else {
				si = MpfPi(prec, rnd)
			}
			si = MpfShift(si, -1)
		}
		if which != 1 {
			ci = MpfDiv(MpfSin(x, wp, RoundFast), x, prec, rnd)
		}
		return ci, si
	}
	wp += iabs(mag)
	// Use an asymptotic series when the terms decay fast enough.
	asymptotic := float64(mag-1) > mathLog2Int(iz(int64(wp)))
	if !asymptotic {
		if which != 0 {
			si = MpfPos(mpfCiSiTaylor(x, wp, 1), prec, rnd)
		}
		if which != 1 {
			ci = mpfCiSiTaylor(x, wp, 0)
			ci = MpfAdd(ci, MpfEuler(wp, RoundFast), wp, RoundFast)
			ci = MpfAdd(ci, MpfLn(MpfAbs(x, 0, RoundFast), wp, RoundFast), prec, rnd)
		}
		return ci, si
	}
	x = MpfAbs(x, 0, RoundFast)
	xf := ToFixed(x, wp)
	xr := fdiv(one1(2*wp), xf)
	s1 := one1(wp)
	s2 := xr
	t := xr
	k := int64(2)
	for t.Sign() != 0 {
		t = neg(t)
		t = shr(mul(muli(t, k), xr), wp)
		k++
		s1 = add(s1, t)
		t = shr(mul(muli(t, k), xr), wp)
		k++
		s2 = add(s2, t)
	}
	s1m := FromManExp(s1, -wp, 0, RoundFast)
	s2m := FromManExp(s2, -wp, 0, RoundFast)
	s1m = MpfDiv(s1m, x, wp, RoundFast)
	s2m = MpfDiv(s2m, x, wp, RoundFast)
	cos, sin := MpfCosSin(x, wp, RoundFast, 0, false)
	if which != 0 {
		si = MpfAdd(MpfMul(cos, s1m, 0, RoundFast), MpfMul(sin, s2m, 0, RoundFast), wp, RoundFast)
		si = MpfSub(MpfShift(MpfPi(wp, RoundFast), -1), si, wp, RoundFast)
		if sign != 0 {
			si = MpfNeg(si, 0, RoundFast)
		}
		si = MpfPos(si, prec, rnd)
	}
	if which != 1 {
		ci = MpfSub(MpfMul(sin, s1m, 0, RoundFast), MpfMul(cos, s2m, 0, RoundFast), prec, rnd)
	}
	return ci, si
}

// MpfCi computes the cosine integral of a real argument.
func MpfCi(x Mpf, prec int, rnd string) Mpf {
	if MpfSign(x) < 0 {
		pyerr.ComplexResult("")
	}
	ci, _ := MpfCiSi(x, prec, rnd, 0)
	return ci
}

// MpfSi computes the sine integral of a real argument.
func MpfSi(x Mpf, prec int, rnd string) Mpf {
	_, si := MpfCiSi(x, prec, rnd, 1)
	return si
}

// McCi computes the cosine integral of a complex argument.
func McCi(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		ci, _ := MpfCiSi(re, prec, rnd, 0)
		if MpfSign(re) < 0 {
			return Mpc{ci, MpfPi(prec, rnd)}
		}
		return Mpc{ci, FZero}
	}
	wp := prec + 20
	c := mcCiSiTaylor(re, im, wp, 0)
	cre := MpfAdd(c.Re, MpfEuler(wp, RoundFast), wp, RoundFast)
	return McAdd(Mpc{cre, c.Im}, McLn(z, wp, RoundFast), prec, rnd)
}

// McSi computes the sine integral of a complex argument.
func McSi(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		_, si := MpfCiSi(re, prec, rnd, 1)
		return Mpc{si, FZero}
	}
	wp := prec + 20
	return McPos(mcCiSiTaylor(re, im, wp, 1), prec, rnd)
}

// MpfBesseljn computes the Bessel function J_n of a real argument for an
// integer order.
func MpfBesseljn(n int, x Mpf, prec int, rnd string) Mpf {
	prec += 50
	negate := n < 0 && n&1 != 0
	mag := x.Exp + x.BC
	if n < 0 {
		n = -n
	}
	wp := prec + 20 + n*bl(iz(int64(n)))
	if mag < 0 {
		wp -= n * mag
	}
	xf := ToFixed(x, wp)
	x2 := shr(mul(xf, xf), wp)
	var s, t *big.Int
	if n == 0 {
		s = one1(wp)
		t = s
	} else {
		t = shr(fdiv(ipow(xf, n), Ifac(n)), (n-1)*wp+n)
		s = t
	}
	k := int64(1)
	for t.Sign() != 0 {
		t = shr(fdiv(mul(t, x2), iz(-4*k*(k+int64(n)))), wp)
		s = add(s, t)
		k++
	}
	if negate {
		s = neg(s)
	}
	return FromManExp(s, -wp, prec, rnd)
}

// McBesseljn computes the Bessel function J_n of a complex argument for an
// integer order.
func McBesseljn(n int, z Mpc, prec int, rnd string) Mpc {
	negate := n < 0 && n&1 != 0
	if n < 0 {
		n = -n
	}
	origprec := prec
	zre, zim := z.Re, z.Im
	mag := zre.Exp + zre.BC
	if m := zim.Exp + zim.BC; m > mag {
		mag = m
	}
	prec += 20 + n*bl(iz(int64(n))) + iabs(mag)
	if mag < 0 {
		prec -= n * mag
	}
	zrf := ToFixed(zre, prec)
	zif := ToFixed(zim, prec)
	z2re := shr(sub(mul(zrf, zrf), mul(zif, zif)), prec)
	z2im := shr(mul(zrf, zif), prec-1)
	var sre, sim, tre, tim *big.Int
	if n == 0 {
		sre = one1(prec)
		tre = sre
		sim = izero
		tim = izero
	} else {
		re, im := complexIntPow(zrf, zif, n)
		tre = shr(fdiv(re, Ifac(n)), (n-1)*prec+n)
		tim = shr(fdiv(im, Ifac(n)), (n-1)*prec+n)
		sre, sim = tre, tim
	}
	k := int64(1)
	for cmpi(add(abs(tre), abs(tim)), 3) > 0 {
		p := iz(-4 * k * (k + int64(n)))
		tre, tim = sub(mul(tre, z2re), mul(tim, z2im)), add(mul(tim, z2re), mul(tre, z2im))
		tre = shr(fdiv(tre, p), prec)
		tim = shr(fdiv(tim, p), prec)
		sre = add(sre, tre)
		sim = add(sim, tim)
		k++
	}
	if negate {
		sre = neg(sre)
		sim = neg(sim)
	}
	return Mpc{FromManExp(sre, -prec, origprec, rnd), FromManExp(sim, -prec, origprec, rnd)}
}

// MpfAgm computes the arithmetic-geometric mean of nonnegative values.
func MpfAgm(a, b Mpf, prec int, rnd string) Mpf {
	if a.Sign != 0 || b.Sign != 0 {
		pyerr.ComplexResult("agm of a negative number")
	}
	if a.Man.Sign() == 0 || b.Man.Sign() == 0 {
		if a.IsNan() || b.IsNan() {
			return FNan
		}
		if a.IsInf() {
			if b.IsZero() {
				return FNan
			}
			return FInf
		}
		if b.IsInf() {
			if a.IsZero() {
				return FNan
			}
			return FInf
		}
		return FZero
	}
	wp := prec + 20
	amag := a.Exp + a.BC
	bmag := b.Exp + b.BC
	magDelta := amag - bmag
	absMagDelta := iabs(magDelta)
	if absMagDelta > 10 {
		for absMagDelta > 10 {
			a, b = MpfShift(MpfAdd(a, b, wp, RoundFast), -1),
				MpfSqrt(MpfMul(a, b, wp, RoundFast), wp, RoundFast)
			absMagDelta /= 2
		}
		amag = a.Exp + a.BC
		bmag = b.Exp + b.BC
	}
	minMag := amag
	if bmag < minMag {
		minMag = bmag
	}
	maxMag := amag
	if bmag > maxMag {
		maxMag = bmag
	}
	n := 0
	if minMag < -8 {
		n = -minMag
	} else if maxMag > 20 {
		n = -maxMag
	}
	if n != 0 {
		a = MpfShift(a, n)
		b = MpfShift(b, n)
	}
	af := ToFixed(a, wp)
	bf := ToFixed(b, wp)
	g := agmFixed(af, bf, wp)
	return FromManExp(g, -wp-n, prec, rnd)
}

// MpfAgm1 computes agm(1, a).
func MpfAgm1(a Mpf, prec int, rnd string) Mpf {
	return MpfAgm(FOne, a, prec, rnd)
}

// McAgm computes the complex arithmetic-geometric mean.
func McAgm(a, b Mpc, prec int, rnd string) Mpc {
	if McIsInfnan(a) || McIsInfnan(b) {
		return Mpc{FNan, FNan}
	}
	if a.Eq(McZero) || b.Eq(McZero) {
		return McZero
	}
	if McNeg(a, 0, RoundFast).Eq(b) {
		return McZero
	}
	wp := prec + 20
	eps := MpfShift(FOne, -wp+10)
	for {
		a1 := McShift(McAdd(a, b, wp, RoundFast), -1)
		b1 := McSqrt(McMul(a, b, wp, RoundFast), wp, RoundFast)
		a, b = a1, b1
		_, size := MpfMinMax([]Mpf{McAbs(a, 10, RoundFast), McAbs(b, 10, RoundFast)})
		err := McAbs(McSub(a, b, 10, RoundFast), 10, RoundFast)
		if size.IsZero() || MpfLt(err, MpfMul(eps, size, 0, RoundFast)) {
			return a
		}
	}
}

// McAgm1 computes agm(1, a) for a complex a.
func McAgm1(a Mpc, prec int, rnd string) Mpc {
	return McAgm(McOne, a, prec, rnd)
}

// MpfEllipk computes the complete elliptic integral of the first kind.
func MpfEllipk(x Mpf, prec int, rnd string) Mpf {
	if x.Man.Sign() == 0 {
		if x.IsZero() {
			return MpfShift(MpfPi(prec, rnd), -1)
		}
		if x.IsNinf() {
			return FZero
		}
		if x.IsNan() {
			return x
		}
	}
	if x.Eq(FOne) {
		return FInf
	}
	wp := prec + 15
	// K(x) = pi/2/agm(1,a) with a = sqrt(1-x).
	a := MpfSqrt(MpfSub(FOne, x, wp, RoundFast), wp, RoundFast)
	v := MpfAgm1(a, wp, RoundFast)
	r := MpfDiv(MpfPi(wp, RoundFast), v, prec, rnd)
	return MpfShift(r, -1)
}

// McEllipk computes the complete elliptic integral of the first kind for a
// complex argument.
func McEllipk(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		if re.IsInf() {
			return McZero
		}
		if MpfLe(re, FOne) {
			return Mpc{MpfEllipk(re, prec, rnd), FZero}
		}
	}
	wp := prec + 15
	a := McSqrt(McSub(McOne, z, wp, RoundFast), wp, RoundFast)
	v := McAgm1(a, wp, RoundFast)
	r := McMpfDiv(MpfPi(wp, RoundFast), v, prec, rnd)
	return McShift(r, -1)
}

// MpfEllipe computes the complete elliptic integral of the second kind.
func MpfEllipe(x Mpf, prec int, rnd string) Mpf {
	man, exp, bc := x.Man, x.Exp, x.BC
	if man.Sign() == 0 {
		if x.IsZero() {
			return MpfShift(MpfPi(prec, rnd), -1)
		}
		if x.IsNinf() {
			return FInf
		}
		if x.IsNan() {
			return x
		}
		if x.IsInf() {
			pyerr.ComplexResult("")
		}
	}
	if x.Eq(FOne) {
		return FOne
	}
	wp := prec + 20
	mag := exp + bc
	if mag < -wp {
		return MpfShift(MpfPi(prec, rnd), -1)
	}
	// A finite difference for K'.
	p := mag
	if p < 0 {
		p = 0
	}
	p -= wp
	h := MpfShift(FOne, p)
	k := MpfEllipk(x, 2*wp, RoundFast)
	kh := MpfEllipk(MpfSub(x, h, 0, RoundFast), 2*wp, RoundFast)
	kdiff := MpfShift(MpfSub(k, kh, 0, RoundFast), -p)
	t := MpfSub(FOne, x, 0, RoundFast)
	b := MpfMul(kdiff, MpfShift(x, 1), wp, RoundFast)
	return MpfMul(t, MpfAdd(k, b, 0, RoundFast), prec, rnd)
}

// McEllipe computes the complete elliptic integral of the second kind for a
// complex argument.
func McEllipe(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		if re.IsInf() {
			return Mpc{FZero, FInf}
		}
		if MpfLe(re, FOne) {
			return Mpc{MpfEllipe(re, prec, rnd), FZero}
		}
	}
	wp := prec + 15
	mag := McAbs(z, 1, RoundFast)
	p := mag.Exp + mag.BC
	if p < 0 {
		p = 0
	}
	p -= wp
	h := MpfShift(FOne, p)
	k := McEllipk(z, 2*wp, RoundFast)
	kh := McEllipk(McAddMpf(z, h, 2*wp, RoundFast), 2*wp, RoundFast)
	kdiff := McShift(McSub(kh, k, wp, RoundFast), -p)
	t := McSub(McOne, z, wp, RoundFast)
	b := McMul(kdiff, McShift(z, 1), wp, RoundFast)
	return McMul(t, McAdd(k, b, wp, RoundFast), prec, rnd)
}
