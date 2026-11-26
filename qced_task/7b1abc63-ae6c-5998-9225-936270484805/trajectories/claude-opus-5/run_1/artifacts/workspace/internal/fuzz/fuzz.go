// Package fuzz generates the random `.gitignore` patterns the property tests
// of the lexer and the glob compiler are run over.
package fuzz

import (
	"math/rand"
	"strings"
)

// literals are the characters a literal component of a pattern is built from.
const literals = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-"

// components are the fixed components a pattern can be built from, alongside a
// literal one.
var components = []string{"*", "**", "?", "[abc]", "[0-9]", `\!`, `\#`, `\ `, `\\`}

// Pattern generates one random `.gitignore` pattern.
//
// A pattern is one to nine components long, where each component is either a
// run of literal characters or one of the fixed components, and may be
// prefixed with a comment marker, a negation or a separator, and suffixed with
// a separator.
func Pattern(rng *rand.Rand) string {
	var pattern strings.Builder

	for i, parts := 0, 1+rng.Intn(9); i < parts; i++ {
		choice := rng.Intn(len(components) + 1)
		if choice == len(components) {
			for j, length := 0, 1+rng.Intn(49); j < length; j++ {
				pattern.WriteByte(literals[rng.Intn(len(literals))])
			}

			continue
		}

		pattern.WriteString(components[choice])
	}

	text := pattern.String()
	switch rng.Intn(7) {
	case 0:
		text = "# " + text
	case 1:
		text = "!" + text
	case 2:
		text = "/" + text
	}

	if rng.Intn(2) == 0 {
		text += "/"
	}

	return text
}
