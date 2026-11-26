package libmp

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// formatSpec holds a parsed format specification.
type formatSpec struct {
	fillChar     byte
	align        byte
	sign         byte
	noNeg0       bool
	alternate    bool
	thousandsSep string
	fracSep      string
	width        int
	precision    int
	typ          byte
	rounding     string
	hasRounding  bool
}

// readFormatSpec parses a format specification the way CPython parses one
// for floats, with mpmath's extra rounding character.
func readFormatSpec(spec string) formatSpec {
	f, ok := parseFormatSpec(spec)
	if !ok {
		pyerr.Value("Invalid format specifier '" + spec + "'")
	}
	return f
}

// parseFormatSpec implements the grammar of the original's regular
// expression, including its backtracking over the fill and align characters.
func parseFormatSpec(spec string) (formatSpec, bool) {
	// The optional (fill, align) group is tried with a fill character
	// first, then without and finally skipped, as the regex backtracks.
	for _, mode := range []int{0, 1, 2} {
		s := spec
		f := formatSpec{fillChar: ' ', align: '>', sign: '-', width: -1, precision: -1}
		hasAlign := false
		hasFill := false
		switch mode {
		case 0:
			if len(s) >= 2 && isAlignChar(s[1]) {
				f.fillChar = s[0]
				f.align = s[1]
				hasFill, hasAlign = true, true
				s = s[2:]
			} else {
				continue
			}
		case 1:
			if len(s) >= 1 && isAlignChar(s[0]) {
				f.align = s[0]
				hasAlign = true
				s = s[1:]
			} else {
				continue
			}
		}
		rest, ok := parseFormatTail(s, &f, hasAlign, hasFill)
		if ok && rest == "" {
			if f.precision < 0 {
				t := lowerByte(f.typ)
				if t != 0 && t != 'a' && t != 'b' {
					f.precision = 6
				}
			}
			return f, true
		}
	}
	return formatSpec{}, false
}

func isAlignChar(c byte) bool {
	return c == '<' || c == '>' || c == '=' || c == '^'
}

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

