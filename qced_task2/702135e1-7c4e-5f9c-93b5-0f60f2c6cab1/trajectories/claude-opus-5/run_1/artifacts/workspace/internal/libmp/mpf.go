package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// The supported rounding modes.
const (
	RoundNearest = "n"
	RoundFloor   = "f"
	RoundCeiling = "c"
	RoundUp      = "u"
	RoundDown    = "d"
	RoundFast    = RoundDown
)

// Blog2_10 is log(10)/log(2), as the original's constant.
const Blog2_10 = 3.3219280948873626

// Mpf is a raw mpf: the number (-1)**Sign * Man * 2**Exp together with the
// bit count of Man. Infinities and NaN are encoded with a zero mantissa and
// a distinguishing exponent.
type Mpf struct {
	Sign int
	Man  *big.Int
	Exp  int
	BC   int
}

// Commonly needed values.
var (
	FZero = Mpf{0, izero, 0, 0}
	FOne  = Mpf{0, ione, 0, 1}
	FNone = Mpf{1, ione, 0, 1}
	FTwo  = Mpf{0, ione, 1, 1}
	FTen  = Mpf{0, ifive, 1, 3}
	FHalf = Mpf{0, ione, -1, 1}

	FNan  = Mpf{0, izero, -123, -1}
	FInf  = Mpf{0, izero, -456, -2}
	FNinf = Mpf{1, izero, -789, -3}
)

// Eq reports whether two raw mpfs are the identical tuple.
func (x Mpf) Eq(y Mpf) bool {
	return x.Sign == y.Sign && x.Exp == y.Exp && x.BC == y.BC && x.Man.Cmp(y.Man) == 0
}

// IsZero reports whether x is the zero tuple.
func (x Mpf) IsZero() bool { return x.Man.Sign() == 0 && x.Exp == 0 }

// IsNan reports whether x is NaN.
func (x Mpf) IsNan() bool { return x.Man.Sign() == 0 && x.Exp == -123 }

// IsInf reports whether x is +infinity.
func (x Mpf) IsInf() bool { return x.Man.Sign() == 0 && x.Exp == -456 }

// IsNinf reports whether x is -infinity.
func (x Mpf) IsNinf() bool { return x.Man.Sign() == 0 && x.Exp == -789 }

// IsSpecial reports whether x is an infinity or NaN.
func (x Mpf) IsSpecial() bool { return x.Man.Sign() == 0 && x.Exp != 0 }

// PrecToDps returns the number of accurate decimals of an n-bit precision.
func PrecToDps(n int) int {
	v := int(pyRound(float64(n)/Blog2_10) - 1)
	if v < 1 {
		return 1
	}
	return v
}

// DpsToPrec returns the number of bits needed for n accurate decimals.
func DpsToPrec(n int) int {
	v := int(pyRound(float64(n+1) * Blog2_10))
	if v < 1 {
		return 1
	}
	return v
}

// ReprDps returns the number of decimals that uniquely identify a number of
// n-bit precision.
func ReprDps(n int) int {
	dps := PrecToDps(n)
	if dps == 15 {
		return 17
	}
	return dps + 3
}

// shiftsDown tells whether shifting right is the correct direction for the
// given rounding mode and sign.
func shiftsDown(rnd string, sign int) bool {
	switch rnd {
	case RoundFloor:
		return sign == 0
	case RoundCeiling:
		return sign == 1
	case RoundDown:
		return true
	case RoundUp:
		return false
	}
	pyerr.Key(rnd)
	return false
}

func reciprocalRnd(rnd string) string {
	switch rnd {
	case RoundDown:
		return RoundUp
	case RoundUp:
		return RoundDown
	case RoundFloor:
		return RoundCeiling
	case RoundCeiling:
		return RoundFloor
	case RoundNearest:
		return RoundNearest
	}
	pyerr.Key(rnd)
	return ""
}

func negativeRnd(rnd string) string {
	switch rnd {
	case RoundDown:
		return RoundDown
	case RoundUp:
		return RoundUp
	case RoundFloor:
		return RoundCeiling
	case RoundCeiling:
		return RoundFloor
	case RoundNearest:
		return RoundNearest
	}
	pyerr.Key(rnd)
	return ""
}

// NegativeRnd is the rounding mode to use for the negation of a result.
func NegativeRnd(rnd string) string { return negativeRnd(rnd) }

