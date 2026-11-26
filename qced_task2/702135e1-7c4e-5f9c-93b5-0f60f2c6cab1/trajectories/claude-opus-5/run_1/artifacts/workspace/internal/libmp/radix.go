package libmp

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/mpmath/mpmath/internal/pyerr"
	"github.com/mpmath/mpmath/internal/pyfmt"
)

// ToDigitsExp represents s as a digit string in the given base with dps
// digits, returning the sign, the digits and the exponent. An inexact
// representation is rounded towards zero.
func ToDigitsExp(s Mpf, dps float64, base int) (string, string, int) {
	sign := ""
	if s.Sign != 0 {
		sign = "-"
		s = MpfNeg(s, 0, RoundFast)
	}
	exp, bc := s.Exp, s.BC
	if s.Man.Sign() == 0 {
		return "", strings.Repeat("0", int(dps)), 0
	}
	blog2 := baseLog2(base)
	bitprec := int(dps*blog2) + 10

	expFrom1 := exp + bc
	exponent := 0
	if base == 10 && iabs(expFrom1) > 3500 {
		// If exp is huge, high-precision arithmetic is needed to find the
		// nearest power of ten.
		expprec := bl(iz(int64(exp))) + 5
		tmp := FromIntExact(int64(exp))
		tmp = MpfMul(tmp, MpfLn2(expprec, RoundFast), 0, RoundFast)
		tmp = MpfDiv(tmp, MpfLn10(expprec, RoundFast), expprec, RoundFast)
		b := toIntSmall(tmp)
		s = MpfDiv(s, MpfPowIntSmall(FTen, int64(b), bitprec, RoundFast), bitprec, RoundFast)
		exp, bc = s.Exp, s.BC
		exponent = b
	}

	fixprec := bitprec - exp - bc
	if fixprec < 0 {
		fixprec = 0
	}
	if blog2 == 0 {
		pyerr.ZeroDivision("float division by zero")
	}
	fixdps := int(float64(fixprec)/blog2 + 0.5)
	sf := ToFixed(s, fixprec)
	sb := binToRadix(sf, fixprec, base, fixdps)
	digits := numeral(sb, base)
	exponent += len(digits) - fixdps - 1
	return sign, digits, exponent
}

// baseLog2 is the number of bits per digit of the given base. Only base ten
// and powers of two are supported, as in the original.
func baseLog2(base int) float64 {
	if base == 10 {
		return Blog2_10
	}
	if base <= 0 {
		pyerr.Value("math domain error")
	}
	e2 := int(math.Log2(float64(base)))
	if 1<<uint(e2) != base {
		pyerr.NotImplemented("")
	}
	return float64(e2)
}

func iabs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// RoundDigits rounds a digit string to dps digits, returning the digits and
// the number of places the radix point moved.
func RoundDigits(sign int, digits string, dps, base int, rnd string, fixed bool) (string, int) {
	if len(digits) <= dps {
		pyerr.Raise("AssertionError", "")
	}
	switch rnd {
	case RoundNearest, RoundUp, RoundDown, RoundCeiling, RoundFloor:
	default:
		pyerr.Raise("AssertionError", "")
	}
	if rnd == RoundCeiling {
		if sign != 0 {
			rnd = RoundDown
		} else {
			rnd = RoundUp
		}
	} else if rnd == RoundFloor {
		if sign != 0 {
			rnd = RoundUp
		} else {
			rnd = RoundDown
		}
	}

	exponent := 0
	if rnd == RoundDown {
		return digits[:dps], 0
	}
	var rndDigs string
	if rnd == RoundNearest {
		rndDigs = stddigits[base/2+base%2 : base]
	} else {
		rndDigs = stddigits[1:base]
	}

	tieDown := false
	tieUp := false

	if rnd == RoundNearest {
		if digits[dps] == rndDigs[0] {
			tieDown = true
			for i := dps + 1; i < len(digits); i++ {
				if digits[i] != '0' {
					tieDown = false
					break
				}
			}
			// An odd digit before the tie always rounds up.
			for i := 1; i < base; i += 2 {
				if digits[dps-1] == stddigits[i] {
					tieDown = false
					break
				}
			}
		}
	} else if rnd == RoundUp {
		if digits[dps] == '0' {
			for i := dps + 1; i < len(digits); i++ {
				if digits[i] != '0' {
					tieUp = true
					break
				}
			}
		}
	}

	if tieDown {
		digits = digits[:dps] + string(stddigits[digitValue(digits[dps], base)-1])
	} else if tieUp {
		digits = digits[:dps] + "1"
	}

	if strings.IndexByte(rndDigs, digits[dps]) >= 0 {
		digits = digits[:dps]
		i := dps - 1
		dig := stddigits[base-1]
		for i >= 0 && digits[i] == dig {
			i--
		}
		if i >= 0 {
			digits = digits[:i] + string(stddigits[digitValue(digits[i], base)+1]) +
				strings.Repeat("0", dps-i-1)
		} else {
			n := dps - 1
			if fixed {
				n = dps
			}
			digits = "1" + strings.Repeat("0", n)
			exponent++
		}
	} else {
		digits = digits[:dps]
	}
	return digits, exponent
}

