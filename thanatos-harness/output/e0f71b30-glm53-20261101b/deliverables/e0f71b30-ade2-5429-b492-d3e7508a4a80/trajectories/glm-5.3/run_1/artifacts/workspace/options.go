package jsonata

import (
	"math"
	"math/rand"
	"regexp"
	"strings"
)

// Options controls an evaluation, mirroring the options of the reference
// implementation's jsonata function.
type Options struct {
	// Recover compiles in recovery mode: syntax errors are recorded rather
	// than thrown.
	Recover bool
	// RegexEngine is not used: the standard library's regular expressions
	// provide the engine.
	// MaxDepth limits the depth of evaluation.
	MaxDepth *int
	// Sequence limits the size of a sequence created by the range operator or
	// by $append.
	Sequence *int
}

// randomFloat returns a pseudo random number in the range [0, 1), which is what
// the $random function returns.
func randomFloat() float64 {
	return rand.Float64()
}

// randomInt returns a pseudo random integer in the range [0, n).
func randomInt(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.Intn(n)
}

// regexpDecimal is the pattern of the decimal numbers that $number accepts.
var regexpDecimal = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([Ee][-+]?[0-9]+)?$`)

// isFiniteNumber reports whether a value is a finite number.
func isFiniteNumber(v Value) bool {
	n, ok := v.(float64)
	return ok && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// jsonStringify serialises a value the way the $string function does.
func jsonStringify(v Value, space int, replacer Replacer) (Value, *Error) {
	text, ok, err := Stringify(v, space, replacer)
	if err != nil {
		return nil, newError("S0102").withMessage(err.Error())
	}
	if !ok {
		return nil, nil
	}
	return text, nil
}

// stringHasGroup reports whether a pattern contains a capture group.
func stringHasGroup(pattern string) bool {
	return strings.Contains(pattern, "(")
}
