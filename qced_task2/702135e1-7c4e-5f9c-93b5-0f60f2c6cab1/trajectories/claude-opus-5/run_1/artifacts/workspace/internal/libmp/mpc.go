package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Mpc is a raw complex value: a pair of raw mpfs.
type Mpc struct {
	Re Mpf
	Im Mpf
}

// Commonly needed complex values.
var (
	McOne  = Mpc{FOne, FZero}
	McZero = Mpc{FZero, FZero}
	McTwo  = Mpc{FTwo, FZero}
	McHalf = Mpc{FHalf, FZero}
)

// Eq reports whether two raw complex values are identical.
func (z Mpc) Eq(w Mpc) bool { return z.Re.Eq(w.Re) && z.Im.Eq(w.Im) }

// McIsInf reports whether either part is infinite.
func McIsInf(z Mpc) bool {
	return z.Re.IsInf() || z.Re.IsNinf() || z.Im.IsInf() || z.Im.IsNinf()
}

// McIsInfnan reports whether either part is infinite or NaN.
func McIsInfnan(z Mpc) bool {
	return McIsInf(z) || z.Re.IsNan() || z.Im.IsNan()
}

// McToStr formats a raw complex value.
func McToStr(z Mpc, dps int, o StrOptions) string {
	rs := ToStr(z.Re, dps, o)
	if z.Im.Sign != 0 {
		return rs + " - " + ToStr(MpfNeg(z.Im, 0, RoundFast), dps, o) + "j"
	}
	return rs + " + " + ToStr(z.Im, dps, o) + "j"
}

// McToComplex converts a raw complex value to a Go complex.
func McToComplex(z Mpc, rnd string) complex128 {
	return complex(ToFloat(z.Re, rnd), ToFloat(z.Im, rnd))
}

// McHash is Python's hash of a complex value. The sum may exceed the hash
// range, in which case Python hashes the resulting integer.
func McHash(z Mpc) int64 {
	h := add(iz(MpfHash(z.Re)), muli(iz(MpfHash(z.Im)), hashImag))
	if cmpi(h, -1) == 0 {
		h = iz(-2)
	}
	return pyHashBig(h)
}

// pyHashBig is CPython's hash of an integer.
func pyHashBig(v *big.Int) int64 {
	r := new(big.Int).Mod(abs(v), iz(hashModulus)).Int64()
	if v.Sign() < 0 {
		r = -r
	}
	if r == -1 {
		r = -2
	}
	return r
}

// McConjugate is the complex conjugate.
func McConjugate(z Mpc, prec int, rnd string) Mpc {
	return Mpc{z.Re, MpfNeg(z.Im, prec, rnd)}
}

// McIsNonzero reports whether z is not zero.
func McIsNonzero(z Mpc) bool { return !z.Eq(McZero) }

// McAdd adds two complex values.
func McAdd(z, w Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfAdd(z.Re, w.Re, prec, rnd), MpfAdd(z.Im, w.Im, prec, rnd)}
}

// McAddMpf adds a real value to a complex one.
func McAddMpf(z Mpc, x Mpf, prec int, rnd string) Mpc {
	return Mpc{MpfAdd(z.Re, x, prec, rnd), z.Im}
}

// McSub subtracts two complex values.
func McSub(z, w Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfSub(z.Re, w.Re, prec, rnd), MpfSub(z.Im, w.Im, prec, rnd)}
}

// McSubMpf subtracts a real value from a complex one.
func McSubMpf(z Mpc, p Mpf, prec int, rnd string) Mpc {
	return Mpc{MpfSub(z.Re, p, prec, rnd), z.Im}
}

// McMpfSub subtracts a complex value from a real one.
func McMpfSub(p Mpf, z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfSub(p, z.Re, prec, rnd), MpfNeg(z.Im, prec, rnd)}
}

// McPos rounds a complex value.
func McPos(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfPos(z.Re, prec, rnd), MpfPos(z.Im, prec, rnd)}
}

// McNeg negates a complex value.
func McNeg(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfNeg(z.Re, prec, rnd), MpfNeg(z.Im, prec, rnd)}
}

// McShift multiplies a complex value by 2**n.
func McShift(z Mpc, n int) Mpc {
	return Mpc{MpfShift(z.Re, n), MpfShift(z.Im, n)}
}

// McAbs is the absolute value of a complex number.
func McAbs(z Mpc, prec int, rnd string) Mpf {
	return MpfHypot(z.Re, z.Im, prec, rnd)
}

// McArg is the argument of a complex number.
func McArg(z Mpc, prec int, rnd string) Mpf {
	return MpfAtan2(z.Im, z.Re, prec, rnd)
}