func parseFormatTail(s string, f *formatSpec, hasAlign, hasFill bool) (string, bool) {
	if len(s) > 0 && (s[0] == '-' || s[0] == '+' || s[0] == ' ') {
		f.sign = s[0]
		s = s[1:]
	}
	if len(s) > 0 && s[0] == 'z' {
		f.noNeg0 = true
		s = s[1:]
	}
	if len(s) > 0 && s[0] == '#' {
		f.alternate = true
		s = s[1:]
	}
	// A zero pad is a leading zero followed by zeros and then a nonzero
	// digit, so that a plain "0" width is not mistaken for padding.
	zeropad := false
	if len(s) > 0 && s[0] == '0' {
		i := 0
		for i < len(s) && s[i] == '0' {
			i++
		}
		if i < len(s) && s[i] >= '1' && s[i] <= '9' {
			zeropad = true
			s = s[1:]
		}
	}
	if i := countDigits(s); i > 0 {
		w, err := strconv.Atoi(s[:i])
		if err != nil {
			return s, false
		}
		f.width = w
		s = s[i:]
	}
	if len(s) > 0 && (s[0] == ',' || s[0] == '_') {
		f.thousandsSep = s[:1]
		s = s[1:]
	}
	if len(s) > 0 && s[0] == '.' {
		if len(s) < 2 || !(s[1] == ',' || s[1] == '_' || isDigit(s[1])) {
			return s, false
		}
		s = s[1:]
		if i := countDigits(s); i > 0 {
			p, err := strconv.Atoi(s[:i])
			if err != nil {
				return s, false
			}
			f.precision = p
			s = s[i:]
		}
		if len(s) > 0 && (s[0] == ',' || s[0] == '_') {
			f.fracSep = s[:1]
			s = s[1:]
		}
	}
	if len(s) > 0 && strings.IndexByte("UDYZN", s[0]) >= 0 {
		switch s[0] {
		case 'U':
			f.rounding = RoundCeiling
		case 'D':
			f.rounding = RoundFloor
		case 'Y':
			f.rounding = RoundUp
		case 'Z':
			f.rounding = RoundDown
		case 'N':
			f.rounding = RoundNearest
		}
		f.hasRounding = true
		s = s[1:]
	}
	if len(s) > 0 && strings.IndexByte("aAbeEfFgG%", s[0]) >= 0 {
		f.typ = s[0]
		s = s[1:]
	}
	if zeropad {
		if !hasAlign {
			f.align = '='
		}
		if !hasFill {
			f.fillChar = '0'
		}
	}
	return s, true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func countDigits(s string) int {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return i
}

// calcPadding computes the left and right padding for the given alignment.
func calcPadding(nchars, width int, align byte) (int, int) {
	ntotal := nchars
	if width > ntotal {
		ntotal = width
	}
	switch align {
	case '>', '=':
		return ntotal - nchars, 0
	case '^':
		lpad := (ntotal - nchars) / 2
		return lpad, ntotal - nchars - lpad
	}
	return 0, ntotal - nchars
}

func formatFixedParts(s Mpf, dps int, rnd string) (string, string) {
	base := 10
	_, _, exponent := ToDigitsExp(s, 1, base)
	n := dps + exponent + 4
	if m := int(float64(s.BC) / Blog2_10); m > n {
		n = m
	}
	_, digits, exponent := ToDigitsExp(s, float64(n), base)
	origDps := dps
	dps += exponent + 1

	if dps < 0 {
		return "0", strings.Repeat("0", origDps)
	}
	digits, expAdd := RoundDigits(s.Sign, digits, dps, base, rnd, true)
	exponent += expAdd
	split := 1
	if exponent < 0 {
		digits = strings.Repeat("0", -exponent) + digits
	} else {
		split = exponent + 1
	}
	intPart := digits[:split]
	if origDps == 0 {
		return intPart, ""
	}
	return intPart, digits[split:]
}

func formatScientificParts(s Mpf, dps int, rnd string) (string, string, string) {
	base := 10
	dps += 1
	n := dps + 10
	if m := int(float64(s.BC)/Blog2_10) + 10; m > n {
		n = m
	}
	_, digits, exponent := ToDigitsExp(s, float64(n), base)
	digits, expAdd := RoundDigits(s.Sign, digits, dps, base, rnd, false)
	exponent += expAdd
	return digits[:1], digits[1:], "e" + signedInt(exponent, 3)
}

func formatHexadecimalParts(s Mpf, dps int, rnd string) (string, string, string) {
	prec := 4*dps + 1
	if dps < 0 {
		prec = bl(s.Man)
	}
	exponent := 0
	fracDigits := ""
	digits := "0"
	if s.Man.Sign() != 0 {
		s = MpfPos(s, prec, rnd)
		exponent = s.Exp + s.BC - 1
		man := new(big.Int).Or(s.Man, one1(s.BC+2))
		man = shl(man, 1+4*((s.BC+3)/4)-s.BC)
		fracDigits = man.Text(16)[1:]
		digits = "1"
	}
	if dps >= 0 {
		if len(fracDigits) > dps {
			fracDigits = fracDigits[:dps]
		}
		fracDigits += strings.Repeat("0", dps-len(fracDigits))
	} else {
		fracDigits = strings.TrimRight(fracDigits, "0")
	}
	return digits, fracDigits, "p" + signedInt(exponent, 1)
}

func formatBinaryParts(s Mpf, dps int, rnd string) (string, string, string) {
	prec := dps + 1
	if dps < 0 {
		prec = bl(s.Man)
	}
	s = MpfPos(s, prec, rnd)
	digits := s.Man.Text(2)
	if n := dps + 1 - len(digits); n > 0 {
		digits += strings.Repeat("0", n)
	}
	exponent := s.Exp
	if s.Man.Sign() != 0 {
		exponent += bl(s.Man) - 1
	}
	return digits[:1], digits[1:], "p" + signedInt(exponent, 1)
}

// fillSep inserts a separator every sepRange digits.
func fillSep(digits, sep, prev string, nmod, sepRange int) string {
	var parts []string
	for pos := nmod; pos < len(digits); pos += sepRange {
		end := pos + sepRange
		if end > len(digits) {
			end = len(digits)
		}
		parts = append(parts, digits[pos:end])
	}
	return prev + strings.Join(parts, sep)
}

// formatDigits renders a number according to a parsed format specification,
// returning the sign and the digits.
func formatDigits(num Mpf, f formatSpec, prec int, rnd string, prettyReprDps bool) (string, string) {
	capitalize := strings.IndexByte("AFGE", f.typ) >= 0
	fmtType := lowerByte(f.typ)

	percent := false
	if fmtType == '%' {
		percent = true
		fmtType = 'f'
		num = MpfMul(num, FromIntExact(100), prec, RoundNearest)
	}

	dps := f.precision
	intPart := ""
	exponent := ""
	stripLastZero := false
	stripZeros := false

	if f.hasRounding {
		rnd = f.rounding
	}

	if fmtType == 0 || fmtType == 'g' {
		if !f.alternate {
			stripZeros = true
			if fmtType == 'g' {
				stripLastZero = true
			}
		}
		if dps < 0 {
			if prettyReprDps {
				dps = ReprDps(prec)
			} else {
				dps = PrecToDps(prec)
			}
		}
		if dps == 0 {
			dps = 1
		}
		d := 53 / Blog2_10
		if float64(dps) > d {
			d = float64(dps)
		}
		_, tdigits, exp := ToDigitsExp(num, d, 10)
		if num.Man.Sign() != 0 {
			// The original passes the whole number here, which is always
			// truthy, so the digits round as for a negative value.
			_, expAdd := RoundDigits(1, tdigits, dps, 10, rnd, false)
			exp += expAdd
		}
		fix0 := 0
		if fmtType == 0 {
			fix0 = 1
		}
		if -4 <= exp && exp < dps-fix0 {
			dps = dps - exp - 1
			if dps < 0 {
				dps = 0
			}
		} else {
			fmtType = 'e'
			dps = dps - 1
			if dps < 0 {
				dps = 0
			}
		}
	}

	var fracPart string
	switch {
	case num.IsInf() || num.IsNinf() || num.IsNan():
		if num.IsNan() {
			fracPart = "nan"
		} else {
			fracPart = "inf"
		}
		if capitalize {
			fracPart = strings.ToUpper(fracPart)
		}
	case fmtType == 'e':
		intPart, fracPart, exponent = formatScientificParts(num, dps, rnd)
		if stripZeros {
			fracPart = strings.TrimRight(fracPart, "0")
		}
		if fracPart != "" || f.alternate {
			fracPart = "." + fracPart
		}
		if capitalize {
			exponent = strings.Replace(exponent, "e", "E", 1)
		}
	case fmtType == 'a':
		intPart, fracPart, exponent = formatHexadecimalParts(num, dps, rnd)
		if capitalize {
			intPart = "0X" + intPart
			fracPart = strings.ToUpper(fracPart)
			exponent = strings.Replace(exponent, "p", "P", 1)
		} else {
			intPart = "0x" + intPart
		}
		if fracPart != "" || f.alternate {
			fracPart = "." + fracPart
		}
	case fmtType == 'b':
		intPart, fracPart, exponent = formatBinaryParts(num, dps, rnd)
		if fracPart != "" || f.alternate {
			fracPart = "." + fracPart
		}
	default:
		intPart, fracPart = formatFixedParts(num, dps, rnd)
		if stripZeros {
			fracPart = strings.TrimRight(fracPart, "0")
		}
		if fracPart == "" && fmtType == 0 {
			fracPart = "0"
		}
		if fracPart != "" || f.alternate || (dps != 0 && !stripLastZero) {
			fracPart = "." + fracPart
		}
	}

	sepRange := 3
	if f.fracSep != "" && fracPart != "" {
		fracPart = fillSep(fracPart, f.fracSep, fracPart[:1], 1, sepRange)
	}
	digits := fracPart + exponent

	sign := ""
	if num.Sign != 0 {
		sign = "-"
	}
	if sign != "-" && f.sign != '-' {
		sign = string(f.sign)
	}
	if fmtType == 'f' && f.noNeg0 {
		if intPart == "0" && onlyZeroChars(digits) {
			if f.sign == '-' {
				sign = ""
			} else {
				sign = string(f.sign)
			}
		}
	}
	if percent {
		digits += "%"
	}

	sep := f.thousandsSep
	width := f.width
	minLeading := width - len(digits) - len(sign)
	if intPart != "" && fmtType != 'a' && fmtType != 'b' &&
		f.fillChar == '0' && f.align == '=' && minLeading > len(intPart) {
		n := minLeading
		if sep != "" {
			n = sepRange*minLeading/(sepRange+1) + 1
		}
		intPart = zfill(intPart, n)
	}

	split := len(intPart)
	if sep != "" && split > sepRange {
		nmod := split % sepRange
		prev := ""
		if nmod != 0 {
			prev = intPart[:nmod] + sep
		}
		intPart = fillSep(intPart, sep, prev, nmod, sepRange)
	}
	return sign, intPart + digits
}

// onlyZeroChars reports whether a digit group holds nothing but zeros and
// separators.
func onlyZeroChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if strings.IndexByte("0._,", s[i]) < 0 {
			return false
		}
	}
	return true
}

