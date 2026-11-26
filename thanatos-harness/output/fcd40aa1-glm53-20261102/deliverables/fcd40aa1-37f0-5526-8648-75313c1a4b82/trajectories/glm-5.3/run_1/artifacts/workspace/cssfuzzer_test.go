// Copyright (c) 2013, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strings"
	"testing"
	"time"
)

// cssFuzzSeed is the seed the fuzzer's generator uses.  The original seeds from
// the clock and reports the seed with any failure; this port seeds from the
// clock too, and reports it the same way, so a failure can be repeated by
// setting the seed here.
var cssFuzzSeed = time.Now().UnixNano()

// cssFuzzTokenParts are the parts the fuzzer composes its inputs from.
var cssFuzzTokenParts = []string{
	"'", "\"", "<!--", "-->", "/*", "*/", "***", "//", "\r", "\n",
	"<", ">", "/", ",", ";", ":", "(", "url", "Url", ")", "[", "]", "{", "}",
	"\\", "\\a", "\\d", "\\0", " ", "\t", "42", ".", "ex", "auto", "foo", "BAr",
	"important", "!", "\ufeff", "\u0000", "\u00a0", "\ufffd", "\U00010402",
	"\u007f", "\u000c", "CDATA", "style",
}

var cssFuzzFrequentTokenParts = []string{
	"*/", " ", "\t", "\r", "\n",
}

var cssFuzzDisallowedInOutput = []string{
	"</style", "<![CDATA[", "]]>", "\r", "\n",
}

// TestCssFuzzerBracketPairingMatchesAStackWalk: the lexer pairs brackets as a
// plain stack walk does: a close bracket with a partner closes everything opened
// after that partner, one without is dropped, and whatever is still open at the
// end is closed.  The lexer keeps a count of open brackets per kind so that it
// can drop an orphan without walking, so compare the two on random bracket
// soup, function openers included.  A count that fell behind the stack would
// drop a close that has a partner, and show up here.
func TestCssFuzzerBracketPairingMatchesAStackWalk(t *testing.T) {
	parts := []string{"(", ")", "[", "]", "{", "}", "f(", " ", "x"}
	rnd := newJavaRandom(cssFuzzSeed)
	for run := 0; run < 1<<14; run++ {
		var sb strings.Builder
		for j := rnd.nextInt(48); j > 0; j-- {
			sb.WriteString(parts[rnd.nextInt(len(parts))])
		}
		css := sb.String()
		if got, want := cssFuzzerBracketsOnly(cssLex(css).normalizedCss),
			cssFuzzerBracketsAfterAStackWalk(css); got != want {
			t.Fatalf("seed=%d, css=`%s`: brackets = %q, want %q",
				cssFuzzSeed, css, got, want)
		}
	}
}