// McFloor is the componentwise floor.
func McFloor(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfFloor(z.Re, prec, rnd), MpfFloor(z.Im, prec, rnd)}
}

// McCeil is the componentwise ceiling.
func McCeil(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfCeil(z.Re, prec, rnd), MpfCeil(z.Im, prec, rnd)}
}

// McNint is the componentwise nearest integer.
func McNint(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfNint(z.Re, prec, rnd), MpfNint(z.Im, prec, rnd)}
}

// McFrac is the componentwise fractional part.
func McFrac(z Mpc, prec int, rnd string) Mpc {
	return Mpc{MpfFrac(z.Re, prec, rnd), MpfFrac(z.Im, prec, rnd)}
}

// McMul multiplies two complex values.
func McMul(z, w Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	c, d := w.Re, w.Im
	p := MpfMul(a, c, 0, RoundFast)
	q := MpfMul(b, d, 0, RoundFast)
	r := MpfMul(a, d, 0, RoundFast)
	s := MpfMul(b, c, 0, RoundFast)
	return Mpc{MpfSub(p, q, prec, rnd), MpfAdd(r, s, prec, rnd)}
}

// McSquare squares a complex value.
func McSquare(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	p := MpfMul(a, a, 0, RoundFast)
	q := MpfMul(b, b, 0, RoundFast)
	r := MpfMul(a, b, prec, rnd)
	return Mpc{MpfSub(p, q, prec, rnd), MpfShift(r, 1)}
}

// McMulMpf multiplies a complex value by a real one.
func McMulMpf(z Mpc, p Mpf, prec int, rnd string) Mpc {
	return Mpc{MpfMul(z.Re, p, prec, rnd), MpfMul(z.Im, p, prec, rnd)}
}

// McMulInt multiplies a complex value by an integer.
func McMulInt(z Mpc, n *big.Int, prec int, rnd string) Mpc {
	return Mpc{MpfMulInt(z.Re, n, prec, rnd), MpfMulInt(z.Im, n, prec, rnd)}
}

// McMulIntSmall multiplies a complex value by a small integer.
func McMulIntSmall(z Mpc, n int64, prec int, rnd string) Mpc {
	return McMulInt(z, iz(n), prec, rnd)
}

// McDiv divides two complex values.
func McDiv(z, w Mpc, prec int, rnd string) Mpc {
	if McIsInf(w) && !McIsInfnan(z) {
		return McZero
	}
	a, b := z.Re, z.Im
	c, d := w.Re, w.Im
	wp := prec + 10
	mag := MpfAdd(MpfMul(c, c, 0, RoundFast), MpfMul(d, d, 0, RoundFast), wp, RoundFast)
	t := MpfAdd(MpfMul(a, c, 0, RoundFast), MpfMul(b, d, 0, RoundFast), wp, RoundFast)
	u := MpfSub(MpfMul(b, c, 0, RoundFast), MpfMul(a, d, 0, RoundFast), wp, RoundFast)
	return Mpc{MpfDiv(t, mag, prec, rnd), MpfDiv(u, mag, prec, rnd)}
}

// McDivMpf divides a complex value by a real one.
func McDivMpf(z Mpc, p Mpf, prec int, rnd string) Mpc {
	return Mpc{MpfDiv(z.Re, p, prec, rnd), MpfDiv(z.Im, p, prec, rnd)}
}

// McReciprocal computes 1/z.
func McReciprocal(z Mpc, prec int, rnd string) Mpc {
	if McIsInf(z) {
		return McZero
	}
	a, b := z.Re, z.Im
	m := MpfAdd(MpfMul(a, a, 0, RoundFast), MpfMul(b, b, 0, RoundFast), prec+10, RoundFast)
	return Mpc{MpfDiv(a, m, prec, rnd), MpfNeg(MpfDiv(b, m, prec, rnd), 0, RoundFast)}
}

// McMpfDiv computes p/z for a real p.
func McMpfDiv(p Mpf, z Mpc, prec int, rnd string) Mpc {
	if McIsInf(z) && !p.IsInf() && !p.IsNinf() && !p.IsNan() {
		return McZero
	}
	a, b := z.Re, z.Im
	m := MpfAdd(MpfMul(a, a, 0, RoundFast), MpfMul(b, b, 0, RoundFast), prec+10, RoundFast)
	re := MpfDiv(MpfMul(a, p, 0, RoundFast), m, prec, rnd)
	im := MpfDiv(MpfNeg(MpfMul(b, p, 0, RoundFast), 0, RoundFast), m, prec, rnd)
	return Mpc{re, im}
}

