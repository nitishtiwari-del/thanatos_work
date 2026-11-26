package sanitize

import (
	"os"
	"strconv"
)

// fuzzSeed is the seed the stochastic tests use.  The original read it from the
// junit.seed system property, falling back to the clock when it was unset, and
// printed the seed of any failure so that it could be replayed; Go has no
// system properties, so the seed comes from the SANITIZE_TEST_SEED environment
// variable and defaults to a fixed value, which makes the stochastic tests
// reproducible from one run to the next and keeps them offline.
func fuzzSeed() int64 {
	seedStr, ok := os.LookupEnv("SANITIZE_TEST_SEED")
	if !ok {
		return 0xC0FFEE
	}
	seed, err := strconv.ParseInt(seedStr, 10, 64)
	if err != nil {
		panic("SANITIZE_TEST_SEED must be a 64-bit integer, not `" + seedStr + "`")
	}
	return seed
}

// fuzzRnd returns a fresh generator for the fuzz seed, which the original gave
// each test method of a FuzzyTestCase its own generator of.
func fuzzRnd() *jRandom {
	return newJRandom(fuzzSeed())
}

// fuzzMessage reports a test's own context with the seed, as the original's
// FuzzyTestCase did so that a failure could be replayed.
func fuzzMessage(context string) string {
	return context + ", seed=" + strconv.FormatInt(fuzzSeed(), 10)
}