// zfill is Python's str.zfill.
func zfill(s string, width int) string {
	if len(s) >= width {
		return s
	}
	neg := strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+")
	if neg {
		return s[:1] + strings.Repeat("0", width-len(s)) + s[1:]
	}
	return strings.Repeat("0", width-len(s)) + s
}

// FormatMpf formats a raw mpf according to a format specification.
func FormatMpf(num Mpf, spec string, prec int, rnd string, prettyReprDps bool) string {
	f := readFormatSpec(spec)
	sign, digits := formatDigits(num, f, prec, rnd, prettyReprDps)
	nchars := len(digits) + len(sign)
	lpad, rpad := calcPadding(nchars, f.width, f.align)
	fill := string(f.fillChar)
	if f.align == '=' {
		return sign + strings.Repeat(fill, lpad) + digits + strings.Repeat(fill, rpad)
	}
	return strings.Repeat(fill, lpad) + sign + digits + strings.Repeat(fill, rpad)
}

// FormatMpc formats a raw complex value according to a format specification.
func FormatMpc(num Mpc, spec string, prec int, rnd string, prettyReprDps bool) string {
	f := readFormatSpec(spec)
	if f.fillChar == '0' {
		pyerr.Value("Zero padding is not allowed in complex format specifier.")
	}
	if f.align == '=' {
		pyerr.Value("'=' alignment flag is not allowed in complex format specifier.")
	}
	if f.typ == '%' {
		pyerr.Value("'%' formatting type is not allowed in complex format specifier.")
	}
	fmtType := lowerByte(f.typ)
	if fmtType == 0 {
		f.typ = 'g'
	}
	signRe, digitsRe := formatDigits(num.Re, f, prec, rnd, prettyReprDps)
	fmtSign := f.sign
	f.sign = '+'
	signIm, digitsIm := formatDigits(num.Im, f, prec, rnd, prettyReprDps)
	digitsIm += "j"

	if fmtType == 0 {
		if num.Re.Eq(FZero) {
			signRe = ""
			digitsRe = ""
			if signIm == "+" {
				if fmtSign == ' ' || fmtSign == '+' {
					signIm = string(fmtSign)
				} else {
					signIm = ""
				}
			}
		} else {
			signRe = "(" + signRe
			digitsIm += ")"
		}
	}

	nchars := len(signRe) + len(digitsRe) + len(signIm) + len(digitsIm)
	lpad, rpad := calcPadding(nchars, f.width, f.align)
	fill := string(f.fillChar)
	return strings.Repeat(fill, lpad) + signRe + digitsRe + signIm + digitsIm +
		strings.Repeat(fill, rpad)
}
