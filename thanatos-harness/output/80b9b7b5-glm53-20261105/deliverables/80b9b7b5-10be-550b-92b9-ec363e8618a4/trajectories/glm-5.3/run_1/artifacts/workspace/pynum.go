package yaml

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

const intMaxStrDigits = 4300

// intStrLimitError is the exception int() and str() raise on an integer with
// more than 4300 decimal digits.
func intStrLimitError() *PyError {
	return &PyError{
		Class: "ValueError",
		Msg: "Exceeds the limit (4300 digits) for integer string conversion; " +
			"use sys.set_int_max_str_digits() to raise the limit",
	}
}

// pyIntStr is str(int): the decimal form, or the limit exception.
func pyIntStr(x *big.Int) (string, error) {
	neg := x.Sign() < 0
	digits := len(x.Text(10))
	if neg {
		digits--
	}
	if digits > intMaxStrDigits {
		return "", intStrLimitError()
	}
	return x.Text(10), nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	}
	return -1
}

// pyIntFromString is int(s, base) with CPython's rules and message.
func pyIntFromString(s string, base int) (*big.Int, error) {
	start := 0
	for start < len(s) && isPySpace(rune(s[start])) {
		start++
	}
	i := start
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	// A prefix is optional for the base it matches; a lone '0' is octal.
	b := base
	hadPrefix := false
	if i < len(s) && s[i] == '0' && i+1 < len(s) {
		c := s[i+1]
		switch {
		case (c == 'x' || c == 'X') && base == 16:
			i += 2
			b = 16
			hadPrefix = true
		case (c == 'o' || c == 'O') && base == 8:
			i += 2
			b = 8
			hadPrefix = true
		case (c == 'b' || c == 'B') && base == 2:
			i += 2
			b = 2
			hadPrefix = true
		}
	} else if i < len(s) && s[i] == '0' && base == 8 {
		// A leading zero of an octal number.
		b = 8
	}
	digitsStart := i
	ndigits := 0
	lastUnderscore := false
	underscoreOk := false
	result := new(big.Int)
	anyDigit := false
	for i < len(s) {
		c := s[i]
		if c == '_' {
			if !underscoreOk || lastUnderscore {
				return nil, invalidIntLiteral(s, base)
			}
			lastUnderscore = true
			underscoreOk = false
			i++
			continue
		}
		v := digitValue(c)
		if v < 0 || v >= b {
			break
		}
		result.Mul(result, big.NewInt(int64(b)))
		result.Add(result, big.NewInt(int64(v)))
		anyDigit = true
		ndigits++
		lastUnderscore = false
		underscoreOk = true
		i++
	}
	_ = digitsStart
	_ = hadPrefix
	if !anyDigit {
		return nil, invalidIntLiteral(s, base)
	}
	// Only whitespace may follow the number.
	for i < len(s) {
		if !isPySpace(rune(s[i])) {
			return nil, invalidIntLiteral(s, base)
		}
		i++
	}
	if ndigits > intMaxStrDigits {
		return nil, intStrLimitError()
	}
	if neg {
		result.Neg(result)
	}
	return result, nil
}

func invalidIntLiteral(s string, base int) *PyError {
	r := pyRepr(s)
	return &PyError{Class: "ValueError", Msg: "invalid literal for int() with base " +
		strconv.Itoa(base) + ": " + r}
}

func isPySpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