// complexIntPow computes (a+b*I)**n exactly for a nonnegative n.
func complexIntPow(a, b *big.Int, n int) (*big.Int, *big.Int) {
	wre, wim := ione, izero
	for n != 0 {
		if n&1 != 0 {
			wre, wim = sub(mul(wre, a), mul(wim, b)), add(mul(wim, a), mul(wre, b))
			n--
		}
		a, b = sub(mul(a, a), mul(b, b)), shl(mul(a, b), 1)
		n /= 2
	}
	return wre, wim
}

// McPow computes z**w.
func McPow(z, w Mpc, prec int, rnd string) Mpc {
	if w.Im.Eq(FZero) {
		return McPowMpf(z, w.Re, prec, rnd)
	}
	return McExp(McMul(McLn(z, prec+10, RoundFast), w, prec+10, RoundFast), prec, rnd)
}

// McPowMpf computes z**p for a real p.
func McPowMpf(z Mpc, p Mpf, prec int, rnd string) Mpc {
	psign, pman, pexp := p.Sign, p.Man, p.Exp
	if pexp >= 0 {
		n := shl(pman, pexp)
		if psign != 0 {
			n = neg(n)
		}
		return McPowInt(z, n, prec, rnd)
	}
	if pexp == -1 {
		sqrtz := McSqrt(z, prec+10, RoundFast)
		n := pman
		if psign != 0 {
			n = neg(n)
		}
		return McPowInt(sqrtz, n, prec, rnd)
	}
	return McExp(McMulMpf(McLn(z, prec+10, RoundFast), p, prec+10, RoundFast), prec, rnd)
}

// McPowInt computes z**n for an integer n.
func McPowInt(z Mpc, nb *big.Int, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		return Mpc{MpfPowInt(a, nb, prec, rnd), FZero}
	}
	if a.Eq(FZero) {
		v := MpfPowInt(b, nb, prec, rnd)
		switch toIntExact(fmod(nb, iz(4))) {
		case 0:
			return Mpc{v, FZero}
		case 1:
			return Mpc{FZero, v}
		case 2:
			return Mpc{MpfNeg(v, 0, RoundFast), FZero}
		default:
			return Mpc{FZero, MpfNeg(v, 0, RoundFast)}
		}
	}
	if nb.Sign() == 0 {
		return McOne
	}
	if cmpi(nb, 1) == 0 {
		return McPos(z, prec, rnd)
	}
	if cmpi(nb, 2) == 0 {
		return McSquare(z, prec, rnd)
	}
	if cmpi(nb, -1) == 0 {
		return McReciprocal(z, prec, rnd)
	}
	if nb.Sign() < 0 {
		return McReciprocal(McPowInt(z, neg(nb), prec+4, RoundFast), prec, rnd)
	}
	aman, aexp, abc := a.Man, a.Exp, a.BC
	bman, bexp, bbc := b.Man, b.Exp, b.BC
	if a.Sign != 0 {
		aman = neg(aman)
	}
	if b.Sign != 0 {
		bman = neg(bman)
	}
	de := aexp - bexp
	absDe := iabs(de)
	maxbc := abc
	if bbc > maxbc {
		maxbc = bbc
	}
	minbc := abc
	if bbc < minbc {
		minbc = bbc
	}
	n := 0
	exactSize := int64(1 << 40)
	if nb.BitLen() < 32 {
		n = toIntExact(nb)
		exactSize = int64(n) * int64(absDe+maxbc)
	}
	if exactSize < 10000 && minbc >= 0 {
		if de > 0 {
			aman = shl(aman, de)
			aexp = bexp
		} else {
			bman = shl(bman, -de)
			bexp = aexp
		}
		re, im := complexIntPow(aman, bman, n)
		return Mpc{FromManExp(re, n*aexp, prec, rnd), FromManExp(im, n*bexp, prec, rnd)}
	}
	return McExp(McMulInt(McLn(z, prec+10, RoundFast), nb, prec+10, RoundFast), prec, rnd)
}

// McSqrt computes the principal complex square root.
func McSqrt(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		if a.Eq(FZero) {
			return z
		}
		if a.Sign != 0 {
			return Mpc{FZero, MpfSqrt(MpfNeg(a, 0, RoundFast), prec, rnd)}
		}
		return Mpc{MpfSqrt(a, prec, rnd), FZero}
	}
	if b.IsInf() || b.IsNinf() {
		return Mpc{FInf, b}
	}
	wp := prec + 20
	var re, im Mpf
	if a.Sign == 0 {
		t := MpfAdd(McAbs(Mpc{a, b}, wp, RoundFast), a, wp, RoundFast)
		u := MpfShift(t, -1)
		re = MpfSqrt(u, prec, rnd)
		v := MpfShift(t, 1)
		w := MpfSqrt(v, wp, RoundFast)
		im = MpfDiv(b, w, prec, rnd)
	} else {
		t := MpfSub(McAbs(Mpc{a, b}, wp, RoundFast), a, wp, RoundFast)
		u := MpfShift(t, -1)
		im = MpfSqrt(u, prec, rnd)
		v := MpfShift(t, 1)
		w := MpfSqrt(v, wp, RoundFast)
		re = MpfDiv(b, w, prec, rnd)
		if b.Sign != 0 {
			re = MpfNeg(re, 0, RoundFast)
			im = MpfNeg(im, 0, RoundFast)
		}
	}
	return Mpc{re, im}
}

