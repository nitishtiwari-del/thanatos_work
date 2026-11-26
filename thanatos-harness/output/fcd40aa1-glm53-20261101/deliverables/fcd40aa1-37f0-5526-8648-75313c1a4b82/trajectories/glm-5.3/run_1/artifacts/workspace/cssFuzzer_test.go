package sanitize

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// cssTokenParts are the pieces the fuzzer composes its stylesheets from.  The
// original also included a surrogate pair, which a Go string holds as one
// UTF-8-encoded code point.
var cssTokenParts = []string{
	"'", "\"", "<!--", "-->", "/*", "*/", "", "//", "\r", "\n",
	"<", ">", "/", ",", ";", ":", "(", "url", "Url", ")", "[", "]", "{", "}",
	"\\", "\\a", "\\d", "\\0", " ", "\t", "42", ".", "ex", "auto", "foo", "BAr",
	"important", "!", "\ufeff", "\u0000", "\u00a0", "\ufffd", "\U00010402",
}

// cssFrequentTokenParts are the pieces that come up most often.
var cssFrequentTokenParts = []string{"*/", " ", "\t", "\r", "\n"}

// cssDisallowedInOutput must not appear in normalized CSS, since any one of
// them would break out of the style element the CSS ends up in.
var cssDisallowedInOutput = []string{"</style", "<![CDATA[", "]]>", "\r", "\n"}

// TestBracketPairingMatchesAStackWalk checks that the lexer pairs brackets as a
// plain stack walk does: a close bracket with a partner closes everything opened
// after that partner, one without is dropped, and whatever is still open at the
// end is closed.  The lexer keeps a count of open brackets per kind so that it
// can drop an orphan without walking, so the two are compared on random bracket
// soup, function openers included.  A count that fell behind the stack would
// drop a close that has a partner, and show up here.
func TestBracketPairingMatchesAStackWalk(t *testing.T) {
	parts := []string{"(", ")", "[", "]", "{", "}", "f(", " ", "x"}
	rnd := fuzzRnd()
	for run := 0; run < 1<<14; run++ {
		var sb strings.Builder
		for j := rnd.NextInt(48); j > 0; j-- {
			sb.WriteString(pick(rnd, parts))
		}
		css := sb.String()
		assertEqMsg(t, bracketsOnly(lexCss(css).normalizedCss),
			bracketsAfterAStackWalk(css),
			fuzzMessage("css=`"+css+"`"))
	}
}