// pyFloatFromString is float(s) with CPython's rules and message.
func pyFloatFromString(s string) (float64, error) {
	i := 0
	for i < len(s) && isPySpace(rune(s[i])) {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	rest := s[i:]
	lower := strings.ToLower(rest)
	var value float64
	known := false
	switch {
	case strings.HasPrefix(lower, "infinity"):
		value = math.Inf(1)
		known = true
		rest = rest[8:]
	case strings.HasPrefix(lower, "inf"):
		value = math.Inf(1)
		known = true
		rest = rest[3:]
	case strings.HasPrefix(lower, "nan"):
		value = math.NaN()
		known = true
		rest = rest[3:]
		if len(rest) > 0 && rest[0] == '(' {
			j := 1
			for j < len(rest) && isDigit(rest[j]) {
				j++
			}
			if j < len(rest) && rest[j] == ')' {
				rest = rest[j+1:]
			}
		}
	default:
		v, n := parseDecimal(rest)
		if n == 0 {
			return 0, invalidFloatLiteral(s)
		}
		value = v
		rest = rest[n:]
	}
	for j := 0; j < len(rest); j++ {
		if !isPySpace(rune(rest[j])) {
			return 0, invalidFloatLiteral(s)
		}
	}
	if known && math.IsNaN(value) {
		return value, nil
	}
	if neg {
		value = -value
	}
	return value, nil
}

func invalidFloatLiteral(s string) *PyError {
	r := pyRepr(s)
	return &PyError{Class: "ValueError", Msg: "could not convert string to float: " + r}
}

// parseDecimal returns the value of the decimal number at the start of s and
// how many bytes it takes, 0 when there is no number. Underscores are allowed
// between digits.
func parseDecimal(s string) (float64, int) {
	j := 0
	var intPart []byte
	var fracPart []byte
	var expPart []byte
	for j < len(s) {
		c := s[j]
		if c == '_' {
			if j == 0 || !isDigit(s[j-1]) || j+1 >= len(s) || !isDigit(s[j+1]) {
				return 0, 0
			}
			j++
			continue
		}
		if !isDigit(c) {
			break
		}
		intPart = append(intPart, c)
		j++
	}
	if j < len(s) && s[j] == '.' {
		j++
		for j < len(s) {
			c := s[j]
			if c == '_' {
				if !isDigit(s[j-1]) || j+1 >= len(s) || !isDigit(s[j+1]) {
					return 0, 0
				}
				j++
				continue
			}
			if !isDigit(c) {
				break
			}
			fracPart = append(fracPart, c)
			j++
		}
	}
	if len(intPart) == 0 && len(fracPart) == 0 {
		return 0, 0
	}
	if j < len(s) && (s[j] == 'e' || s[j] == 'E') {
		k := j + 1
		if k < len(s) && (s[k] == '+' || s[k] == '-') {
			expPart = append(expPart, s[k])
			k++
		}
		expDigits := 0
		for k < len(s) {
			c := s[k]
			if c == '_' {
				if !isDigit(s[k-1]) || k+1 >= len(s) || !isDigit(s[k+1]) {
					break
				}
				k++
				continue
			}
			if !isDigit(c) {
				break
			}
			expPart = append(expPart, c)
			expDigits++
			k++
		}
		if expDigits > 0 {
			j = k
		} else {
			expPart = nil
		}
	}
	if len(intPart) == 0 {
		intPart = append(intPart, '0')
	}
	lit := string(intPart)
	if len(fracPart) > 0 {
		lit += "." + string(fracPart)
	}
	if len(expPart) > 0 {
		lit += "e" + string(expPart)
	}
	v, err := strconv.ParseFloat(lit, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v, j
		}
		return math.NaN(), j
	}
	return v, j
}

func containsDotOnlyZero(s string, j int) bool { return false }

// pyComplexFromString is complex(s) with CPython's rules and message.
func pyComplexFromString(s string) (*Complex, error) {
	n := len(s)
	i := 0
	skipSpace := func() {
		for i < n && isPySpace(rune(s[i])) {
			i++
		}
	}
	skipSpace()
	if i < n && s[i] == '(' {
		i++
		skipSpace()
	}
	if i >= n {
		return nil, malformedComplex()
	}
	// first component
	v, sign, isImag, ok := parseComplexPart(s, &i, skipSpace)
	if !ok {
		return nil, malformedComplex()
	}
	if isImag {
		if !parseComplexTail(s, &i, n) {
			return nil, malformedComplex()
		}
		return &Complex{Imag: sign * v}, nil
	}
	real := sign * v
	skipSpace()
	if i < n && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		} else {
			sign = 1
		}
		i++
		skipSpace()
		if i < n && (s[i] == 'j' || s[i] == 'J') {
			v = 1
			i++
		} else {
			v2, _, ok2 := parseComplexNumber(s, &i)
			if !ok2 || i >= n || (s[i] != 'j' && s[i] != 'J') {
				return nil, malformedComplex()
			}
			v = v2
			i++
		}
		if !parseComplexTail(s, &i, n) {
			return nil, malformedComplex()
		}
		return &Complex{Real: real, Imag: sign * v}, nil
	}
	if !parseComplexTail(s, &i, n) {
		return nil, malformedComplex()
	}
	return &Complex{Real: real}, nil
}