func mcNthrootFixed(a, b *big.Int, n, prec int) (*big.Int, *big.Int) {
	start := 50
	a1 := shr(a, prec-n*start)
	b1 := shr(b, prec-n*start)
	var re, im *big.Int
	fa, fb := toFloat(a1), toFloat(b1)
	if math.IsInf(fa, 0) || math.IsInf(fb, 0) {
		fa1 := FromInt(a1, start, RoundFast)
		fb1 := FromInt(b1, start, RoundFast)
		fn := FromIntExact(int64(n))
		nth := MpfRdivInt(1, fn, start, RoundFast)
		r := McPow(Mpc{fa1, fb1}, Mpc{nth, FZero}, start, RoundFast)
		re = ToIntFast(r.Re)
		im = ToIntFast(r.Im)
	} else {
		r := cpow(complex(fa, fb), 1.0/float64(n))
		re = floatToBig(real(r))
		im = floatToBig(imag(r))
	}
	extra := 10
	prevp := start
	extra1 := n
	for _, p := range giantSteps(start, prec+extra, 2) {
		re2, im2 := complexIntPow(re, im, n-1)
		re2 = shr(re2, (n-1)*prevp-p-extra1)
		im2 = shr(im2, (n-1)*prevp-p-extra1)
		r4 := shr(add(mul(re2, re2), mul(im2, im2)), p+extra1)
		ap := shr(a, prec-p)
		bp := shr(b, prec-p)
		rec := shr(add(mul(ap, re2), mul(bp, im2)), p)
		imc := shr(add(mul(neg(ap), im2), mul(bp, re2)), p)
		reb := fdiv(shl(rec, p), r4)
		imb := fdiv(shl(imc, p), r4)
		re = fdivi(add(reb, muli(shl(re, p-prevp), int64(n-1))), int64(n))
		im = fdivi(add(imb, muli(shl(im, p-prevp), int64(n-1))), int64(n))
		prevp = p
	}
	return re, im
}

// cpow is Python's complex ** float for a positive exponent.
func cpow(z complex128, p float64) complex128 {
	r := math.Hypot(real(z), imag(z))
	if r == 0 {
		return 0
	}
	theta := math.Atan2(imag(z), real(z))
	rp := math.Pow(r, p)
	return complex(rp*math.Cos(p*theta), rp*math.Sin(p*theta))
}

// McNthroot computes the complex n-th root.
func McNthroot(z Mpc, n, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if a.Sign == 0 && b.Eq(FZero) {
		return Mpc{MpfNthroot(a, n, prec, rnd), FZero}
	}
	if n < 2 {
		if n == 0 {
			return McOne
		}
		if n == 1 {
			return McPos(z, prec, rnd)
		}
		if n == -1 {
			return McDiv(McOne, z, prec, rnd)
		}
		inverse := McNthroot(z, -n, prec+5, reciprocalRnd(rnd))
		return McDiv(McOne, inverse, prec, rnd)
	}
	if n <= 20 {
		prec2 := int(1.2 * float64(prec+10))
		pf := McAbs(z, prec, RoundFast)
		if pf.Exp+pf.BC > -10 && pf.Exp+pf.BC < prec {
			af := ToFixed(a, prec2)
			bf := ToFixed(b, prec2)
			re, im := mcNthrootFixed(af, bf, n, prec2)
			extra := 10
			return Mpc{FromManExp(re, -prec2-extra, prec2, rnd),
				FromManExp(im, -prec2-extra, prec2, rnd)}
		}
	}
	fn := FromIntExact(int64(n))
	prec2 := prec + 10 + 10
	nth := MpfRdivInt(1, fn, prec2, RoundFast)
	r := McPow(z, Mpc{nth, FZero}, prec2, rnd)
	return Mpc{
		Normalize(r.Re.Sign, r.Re.Man, r.Re.Exp, r.Re.BC, prec, rnd),
		Normalize(r.Im.Sign, r.Im.Man, r.Im.Exp, r.Im.BC, prec, rnd),
	}
}

// McCbrt computes the complex cube root.
func McCbrt(z Mpc, prec int, rnd string) Mpc {
	return McNthroot(z, 3, prec, rnd)
}

