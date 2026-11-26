package markdown2

import (
	"crypto/sha256"
	"encoding/hex"
)

// Version information, mirroring the original module's __version__.
const (
	VersionString = "2.5.6"
	VersionInfo0  = 2
	VersionInfo1  = 5
	VersionInfo2  = 6
)

// secretSalt is the per-process salt used to build the placeholders that
// protect escaped characters and hashed HTML. Like the original, the salt is
// random per process; the placeholders never survive into the final output.
var secretSalt = randomSalt()

func randomSalt() []byte {
	b := make([]byte, 16)
	if _, err := readRandom(b); err != nil {
		for i := range b {
			b[i] = byte(i * 7)
		}
	}
	return b
}

// hashText mirrors the original _hash_text.
func hashText(s string) string {
	h := sha256.New()
	h.Write(secretSalt)
	h.Write([]byte(s))
	digest := hex.EncodeToString(h.Sum(nil))
	return "md5-" + digest[32:]
}

// gEscapeTable holds the hash values for the characters that markdown
// escapes.
var gEscapeTable = func() *orderedMap {
	m := newOrderedMap()
	for _, ch := range "\\`*_{}[]()>#+-.!" {
		m.Set(string(ch), hashText(string(ch)))
	}
	return m
}()
