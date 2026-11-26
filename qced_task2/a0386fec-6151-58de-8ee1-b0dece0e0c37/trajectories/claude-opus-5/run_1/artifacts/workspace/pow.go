package twig

import (
	"math"
	"math/big"
)

// This file implements the exponentiation operator. The runtime of the
// original returns the correctly rounded result, which Go's math.Pow does not
// always do, so the general case is computed with extended precision.

// powPrec is the working precision of the extended precision computation.
const powPrec = 240

// ieee754Pow implements the Number::exponentiate operation.
func ieee754Pow(x, y float64) float64 {
	switch {
	case math.IsNaN(y):
		return math.NaN()
	case y == 0:
		return 1
	case math.IsNaN(x):
		return math.NaN()
	}

	yIsOddInteger := y == math.Trunc(y) && math.Mod(math.Abs(y), 2) == 1

	if math.IsInf(x, 0) {
		if x > 0 {
			if y > 0 {
				return math.Inf(1)
			}
			return 0
		}
		if y > 0 {
			if yIsOddInteger {
				return math.Inf(-1)
			}
			return math.Inf(1)
		}
		if yIsOddInteger {
			return math.Copysign(0, -1)
		}
		return 0
	}

	if x == 0 {
		negZero := math.Signbit(x)
		if y > 0 {
			if negZero && yIsOddInteger {
				return math.Copysign(0, -1)
			}
			return 0
		}
		if negZero && yIsOddInteger {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}

	if math.IsInf(y, 0) {
		ax := math.Abs(x)
		switch {
		case ax == 1:
			return math.NaN()
		case (ax > 1) == (y > 0):
			return math.Inf(1)
		default:
			return 0
		}
	}

	if x < 0 && y != math.Trunc(y) {
		return math.NaN()
	}

	negative := x < 0 && yIsOddInteger
	ax := math.Abs(x)

	if ax == 1 {
		if negative {
			return -1
		}
		return 1
	}

	// Estimate the exponent of the result to catch overflow and underflow
	// before the extended precision computation.
	estimate := y * math.Log2(ax)
	switch {
	case estimate > 1025:
		if negative {
			return math.Inf(-1)
		}
		return math.Inf(1)
	case estimate < -1080:
		if negative {
			return math.Copysign(0, -1)
		}
		return 0
	}

	out, _ := bigPow(ax, y).Float64()
	if negative {
		out = -out
	}
	return out
}

func bigFloat(v int64) *big.Float {
	return new(big.Float).SetPrec(powPrec).SetInt64(v)
}

// bigPow computes x**y with extended precision for x > 0.
func bigPow(x, y float64) *big.Float {
	bx := new(big.Float).SetPrec(powPrec).SetFloat64(x)

	// An integral exponent can be computed by squaring, which is exact up to
	// the final rounding.
	if y == math.Trunc(y) && math.Abs(y) <= 1<<20 {
		n := int64(math.Abs(y))
		result := bigFloat(1)
		base := new(big.Float).SetPrec(powPrec).Set(bx)
		for n > 0 {
			if n&1 == 1 {
				result.Mul(result, base)
			}
			base.Mul(base, base)
			n >>= 1
		}
		if y < 0 {
			return new(big.Float).SetPrec(powPrec).Quo(bigFloat(1), result)
		}
		return result
	}

	by := new(big.Float).SetPrec(powPrec).SetFloat64(y)
	logX := bigLog(bx)
	return bigExp(new(big.Float).SetPrec(powPrec).Mul(by, logX))
}

// bigLn2 returns the natural logarithm of 2.
func bigLn2() *big.Float {
	// ln(2) = 2 * atanh(1/3)
	third := new(big.Float).SetPrec(powPrec).Quo(bigFloat(1), bigFloat(3))
	return new(big.Float).SetPrec(powPrec).Mul(bigAtanh(third), bigFloat(2))
}

// bigAtanh computes atanh(z) for |z| <= 1/3 with its Taylor series.
func bigAtanh(z *big.Float) *big.Float {
	sum := new(big.Float).SetPrec(powPrec).Set(z)
	term := new(big.Float).SetPrec(powPrec).Set(z)
	z2 := new(big.Float).SetPrec(powPrec).Mul(z, z)
	limit := new(big.Float).SetPrec(powPrec).SetMantExp(bigFloat(1), -powPrec-16)

	for n := int64(3); n < 10000; n += 2 {
		term.Mul(term, z2)
		part := new(big.Float).SetPrec(powPrec).Quo(term, bigFloat(n))
		sum.Add(sum, part)
		if new(big.Float).Abs(part).Cmp(limit) < 0 {
			break
		}
	}

	return sum
}

// bigLog computes the natural logarithm of x for x > 0.
func bigLog(x *big.Float) *big.Float {
	mant := new(big.Float).SetPrec(powPrec)
	exp := x.MantExp(mant)

	// mant is in [0.5, 1), so z = (mant-1)/(mant+1) is in [-1/3, 0).
	one := bigFloat(1)
	num := new(big.Float).SetPrec(powPrec).Sub(mant, one)
	den := new(big.Float).SetPrec(powPrec).Add(mant, one)
	z := new(big.Float).SetPrec(powPrec).Quo(num, den)

	logMant := new(big.Float).SetPrec(powPrec).Mul(bigAtanh(z), bigFloat(2))
	expPart := new(big.Float).SetPrec(powPrec).Mul(bigLn2(), bigFloat(int64(exp)))

	return new(big.Float).SetPrec(powPrec).Add(logMant, expPart)
}

// bigExp computes e**x.
func bigExp(x *big.Float) *big.Float {
	ln2 := bigLn2()

	// Reduce x to k*ln2 + r with |r| <= ln2/2.
	kf, _ := new(big.Float).SetPrec(powPrec).Quo(x, ln2).Float64()
	k := int64(math.Round(kf))

	r := new(big.Float).SetPrec(powPrec).Sub(x,
		new(big.Float).SetPrec(powPrec).Mul(ln2, bigFloat(k)))

	// exp(r) with its Taylor series.
	sum := bigFloat(1)
	term := bigFloat(1)
	limit := new(big.Float).SetPrec(powPrec).SetMantExp(bigFloat(1), -powPrec-16)

	for n := int64(1); n < 10000; n++ {
		term.Mul(term, r)
		term.Quo(term, bigFloat(n))
		sum.Add(sum, term)
		if new(big.Float).Abs(term).Cmp(limit) < 0 {
			break
		}
	}

	return new(big.Float).SetPrec(powPrec).SetMantExp(sum, int(k))
}