// bracketsOnly returns the brackets of s, dropping everything else.
func bracketsOnly(s string) string {
	var sb strings.Builder
	for _, ch := range s {
		if strings.ContainsRune("()[]{}", ch) {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

// bracketsAfterAStackWalk walks s as a stack: every bracket pairs with the one
// it closes, and whatever is still open at the end closes at the end.
func bracketsAfterAStackWalk(s string) string {
	var out strings.Builder
	// The close brackets owed, innermost last.
	var owed []rune
	for _, ch := range s {
		if open := strings.IndexRune("([{", ch); open >= 0 {
			out.WriteRune(ch)
			owed = append(owed, []rune(")]}")[open])
		} else if strings.ContainsRune(")]}", ch) {
			partner := lastIndexOfRune(owed, ch)
			if partner >= 0 {
				for i := len(owed) - 1; i >= partner; i-- {
					out.WriteRune(owed[i])
				}
				owed = owed[:partner]
			}
		}
	}
	for i := len(owed) - 1; i >= 0; i-- {
		out.WriteRune(owed[i])
	}
	return out.String()
}

// lastIndexOfRune returns the last index of ch in runes, or -1 if it is not
// there.
func lastIndexOfRune(runes []rune, ch rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] == ch {
			return i
		}
	}
	return -1
}

// The patterns the fuzzer checks the tokens it lexes against, rewritten for
// Go's regular expressions: the original's \w is ASCII letters, digits and
// underscore, which Go's \w is as well, and its \uXXXX code point escapes are
// Go's \x{XXXX}.  A Go string holds a whole code point, where the original
// worked in UTF-16 code units, so the range that ended at \uffff ends at the
// greatest code point instead.
const (
	cssFuzzIdentStart = `[a-zA-Z_\x{0080}-\x{10FFFF}\-]`
	cssFuzzIdentPart  = `(?:` + cssFuzzIdentStart + `|[0-9])`
	cssFuzzIdent      = cssFuzzIdentStart + cssFuzzIdentPart + `*`
	cssFuzzNumber     = `-?(?:0|[1-9][0-9]*)(?:\.[0-9]*[1-9])?(?:e-?[1-9][0-9]*)?`
)

// cssTokenTypeFilters holds, for each token type, a pattern that every token of
// that type matches.
var cssTokenTypeFilters = map[cssTokenType]*regexp.Regexp{
	cssAt:               pattern(`@` + cssFuzzIdent),
	cssColon:            pattern(`:`),
	cssColumn:           pattern(`\|\|`),
	cssComma:            pattern(`,`),
	cssDelim:            pattern(`[^\w\x{0000}-\x{0020}\x{0080}-\x{FFFF}\-]`),
	cssDimension:        pattern(cssFuzzNumber + `[a-z]+`),
	cssDotIdent:         pattern(`\.` + cssFuzzIdent),
	cssFunction:         pattern(cssFuzzIdent + `[(]`),
	cssHashID:           pattern(`#` + cssFuzzIdentPart + `+`),
	cssHashUnrestricted: pattern(`#[a-fA-F0-9]+`),
	cssIdent:            pattern(cssFuzzIdent),
	cssLeftCurly:        pattern(`[{]`),
	cssLeftParen:        pattern(`[(]`),
	cssLeftSquare:       pattern(`[\[]`),
	cssMatch:            pattern(`[~^$|*]=`),
	cssNumber:           pattern(cssFuzzNumber),
	cssPercentage:       pattern(cssFuzzNumber + `%`),
	cssRightCurly:       pattern(`[}]`),
	cssRightParen:       pattern(`[)]`),
	cssRightSquare:      pattern(`[\]]`),
	cssSemicolon:         pattern(`;`),
	cssString:           pattern(`'(?:[^'\r\n\\]|\\[^\r\n])*'`),
	cssUnicodeRange:     pattern(`U\+[0-9a-f]{1,6}(?:-[0-9a-f]{1,6}|\?{0,5})?`),
	cssURL:              pattern(`url\('[0-9A-Za-z\-_.~:/?#\[\]@!$&+,;=%]*'\)`),
	cssWhitespace:       pattern(` `),
}

// TestUnderStress composes random stylesheets from token parts and checks that
// lexing is idempotent, that what it produces carries no token that would break
// out of a style element, that every token has the shape its type promises, and
// that the bracket list is its own inverse.  The original had a watcher thread
// report an input that kept the lexer busy for over a second; a run that takes
// that long here fails the test instead of printing a report.
func TestUnderStress(t *testing.T) {
	rnd := fuzzRnd()
	for run := 0; run < 1<<16; run++ {
		// Compose a random string from token parts.
		var sb strings.Builder
		nParts := rnd.NextInt(64) + 16
		for j := nParts; j > 0; j-- {
			die := rnd.NextInt(32)
			switch die {
			case 0:
				sb.WriteRune(rune(rnd.NextInt(0x80)))
			case 1:
				sb.WriteRune(rune(rnd.NextInt(0x1800)))
			default:
				arr := cssFrequentTokenParts
				if die&1 == 0 {
					arr = cssTokenParts
				}
				sb.WriteString(arr[rnd.NextInt(len(arr))])
			}
		}
		randomCss := sb.String()
		started := time.Now()

		msg := fuzzMessage("css=`" + randomCss + "`")
		tokens := lexCss(randomCss)

		// Test idempotent.
		renormalized := lexCss(tokens.normalizedCss).normalizedCss
		if renormalized != tokens.normalizedCss &&
			renormalized != fixDigitSpaceUnit(tokens) {
			assertEqMsg(t, tokens.normalizedCss, renormalized,
				"not idempotent, "+msg)
		}

		// Test normalized CSS does not contain HTML/XML breaking tokens.
		for _, disallowed := range cssDisallowedInOutput {
			assertFalseMsg(t, "contains "+disallowed+", "+msg,
				strings.Contains(tokens.normalizedCss, disallowed))
		}

		// Test that tokens are roughly well-formed.
		nTokens := len(tokens.tokenTypes)
		for it := tokens.start(); it.hasToken(); {
			typ := it.typ()
			token := it.token()
			if filter, ok := cssTokenTypeFilters[typ]; ok && !filter.MatchString(token) {
				failNow(t, tokenTypeNames[typ]+" `"+token+"`, "+msg)
			}
			it.advance()
		}

		// Test that walking the bracket list works.
		reverse := make([]int, nTokens)
		for j := range reverse {
			reverse[j] = -1
		}
		for j := 0; j < nTokens; j++ {
			if partner := tokens.partner(j); partner != -1 {
				reverse[partner] = j
			}
		}
		for j := 0; j < nTokens; j++ {
			if reverse[j] != -1 {
				assertEqMsg(t, reverse[reverse[j]], j, msg)
			}
		}

		if elapsed := time.Since(started); elapsed > time.Second {
			failNow(t, "`"+randomCss+"` is slow, "+msg)
		}
	}
}

// fixDigitSpaceUnit rewrites "1:NUMBER ex:IDENT" as "1ex:DIMENSION", a common
// source of a-idempotency, but not one that causes problems in practice.  This
// hack helps ignore it.
func fixDigitSpaceUnit(tokens *cssTokens) string {
	var sb strings.Builder
	for it := tokens.start(); it.hasToken(); {
		if it.typ() != cssNumber {
			sb.WriteString(it.token())
			it.advance()
			continue
		}
		for it.hasToken() && it.typ() == cssNumber {
			sb.WriteString(it.token())
			it.advance()
		}
		if !it.hasToken() || it.typ() != cssWhitespace {
			continue
		}
		it.advance()
		numberFollower := ""
		if it.hasToken() {
			token := it.token()
			switch it.typ() {
			case cssIdent:
				if isWellKnownUnitString(token) {
					numberFollower = token
					it.advance()
					if it.hasToken() && strings.HasPrefix(it.token(), ".") {
						numberFollower += " "
					}
					it.backup()
				}
			case cssFunction:
				name := token[:len(token)-1]
				if isWellKnownUnitString(name) {
					numberFollower = token
				}
			case cssDelim:
				if token == "%" {
					numberFollower = token
				}
			}
		}
		if numberFollower == "" {
			sb.WriteString(" ")
		} else {
			// Drop the space and append a lower-case version of the unit.
			sb.WriteString(strings.ToLower(numberFollower))
			it.advance()
		}
	}
	return sb.String()
}