// roundInt rounds x >> n in the given direction.
func roundInt(x *big.Int, n int, rnd string) *big.Int {
	switch rnd {
	case RoundNearest:
		if x.Sign() >= 0 {
			t := shr(x, n-1)
			if isOdd(t) && (t.Bit(1) == 1 || new(big.Int).And(x, sub(one1(n-1), ione)).Sign() != 0) {
				return addi(shr(t, 1), 1)
			}
			return shr(t, 1)
		}
		return neg(roundInt(neg(x), n, rnd))
	case RoundFloor:
		return shr(x, n)
	case RoundCeiling:
		return neg(shr(neg(x), n))
	case RoundDown:
		if x.Sign() >= 0 {
			return shr(x, n)
		}
		return neg(shr(neg(x), n))
	case RoundUp:
		if x.Sign() >= 0 {
			return neg(shr(neg(x), n))
		}
		return shr(x, n)
	}
	return nil
}

// Normalize builds a canonical raw mpf from (-1)**sign * man * 2**exp,
// rounding the mantissa to prec bits in the given direction and stripping
// trailing zero bits. The mantissa must be nonnegative and bc exact.
func Normalize(sign int, man *big.Int, exp, bc, prec int, rnd string) Mpf {
	// The original checks its preconditions with assertions, which a caller
	// that passes an infinity or a NaN trips.
	if man.Sign() < 0 || bc != man.BitLen() {
		pyerr.Raise("AssertionError", "")
	}
	if man.Sign() == 0 {
		return FZero
	}
	n := bc - prec
	if n > 0 {
		if rnd == RoundNearest {
			t := shr(man, n-1)
			if isOdd(t) && (t.Bit(1) == 1 || new(big.Int).And(man, sub(one1(n-1), ione)).Sign() != 0) {
				man = addi(shr(t, 1), 1)
			} else {
				man = shr(t, 1)
			}
		} else if shiftsDown(rnd, sign) {
			man = shr(man, n)
		} else {
			man = neg(shr(neg(man), n))
		}
		exp += n
		bc = prec
	}
	if !isOdd(man) {
		t := trailing(man)
		man = shr(man, t)
		exp += t
		bc -= t
	}
	if man.Cmp(ione) == 0 {
		bc = 1
	}
	return Mpf{sign, man, exp, bc}
}

// FromManExp builds a raw mpf from a signed mantissa and an exponent. With
// prec == 0 the mantissa is stored exactly.
func FromManExp(man *big.Int, exp, prec int, rnd string) Mpf {
	sign := 0
	if man.Sign() < 0 {
		sign = 1
		man = neg(man)
	}
	bc := bl(man)
	if prec == 0 {
		if man.Sign() == 0 {
			return FZero
		}
		if !isOdd(man) {
			t := trailing(man)
			man = shr(man, t)
			exp += t
			bc -= t
		}
		return Mpf{sign, man, exp, bc}
	}
	return Normalize(sign, man, exp, bc, prec, rnd)
}

// FromInt builds a raw mpf from an integer.
func FromInt(n *big.Int, prec int, rnd string) Mpf {
	return FromManExp(n, 0, prec, rnd)
}

// FromIntExact builds an exact raw mpf from a small integer.
func FromIntExact(n int64) Mpf {
	return FromManExp(iz(n), 0, 0, RoundFast)
}

// ToManExp returns the mantissa and exponent of a finite raw mpf.
func ToManExp(x Mpf, signed bool) (*big.Int, int) {
	if x.Man.Sign() == 0 && x.Exp != 0 {
		pyerr.Value("mantissa and exponent are defined for finite numbers only")
	}
	man := x.Man
	if signed && x.Sign != 0 {
		man = neg(man)
	}
	return man, x.Exp
}

// ToInt converts a raw mpf to the nearest integer in the given direction.
func ToInt(x Mpf, rnd string) *big.Int {
	if x.Man.Sign() == 0 && x.Exp != 0 {
		if x.IsNan() {
			pyerr.Value("cannot convert nan to int")
		}
		pyerr.Overflow("cannot convert infinity to int")
	}
	if x.Exp >= 0 {
		if x.Sign != 0 {
			return shl(neg(x.Man), x.Exp)
		}
		return shl(x.Man, x.Exp)
	}
	if rnd == RoundFast {
		if x.Sign != 0 {
			return neg(shr(x.Man, -x.Exp))
		}
		return shr(x.Man, -x.Exp)
	}
	if x.Sign != 0 {
		return roundInt(neg(x.Man), -x.Exp, rnd)
	}
	return roundInt(x.Man, -x.Exp, rnd)
}

// ToIntFast converts a raw mpf to an integer, rounding towards zero.
func ToIntFast(x Mpf) *big.Int { return ToInt(x, RoundFast) }

// toIntSmall is Python's int(to_int(x)) where the value is known to be small.
func toIntSmall(x Mpf) int {
	return toIntExact(ToInt(x, RoundFast))
}

