package temporal

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

var (
	bigZero    = big.NewInt(0)
	bigOne     = big.NewInt(1)
	bigTwo     = big.NewInt(2)
	bigTen     = big.NewInt(10)
	bigMillion = big.NewInt(1e6)
	bigBillion = big.NewInt(1e9)
	bigDayNs   = new(big.Int).Mul(big.NewInt(86400), bigBillion)
)

func bigAbs(x *big.Int) *big.Int { return new(big.Int).Abs(x) }

func bigIsEven(x *big.Int) bool {
	return new(big.Int).Rem(x, bigTwo).Sign() == 0
}

// bigDivMod performs truncating division, as JavaScript BigInt does.
func bigDivMod(x, y *big.Int) (quotient, remainder *big.Int) {
	quotient = new(big.Int)
	remainder = new(big.Int)
	quotient.QuoRem(x, y, remainder)
	return
}

func bigFromFloat(f float64) *big.Int {
	if f == 0 {
		return big.NewInt(0)
	}
	bf := new(big.Float).SetFloat64(f)
	result, _ := bf.Int(nil)
	return result
}

func bigToFloat(x *big.Int) float64 {
	f, _ := new(big.Float).SetInt(x).Float64()
	return f
}

type unsignedRoundingMode int

const (
	urmHalfEven unsignedRoundingMode = iota
	urmHalfInfinity
	urmHalfZero
	urmInfinity
	urmZero
)

func getUnsignedRoundingMode(mode string, negative bool) unsignedRoundingMode {
	switch mode {
	case "ceil":
		if negative {
			return urmZero
		}
		return urmInfinity
	case "floor":
		if negative {
			return urmInfinity
		}
		return urmZero
	case "expand":
		return urmInfinity
	case "trunc":
		return urmZero
	case "halfCeil":
		if negative {
			return urmHalfZero
		}
		return urmHalfInfinity
	case "halfFloor":
		if negative {
			return urmHalfInfinity
		}
		return urmHalfZero
	case "halfExpand":
		return urmHalfInfinity
	case "halfTrunc":
		return urmHalfZero
	case "halfEven":
		return urmHalfEven
	}
	assertNotReached("unknown rounding mode " + mode)
	return urmHalfEven
}

// applyUnsignedRoundingMode chooses between r1 and r2 as ApplyUnsignedRoundingMode does.
// cmp is the comparison of the distance to r1 against the distance to r2.
func applyUnsignedRoundingModeChoice(cmp int, evenCardinality bool, mode unsignedRoundingMode) bool {
	// returns true to choose r1, false to choose r2
	switch mode {
	case urmZero:
		return true
	case urmInfinity:
		return false
	}
	if cmp < 0 {
		return true
	}
	if cmp > 0 {
		return false
	}
	switch mode {
	case urmHalfZero:
		return true
	case urmHalfInfinity:
		return false
	}
	return evenCardinality
}

func applyUnsignedRoundingModeFloat(r1, r2 float64, cmp int, evenCardinality bool, mode unsignedRoundingMode) float64 {
	if applyUnsignedRoundingModeChoice(cmp, evenCardinality, mode) {
		return r1
	}
	return r2
}

func applyUnsignedRoundingModeBig(r1, r2 *big.Int, cmp int, evenCardinality bool, mode unsignedRoundingMode) *big.Int {
	if applyUnsignedRoundingModeChoice(cmp, evenCardinality, mode) {
		return r1
	}
	return r2
}

// truncatingDivModByPowerOf10 computes trunc(x / 10**p) and x % 10**p the same
// way the JavaScript implementation does, including its precision loss.
func truncatingDivModByPowerOf10(x float64, p int) (div, mod float64) {
	if x == 0 {
		return x, x
	}
	sign := 1.0
	if x < 0 {
		sign = -1
	}
	x = math.Abs(x)

	xDigits := int(math.Trunc(1 + math.Log10(x)))
	if p >= xDigits {
		return sign * 0, sign * x
	}
	if p == 0 {
		return sign * x, sign * 0
	}
	xStr := toPrecisionDigits(x, xDigits)
	div = sign * jsParseDigits(xStr[:xDigits-p])
	mod = sign * jsParseDigits(xStr[xDigits-p:])
	return div, mod
}

