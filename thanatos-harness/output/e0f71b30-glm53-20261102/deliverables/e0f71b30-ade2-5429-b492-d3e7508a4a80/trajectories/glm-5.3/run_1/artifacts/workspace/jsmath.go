package jsonata

import (
	"math"
	"math/rand"
)

// isNaN reports whether a number is NaN, as JavaScript's Number.isNaN does.
func isNaN(f float64) bool { return f != f }

// isInf reports whether a number is Infinity or -Infinity.
func isInf(f float64) bool { return math.IsInf(f, 0) }

// nextRandom returns a pseudo random number in [0, 1), the way the reference
// implementation uses Math.random. The results of the functions that depend on
// it ($random and $shuffle) are not reproducible.
func nextRandom() float64 {
	return rand.Float64()
}