// MpfRoundInt rounds a raw mpf to an integer value in the given direction.
func MpfRoundInt(x Mpf, rnd string) Mpf {
	if x.Man.Sign() == 0 && x.Exp != 0 {
		return x
	}
	if x.Exp >= 0 {
		return x
	}
	mag := x.Exp + x.BC
	if mag < 1 {
		switch rnd {
		case RoundCeiling:
			if x.Sign != 0 {
				return FZero
			}
			return FOne
		case RoundFloor:
			if x.Sign != 0 {
				return FNone
			}
			return FZero
		case RoundNearest:
			if mag < 0 || x.Man.Cmp(ione) == 0 {
				return FZero
			}
			if x.Sign != 0 {
				return FNone
			}
			return FOne
		default:
			pyerr.NotImplemented("")
		}
	}
	p := x.BC
	if mag < p {
		p = mag
	}
	return MpfPos(x, p, rnd)
}

// MpfFloor is the floor of a raw mpf.
func MpfFloor(x Mpf, prec int, rnd string) Mpf {
	v := MpfRoundInt(x, RoundFloor)
	if prec != 0 {
		v = MpfPos(v, prec, rnd)
	}
	return v
}

// MpfCeil is the ceiling of a raw mpf.
func MpfCeil(x Mpf, prec int, rnd string) Mpf {
	v := MpfRoundInt(x, RoundCeiling)
	if prec != 0 {
		v = MpfPos(v, prec, rnd)
	}
	return v
}

// MpfNint is the nearest integer to a raw mpf.
func MpfNint(x Mpf, prec int, rnd string) Mpf {
	v := MpfRoundInt(x, RoundNearest)
	if prec != 0 {
		v = MpfPos(v, prec, rnd)
	}
	return v
}

// MpfFrac is the fractional part of a raw mpf.
func MpfFrac(x Mpf, prec int, rnd string) Mpf {
	return MpfSub(x, MpfFloor(x, 0, RoundFast), prec, rnd)
}

// FromFloat builds a raw mpf from a float.
func FromFloat(x float64, prec int, rnd string) Mpf {
	if math.IsNaN(x) {
		return FNan
	}
	if math.IsInf(x, 1) {
		return FInf
	}
	if math.IsInf(x, -1) {
		return FNinf
	}
	m, e := math.Frexp(x)
	return FromManExp(floatToBig(m*(1<<53)), e-53, prec, rnd)
}

// ToFloat converts a raw mpf to a float, overflowing to infinity and
// underflowing to zero.
func ToFloat(x Mpf, rnd string) float64 {
	if x.Man.Sign() == 0 {
		switch {
		case x.IsZero():
			return 0.0
		case x.IsInf():
			return math.Inf(1)
		case x.IsNinf():
			return math.Inf(-1)
		}
		return math.NaN()
	}
	sign, man, exp, bc := x.Sign, x.Man, x.Exp, x.BC
	if bc > 53 {
		y := Normalize(sign, man, exp, bc, 53, rnd)
		sign, man, exp = y.Sign, y.Man, y.Exp
	}
	f := toFloat(man)
	if sign != 0 {
		f = -f
	}
	return math.Ldexp(f, exp)
}

// FromRational builds a raw mpf from the quotient p/q.
func FromRational(p, q *big.Int, prec int, rnd string) Mpf {
	return MpfDiv(FromInt(p, 0, RoundFast), FromInt(q, 0, RoundFast), prec, rnd)
}

// FromRationalInt builds a raw mpf from a quotient of small integers.
func FromRationalInt(p, q int64, prec int, rnd string) Mpf {
	return FromRational(iz(p), iz(q), prec, rnd)
}

// ToRational returns integers p, q with x = p/q exactly.
func ToRational(x Mpf) (*big.Int, *big.Int) {
	if x.IsNan() {
		pyerr.Value("cannot convert nan to a rational number")
	}
	if x.IsInf() || x.IsNinf() {
		pyerr.Overflow("cannot convert infinity to a rational number")
	}
	man := x.Man
	if x.Sign != 0 {
		man = neg(man)
	}
	if x.Exp >= 0 {
		return mul(man, one1(x.Exp)), ione
	}
	return man, one1(-x.Exp)
}

// ToFixed converts a raw mpf to a fixed-point big integer with prec
// fractional bits.
func ToFixed(x Mpf, prec int) *big.Int {
	offset := x.Exp + prec
	man := x.Man
	if x.Sign != 0 {
		man = neg(man)
	}
	return shl(man, offset)
}

