package markdown2

import (
	crand "crypto/rand"
	"math/rand"
)

// readRandom fills b with cryptographically secure random bytes.
func readRandom(b []byte) (int, error) {
	return crand.Read(b)
}

// randFloat returns a pseudo-random float in [0, 1), mirroring Python's
// random.random() as used when obfuscating e-mail addresses.
var globalRand = rand.New(rand.NewSource(rand.Int63()))

func randFloat() float64 { return globalRand.Float64() }
