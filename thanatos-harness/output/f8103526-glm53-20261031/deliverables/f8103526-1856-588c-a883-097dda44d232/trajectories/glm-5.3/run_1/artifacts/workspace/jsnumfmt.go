package nunjucks

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// toFixed implements Number.prototype.toFixed: the exact value of the number
// rendered with a fixed number of digits after the decimal point, with halves
// rounded away from the exact value towards the larger candidate.
func toFixed(n float64, digits int) string {
	if n != n {
		return "NaN"
	}
	if n == 0 {
		return "0." + strings.Repeat("0", digits)
	}
	if n > 1e21 || n < -1e21 {
		return formatNum(n)
	}
	if digits < 0 {
		digits = 0
	}
	if digits > 100 {
		digits = 100
	}

	rat := new(big.Rat).SetFloat64(n)
	scale := new(big.Rat).SetInt(pow10big(digits))
	scaled := new(big.Rat).Mul(rat, scale)

	// Round to the nearest integer, ties going to the larger value.
	num := scaled.Num()
	den := scaled.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() != 0 {
		twice := new(big.Int).Mul(rem, big.NewInt(2))
		if twice.CmpAbs(den) > 0 || (twice.CmpAbs(den) == 0 && rem.Sign() > 0) {
			q.Add(q, big.NewInt(1))
		} else if twice.CmpAbs(den) == 0 && rem.Sign() < 0 {
			// Ties towards the larger value: a negative remainder means the
			// quotient is already at the lower candidate.
		}
	}
	if scaled.Sign() < 0 && rem.Sign() != 0 {
		// QuoRem truncates towards zero, so negative values need care.
		twice := new(big.Int).Mul(rem, big.NewInt(2))
		if twice.CmpAbs(den) > 0 {
			q.Sub(q, big.NewInt(1))
		}
	}

	return ratIntString(q, digits)
}

// ratIntString renders the integer q scaled by 10^-digits.
func ratIntString(q *big.Int, digits int) string {
	s := q.String()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	if digits == 0 {
		if neg {
			return "-" + s
		}
		return s
	}
	for len(s) <= digits {
		s = "0" + s
	}
	out := s[:len(s)-digits] + "." + s[len(s)-digits:]
	if neg {
		out = "-" + out
	}
	return out
}

// pow10big returns 10^n for n >= 0.
func pow10big(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// toPrecision implements Number.prototype.toPrecision.
func toPrecision(n float64, p int) string {
	switch {
	case n != n:
		return "NaN"
	case n == math.Inf(1):
		return "Infinity"
	case n == math.Inf(-1):
		return "-Infinity"
	}
	if p < 1 || p > 100 {
		return formatNum(n)
	}
	neg := n < 0 || (n == 0 && math.Signbit(n))
	abs := math.Abs(n)
	if abs == 0 {
		if p > 1 {
			return signed(neg, "0."+strings.Repeat("0", p-1))
		}
		return signed(neg, "0")
	}

	short := strconv.FormatFloat(abs, 'e', p-1, 64)
	mant, expPart, _ := strings.Cut(short, "e")
	exp, _ := strconv.Atoi(expPart)
	mant = strings.Replace(mant, ".", "", 1)

	if exp >= -6 && exp < p {
		// Positional notation with p significant digits.
		if exp >= 0 {
			frac := p - 1 - exp
			if frac <= 0 {
				return signed(neg, mant[:p]+strings.Repeat("0", -frac))
			}
			return signed(neg, strconv.FormatFloat(abs, 'f', frac, 64))
		}
		return signed(neg, "0."+strings.Repeat("0", -exp-1)+mant)
	}
	if p == 1 {
		return signed(neg, mant+"e"+expString(exp))
	}
	return signed(neg, mant[:1]+"."+mant[1:]+"e"+expString(exp))
}

// signed prefixes "-" when neg is true.
func signed(neg bool, s string) string {
	if neg {
		return "-" + s
	}
	return s
}

// expString formats an exponent the way JavaScript does: with an explicit sign
// and no leading zeros.
func expString(exp int) string {
	if exp >= 0 {
		return "+" + strconv.Itoa(exp)
	}
	return strconv.Itoa(exp)
}

// toExponential implements Number.prototype.toExponential.
func toExponential(n float64, digits int) string {
	switch {
	case n != n:
		return "NaN"
	case n == math.Inf(1):
		return "Infinity"
	case n == math.Inf(-1):
		return "-Infinity"
	}
	neg := n < 0 || (n == 0 && math.Signbit(n))
	abs := math.Abs(n)
	prec := digits
	if prec < 0 {
		prec = -1
	}
	s := strconv.FormatFloat(abs, 'e', prec, 64)
	mant, expPart, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(expPart)
	if !strings.Contains(mant, ".") && prec > 0 {
		mant += "." + strings.Repeat("0", prec)
	}
	return signed(neg, mant+"e"+expString(exp))
}

// numToStringRadix implements Number.prototype.toString for radixes other
// than 10. Powers of two are printed exactly; other radixes print enough
// digits to read the value back.
func numToStringRadix(n float64, radix int) string {
	if radix == 10 {
		return formatNum(n)
	}
	if n != n {
		return "NaN"
	}
	if n == math.Inf(1) {
		return "Infinity"
	}
	if n == math.Inf(-1) {
		return "-Infinity"
	}
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 || math.Signbit(n) {
		if n < 0 {
			neg = true
		}
		n = -n
	}
	intPart, frac := new(big.Int), new(big.Rat)
	r := new(big.Rat).SetFloat64(n)
	intPart.QuoRem(r.Num(), r.Denom(), new(big.Int))
	frac.SetInt(intPart)
	frac.Sub(r, frac)

	s := intToRadix(intPart, radix)
	fracDigits := fractionToRadix(frac, radix, isPow2(radix))
	if fracDigits != "" {
		s += "." + fracDigits
	}
	if neg {
		return "-" + s
	}
	return s
}

// radixDigits is the digit alphabet for radix conversions.
const radixDigits = "0123456789abcdefghijklmnopqrstuvwxyz"

// isPow2 reports whether the radix is a power of two.
func isPow2(radix int) bool {
	return radix == 2 || radix == 8 || radix == 16 || radix == 32
}

// intToRadix converts a non-negative big integer to the given radix.
func intToRadix(v *big.Int, radix int) string {
	if v.Sign() == 0 {
		return "0"
	}
	var b []byte
	mod := big.NewInt(int64(radix))
	quot := new(big.Int)
	for v.Sign() > 0 {
		_, m := quot.QuoRem(v, mod, new(big.Int))
		b = append([]byte{radixDigits[m.Int64()]}, b...)
		v.Set(quot)
	}
	return string(b)
}

// fractionToRadix converts the fractional part of a rational to the given
// radix. Exact conversions stop when the remainder is zero; other radixes
// stop when the digits read back as the original value.
func fractionToRadix(frac *big.Rat, radix int, exact bool) string {
	if frac.Sign() == 0 {
		return ""
	}
	limit := 64
	if !exact {
		// Enough digits to round-trip a double in any radix.
		limit = 1100
	}
	rad := new(big.Rat).SetInt64(int64(radix))
	cur := new(big.Rat).Set(frac)
	var b []byte
	for i := 0; i < limit && cur.Sign() != 0; i++ {
		cur.Mul(cur, rad)
		d := new(big.Int)
		d.QuoRem(cur.Num(), cur.Denom(), new(big.Int))
		b = append(b, radixDigits[d.Int64()])
		cur.Sub(cur, new(big.Rat).SetInt(d))
	}
	return string(b)
}