func digitValue(c byte, base int) int {
	v := strings.IndexByte(stddigits[:base], c)
	if v < 0 {
		pyerr.Value("invalid digit")
	}
	return v
}

// StrOptions holds the keyword arguments of to_str.
type StrOptions struct {
	StripZeros       bool
	MinFixed         *float64
	MaxFixed         *float64
	ShowZeroExponent bool
	Base             int
	BinaryExp        bool
	Rnd              string
}

// DefaultStrOptions returns the defaults of to_str.
func DefaultStrOptions() StrOptions {
	return StrOptions{StripZeros: true, Base: 10, Rnd: RoundNearest}
}

// ToStr converts a raw mpf to a literal in the given base with at most dps
// digits in the mantissa.
func ToStr(s Mpf, dps int, o StrOptions) string {
	base := o.Base
	sep := "e"
	if base > 10 {
		sep = "@"
	}
	if o.BinaryExp {
		sep = "p"
		if base != 2 && base != 16 {
			pyerr.Value("binary_exp option could be used for base 2 and 16")
		}
	}
	rnd := o.Rnd
	switch rnd {
	case RoundNearest, RoundFloor, RoundCeiling, RoundUp, RoundDown:
	default:
		pyerr.Value("rnd should be one of " +
			strings.Join([]string{RoundNearest, RoundFloor, RoundCeiling, RoundUp, RoundDown}, ", ") + ".")
	}

	prefix := ""
	switch base {
	case 2:
		prefix = "0b"
	case 8:
		prefix = "0o"
	case 16:
		prefix = "0x"
	}

	if s.Man.Sign() == 0 {
		if s.IsZero() {
			t := ".0"
			if dps != 0 {
				t = "0.0"
			}
			if o.ShowZeroExponent {
				t += sep + "+0"
			}
			return prefix + t
		}
		if s.IsInf() {
			return "inf"
		}
		if s.IsNinf() {
			return "-inf"
		}
		if s.IsNan() {
			return "nan"
		}
		pyerr.Value("")
	}

	minFixed := float64(-floorDivInt(dps, 3))
	if minFixed > -5 {
		minFixed = -5
	}
	if o.MinFixed != nil {
		minFixed = *o.MinFixed
	}
	maxFixed := float64(dps)
	if o.MaxFixed != nil {
		maxFixed = *o.MaxFixed
	}

	sign, digits, exponent := ToDigitsExp(s, float64(dps+10), base)
	rndDigs := stddigits[base/2+base%2 : base]

	if dps == 0 {
		if strings.IndexByte(rndDigs, digits[0]) >= 0 {
			exponent++
		}
		digits = ".0"
	} else {
		if o.BinaryExp && base == 16 {
			exponent *= 4
			if digitValue(digits[0], 16) > 1 {
				shift := int(math.Floor(math.Log2(float64(digitValue(digits[0], 16)))))
				exponent += shift
				n, ok := new(big.Int).SetString(digits, 16)
				if !ok {
					pyerr.Value("invalid digits")
				}
				digits = shr(n, shift).Text(16)
			}
		}
		var expAdd int
		digits, expAdd = RoundDigits(s.Sign, digits, dps, base, rnd, false)
		exponent += expAdd

		split := 1
		if !o.BinaryExp && minFixed < float64(exponent) && float64(exponent) < maxFixed {
			if exponent < 0 {
				digits = strings.Repeat("0", -exponent) + digits
				split = 1
			} else {
				split = exponent + 1
				if split > dps {
					digits += strings.Repeat("0", split-dps)
				}
			}
			exponent = 0
		}
		digits = digits[:split] + "." + digits[split:]
		if o.StripZeros {
			digits = strings.TrimRight(digits, "0")
			if digits[len(digits)-1] == '.' {
				digits += "0"
			}
		}
	}

	sign += prefix
	if exponent == 0 && dps != 0 && !o.ShowZeroExponent {
		return sign + digits
	}
	return sign + digits + sep + signedInt(exponent, 0)
}

// signedInt formats an integer with an explicit sign, zero-padded to the
// given total width.
func signedInt(v, width int) string {
	s := strconv.Itoa(v)
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	for len(s)+1 < width {
		s = "0" + s
	}
	if neg {
		return "-" + s
	}
	return "+" + s
}

