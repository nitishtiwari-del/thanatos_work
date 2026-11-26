package sanitizer

import (
	"strconv"
	"strings"
)

// cssMaxFunctionDepth is the deepest a declaration's value may nest functions
// before the declaration is dropped without being parsed.
//
// parsePropertyValue recurses once per function, so a value that nests functions
// without bound would overflow the goroutine's stack.  Nothing in the schema
// has a use for anything like this depth: a colour function inside a gradient,
// or a calc() inside a transform, nests two or three levels.
const cssMaxFunctionDepth = 16

// A cssPropertyHandler receives the tokens of one CSS property value.
type cssPropertyHandler interface {
	startProperty(propertyName string)
	quantity(token string)
	identifier(token string)
	hash(token string)
	quotedString(token string)
	url(token string)
	punctuation(token string)
	startFunction(token string)
	endFunction(token string)
	endProperty()
}

// cssErrorRecoveryUntilSemiOrCloseBracket moves the iterator past the
// declaration it is in, so the next one can be parsed.
func cssErrorRecoveryUntilSemiOrCloseBracket(it *cssTokenIterator) {
	bracketDepth := 0
	for it.hasNext() {
		switch it.typeOf() {
		case cssSemicolon:
			it.advance()
			return
		case cssLeftCurly, cssLeftParen, cssLeftSquare:
			bracketDepth++
		case cssRightCurly, cssRightParen, cssRightSquare:
			bracketDepth--
			if bracketDepth <= 0 {
				if bracketDepth != 0 {
					it.advance()
				}
				return
			}
		}
		it.advance()
	}
}

// parsePropertyGroup splits tokens by semicolons and curly-braces, then by the
// first colon, dropping spaces and comments to identify property names and the
// token runs that form the value.
func parsePropertyGroup(css string, handler cssPropertyHandler) {
	tokens := lexCSS(css)
	it := tokens.iterator()
propertyNameLoop:
	for it.hasTokenAfterSpace() {
		// Check that we have an identifier that might be a property name.
		if it.typeOf() != cssIdent {
			cssErrorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}

		name := it.next()

		// Look for a colon.
		if !(it.hasTokenAfterSpace() && it.token() == ":") {
			cssErrorRecoveryUntilSemiOrCloseBracket(it)
			continue propertyNameLoop
		}
		it.advance()

		if skipIfNestedTooDeeply(it) {
			continue
		}

		handler.startProperty(toLower(name))
		cssParsePropertyValue(it, handler)
		handler.endProperty()
	}
}

// skipIfNestedTooDeeply moves the iterator past the end of the declaration at
// its position and returns true if the value nests functions deeper than
// cssMaxFunctionDepth, so the handler never hears of it.  Otherwise it leaves the
// iterator where it was and returns false.
//
// The declaration ends where cssParsePropertyValue would stop: at the first
// semicolon that is inside no function, or at the end of the input.  A semicolon
// inside a function ends only that function's arguments, and one inside a bare
// bracket ends the declaration.  Stopping exactly there matters: stopping later
// and seeking back would read the same tokens again for the next declaration,
// and again for the one after, which is quadratic.  Within a function, the value
// parse reads nothing after a semicolon, while this scan still counts the
// functions there, so a declaration can be dropped for nesting the parse would
// never have reached.  That can lose valid CSS: if() separates its branches
// with semicolons, and a declaration such as
// `margin: 1px if(media(print): 2px; else: calc(...))` is dropped whole, 1px and
// all, once its later branch nests deep enough to pass the limit.  The loss is
// conservative, dropping what could have been kept, and only a value nested that
// deeply is affected.
//
// The lexer pairs every bracket, closing what the input left open and dropping
// what it never opened, so a close bracket here always closes the innermost open
// one.  functionAt records, per depth, whether that open bracket is a function.
// A close bracket with no open partner in this value is left over from an
// earlier declaration that ended inside it, and is ignored, as the value parse
// ignores it.
//
// Every function the value parse recurses into lies in this range and is
// counted here, so the recursion that follows goes no more than
// cssMaxFunctionDepth frames deep, however long the input.
func skipIfNestedTooDeeply(it *cssTokenIterator) bool {
	start := it.tokenIndexOf()
	functionAt := make([]bool, 16)
	depth := 0
	functionDepth := 0
	tooDeep := false
declaration:
	for it.hasNext() {
		kind := it.typeOf()
		it.advance()
		switch kind {
		case cssSemicolon:
			if functionDepth == 0 {
				break declaration
			}
		case cssFunction, cssLeftCurly, cssLeftParen, cssLeftSquare:
			if depth == len(functionAt) {
				// The lexer's tables, several ints per bracket, give out long
				// before depth could get near overflowing this.
				grown := make([]bool, depth*2)
				copy(grown, functionAt)
				functionAt = grown
			}
			isFunction := kind == cssFunction
			functionAt[depth] = isFunction
			depth++
			if isFunction {
				functionDepth++
				if functionDepth > cssMaxFunctionDepth {
					tooDeep = true
				}
			}
		case cssRightCurly, cssRightParen, cssRightSquare:
			if depth != 0 {
				depth--
				if functionAt[depth] {
					functionDepth--
				}
			}
		}
	}
	if !tooDeep {
		it.seek(start)
	}
	return tooDeep
}

