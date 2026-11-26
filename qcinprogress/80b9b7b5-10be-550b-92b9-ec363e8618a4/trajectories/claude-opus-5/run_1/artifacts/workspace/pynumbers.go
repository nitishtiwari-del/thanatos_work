package yaml

import (
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

// The number parsers of Python, with CPython 3.12's exceptions.

// pyInt is int(text, base).
func pyInt(text string, base int) *big.Int {
	digits, ok := intDigits(pyRunes(text), base)
	if !ok {
		raise(valueError("invalid literal for int() with base %d: %s", base, reprStr(text)))
	}
	if base == 10 && len(strings.TrimLeft(digits, "-")) > maxStrDigits {
		raise(valueError("Exceeds the limit (%d digits) for integer string conversion: value has %d digits; use sys.set_int_max_str_digits() to increase the limit",
			maxStrDigits, len(strings.TrimLeft(digits, "-"))))
	}
	value, parsed := new(big.Int).SetString(digits, base)
	if !parsed {
		raise(valueError("invalid literal for int() with base %d: %s", base, reprStr(text)))
	}
	return value
}

// intDigits validates the literal Python accepts for the base and returns the
// digits, with the sign kept and the underscores dropped.
func intDigits(rs []rune, base int) (string, bool) {
	rs = trimPySpace(rs)
	if len(rs) == 0 {
		return "", false
	}
	var b strings.Builder
	i := 0
	if rs[i] == '+' || rs[i] == '-' {
		if rs[i] == '-' {
			b.WriteByte('-')
		}
		i++
	}
	if prefix, ok := basePrefixes[base]; ok && len(rs)-i >= 2 &&
		rs[i] == '0' && (rs[i+1] == prefix || rs[i+1] == unicode.ToUpper(prefix)) {
		i += 2
	}
	digits := 0
	lastUnderscore := true
	for ; i < len(rs); i++ {
		ch := rs[i]
		if ch == '_' {
			if lastUnderscore {
				return "", false
			}
			lastUnderscore = true
			continue
		}
		if digitValue(ch) < 0 || digitValue(ch) >= base {
			return "", false
		}
		lastUnderscore = false
		digits++
		b.WriteRune(ch)
	}
	if digits == 0 || lastUnderscore {
		return "", false
	}
	return b.String(), true
}

var basePrefixes = map[int]rune{2: 'b', 8: 'o', 16: 'x'}

func digitValue(ch rune) int {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0')
	case ch >= 'a' && ch <= 'z':
		return int(ch-'a') + 10
	case ch >= 'A' && ch <= 'Z':
		return int(ch-'A') + 10
	}
	return -1
}

func trimPySpace(rs []rune) []rune {
	start, end := 0, len(rs)
	for start < end && unicode.IsSpace(rs[start]) {
		start++
	}
	for end > start && unicode.IsSpace(rs[end-1]) {
		end--
	}
	return rs[start:end]
}

// pyFloat is float(text).
func pyFloat(text string) float64 {
	clean, ok := floatLiteral(trimPySpace(pyRunes(text)), true)
	if !ok {
		raise(valueError("could not convert string to float: %s", reprStr(text)))
	}
	return parseCleanFloat(clean)
}

func parseCleanFloat(clean string) float64 {
	value, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		numErr, isNumErr := err.(*strconv.NumError)
		if !isNumErr || numErr.Err != strconv.ErrRange {
			// Every literal floatLiteral accepts parses; a range error is the
			// infinity or the zero Python itself returns.
			raise(valueError("could not convert string to float: %s", reprStr(clean)))
		}
	}
	return value
}

// floatLiteral validates the literal Python's float() accepts and returns it
// without its underscores. Underscores are allowed only where Python allows
// them, which complex() does not.
func floatLiteral(rs []rune, allowUnderscore bool) (string, bool) {
	var b strings.Builder
	i := 0
	if i < len(rs) && (rs[i] == '+' || rs[i] == '-') {
		b.WriteRune(rs[i])
		i++
	}
	rest := strings.ToLower(pyString(rs[i:]))
	switch rest {
	case "inf", "infinity":
		b.WriteString("Inf")
		return b.String(), true
	case "nan":
		b.WriteString("NaN")
		return b.String(), true
	}
	digits := func() int {
		count := 0
		lastUnderscore := true
		for i < len(rs) {
			ch := rs[i]
			if ch == '_' {
				if !allowUnderscore || lastUnderscore {
					return -1
				}
				lastUnderscore = true
				i++
				continue
			}
			if ch < '0' || ch > '9' {
				break
			}
			lastUnderscore = false
			b.WriteRune(ch)
			count++
			i++
		}
		if lastUnderscore && count > 0 {
			return -1
		}
		return count
	}
	whole := digits()
	if whole < 0 {
		return "", false
	}
	fraction := 0
	if i < len(rs) && rs[i] == '.' {
		b.WriteByte('.')
		i++
		fraction = digits()
		if fraction < 0 {
			return "", false
		}
	}
	if whole == 0 && fraction == 0 {
		return "", false
	}
	if i < len(rs) && (rs[i] == 'e' || rs[i] == 'E') {
		b.WriteByte('e')
		i++
		if i < len(rs) && (rs[i] == '+' || rs[i] == '-') {
			b.WriteRune(rs[i])
			i++
		}
		if exponent := digits(); exponent <= 0 {
			return "", false
		}
	}
	if i != len(rs) {
		return "", false
	}
	return b.String(), true
}

// pyComplex is complex(text).
func pyComplex(text string) *Complex {
	value, ok := parseComplex(pyRunes(text))
	if !ok {
		raise(valueError("complex() arg is a malformed string"))
	}
	return value
}

func parseComplex(rs []rune) (*Complex, bool) {
	rs = trimPySpace(rs)
	if len(rs) >= 2 && rs[0] == '(' && rs[len(rs)-1] == ')' {
		rs = trimPySpace(rs[1 : len(rs)-1])
	}
	if len(rs) == 0 {
		return nil, false
	}
	if len(rs) == 1 && (rs[0] == 'j' || rs[0] == 'J') {
		// The form Python keeps for backwards compatibility.
		return &Complex{Imag: 1}, true
	}
	first, rest, ok := complexNumber(rs)
	if !ok {
		return nil, false
	}
	if len(rest) == 0 {
		return &Complex{Real: first.value}, true
	}
	if len(rest) == 1 && (rest[0] == 'j' || rest[0] == 'J') {
		return &Complex{Imag: first.value}, true
	}
	if rest[0] != '+' && rest[0] != '-' {
		return nil, false
	}
	second, tail, ok := complexNumber(rest)
	if !ok || len(tail) != 1 || (tail[0] != 'j' && tail[0] != 'J') {
		return nil, false
	}
	return &Complex{Real: first.value, Imag: second.value}, true
}

// complexPart is one number of a complex literal; a bare sign stands for 1.
type complexPart struct{ value float64 }

// complexNumber reads the longest float literal at the head of rs and returns
// the rest. A lone sign is the implicit 1 of "1+j".
func complexNumber(rs []rune) (complexPart, []rune, bool) {
	end := len(rs)
	for end > 0 {
		if clean, ok := floatLiteral(rs[:end], false); ok {
			return complexPart{value: parseCleanFloat(clean)}, rs[end:], true
		}
		end--
	}
	if len(rs) > 0 && (rs[0] == '+' || rs[0] == '-') {
		sign := 1.0
		if rs[0] == '-' {
			sign = -1
		}
		return complexPart{value: sign}, rs[1:], true
	}
	return complexPart{}, nil, false
}