// MpfEq tests equality of two raw mpfs.
func MpfEq(s, t Mpf) bool {
	if s.Man.Sign() == 0 || t.Man.Sign() == 0 {
		if s.IsNan() || t.IsNan() {
			return false
		}
	}
	return s.Eq(t)
}

const hashModulus = (1 << 61) - 1
const hashBits = 61
const hashInf = 314159
const hashImag = 1000003

// MpfHash is Python's hash of a raw mpf.
func MpfHash(s Mpf) int64 {
	if s.Man.Sign() == 0 {
		if s.IsNan() {
			pyerr.NotImplemented("hash of nan is not supported")
		}
		if s.IsInf() {
			return hashInf
		}
		if s.IsNinf() {
			return -hashInf
		}
	}
	modulus := iz(hashModulus)
	h := new(big.Int).Mod(s.Man, modulus)
	sexp := s.Exp
	if sexp >= 0 {
		sexp = sexp % hashBits
	} else {
		sexp = hashBits - 1 - ((-1 - sexp) % hashBits)
	}
	h = new(big.Int).Mod(shl(h, sexp), modulus)
	v := h.Int64()
	if s.Sign != 0 {
		v = -v
	}
	if v == -1 {
		v = -2
	}
	return v
}

// MpfCmp compares two raw mpfs, returning -1, 0 or 1.
func MpfCmp(s, t Mpf) int {
	if s.Man.Sign() == 0 || t.Man.Sign() == 0 {
		if s.IsZero() {
			return -MpfSign(t)
		}
		if t.IsZero() {
			return MpfSign(s)
		}
		if s.Eq(t) {
			return 0
		}
		if t.IsNan() {
			return 1
		}
		if s.IsInf() {
			return 1
		}
		if t.IsNinf() {
			return 1
		}
		return -1
	}
	if s.Sign != t.Sign {
		if s.Sign == 0 {
			return 1
		}
		return -1
	}
	if s.Exp == t.Exp {
		c := s.Man.Cmp(t.Man)
		if c == 0 {
			return 0
		}
		if c > 0 {
			if s.Sign != 0 {
				return -1
			}
			return 1
		}
		if s.Sign != 0 {
			return 1
		}
		return -1
	}
	a := s.BC + s.Exp
	b := t.BC + t.Exp
	if s.Sign != 0 {
		if a < b {
			return 1
		}
		if a > b {
			return -1
		}
	} else {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	delta := MpfSub(s, t, 5, RoundFloor)
	if delta.Sign != 0 {
		return -1
	}
	return 1
}

// MpfLt reports whether s < t.
func MpfLt(s, t Mpf) bool {
	if s.IsNan() || t.IsNan() {
		return false
	}
	return MpfCmp(s, t) < 0
}

// MpfLe reports whether s <= t.
func MpfLe(s, t Mpf) bool {
	if s.IsNan() || t.IsNan() {
		return false
	}
	return MpfCmp(s, t) <= 0
}

// MpfGt reports whether s > t.
func MpfGt(s, t Mpf) bool {
	if s.IsNan() || t.IsNan() {
		return false
	}
	return MpfCmp(s, t) > 0
}

// MpfGe reports whether s >= t.
func MpfGe(s, t Mpf) bool {
	if s.IsNan() || t.IsNan() {
		return false
	}
	return MpfCmp(s, t) >= 0
}

// MpfMinMax returns the smallest and largest of a sequence.
func MpfMinMax(seq []Mpf) (Mpf, Mpf) {
	mn, mx := seq[0], seq[0]
	for _, x := range seq[1:] {
		if MpfLt(x, mn) {
			mn = x
		}
		if MpfGt(x, mx) {
			mx = x
		}
	}
	return mn, mx
}

// MpfPos rounds s to the given precision.
func MpfPos(s Mpf, prec int, rnd string) Mpf {
	if prec != 0 {
		if s.Man.Sign() == 0 && s.Exp != 0 {
			return s
		}
		return Normalize(s.Sign, s.Man, s.Exp, s.BC, prec, rnd)
	}
	return s
}

// MpfNeg negates s.
func MpfNeg(s Mpf, prec int, rnd string) Mpf {
	if s.Man.Sign() == 0 {
		if s.Exp != 0 {
			if s.IsInf() {
				return FNinf
			}
			if s.IsNinf() {
				return FInf
			}
		}
		return s
	}
	if prec == 0 {
		return Mpf{1 - s.Sign, s.Man, s.Exp, s.BC}
	}
	return Normalize(1-s.Sign, s.Man, s.Exp, s.BC, prec, rnd)
}

// MpfAbs is the absolute value of s.
func MpfAbs(s Mpf, prec int, rnd string) Mpf {
	if s.Man.Sign() == 0 && s.Exp != 0 {
		if s.IsNinf() {
			return FInf
		}
		return s
	}
	if prec == 0 {
		if s.Sign != 0 {
			return Mpf{0, s.Man, s.Exp, s.BC}
		}
		return s
	}
	return Normalize(0, s.Man, s.Exp, s.BC, prec, rnd)
}

// MpfSign returns -1, 0 or 1 according to the sign of s; NaN gives 0.
func MpfSign(s Mpf) int {
	if s.Man.Sign() == 0 {
		if s.IsInf() {
			return 1
		}
		if s.IsNinf() {
			return -1
		}
		return 0
	}
	if s.Sign != 0 {
		return -1
	}
	return 1
}

// MpfAdd adds two raw mpfs. With prec == 0 no rounding is performed.
func MpfAdd(s, t Mpf, prec int, rnd string) Mpf {
	return mpfAddSub(s, t, prec, rnd, 0)
}

// MpfSub subtracts two raw mpfs.
func MpfSub(s, t Mpf, prec int, rnd string) Mpf {
	return mpfAddSub(s, t, prec, rnd, 1)
}

// mpfAddSub adds s and t, or subtracts t from s when isSub is one.
func mpfAddSub(s, t Mpf, prec int, rnd string, isSub int) Mpf {
	ssign, sman, sexp, sbc := s.Sign, s.Man, s.Exp, s.BC
	tsign, tman, texp, tbc := t.Sign, t.Man, t.Exp, t.BC
	tsign ^= isSub
	if sman.Sign() != 0 && tman.Sign() != 0 {
		offset := sexp - texp
		if offset != 0 {
			if offset > 0 {
				if offset > 100 && prec != 0 {
					delta := sbc + sexp - tbc - texp
					if delta > prec+4 {
						offset = prec + 4
						m := shl(sman, offset)
						if tsign == ssign {
							m = addi(m, 1)
						} else {
							m = addi(m, -1)
						}
						return Normalize(ssign, m, sexp-offset, bl(m), prec, rnd)
					}
				}
				var man *big.Int
				if ssign == tsign {
					man = add(tman, shl(sman, offset))
				} else {
					if ssign != 0 {
						man = sub(tman, shl(sman, offset))
					} else {
						man = sub(shl(sman, offset), tman)
					}
					if man.Sign() >= 0 {
						ssign = 0
					} else {
						man = neg(man)
						ssign = 1
					}
				}
				bc := bl(man)
				p := prec
				if p == 0 {
					p = bc
				}
				return Normalize(ssign, man, texp, bc, p, rnd)
			}
			// offset < 0
			if offset < -100 && prec != 0 {
				delta := tbc + texp - sbc - sexp
				if delta > prec+4 {
					offset = prec + 4
					m := shl(tman, offset)
					if ssign == tsign {
						m = addi(m, 1)
					} else {
						m = addi(m, -1)
					}
					return Normalize(tsign, m, texp-offset, bl(m), prec, rnd)
				}
			}
			var man *big.Int
			if ssign == tsign {
				man = add(sman, shl(tman, -offset))
			} else {
				if tsign != 0 {
					man = sub(sman, shl(tman, -offset))
				} else {
					man = sub(shl(tman, -offset), sman)
				}
				if man.Sign() >= 0 {
					ssign = 0
				} else {
					man = neg(man)
					ssign = 1
				}
			}
			bc := bl(man)
			p := prec
			if p == 0 {
				p = bc
			}
			return Normalize(ssign, man, sexp, bc, p, rnd)
		}
		// Equal exponents
		var man *big.Int
		if ssign == tsign {
			man = add(tman, sman)
		} else {
			if ssign != 0 {
				man = sub(tman, sman)
			} else {
				man = sub(sman, tman)
			}
			if man.Sign() >= 0 {
				ssign = 0
			} else {
				man = neg(man)
				ssign = 1
			}
		}
		bc := bl(man)
		p := prec
		if p == 0 {
			p = bc
		}
		return Normalize(ssign, man, texp, bc, p, rnd)
	}
	// Zeros and special numbers
	if isSub != 0 {
		t = MpfNeg(t, 0, RoundFast)
		tsign, tman, texp, tbc = t.Sign, t.Man, t.Exp, t.BC
	}
	if sman.Sign() == 0 {
		if sexp != 0 {
			if s.Eq(t) || tman.Sign() != 0 || texp == 0 {
				return s
			}
			return FNan
		}
		if tman.Sign() != 0 {
			p := prec
			if p == 0 {
				p = tbc
			}
			return Normalize(tsign, tman, texp, tbc, p, rnd)
		}
		return t
	}
	if texp != 0 {
		return t
	}
	p := prec
	if p == 0 {
		p = sbc
	}
	return Normalize(ssign, sman, sexp, sbc, p, rnd)
}

// MpfSum adds a list of raw mpfs without intermediate rounding.
func MpfSum(xs []Mpf, prec int, rnd string, absolute bool) Mpf {
	man := izero
	exp := 0
	maxExtraPrec := prec * 2
	if maxExtraPrec == 0 {
		maxExtraPrec = 1000000
	}
	var special Mpf
	haveSpecial := false
	for _, x := range xs {
		xsign, xman, xexp, xbc := x.Sign, x.Man, x.Exp, x.BC
		if xman.Sign() != 0 {
			if xsign != 0 && !absolute {
				xman = neg(xman)
			}
			delta := xexp - exp
			if xexp >= exp {
				if delta > maxExtraPrec && (man.Sign() == 0 || delta-bl(man) > maxExtraPrec) {
					man = xman
					exp = xexp
				} else {
					man = add(man, shl(xman, delta))
				}
			} else {
				delta = -delta
				if delta-xbc > maxExtraPrec {
					if man.Sign() == 0 {
						man, exp = xman, xexp
					}
				} else {
					man = add(shl(man, delta), xman)
					exp = xexp
				}
			}
		} else if xexp != 0 {
			if absolute {
				x = MpfAbs(x, 0, RoundFast)
			}
			if !haveSpecial {
				special = FZero
			}
			special = MpfAdd(special, x, 1, RoundFast)
			haveSpecial = true
		}
	}
	if haveSpecial {
		return special
	}
	return FromManExp(man, exp, prec, rnd)
}

// MpfMul multiplies two raw mpfs.
func MpfMul(s, t Mpf, prec int, rnd string) Mpf {
	sign := s.Sign ^ t.Sign
	man := mul(s.Man, t.Man)
	if man.Sign() != 0 {
		bc := bl(man)
		if prec != 0 {
			return Normalize(sign, man, s.Exp+t.Exp, bc, prec, rnd)
		}
		return Mpf{sign, man, s.Exp + t.Exp, bc}
	}
	sSpecial := s.Man.Sign() == 0 && s.Exp != 0
	tSpecial := t.Man.Sign() == 0 && t.Exp != 0
	if !sSpecial && !tSpecial {
		return FZero
	}
	if s.IsNan() || t.IsNan() {
		return FNan
	}
	if tSpecial {
		s, t = t, s
	}
	if t.IsZero() {
		return FNan
	}
	if MpfSign(s)*MpfSign(t) > 0 {
		return FInf
	}
	return FNinf
}

// MpfMulInt multiplies a raw mpf by an integer.
func MpfMulInt(s Mpf, n *big.Int, prec int, rnd string) Mpf {
	sign, man := s.Sign, s.Man
	if man.Sign() == 0 {
		return MpfMul(s, FromInt(n, 0, RoundFast), prec, rnd)
	}
	if n.Sign() == 0 {
		return FZero
	}
	if n.Sign() < 0 {
		sign ^= 1
		n = neg(n)
	}
	man = mul(man, n)
	bc := s.BC + bl(n) - 1
	bc += toIntExact(shr(man, bc))
	return Normalize(sign, man, s.Exp, bc, prec, rnd)
}

// MpfMulIntSmall multiplies a raw mpf by a small integer.
func MpfMulIntSmall(s Mpf, n int64, prec int, rnd string) Mpf {
	return MpfMulInt(s, iz(n), prec, rnd)
}

// MpfShift multiplies a raw mpf by 2**n without rounding.
func MpfShift(s Mpf, n int) Mpf {
	if s.Man.Sign() == 0 {
		return s
	}
	return Mpf{s.Sign, s.Man, s.Exp + n, s.BC}
}

// MpfFrexp splits x into y * 2**n with abs(y) in [0.5, 1).
func MpfFrexp(x Mpf) (Mpf, int) {
	if x.Man.Sign() == 0 {
		if x.IsZero() {
			return FZero, 0
		}
		pyerr.Value("")
	}
	return MpfShift(x, -x.BC-x.Exp), x.BC + x.Exp
}

// MpfDiv divides two raw mpfs.
func MpfDiv(s, t Mpf, prec int, rnd string) Mpf {
	if s.Man.Sign() == 0 || t.Man.Sign() == 0 {
		if s.IsZero() {
			if t.IsZero() {
				pyerr.ZeroDivision("")
			}
			if t.IsNan() {
				return FNan
			}
			return FZero
		}
		if t.IsZero() {
			pyerr.ZeroDivision("")
		}
		sSpecial := s.Man.Sign() == 0 && s.Exp != 0
		tSpecial := t.Man.Sign() == 0 && t.Exp != 0
		if sSpecial && tSpecial {
			return FNan
		}
		if s.IsNan() || t.IsNan() {
			return FNan
		}
		if !tSpecial {
			if MpfSign(s)*MpfSign(t) > 0 {
				return FInf
			}
			return FNinf
		}
		return FZero
	}
	sign := s.Sign ^ t.Sign
	if t.Man.Cmp(ione) == 0 {
		return Normalize(sign, s.Man, s.Exp-t.Exp, s.BC, prec, rnd)
	}
	var extra int
	if prec == 0 {
		m := s.BC
		if t.BC > m {
			m = t.BC
		}
		extra = m - s.BC + t.BC + 5
	} else {
		extra = prec - s.BC + t.BC + 5
	}
	if extra < 5 {
		extra = 5
	}
	quot, rem := fdivmod(shl(s.Man, extra), t.Man)
	if rem.Sign() != 0 {
		quot = addi(shl(quot, 1), 1)
		extra++
	}
	bc := bl(quot)
	p := prec
	if p == 0 {
		p = bc
	}
	return Normalize(sign, quot, s.Exp-t.Exp-extra, bc, p, rnd)
}

// MpfRdivInt divides an integer by a raw mpf.
func MpfRdivInt(n int64, t Mpf, prec int, rnd string) Mpf {
	sign, man, exp := t.Sign, t.Man, t.Exp
	if n == 0 || man.Sign() == 0 {
		return MpfDiv(FromIntExact(n), t, prec, rnd)
	}
	if n < 0 {
		sign ^= 1
		n = -n
	}
	extra := prec + t.BC + 5
	quot, rem := fdivmod(shl(iz(n), extra), man)
	if rem.Sign() != 0 {
		quot = addi(shl(quot, 1), 1)
		extra++
	}
	return Normalize(sign, quot, -exp-extra, bl(quot), prec, rnd)
}

// MpfMod is the floating-point remainder s mod t.
func MpfMod(s, t Mpf, prec int, rnd string) Mpf {
	if (s.Man.Sign() == 0 && s.Exp != 0) || (t.Man.Sign() == 0 && t.Exp != 0) {
		if t.IsInf() || t.IsNinf() {
			return s
		}
		return FNan
	}
	if s.Sign == t.Sign && t.Exp > s.Exp+s.BC {
		return s
	}
	if t.Man.Cmp(ione) == 0 && s.Exp > t.Exp+t.BC {
		return FZero
	}
	base := s.Exp
	if t.Exp < base {
		base = t.Exp
	}
	sman := s.Man
	if s.Sign != 0 {
		sman = neg(sman)
	}
	tman := t.Man
	if t.Sign != 0 {
		tman = neg(tman)
	}
	man := fmod(shl(sman, s.Exp-base), shl(tman, t.Exp-base))
	sign := 0
	if man.Sign() < 0 {
		man = neg(man)
		sign = 1
	}
	return Normalize(sign, man, base, bl(man), prec, rnd)
}

// MpfPowInt computes s**n for an integer n.
func MpfPowInt(s Mpf, n *big.Int, prec int, rnd string) Mpf {
	sign, man, exp, bc := s.Sign, s.Man, s.Exp, s.BC
	if man.Sign() == 0 && exp != 0 {
		if s.IsInf() {
			if n.Sign() > 0 {
				return s
			}
			if n.Sign() == 0 {
				return FOne
			}
			return FZero
		}
		if s.IsNinf() {
			if n.Sign() > 0 {
				if isOdd(n) {
					return FNinf
				}
				return FInf
			}
			if n.Sign() == 0 {
				return FOne
			}
			return FZero
		}
		if n.Sign() == 0 {
			return FOne
		}
		return FNan
	}
	if n.Sign() == 0 {
		return FOne
	}
	if n.Cmp(ione) == 0 {
		return MpfPos(s, prec, rnd)
	}
	if cmpi(n, 2) == 0 {
		if man.Sign() == 0 {
			return FZero
		}
		m := mul(man, man)
		if m.Cmp(ione) == 0 {
			return Mpf{0, ione, exp + exp, 1}
		}
		b := bc + bc - 2
		b += bl(shr(m, b))
		return Normalize(0, m, exp+exp, b, prec, rnd)
	}
	if cmpi(n, -1) == 0 {
		return MpfDiv(FOne, s, prec, rnd)
	}
	if n.Sign() < 0 {
		inverse := MpfPowInt(s, neg(n), prec+5, reciprocalRnd(rnd))
		return MpfDiv(FOne, inverse, prec, rnd)
	}
	resultSign := 0
	if sign != 0 && isOdd(n) {
		resultSign = 1
	}
	if man.Cmp(ione) == 0 {
		return Mpf{resultSign, ione, exp * toIntExact(n), 1}
	}
	// bc*n < 1000 with bc >= 1 implies that n is small.
	if bl(n) <= 10 {
		ni := toIntExact(n)
		if bc*ni < 1000 {
			m := ipow(man, ni)
			return Normalize(resultSign, m, exp*ni, bl(m), prec, rnd)
		}
	}
	roundsDown := rnd == RoundNearest || shiftsDown(rnd, resultSign)
	workprec := prec + 4*bl(n) + 4
	pm, pe, pbc := ione, 0, 1
	k := new(big.Int).Set(n)
	for {
		if isOdd(k) {
			pm = mul(pm, man)
			pe = pe + exp
			pbc += bc - 2
			pbc = pbc + bl(shr(pm, pbc))
			if pbc > workprec {
				if roundsDown {
					pm = shr(pm, pbc-workprec)
				} else {
					pm = neg(shr(neg(pm), pbc-workprec))
				}
				pe += pbc - workprec
				pbc = workprec
			}
			k = sub(k, ione)
			if k.Sign() == 0 {
				break
			}
		}
		man = mul(man, man)
		exp = exp + exp
		bc = bc + bc - 2
		bc = bc + bl(shr(man, bc))
		if bc > workprec {
			if roundsDown {
				man = shr(man, bc-workprec)
			} else {
				man = neg(shr(neg(man), bc-workprec))
			}
			exp += bc - workprec
			bc = workprec
		}
		k = shr(k, 1)
	}
	return Normalize(resultSign, pm, pe, pbc, prec, rnd)
}

// MpfPowIntSmall computes s**n for a small integer n.
func MpfPowIntSmall(s Mpf, n int64, prec int, rnd string) Mpf {
	return MpfPowInt(s, iz(n), prec, rnd)
}

// MpfPerturb computes x + eps with directed rounding, where eps is smaller
// than the precision and has the given sign. Rounding to nearest just
// normalizes x.
func MpfPerturb(x Mpf, epsSign, prec int, rnd string) Mpf {
	if rnd == RoundNearest {
		return MpfPos(x, prec, rnd)
	}
	eps := Mpf{epsSign, ione, x.Exp + x.BC - prec - 1, 1}
	var away bool
	if x.Sign != 0 {
		away = (rnd == RoundDown || rnd == RoundCeiling) != (epsSign != 0)
	} else {
		away = (rnd == RoundUp || rnd == RoundCeiling) != (epsSign != 0)
	}
	if away {
		return MpfAdd(x, eps, prec, rnd)
	}
	return MpfPos(x, prec, rnd)
}

// MpfSqrt computes the correctly rounded square root of a nonnegative value.
func MpfSqrt(s Mpf, prec int, rnd string) Mpf {
	sign, man, exp, bc := s.Sign, s.Man, s.Exp, s.BC
	if sign != 0 {
		pyerr.ComplexResult("square root of a negative number")
	}
	if man.Sign() == 0 {
		return s
	}
	if exp&1 != 0 {
		exp--
		man = shl(man, 1)
		bc++
	} else if man.Cmp(ione) == 0 {
		return Normalize(sign, man, floorDivInt(exp, 2), bc, prec, rnd)
	}
	shift := 2*prec - bc + 4
	if shift < 4 {
		shift = 4
	}
	shift += shift & 1
	if rnd == RoundFloor || rnd == RoundDown {
		man = isqrt(shl(man, shift))
	} else {
		var rem *big.Int
		man, rem = sqrtrem(shl(man, shift))
		if rem.Sign() != 0 {
			man = addi(shl(man, 1), 1)
			shift += 2
		}
	}
	return FromManExp(man, floorDivInt(exp-shift, 2), prec, rnd)
}

// MpfHypot computes sqrt(x**2 + y**2).
func MpfHypot(x, y Mpf, prec int, rnd string) Mpf {
	if y.IsZero() {
		return MpfAbs(x, prec, rnd)
	}
	if x.IsZero() {
		return MpfAbs(y, prec, rnd)
	}
	hypot2 := MpfAdd(MpfMul(x, x, 0, RoundFast), MpfMul(y, y, 0, RoundFast), prec+4, RoundFast)
	return MpfSqrt(hypot2, prec, rnd)
}

// floorDivInt is Python's a // b for machine ints.
func floorDivInt(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