// McExp computes the complex exponential.
func McExp(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if a.Eq(FZero) {
		c, s := MpfCosSin(b, prec, rnd, 0, false)
		return Mpc{c, s}
	}
	if b.Eq(FZero) {
		return Mpc{MpfExp(a, prec, rnd), FZero}
	}
	mag := MpfExp(a, prec+4, rnd)
	c, s := MpfCosSin(b, prec+4, rnd, 0, false)
	return Mpc{MpfMul(mag, c, prec, rnd), MpfMul(mag, s, prec, rnd)}
}

// McLn computes the complex natural logarithm.
func McLn(z Mpc, prec int, rnd string) Mpc {
	re := MpfLogHypot(z.Re, z.Im, prec, rnd)
	im := McArg(z, prec, rnd)
	return Mpc{re, im}
}

// McCos computes the complex cosine.
func McCos(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		return Mpc{MpfCos(a, prec, rnd), FZero}
	}
	if a.Eq(FZero) {
		return Mpc{MpfCosh(b, prec, rnd), FZero}
	}
	wp := prec + 6
	c, s := MpfCosSin(a, wp, RoundFast, 0, false)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	re := MpfMul(c, ch, prec, rnd)
	im := MpfMul(s, sh, prec, rnd)
	return Mpc{re, MpfNeg(im, 0, RoundFast)}
}

// McSin computes the complex sine.
func McSin(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		return Mpc{MpfSin(a, prec, rnd), FZero}
	}
	if a.Eq(FZero) {
		return Mpc{FZero, MpfSinh(b, prec, rnd)}
	}
	wp := prec + 6
	c, s := MpfCosSin(a, wp, RoundFast, 0, false)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	return Mpc{MpfMul(s, ch, prec, rnd), MpfMul(c, sh, prec, rnd)}
}

// McTan computes the complex tangent.
func McTan(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.IsInf() {
		return Mpc{FZero, FOne}
	}
	if b.IsNinf() {
		return Mpc{FZero, FNone}
	}
	if a.IsInf() || a.IsNinf() {
		if b.Eq(FZero) {
			return Mpc{FNan, FZero}
		}
		return Mpc{FNan, FNan}
	}
	if b.Eq(FZero) {
		return Mpc{MpfTan(a, prec, rnd), FZero}
	}
	if a.Eq(FZero) {
		return Mpc{FZero, MpfTanh(b, prec, rnd)}
	}
	wp := prec + 15
	a = MpfShift(a, 1)
	b = MpfShift(b, 1)
	c, s := MpfCosSin(a, wp, RoundFast, 0, false)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	mag := MpfAdd(c, ch, wp, RoundFast)
	return Mpc{MpfDiv(s, mag, prec, rnd), MpfDiv(sh, mag, prec, rnd)}
}

// McCosPi computes cos(pi*z).
func McCosPi(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		return Mpc{MpfCosPi(a, prec, rnd), FZero}
	}
	b = MpfMul(b, MpfPi(prec+5, RoundFast), prec+5, RoundFast)
	if a.Eq(FZero) {
		return Mpc{MpfCosh(b, prec, rnd), FZero}
	}
	wp := prec + 6
	c, s := MpfCosSinPi(a, wp, RoundFast)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	re := MpfMul(c, ch, prec, rnd)
	im := MpfMul(s, sh, prec, rnd)
	return Mpc{re, MpfNeg(im, 0, RoundFast)}
}

// McSinPi computes sin(pi*z).
func McSinPi(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		return Mpc{MpfSinPi(a, prec, rnd), FZero}
	}
	b = MpfMul(b, MpfPi(prec+5, RoundFast), prec+5, RoundFast)
	if a.Eq(FZero) {
		return Mpc{FZero, MpfSinh(b, prec, rnd)}
	}
	wp := prec + 6
	c, s := MpfCosSinPi(a, wp, RoundFast)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	return Mpc{MpfMul(s, ch, prec, rnd), MpfMul(c, sh, prec, rnd)}
}

// McCosSin computes the complex cosine and sine together.
func McCosSin(z Mpc, prec int, rnd string) (Mpc, Mpc) {
	a, b := z.Re, z.Im
	if a.Eq(FZero) {
		ch, sh := MpfCoshSinh(b, prec, rnd, false)
		return Mpc{ch, FZero}, Mpc{FZero, sh}
	}
	if b.Eq(FZero) {
		c, s := MpfCosSin(a, prec, rnd, 0, false)
		return Mpc{c, FZero}, Mpc{s, FZero}
	}
	wp := prec + 6
	c, s := MpfCosSin(a, wp, RoundFast, 0, false)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	cre := MpfMul(c, ch, prec, rnd)
	cim := MpfMul(s, sh, prec, rnd)
	sre := MpfMul(s, ch, prec, rnd)
	sim := MpfMul(c, sh, prec, rnd)
	return Mpc{cre, MpfNeg(cim, 0, RoundFast)}, Mpc{sre, sim}
}

