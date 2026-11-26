// Package lexer performs lexical analysis of `.gitignore` patterns.
//
// The lexer converts `.gitignore` patterns into a stream of tokens which can be easily parsed
// downstream. It is designed to produce token streams which are byte-for-byte identical to the
// original pattern, so that any given token stream can be converted back into the original
// pattern.
//
// Token streams are independent of the `.gitignore` specification (though inspired by it), and
// are intended as an intermediate representation of the original pattern which can be compiled
// into regular expressions for efficient matching against file paths.
package lexer

import "unicode/utf8"

// Kind identifies the type of a lexed Token.
type Kind int

const (
	// Negation is the "!" prefix which negates a pattern.
	Negation Kind = iota
	// ExplicitLiteral is a literal escaped with a backslash, such as "\*".
	ExplicitLiteral
	// ImplicitLiteral is an unescaped literal, such as "hello".
	ImplicitLiteral
	// DirectorySeparator is the "/" separator.
	DirectorySeparator
	// Asterisk is a single "*".
	Asterisk
	// DoubleAsterisk is a "**".
	DoubleAsterisk
	// QuestionMark is a "?".
	QuestionMark
	// Range is a character range such as "a-zA-Z0-9".
	Range
	// Comment is the remainder of a line starting with "#".
	Comment
)

// Token is an individual token parsed from a `.gitignore` pattern.
//
// Bytes holds the payload of literal, range and comment tokens, and is nil for the remaining
// (symbol) kinds.
type Token struct {
	// Kind is the type of this token.
	Kind Kind
	// Bytes is the raw payload of this token, for the kinds which carry one.
	Bytes []byte
}

// AsStr converts the token back into a string representation of the original pattern.
//
// The result is byte-for-byte identical to the text the token was produced from, and is empty
// when the token payload is not valid UTF-8.
func (t Token) AsStr() string {
	switch t.Kind {
	case Negation:
		return "!"
	case ExplicitLiteral, ImplicitLiteral:
		return utf8OrEmpty(t.Bytes)
	case DirectorySeparator:
		return "/"
	case Asterisk:
		return "*"
	case DoubleAsterisk:
		return "**"
	case QuestionMark:
		return "?"
	case Range, Comment:
		return utf8OrEmpty(t.Bytes)
	default:
		return ""
	}
}

// utf8OrEmpty decodes bytes as UTF-8, returning the empty string when they are not valid UTF-8.
func utf8OrEmpty(bytes []byte) string {
	if !utf8.Valid(bytes) {
		return ""
	}
	return string(bytes)
}

// TokenStream is a sequence of tokens parsed from a `.gitignore` pattern.
//
// The tokens are as close to the original pattern as possible, so that the stream can be
// converted back into the original pattern with String.
type TokenStream []Token

// String converts a stream of tokens back into the original pattern it was produced from.
//
// The result is byte-for-byte identical to the original pattern, including the escaping
// backslashes of explicit literals, the brackets of ranges and the "#" of comments.
func (ts TokenStream) String() string {
	var pattern []byte
	for _, token := range ts {
		switch token.Kind {
		case ExplicitLiteral:
			pattern = append(pattern, '\\')
			pattern = append(pattern, token.AsStr()...)
		case Range:
			pattern = append(pattern, '[')
			pattern = append(pattern, token.AsStr()...)
			pattern = append(pattern, ']')
		case Comment:
			pattern = append(pattern, '#')
			pattern = append(pattern, token.AsStr()...)
		default:
			pattern = append(pattern, token.AsStr()...)
		}
	}
	return string(pattern)
}

// Analyse performs lexical analysis on a `.gitignore` pattern, converting it into a stream of
// tokens which can easily be parsed downstream.
//
// The produced token stream is designed to be byte-for-byte identical to the original pattern.
// Patterns with a trailing escape or an unterminated character range are invalid, and produce
// an *Error.
func Analyse(pattern string) (TokenStream, error) {
	var tokens TokenStream

	patternBytes := []byte(pattern)
	for i := 0; i < len(patternBytes); {
		char := patternBytes[i]
		i++

		// A backslash ("\") can be used to escape any character. E.g., "\*" matches a literal
		// asterisk (and "\a" matches "a", even though there is no need for escaping there). As
		// with fnmatch(3), a backslash at the end of a pattern is an invalid pattern that never
		// matches.
		if char == '\\' {
			if i >= len(patternBytes) {
				return nil, &Error{Pattern: pattern}
			}
			literal := patternBytes[i]
			i++
			tokens = append(tokens, Token{Kind: ExplicitLiteral, Bytes: []byte{literal}})
			continue
		}

		if len(tokens) == 0 && char == '#' {
			// A line starting with # serves as a comment.
			tokens = append(tokens, Token{Kind: Comment, Bytes: cloneBytes(patternBytes[i:])})
			break
		}

		if len(tokens) == 0 && char == '!' {
			// An optional prefix "!" which negates the pattern; any matching file excluded by a
			// previous pattern will become included again. It is not possible to re-include a
			// file if a parent directory of that file is excluded, so any patterns on contained
			// files have no effect, no matter where they are defined. Put a backslash ("\") in
			// front of the first "!" for patterns that begin with a literal "!".
			tokens = append(tokens, Token{Kind: Negation})
			continue
		}

		if char == '/' {
			// The slash "/" is used as the directory separator. Separators may occur at the
			// beginning, middle or end of the `.gitignore` search pattern.
			tokens = append(tokens, Token{Kind: DirectorySeparator})
			continue
		}

		if char == '?' {
			// The character "?" matches any one character except "/".
			tokens = append(tokens, Token{Kind: QuestionMark})
			continue
		}

		if char == '*' {
			// Two consecutive asterisks ("**") in patterns matched against full pathname may
			// have special meaning, otherwise an asterisk "*" matches anything except a slash.
			if i < len(patternBytes) && patternBytes[i] == '*' {
				i++
				tokens = append(tokens, Token{Kind: DoubleAsterisk})
			} else {
				tokens = append(tokens, Token{Kind: Asterisk})
			}
			continue
		}

		if char == '[' {
			// The range notation, e.g. [a-zA-Z], can be used to match one of the characters in
			// a range. See fnmatch(3) and the FNM_PATHNAME flag for a more detailed description.
			start := i
			closed := false
			for i < len(patternBytes) {
				if patternBytes[i] == ']' {
					closed = true
					break
				}
				i++
			}
			if !closed {
				// Unterminated range.
				return nil, &Error{Pattern: pattern}
			}
			tokens = append(tokens, Token{Kind: Range, Bytes: cloneBytes(patternBytes[start:i])})
			i++
			continue
		}

		if len(tokens) > 0 && tokens[len(tokens)-1].Kind == ImplicitLiteral {
			tokens[len(tokens)-1].Bytes = append(tokens[len(tokens)-1].Bytes, char)
		} else {
			tokens = append(tokens, Token{Kind: ImplicitLiteral, Bytes: []byte{char}})
		}
	}

	return tokens, nil
}

// cloneBytes copies bytes so that tokens never alias the lexed pattern.
func cloneBytes(bytes []byte) []byte {
	if len(bytes) == 0 {
		return nil
	}
	clone := make([]byte, len(bytes))
	copy(clone, bytes)
	return clone
}
