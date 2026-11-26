/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// jsNumberToString converts a number to a string exactly as ECMAScript's
// Number::toString does: the shortest representation that round-trips, in
// decimal notation for magnitudes from 1e-6 up to 1e21.
func jsNumberToString(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if f == 0 {
		return "0"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	var sign string
	if f < 0 || math.Signbit(f) {
		sign = "-"
		f = -f
	}
	digits, exp := shortestDigits(f)
	// The value is 0.d1d2...dk * 10^n where n = exp+1.
	n := exp + 1
	k := len(digits)
	var sb strings.Builder
	sb.WriteString(sign)
	switch {
	case k <= n && n <= 21:
		// d1...dk followed by n-k zeros
		sb.WriteString(digits)
		for i := k; i < n; i++ {
			sb.WriteByte('0')
		}
	case 0 < n && n <= 21:
		sb.WriteString(digits[:n])
		sb.WriteByte('.')
		sb.WriteString(digits[n:])
	case -6 < n && n <= 0:
		sb.WriteString("0.")
		for i := 0; i < -n; i++ {
			sb.WriteByte('0')
		}
		sb.WriteString(digits)
	default:
		sb.WriteByte(digits[0])
		if k > 1 {
			sb.WriteByte('.')
			sb.WriteString(digits[1:])
		}
		sb.WriteByte('e')
		if n-1 >= 0 {
			sb.WriteByte('+')
		} else {
			sb.WriteByte('-')
		}
		sb.WriteString(strconv.Itoa(absInt(n - 1)))
	}
	return sb.String()
}

// absInt returns the absolute value of an integer.
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// shortestDigits returns the shortest decimal digits d1d2...dk of f together
// with the decimal exponent e for which f = d1.d2...dk × 10^e. The digits have
// no leading or trailing zeros. f must be finite and non-zero.
func shortestDigits(f float64) (string, int) {
	s := strconv.FormatFloat(f, 'e', -1, 64)
	i := strings.IndexByte(s, 'e')
	digits := s[:i]
	if j := strings.IndexByte(digits, '.'); j >= 0 {
		digits = digits[:j] + digits[j+1:]
	}
	digits = strings.TrimRight(digits, "0")
	exp, err := strconv.Atoi(s[i+1:])
	if err != nil {
		return digits, 0
	}
	return digits, exp
}

// jsToPrecision returns the value of ECMAScript's
// Number(v.toPrecision(precision)) for a finite non-zero v, which is v rounded
// to `precision` significant decimal digits, ties away from zero.
func jsToPrecision(f float64, precision int) float64 {
	if f == 0 || math.IsInf(f, 0) || math.IsNaN(f) {
		return f
	}
	if precision >= 17 {
		// No rounding is needed: a float64 has at most 17 significant digits.
		return f
	}
	n := decimalExponent(f)
	shift := n - precision
	r := new(big.Rat).SetFloat64(f)
	// scale = 10^shift
	scale := new(big.Rat)
	if shift >= 0 {
		scale.SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shift)), nil))
	} else {
		scale.SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-shift)), nil))
		scale.Inv(scale)
	}
	q := new(big.Rat).Quo(r, scale)
	qRound := roundRatHalfAway(q)
	result := new(big.Rat).Mul(qRound, scale)
	v, _ := result.Float64()
	return v
}

// decimalExponent returns n such that 10^(n-1) <= |f| < 10^n, i.e. the number
// of digits before the decimal point.
func decimalExponent(f float64) int {
	_, e := shortestDigits(math.Abs(f))
	return e + 1
}

// roundRatHalfAway rounds a rational to the nearest integer, with ties away
// from zero.
func roundRatHalfAway(r *big.Rat) *big.Rat {
	num := new(big.Int).Set(r.Num())
	den := new(big.Int).Set(r.Denom())
	// Quo truncates towards zero, so the remainder carries the sign of the
	// numerator and is smaller than the denominator in magnitude
	q := new(big.Int).Quo(num, den)
	rem := new(big.Int).Rem(num, den)
	rem.Abs(rem)
	// if the remainder is at least half the denominator, round away from zero
	if new(big.Int).Lsh(rem, 1).CmpAbs(den) >= 0 {
		if r.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return new(big.Rat).SetInt(q)
}