// McCosSinPi computes cos(pi*z) and sin(pi*z) together.
func McCosSinPi(z Mpc, prec int, rnd string) (Mpc, Mpc) {
	a, b := z.Re, z.Im
	if b.Eq(FZero) {
		c, s := MpfCosSinPi(a, prec, rnd)
		return Mpc{c, FZero}, Mpc{s, FZero}
	}
	b = MpfMul(b, MpfPi(prec+5, RoundFast), prec+5, RoundFast)
	if a.Eq(FZero) {
		ch, sh := MpfCoshSinh(b, prec, rnd, false)
		return Mpc{ch, FZero}, Mpc{FZero, sh}
	}
	wp := prec + 6
	c, s := MpfCosSinPi(a, wp, RoundFast)
	ch, sh := MpfCoshSinh(b, wp, RoundFast, false)
	cre := MpfMul(c, ch, prec, rnd)
	cim := MpfMul(s, sh, prec, rnd)
	sre := MpfMul(s, ch, prec, rnd)
	sim := MpfMul(c, sh, prec, rnd)
	return Mpc{cre, MpfNeg(cim, 0, RoundFast)}, Mpc{sre, sim}
}

// McCosh computes the complex hyperbolic cosine.
func McCosh(z Mpc, prec int, rnd string) Mpc {
	return McCos(Mpc{z.Im, MpfNeg(z.Re, 0, RoundFast)}, prec, rnd)
}

// McSinh computes the complex hyperbolic sine.
func McSinh(z Mpc, prec int, rnd string) Mpc {
	v := McSin(Mpc{z.Im, z.Re}, prec, rnd)
	return Mpc{v.Im, v.Re}
}

// McTanh computes the complex hyperbolic tangent.
func McTanh(z Mpc, prec int, rnd string) Mpc {
	v := McTan(Mpc{z.Im, z.Re}, prec, rnd)
	return Mpc{v.Im, v.Re}
}

// McAtan computes the complex inverse tangent.
func McAtan(z Mpc, prec int, rnd string) Mpc {
	a, b := z.Re, z.Im
	wp := prec + 15
	x := Mpc{MpfAdd(FOne, b, wp, RoundFast), MpfNeg(a, 0, RoundFast)}
	y := Mpc{MpfSub(FOne, b, wp, RoundFast), a}
	l1 := McLn(x, wp, RoundFast)
	l2 := McLn(y, wp, RoundFast)
	d := McSub(l1, l2, prec, rnd)
	v := Mpc{MpfNeg(MpfShift(d.Im, -1), 0, RoundFast), MpfShift(d.Re, -1)}
	if v.Im.IsNan() && McIsInf(z) {
		v = Mpc{v.Re, FZero}
	}
	return v
}

var betaCrossover = FromFloat(0.6417, 53, RoundFast)
var alphaCrossover = FromFloat(1.5, 53, RoundFast)