// cssFuzzerBracketsOnly strips everything but the brackets from s.
func cssFuzzerBracketsOnly(s string) string {
	var sb strings.Builder
	for _, ch := range s {
		if strings.ContainsRune("()[]{}", ch) {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

// cssFuzzerBracketsAfterAStackWalk walks the brackets of s the way a plain stack
// would: a close bracket with a partner closes everything opened after it, one
// without is dropped, and whatever is open at the end is closed.
func cssFuzzerBracketsAfterAStackWalk(s string) string {
	var out, owed strings.Builder
	for _, ch := range s {
		if open := strings.IndexRune("([{", ch); open >= 0 {
			out.WriteRune(ch)
			owed.WriteRune([]rune(")]}")[open])
		} else if strings.ContainsRune(")]}", ch) {
			owedRunes := []rune(owed.String())
			partner := -1
			for i := len(owedRunes) - 1; i >= 0; i-- {
				if owedRunes[i] == ch {
					partner = i
					break
				}
			}
			if partner >= 0 {
				for _, r := range cssFuzzerReverse(string(owedRunes[partner:])) {
					out.WriteRune(r)
				}
				owed.Reset()
				owed.WriteString(string(owedRunes[:partner]))
			}
		}
	}
	return out.String() + cssFuzzerReverse(owed.String())
}

// cssFuzzerReverse returns s with its runes in the opposite order.
func cssFuzzerReverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// TestCssFuzzerUnderStress composes random CSS from token parts and checks that
// lexing is idempotent, that the normalized output carries no HTML or XML
// breaking token, and that the bracket list and its partner links agree.
func TestCssFuzzerUnderStress(t *testing.T) {
	rnd := newJavaRandom(cssFuzzSeed)
	started := time.Now()
	for run := 0; run < 1<<14; run++ {
		// Compose a random string from token parts.
		var sb strings.Builder
		nParts := rnd.nextInt(64) + 16
		for j := nParts; j > 0; j-- {
			die := rnd.nextInt(32)
			switch die {
			case 0:
				sb.WriteRune(rune(rnd.nextInt(0x80)))
			case 1:
				sb.WriteRune(rune(rnd.nextInt(0x1800)))
			default:
				arr := cssFuzzFrequentTokenParts
				if die&1 == 0 {
					arr = cssFuzzTokenParts
				}
				sb.WriteString(arr[rnd.nextInt(len(arr))])
			}
		}
		randomCss := sb.String()

		if time.Since(started) > 60*time.Second {
			t.Fatalf("lexing `%s` is slow; seed=%d", randomCss, cssFuzzSeed)
		}

		msg := "seed=" + itoa64(cssFuzzSeed) + ", css=`" + randomCss + "`"
		tokens := cssLex(randomCss)

		// Test idempotent
		renormalized := cssLex(tokens.normalizedCss).normalizedCss
		if renormalized != tokens.normalizedCss &&
			renormalized != cssFuzzerFixDigitSpaceUnit(tokens) {
			t.Errorf("not idempotent, %s: got %q, want %q",
				msg, tokens.normalizedCss, renormalized)
		}

		// Test normalized CSS does not contain HTML/XML breaking tokens.
		for _, disallowed := range cssFuzzDisallowedInOutput {
			if strings.Contains(tokens.normalizedCss, disallowed) {
				t.Errorf("contains %q, %s", disallowed, msg)
			}
		}

		// Test that tokens are roughly well-formed.
		nTokens := 0
		it := tokens.start()
		for ; it.hasToken(); it.advance() {
			typ := it.typ()
			token := it.token()
			filter := cssFuzzerTokenTypeFilters[typ]
			if filter != nil && !filter.Matches(token) {
				t.Errorf("%s `%s`, %s", cssTokenTypeNames[typ], token, msg)
			}
			nTokens++
		}

		// Test that walking the bracket list works.
		reverse := make([]int, nTokens)
		for j := range reverse {
			reverse[j] = -1
		}
		for j := 0; j < nTokens; j++ {
			if partner := tokens.brackets.partner(j); partner != -1 {
				reverse[partner] = j
			}
		}
		for j := 0; j < nTokens; j++ {
			if reverse[j] != -1 && reverse[reverse[j]] != j {
				t.Errorf("bracket %d and %d disagree, %s", j, reverse[j], msg)
			}
		}
	}
}

// itoa64 formats n in decimal.
func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// cssFuzzerTokenTypeFilters holds, per token type, the pattern a token of that
// type must match, as the original's do.
var cssFuzzerTokenTypeFilters = map[cssTokenType]*Regexp{}

func init() {
	number := "-?(?:0|[1-9][0-9]*)(?:\\.[0-9]*[1-9])?(?:e-?[1-9][0-9]*)?"
	identStart := "[a-zA-Z_\\u0080-\\udbff\\udfff\\-]"
	identPart := "(?:" + identStart + "|[0-9])"
	ident := identStart + identPart + "*"
	put := func(typ cssTokenType, pattern string) {
		cssFuzzerTokenTypeFilters[typ] = MustCompilePattern(pattern)
	}
	put(cssAtToken, "@"+ident)
	put(cssColonToken, ":")
	put(cssColumnToken, "\\|\\|")
	put(cssCommaToken, ",")
	put(cssDelimToken, "[^\\w\u0000- \u0080-\\uffff\\-]")
	put(cssDimensionToken, number+"[a-z]+")
	put(cssDotIdentToken, "\\."+ident)
	put(cssFunctionToken, ident+"[(]")
	put(cssHashIdToken, "#"+identPart+"+")
	put(cssHashUnrestrictedToken, "#[a-fA-F0-9]+")
	put(cssIdentToken, ident)
	put(cssLeftCurlyToken, "[{]")
	put(cssLeftParenToken, "[(]")
	put(cssLeftSquareToken, "[\\[]")
	put(cssMatchToken, "[~^$|*]=")
	put(cssNumberToken, number)
	put(cssPercentageToken, number+"%")
	put(cssRightCurlyToken, "[}]")
	put(cssRightParenToken, "[)]")
	put(cssRightSquareToken, "[\\]]")
	put(cssSemicolonToken, ";")
	put(cssStringToken, "'(?:[^'\\r\\n\\\\]|\\\\[^\\r\\n])*'")
	put(cssUnicodeRangeToken, "U\\+[0-9a-f]{1,6}(?:-[0-9a-f]{1,6}|\\?{0,5})?")
	put(cssUrlToken, "url\\('[0-9A-Za-z\\-_.~:/?#\\[\\]@!$&+,;=%]*'\\)")
	put(cssWhitespaceToken, " ")
}

// cssFuzzerFixDigitSpaceUnit is the original's workaround for the one
// a-idempotency it tolerates: "1:NUMBER ex:IDENT" normalizes to "1ex:DIMENSION".
func cssFuzzerFixDigitSpaceUnit(tokens *cssTokens) string {
	var sb strings.Builder
	it := tokens.start()
	for it.hasToken() {
		if it.typ() != cssNumberToken {
			sb.WriteString(it.token())
			it.advance()
			continue
		}
		for it.hasToken() && it.typ() == cssNumberToken {
			sb.WriteString(it.token())
			it.advance()
		}
		if it.hasToken() && it.typ() == cssWhitespaceToken {
			it.advance()
			numberFollower := ""
			if it.hasToken() {
				token := it.token()
				switch it.typ() {
				case cssIdentToken:
					if isWellKnownUnit(token) {
						numberFollower = token
						it.advance()
						if it.hasToken() && strings.HasPrefix(it.token(), ".") {
							numberFollower += " "
						}
						it.backup()
					}
				case cssFunctionToken:
					name := token[:len(token)-1]
					if isWellKnownUnit(name) {
						numberFollower = token
					}
				case cssDelimToken:
					if token == "%" {
						numberFollower = token
					}
				}
			}
			if numberFollower == "" {
				sb.WriteString(" ")
			} else {
				// Drop the space and append a lower-case version of the unit.
				sb.WriteString(toLowerCase(numberFollower))
				it.advance()
			}
		}
	}
	return sb.String()
}

// newJavaRandom returns a generator with the same number stream as the
// original's java.util.Random, so a reported seed reproduces a failure.
func newJavaRandom(seed int64) *javaRandom { return &javaRandom{seed: seed} }

// javaRandom is a java.util.Random with the 48-bit linear congruential generator
// the original seeds its fuzzers with.
type javaRandom struct {
	seed int64
}

func (r *javaRandom) next(bits int) int {
	r.seed = (r.seed*0x5DEECE66D + 0xB) & ((1 << 48) - 1)
	return int(r.seed >> (48 - bits))
}

func (r *javaRandom) nextInt(n int) int {
	if n <= 0 {
		panic("bound must be positive")
	}
	// from java.util.Random.nextInt
	if n&(n-1) == 0 {
		return int(int64(n) * int64(r.next(31)) >> 31)
	}
	var bits, val int
	for {
		bits = r.next(31)
		val = bits % n
		if bits-val+(n-1) < 0 {
			continue
		}
		return val
	}
}