func parseComplexTail(s string, i *int, n int) bool {
	skip := func() {
		for *i < n && isPySpace(rune(s[*i])) {
			*i++
		}
	}
	skip()
	if *i < n && s[*i] == ')' {
		*i++
		skip()
	}
	return *i == n
}

// parseComplexPart reads the optional sign, the number and the imaginary
// indicator of one component.
func parseComplexPart(s string, i *int, skipSpace func()) (float64, float64, bool, bool) {
	sign := 1.0
	if *i < len(s) && (s[*i] == '+' || s[*i] == '-') {
		if s[*i] == '-' {
			sign = -1
		}
		*i++
		skipSpace()
	}
	if *i < len(s) && (s[*i] == 'j' || s[*i] == 'J') {
		*i++
		return 1, sign, true, true
	}
	v, sn, ok := parseComplexNumber(s, i)
	if !ok {
		return 0, 0, false, false
	}
	if *i < len(s) && (s[*i] == 'j' || s[*i] == 'J') {
		*i++
		return v, sign * sn, true, true
	}
	return v, sign * sn, false, true
}

// parseComplexNumber reads inf, infinity, nan or a decimal number.
func parseComplexNumber(s string, i *int) (float64, float64, bool) {
	rest := s[*i:]
	lower := strings.ToLower(rest)
	switch {
	case strings.HasPrefix(lower, "infinity"):
		*i += 8
		return math.Inf(1), 1, true
	case strings.HasPrefix(lower, "inf"):
		*i += 3
		return math.Inf(1), 1, true
	case strings.HasPrefix(lower, "nan"):
		*i += 3
		return math.NaN(), 1, true
	}
	v, n := parseDecimal(rest)
	if n == 0 {
		return 0, 0, false
	}
	*i += n
	return v, 1, true
}

func malformedComplex() *PyError {
	return &PyError{Class: "ValueError", Msg: "complex() arg is a malformed string"}
}

// pyFloatRepr is repr(float).
func pyFloatRepr(f float64) string {
	if math.IsNaN(f) {
		return "nan"
	}
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	digits, decpt := shortestDigits(f)
	sign := ""
	if math.Signbit(f) {
		sign = "-"
	}
	if decpt <= -4 || decpt > 16 {
		// Exponential form.
		s := sign + string(digits[0])
		if len(digits) > 1 {
			s += "." + digits[1:]
		}
		exp := decpt - 1
		es := "+"
		if exp < 0 {
			es = "-"
			exp = -exp
		}
		return s + "e" + es + pad2(exp)
	}
	if decpt <= 0 {
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	}
	if decpt >= len(digits) {
		return sign + digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	}
	return sign + digits[:decpt] + "." + digits[decpt:]
}

func pad2(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

// shortestDigits returns the shortest decimal digits of a float and the
// position of the decimal point in them, without the sign.
func shortestDigits(f float64) (string, int) {
	s := strconv.FormatFloat(f, 'e', -1, 64)
	s = strings.TrimPrefix(s, "-")
	mant := s[:strings.IndexByte(s, 'e')]
	exp, _ := strconv.Atoi(s[strings.IndexByte(s, 'e')+1:])
	digits := strings.Replace(mant, ".", "", 1)
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		digits = "0"
	}
	return digits, exp + 1
}

// Ordering of Python values, used by sorted() for mapping keys.

const (
	pyLessYes = -1
	pyLessNo  = 1
	pyLessErr = 0
)