// acosAsin computes the complex acos (n == 0) or asin (n == 1) following
// Hull, Fairgrieve and Tang.
func acosAsin(z Mpc, prec int, rnd string, n int) Mpc {
	a, b := z.Re, z.Im
	wp := prec + 10
	if b.Eq(FZero) {
		am := MpfSub(FOne, MpfAbs(a, 0, RoundFast), wp, RoundFast)
		if am.Sign == 0 {
			if n == 0 {
				return Mpc{MpfAcos(a, prec, rnd), FZero}
			}
			return Mpc{MpfAsin(a, prec, rnd), FZero}
		}
		if a.Sign != 0 {
			pi := MpfPi(prec, rnd)
			c := MpfAcosh(MpfNeg(a, 0, RoundFast), prec, rnd)
			if n == 0 {
				return Mpc{pi, MpfNeg(c, 0, RoundFast)}
			}
			return Mpc{MpfNeg(MpfShift(pi, -1), 0, RoundFast), c}
		}
		c := MpfAcosh(a, prec, rnd)
		if n == 0 {
			return Mpc{FZero, c}
		}
		pi := MpfPi(prec, rnd)
		return Mpc{MpfShift(pi, -1), MpfNeg(c, 0, RoundFast)}
	}
	asign, bsign := 0, 0
	if a.Sign != 0 {
		a = MpfNeg(a, 0, RoundFast)
		asign = 1
	}
	if b.Sign != 0 {
		b = MpfNeg(b, 0, RoundFast)
		bsign = 1
	}
	am := MpfSub(FOne, a, wp, RoundFast)
	ap := MpfAdd(FOne, a, wp, RoundFast)
	r := MpfHypot(ap, b, wp, RoundFast)
	s := MpfHypot(am, b, wp, RoundFast)
	alpha := MpfShift(MpfAdd(r, s, wp, RoundFast), -1)
	beta := MpfDiv(a, alpha, wp, RoundFast)
	b2 := MpfMul(b, b, wp, RoundFast)
	var re Mpf
	if MpfSub(betaCrossover, beta, wp, RoundFast).Sign == 0 {
		if n == 0 {
			re = MpfAcos(beta, wp, RoundFast)
		} else {
			re = MpfAsin(beta, wp, RoundFast)
		}
	} else {
		ax := MpfAdd(alpha, a, wp, RoundFast)
		if am.Sign == 0 {
			c := MpfDiv(b2, MpfAdd(r, ap, wp, RoundFast), wp, RoundFast)
			d := MpfAdd(s, am, wp, RoundFast)
			re = MpfShift(MpfMul(ax, MpfAdd(c, d, wp, RoundFast), wp, RoundFast), -1)
			if n == 0 {
				re = MpfAtan(MpfDiv(MpfSqrt(re, wp, RoundFast), a, wp, RoundFast), wp, RoundFast)
			} else {
				re = MpfAtan(MpfDiv(a, MpfSqrt(re, wp, RoundFast), wp, RoundFast), wp, RoundFast)
			}
		} else {
			c := MpfDiv(ax, MpfAdd(r, ap, wp, RoundFast), wp, RoundFast)
			d := MpfDiv(ax, MpfSub(s, am, wp, RoundFast), wp, RoundFast)
			re = MpfShift(MpfAdd(c, d, wp, RoundFast), -1)
			re = MpfMul(b, MpfSqrt(re, wp, RoundFast), wp, RoundFast)
			if n == 0 {
				re = MpfAtan(MpfDiv(re, a, wp, RoundFast), wp, RoundFast)
			} else {
				re = MpfAtan(MpfDiv(a, re, wp, RoundFast), wp, RoundFast)
			}
		}
	}
	var im Mpf
	if MpfSub(alphaCrossover, alpha, wp, RoundFast).Sign == 0 {
		c1 := MpfDiv(b2, MpfAdd(r, ap, wp, RoundFast), wp, RoundFast)
		var am1 Mpf
		if MpfNeg(am, 0, RoundFast).Sign != 0 {
			c2 := MpfAdd(s, am, wp, RoundFast)
			c2 = MpfDiv(b2, c2, wp, RoundFast)
			am1 = MpfShift(MpfAdd(c1, c2, wp, RoundFast), -1)
		} else {
			c2 := MpfSub(s, am, wp, RoundFast)
			am1 = MpfShift(MpfAdd(c1, c2, wp, RoundFast), -1)
		}
		im = MpfMul(am1, MpfAdd(alpha, FOne, wp, RoundFast), wp, RoundFast)
		im = MpfLog1p(MpfAdd(am1, MpfSqrt(im, wp, RoundFast), wp, RoundFast), wp, RoundFast)
	} else {
		im = MpfSqrt(MpfSub(MpfMul(alpha, alpha, wp, RoundFast), FOne, wp, RoundFast), wp, RoundFast)
		im = MpfLn(MpfAdd(alpha, im, wp, RoundFast), wp, RoundFast)
	}
	if asign != 0 {
		if n == 0 {
			re = MpfSub(MpfPi(wp, RoundFast), re, wp, RoundFast)
		} else {
			re = MpfNeg(re, 0, RoundFast)
		}
	}
	if bsign == 0 && n == 0 {
		im = MpfNeg(im, 0, RoundFast)
	}
	if bsign != 0 && n == 1 {
		im = MpfNeg(im, 0, RoundFast)
	}
	if re.BC >= 0 {
		re = Normalize(re.Sign, re.Man, re.Exp, re.BC, prec, rnd)
	}
	if im.BC >= 0 {
		im = Normalize(im.Sign, im.Man, im.Exp, im.BC, prec, rnd)
	}
	if re.IsNan() && McIsInf(z) {
		a, b := z.Re, z.Im
		if a.IsInf() || a.IsNinf() {
			if b.IsInf() || b.IsNinf() {
				re = MpfShift(MpfPi(prec, rnd), -2)
				if a.IsNinf() {
					if n == 0 {
						re = MpfMulIntSmall(re, 3, prec, rnd)
					} else {
						re = MpfNeg(re, 0, RoundFast)
					}
				}
			} else if b.IsNan() {
				if n == 0 {
					im = FInf
				} else {
					im = FNinf
				}
			} else {
				if n == 0 {
					if a.IsInf() {
						re = FZero
					} else {
						re = MpfPi(prec, rnd)
					}
				} else {
					re = MpfShift(MpfPi(prec, rnd), -1)
					if a.IsNinf() {
						re = MpfNeg(re, 0, RoundFast)
					}
				}
			}
		} else {
			if n == 0 {
				return Mpc{FNan, MpfNeg(b, 0, RoundFast)}
			}
			return Mpc{FNan, b}
		}
	}
	return Mpc{re, im}
}