// cssParsePropertyValue walks the tokens of one property's value, handing each
// to the handler.
func cssParsePropertyValue(it *cssTokenIterator, handler cssPropertyHandler) {
propertyValueLoop:
	for it.hasNext() {
		kind := it.typeOf()
		token := it.token()
		switch kind {
		case cssSemicolon:
			it.advance()
			break propertyValueLoop
		case cssFunction:
			actuals := it.spliceToEnd()
			handler.startFunction(token)
			cssParsePropertyValue(actuals, handler)
			handler.endFunction(token)
			continue // Skip the advance over token.
		case cssIdent:
			handler.identifier(token)
		case cssHashUnrestricted:
			if len(token) == 4 || len(token) == 7 {
				handler.hash(token)
			}
		case cssString:
			handler.quotedString(token)
		case cssURL:
			handler.url(token)
		case cssDimension, cssNumber, cssPercentage:
			handler.quantity(token)
		case cssAt, cssBadDimension, cssColumn, cssDotIdent, cssHashID,
			cssMatch, cssUnicodeRange, cssWhitespace:
		case cssLeftCurly, cssLeftParen, cssLeftSquare,
			cssRightCurly, cssRightParen, cssRightSquare,
			cssComma, cssColon, cssDelim:
			handler.punctuation(token)
		}
		it.advance()
	}
}

// cssContent decodes any escape sequences and strips any quotes from the input.
func cssContent(token string) string {
	n := len(token)
	pos := 0
	var sb strings.Builder
	if n >= 2 {
		ch0 := token[0]
		if ch0 == '"' || ch0 == '\'' {
			if ch0 == token[n-1] {
				pos = 1
				n--
				sb.Grow(n)
			}
		}
	}
	for {
		esc := strings.IndexByte(token[pos:], '\\')
		if esc < 0 {
			break
		}
		esc += pos
		end := esc + 2
		if esc > n {
			break
		}
		sb.WriteString(token[pos:esc])
		codepoint := rune(token[end-1])
		if isHexDigit(int(codepoint)) {
			// Parse \hhhhh<opt-break> where hhhhh is one or more hex digits
			// and <opt-break> is an optional space or tab character that can be
			// used to separate an escape sequence from a following literal hex
			// digit.
			for end < n && isHexDigit(int(token[end])) {
				end++
			}
			parsed, err := strconv.ParseUint(token[esc+1:end], 16, 32)
			if err != nil {
				codepoint = 0xfffd // Unknown codepoint.
			} else {
				codepoint = rune(parsed)
			}
			if end < n {
				ch := token[end]
				if ch == ' ' || ch == '\t' { // Ignorable hex follower.
					end++
				}
			}
		}
		sb.WriteRune(codepoint)
		pos = end
	}
	if pos == 0 && n == len(token) && sb.Len() == 0 {
		return token
	}
	sb.WriteString(token[pos:n])
	return sb.String()
}

// isHexDigit reports whether the code point is one of 0-9, A-F or a-f.
func isHexDigit(codepoint int) bool {
	return ('0' <= codepoint && codepoint <= '9') ||
		('A' <= codepoint && codepoint <= 'F') ||
		('a' <= codepoint && codepoint <= 'f')
}