// pyLess is a < b: -1 for yes, 1 for no, 0 when the values are not comparable.
func pyLess(a, b any) int {
	// Numeric types compare with each other, booleans as integers.
	an, aok := pyNumeric(a)
	bn, bok := pyNumeric(b)
	if aok && bok {
		return bigLess(an, bn)
	}
	switch x := a.(type) {
	case string:
		if y, ok := b.(string); ok {
			if x < y {
				return pyLessYes
			}
			return pyLessNo
		}
	case []byte:
		if y, ok := b.([]byte); ok {
			if string(x) < string(y) {
				return pyLessYes
			}
			return pyLessNo
		}
	case *Tuple:
		if y, ok := b.(*Tuple); ok {
			return tupleLess(x, y)
		}
	case *Date:
		if y, ok := b.(*Date); ok {
			if dateOrdinal(x.Year, x.Month, x.Day) < dateOrdinal(y.Year, y.Month, y.Day) {
				return pyLessYes
			}
			return pyLessNo
		}
		if _, ok := b.(*DateTime); ok {
			return pyLessErr
		}
	case *DateTime:
		if y, ok := b.(*DateTime); ok {
			if (x.TZ == nil) != (y.TZ == nil) {
				return pyLessErr
			}
			if dtMicros(x) < dtMicros(y) {
				return pyLessYes
			}
			return pyLessNo
		}
		if _, ok := b.(*Date); ok {
			return pyLessErr
		}
	}
	return pyLessErr
}

// dateOrdinal is a date's proleptic Gregorian ordinal, as date.toordinal().
func dateOrdinal(year, month, day int) int64 {
	return daysBeforeYear(year) + dayOfYear(year, month, day)
}

// dtMicros is a datetime's instant in microseconds from year 1, adjusted to UTC
// for an aware one.
func dtMicros(dt *DateTime) int64 {
	m := int64(dt.Microsecond) + int64(dt.Second)*1e6 + int64(dt.Minute)*60e6 +
		int64(dt.Hour)*3600e6 + (dateOrdinal(dt.Year, dt.Month, dt.Day)-1)*86400e6
	if dt.TZ != nil {
		m -= dt.TZ.OffsetMicroseconds
	}
	return m
}

// daysBeforeYear counts the days from 1-1-1 to the start of the year.
func daysBeforeYear(year int) int64 {
	y := int64(year) - 1
	return y*365 + y/4 - y/100 + y/400
}

// dayOfYear is the day of the year, 1-based, of a date whose fields are valid.
func dayOfYear(year, month, day int) int64 {
	var total int64
	for m := 1; m < month; m++ {
		total += int64(daysInMonth(year, m))
	}
	return total + int64(day)
}

func tupleLess(a, b *Tuple) int {
	for i := 0; i < len(a.Items) && i < len(b.Items); i++ {
		c := pyLess(a.Items[i], b.Items[i])
		if c == pyLessErr {
			return pyLessErr
		}
		if c != 0 && pyEqual(a.Items[i], b.Items[i]) == false {
			return c
		}
	}
	if len(a.Items) != len(b.Items) {
		if len(a.Items) < len(b.Items) {
			return pyLessYes
		}
		return pyLessNo
	}
	return pyLessNo
}

// pyNumeric is the value as a fraction, with a flag for numbers.
func pyNumeric(v any) (*big.Rat, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return new(big.Rat).SetInt64(1), true
		}
		return new(big.Rat).SetInt64(0), true
	case *big.Int:
		return new(big.Rat).SetInt(x), true
	case float64:
		if math.IsNaN(x) {
			return nil, false
		}
		r := new(big.Rat)
		if math.IsInf(x, 0) {
			return nil, false
		}
		r.SetFloat64(x)
		return r, true
	}
	return nil, false
}

func bigLess(a, b *big.Rat) int {
	c := a.Cmp(b)
	if c < 0 {
		return pyLessYes
	}
	if c > 0 {
		return pyLessNo
	}
	return pyLessNo
}

// pyEqual is a == b for the values sorted() compares.
func pyEqual(a, b any) bool {
	ca, erra := canonicalKey(a)
	cb, errb := canonicalKey(b)
	if erra != nil || errb != nil {
		return false
	}
	return ca == cb
}