// McAcos computes the complex inverse cosine.
func McAcos(z Mpc, prec int, rnd string) Mpc { return acosAsin(z, prec, rnd, 0) }

// McAsin computes the complex inverse sine.
func McAsin(z Mpc, prec int, rnd string) Mpc { return acosAsin(z, prec, rnd, 1) }

// McAsinh computes the complex inverse hyperbolic sine.
func McAsinh(z Mpc, prec int, rnd string) Mpc {
	v := McAsin(Mpc{z.Im, MpfNeg(z.Re, 0, RoundFast)}, prec, rnd)
	return Mpc{MpfNeg(v.Im, 0, RoundFast), v.Re}
}

// McAcosh computes the complex inverse hyperbolic cosine.
func McAcosh(z Mpc, prec int, rnd string) Mpc {
	v := McAcos(z, prec, rnd)
	if v.Im.Sign != 0 || v.Im.Eq(FZero) {
		return Mpc{MpfNeg(v.Im, 0, RoundFast), v.Re}
	}
	return Mpc{v.Im, MpfNeg(v.Re, 0, RoundFast)}
}

// McAtanh computes the complex inverse hyperbolic tangent.
func McAtanh(z Mpc, prec int, rnd string) Mpc {
	wp := prec + 15
	a := McAdd(z, McOne, wp, RoundFast)
	b := McSub(McOne, z, wp, RoundFast)
	a = McLn(a, wp, RoundFast)
	b = McLn(b, wp, RoundFast)
	v := McShift(McSub(a, b, wp, RoundFast), -1)
	if v.Re.IsNan() && McIsInf(z) {
		v = Mpc{FZero, v.Im}
	}
	return v
}

// McFibonacci computes the complex Fibonacci function.
func McFibonacci(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		return Mpc{MpfFibonacci(re, prec, rnd), FZero}
	}
	size := iabs(re.Exp + re.BC)
	wp := prec + size + 20
	a := MpfPhi(wp, RoundFast)
	b := MpfAdd(MpfShift(a, 1), FNone, wp, RoundFast)
	u := McPow(Mpc{a, FZero}, z, wp, RoundFast)
	v := McCosPi(z, wp, RoundFast)
	v = McDiv(v, u, wp, RoundFast)
	u = McSub(u, v, wp, RoundFast)
	return McDivMpf(u, b, prec, rnd)
}

// MpfExpj always raises ComplexResult: exp(j*x) is not real.
func MpfExpj(x Mpf, prec int, rnd string) Mpf {
	pyerr.ComplexResult("")
	return FZero
}

// McExpj computes exp(j*z).
func McExpj(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		c, s := MpfCosSin(re, prec, rnd, 0, false)
		return Mpc{c, s}
	}
	if re.Eq(FZero) {
		return Mpc{MpfExp(MpfNeg(im, 0, RoundFast), prec, rnd), FZero}
	}
	ey := MpfExp(MpfNeg(im, 0, RoundFast), prec+10, RoundFast)
	c, s := MpfCosSin(re, prec+10, RoundFast, 0, false)
	return Mpc{MpfMul(ey, c, prec, rnd), MpfMul(ey, s, prec, rnd)}
}

// MpfExpjpi always raises ComplexResult: exp(j*pi*x) is not real.
func MpfExpjpi(x Mpf, prec int, rnd string) Mpf {
	pyerr.ComplexResult("")
	return FZero
}

// McExpjpi computes exp(j*pi*z).
func McExpjpi(z Mpc, prec int, rnd string) Mpc {
	re, im := z.Re, z.Im
	if im.Eq(FZero) {
		c, s := MpfCosSinPi(re, prec, rnd)
		return Mpc{c, s}
	}
	wp := prec + 10
	if im.Man.Sign() != 0 {
		if m := im.Exp + im.BC; m > 0 {
			wp += m
		}
	}
	im = MpfNeg(MpfMul(MpfPi(wp, RoundFast), im, wp, RoundFast), 0, RoundFast)
	if re.Eq(FZero) {
		return Mpc{MpfExp(im, prec, rnd), FZero}
	}
	ey := MpfExp(im, prec+10, RoundFast)
	c, s := MpfCosSinPi(re, prec+10, RoundFast)
	return Mpc{MpfMul(ey, c, prec, rnd), MpfMul(ey, s, prec, rnd)}
}