// fmaPowerOf10 computes x * 10**p + z the way the JavaScript implementation does.
func fmaPowerOf10(x float64, p int, z float64) float64 {
	if x == 0 {
		return z
	}
	sign := 1.0
	if x < 0 {
		sign = -1
	}
	x = math.Abs(x)
	z = math.Abs(z)

	xStr := toPrecisionDigits(x, int(math.Trunc(1+math.Log10(x))))
	if z == 0 {
		return sign * jsParseDigits(xStr+strings.Repeat("0", p))
	}
	zStr := toPrecisionDigits(z, int(math.Trunc(1+math.Log10(z))))
	if len(zStr) < p {
		zStr = strings.Repeat("0", p-len(zStr)) + zStr
	}
	return sign * jsParseDigits(xStr+zStr)
}

// toPrecisionDigits returns the significant digits of a non-negative integral
// value rounded to the given number of significant digits, as
// Number.prototype.toPrecision produces them for values without a fraction.
func toPrecisionDigits(x float64, digits int) string {
	if digits < 1 {
		digits = 1
	}
	exact := bigFromFloat(x)
	s := exact.String()
	if len(s) <= digits {
		return s + strings.Repeat("0", digits-len(s))
	}
	// Round half up at position `digits`.
	keep := s[:digits]
	n, _ := new(big.Int).SetString(keep, 10)
	if s[digits] >= '5' {
		n.Add(n, bigOne)
	}
	rounded := n.String()
	if len(rounded) > digits {
		// Rounding overflowed into an extra digit (e.g. 999 -> 1000).
		return rounded
	}
	return rounded
}

// jsParseDigits parses a string of decimal digits into the nearest double.
func jsParseDigits(s string) float64 {
	if s == "" {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.Inf(1)
	}
	return f
}

// roundNumberToIncrement implements RoundNumberToIncrement with Number math.
func roundNumberToIncrement(quantity, increment float64, mode string) float64 {
	quotient := math.Trunc(quantity / increment)
	remainder := math.Mod(quantity, increment)
	negative := quantity < 0
	r1 := math.Abs(quotient)
	r2 := r1 + 1
	cmp := comparisonResult(math.Abs(remainder*2) - increment)
	even := math.Mod(r1, 2) == 0
	urm := getUnsignedRoundingMode(mode, negative)
	rounded := r1
	if remainder != 0 {
		rounded = applyUnsignedRoundingModeFloat(r1, r2, cmp, even, urm)
	}
	if negative {
		return increment * -rounded
	}
	return increment * rounded
}

// roundNumberToIncrementAsIfPositive implements RoundNumberToIncrementAsIfPositive.
func roundNumberToIncrementAsIfPositive(quantity, increment *big.Int, mode string) *big.Int {
	quotient, remainder := bigDivMod(quantity, increment)
	urm := getUnsignedRoundingMode(mode, false)
	var r1, r2 *big.Int
	if quantity.Sign() < 0 {
		r1 = new(big.Int).Sub(quotient, bigOne)
		r2 = quotient
	} else {
		r1 = quotient
		r2 = new(big.Int).Add(quotient, bigOne)
	}
	negFactor := 1
	if quantity.Sign() < 0 {
		negFactor = -1
	}
	cmp := bigAbs(new(big.Int).Mul(remainder, bigTwo)).Cmp(increment) * negFactor
	rounded := quotient
	if remainder.Sign() != 0 {
		rounded = applyUnsignedRoundingModeBig(r1, r2, cmp, bigIsEven(r1), urm)
	}
	return new(big.Int).Mul(rounded, increment)
}

func comparisonResult(value float64) int {
	if value < 0 {
		return -1
	}
	if value > 0 {
		return 1
	}
	return 0
}

// daysFromCivil converts a proleptic Gregorian date to days since 1970-01-01.
// The month must be in 1..12.
func daysFromCivil(y, m, d int64) int64 {
	if m <= 2 {
		y--
	}
	var era int64
	if y >= 0 {
		era = y / 400
	} else {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	var mp int64
	if m > 2 {
		mp = m - 3
	} else {
		mp = m + 9
	}
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// civilFromDays converts days since 1970-01-01 to a proleptic Gregorian date.
func civilFromDays(z int64) (y, m, d int64) {
	z += 719468
	var era int64
	if z >= 0 {
		era = z / 146097
	} else {
		era = (z - 146096) / 146097
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y = yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d = doy - (153*mp+2)/5 + 1
	if mp < 10 {
		m = mp + 3
	} else {
		m = mp - 9
	}
	if m <= 2 {
		y++
	}
	return
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