// strToManExp splits a numeric literal into mantissa and exponent.
func strToManExp(x string, base int) (*big.Int, int) {
	x = strings.TrimRight(strings.ToLower(x), "l")
	x = strings.ReplaceAll(x, "_", "")
	sep := "e"
	if base > 10 {
		sep = "@"
	}
	if base <= 0 {
		pyerr.Value("math domain error")
	}
	e2 := int(math.Log2(float64(base)))
	isPow2 := 1<<uint(e2) == base
	if isPow2 && (e2 == 1 || e2 == 4) && strings.Contains(x, "p") {
		sep = "p"
	}
	parts := strings.Split(x, sep)
	exp := 0
	if len(parts) == 2 {
		x = parts[0]
		exp = parseIntString(parts[1], 10)
	} else if len(parts) != 1 {
		pyerr.Value("couldn't convert a str to mpf")
	}
	parts = strings.Split(x, ".")
	if len(parts) == 2 {
		a, b := parts[0], strings.TrimRight(parts[1], "0")
		if sep != "p" {
			exp -= len(b)
		} else {
			exp -= len(b) * e2
		}
		if a == "" {
			a = "0"
		}
		x = a + b
	}
	return bigFromString(x, base), exp
}

// FromStr parses a literal into a raw mpf.
func FromStr(x string, prec int, rnd string, base int) Mpf {
	x = strings.TrimSpace(strings.ToLower(x))
	switch x {
	case "inf", "+inf", "oo", "+oo":
		return FInf
	case "-inf", "-oo":
		return FNinf
	case "nan":
		return FNan
	}
	if base == 0 {
		switch {
		case strings.HasPrefix(x, "0b"), strings.HasPrefix(x, "-0b"):
			base = 2
		case strings.HasPrefix(x, "0x"), strings.HasPrefix(x, "-0x"):
			base = 16
		case strings.HasPrefix(x, "0o"), strings.HasPrefix(x, "-0o"):
			base = 8
		default:
			base = 10
		}
	}
	if strings.Contains(x, "/") {
		parts := strings.SplitN(x, "/", 2)
		p := strings.TrimRight(parts[0], "l")
		q := strings.TrimRight(parts[1], "l")
		return FromRational(bigFromString(p, base), bigFromString(q, base), prec, rnd)
	}

	man, exp := strToManExp(x, base)

	if base == 10 {
		if iabs(exp) > 400 {
			s := FromInt(man, prec+10, RoundFast)
			return MpfMul(s, MpfPowIntSmall(FTen, int64(exp), prec+10, RoundFast), prec, rnd)
		}
		if exp >= 0 {
			return FromInt(mul(man, ipowi(10, exp)), prec, rnd)
		}
		return FromRational(man, ipowi(10, -exp), prec, rnd)
	}
	if base <= 0 {
		pyerr.Value("math domain error")
	}
	e2 := int(math.Log2(float64(base)))
	if 1<<uint(e2) == base {
		if !strings.Contains(x, "p") {
			return FromManExp(man, exp*e2, prec, rnd)
		}
		return FromManExp(man, exp, prec, rnd)
	}
	pyerr.NotImplemented("")
	return FZero
}

// bigFromString is Python's int(s, base).
func bigFromString(s string, base int) *big.Int {
	v, ok := parseBigInt(s, base)
	if !ok {
		pyerr.Value("invalid literal for int() with base " + strconv.Itoa(base) +
			": " + pyfmt.ReprStr(s))
	}
	return v
}

// parseIntString is Python's int(s, base) for a value known to be small.
func parseIntString(s string, base int) int {
	return toIntExact(bigFromString(s, base))
}

// parseBigInt accepts the literals Python's int() accepts for the given base:
// an optional sign, an optional base prefix and digits separated by single
// underscores.
func parseBigInt(s string, base int) (*big.Int, bool) {
	t := strings.TrimSpace(s)
	neg := false
	if strings.HasPrefix(t, "+") {
		t = t[1:]
	} else if strings.HasPrefix(t, "-") {
		neg = true
		t = t[1:]
	}
	low := strings.ToLower(t)
	switch base {
	case 2:
		low = strings.TrimPrefix(low, "0b")
	case 8:
		low = strings.TrimPrefix(low, "0o")
	case 16:
		low = strings.TrimPrefix(low, "0x")
	}
	if low == "" {
		return nil, false
	}
	if strings.Contains(low, "_") {
		if strings.HasPrefix(low, "_") || strings.HasSuffix(low, "_") ||
			strings.Contains(low, "__") {
			return nil, false
		}
		low = strings.ReplaceAll(low, "_", "")
	}
	for i := 0; i < len(low); i++ {
		if digitIndex(low[i], base) < 0 {
			return nil, false
		}
	}
	v, ok := new(big.Int).SetString(low, base)
	if !ok {
		return nil, false
	}
	if neg {
		v = neg2(v)
	}
	return v, true
}

func digitIndex(c byte, base int) int {
	return strings.IndexByte(stddigits[:base], c)
}

func neg2(x *big.Int) *big.Int { return new(big.Int).Neg(x) }
