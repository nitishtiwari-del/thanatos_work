// Package lexer performs lexical analysis for `.gitignore` patterns.
//
// The lexer is responsible for performing lexical analysis on `.gitignore`
// patterns, converting them into a stream of tokens that can be easily parsed
// by the parser.
//
// It is designed to produce token streams which are byte-for-byte identical to
// the original pattern, so that any given token stream can be converted back
// into the original pattern.
//
// The token streams are independent of the `.gitignore` specification (though
// are inspired by it), and are designed to be an intermediate representation
// of the original pattern which can be compiled into regular expressions by
// the evaluator for efficient matching against file paths.
package lexer

import (
	"strings"
	"unicode/utf8"
)

// Kind identifies what an individual token parsed from a `.gitignore` pattern
// represents.
type Kind int

// The kinds of token a pattern can be made of.
const (
	// Negation is `!`.
	Negation Kind = iota

	// ExplicitLiteral is `\x`.
	ExplicitLiteral

	// ImplicitLiteral is `hello`.
	ImplicitLiteral

	// DirectorySeparator is `/`.
	DirectorySeparator

	// Asterisk is `*`.
	Asterisk

	// DoubleAsterisk is `**`.
	DoubleAsterisk

	// QuestionMark is `?`.
	QuestionMark

	// Range is `a-zA-Z0-9`.
	Range

	// Comment is `# Some comment`.
	Comment
)

// Token is an individual token parsed from a `.gitignore` pattern by the
// lexer.
type Token struct {
	// Kind is what the token represents.
	Kind Kind

	// Bytes is the payload of the token, which is nil for the kinds of token
	// that stand for a symbol.
	Bytes []byte
}

// AsStr converts the token back into a string representation of the original
// pattern.
//
// This is designed to produce a byte-for-byte identical string to the token
// originally in the pattern. In other words, any given token converted back
// into a string should be exactly the same as the original pattern that
// produced that token.
//
// A payload which is not valid UTF-8 has no string representation, and is
// returned as an empty string.
func (t Token) AsStr() string {
	switch t.Kind {
	case Negation:
		return "!"
	case ExplicitLiteral, ImplicitLiteral, Range, Comment:
		if !utf8.Valid(t.Bytes) {
			return ""
		}
		return string(t.Bytes)
	// The slash "/" is used as the directory separator.
	//
	// Notice, this isn't an operating system specific separator (i.e. `\` for
	// Windows) because all `.gitignore` patterns use `/` as the separator,
	// which is where all of these tokens are sourced from.
	case DirectorySeparator:
		return "/"
	case Asterisk:
		return "*"
	case DoubleAsterisk:
		return "**"
	default:
		return "?"
	}
}

// TokenStream is a sequence of tokens parsed from a `.gitignore` pattern by
// the lexer.
//
// The tokens are designed to be as close to the original pattern as possible,
// so that they can be easily converted back into the original pattern if
// needed.
type TokenStream []Token

// String converts a stream of tokens back into the original pattern that
// produced those tokens.
//
// This is designed to produce a byte-for-byte identical string to the original
// pattern that produced the token stream. In other words, any given token
// stream converted back into a string should be exactly the same as the
// original pattern that produced that token stream.
func (s TokenStream) String() string {
	var pattern strings.Builder

	for _, token := range s {
		switch token.Kind {
		case ExplicitLiteral:
			pattern.WriteByte('\\')
			pattern.WriteString(token.AsStr())
		case Range:
			pattern.WriteByte('[')
			pattern.WriteString(token.AsStr())
			pattern.WriteByte(']')
		case Comment:
			pattern.WriteByte('#')
			pattern.WriteString(token.AsStr())
		default:
			pattern.WriteString(token.AsStr())
		}
	}

	return pattern.String()
}

// Analyse performs lexical analysis on a `.gitignore` pattern, converting it
// into a stream of tokens that can be easily parsed by the parser.
//
// It returns an error if the pattern is not valid syntactically. Otherwise, it
// returns a stream of tokens representing the original pattern.
//
// This stream is designed to be byte-for-byte identical to the original
// pattern.
func Analyse(pattern string) (TokenStream, error) {
	tokens := TokenStream{}

	for i := 0; i < len(pattern); i++ {
		char := pattern[i]

		// A backslash ("\") can be used to escape any character. E.g., "\*"
		// matches a literal asterisk (and "\a" matches "a", even though there
		// is no need for escaping there). As with fnmatch(3), a backslash at
		// the end of a pattern is an invalid pattern that never matches.
		if char == '\\' {
			if i+1 >= len(pattern) {
				return nil, &Error{Pattern: pattern}
			}

			i++
			tokens = append(tokens, Token{Kind: ExplicitLiteral, Bytes: []byte{pattern[i]}})
			continue
		}

		if len(tokens) == 0 && char == '#' {
			// A line starting with # serves as a comment.
			tokens = append(tokens, Token{Kind: Comment, Bytes: []byte(pattern[i+1:])})
			break
		}

		if len(tokens) == 0 && char == '!' {
			// An optional prefix "!" which negates the pattern; any matching
			// file excluded by a previous pattern will become included again.
			// It is not possible to re-include a file if a parent directory of
			// that file is excluded. Git doesn't list excluded directories for
			// performance reasons, so any patterns on contained files have no
			// effect, no matter where they are defined. Put a backslash ("\")
			// in front of the first "!" for patterns that begin with a literal
			// "!", for example, "\!important!.txt".
			tokens = append(tokens, Token{Kind: Negation})
			continue
		}

		if char == '/' {
			// The slash "/" is used as the directory separator. Separators may
			// occur at the beginning, middle or end of the `.gitignore` search
			// pattern.
			tokens = append(tokens, Token{Kind: DirectorySeparator})
			continue
		}

		if char == '?' {
			// The character "?" matches any one character except "/".
			tokens = append(tokens, Token{Kind: QuestionMark})
			continue
		}

		if char == '*' {
			kind := Asterisk
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				// Two consecutive asterisks ("**") in patterns matched against
				// full pathname may have special meaning.
				kind = DoubleAsterisk
				i++
			}

			// An asterisk "*" matches anything except a slash.
			tokens = append(tokens, Token{Kind: kind})
			continue
		}

		if char == '[' {
			// The range notation, e.g. [a-zA-Z], can be used to match one of
			// the characters in a range. See fnmatch(3) and the FNM_PATHNAME
			// flag for a more detailed description.
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				// Unterminated range.
				return nil, &Error{Pattern: pattern}
			}

			tokens = append(tokens, Token{Kind: Range, Bytes: []byte(pattern[i+1 : i+1+end])})
			i += end + 1
			continue
		}

		if last := len(tokens) - 1; last >= 0 && tokens[last].Kind == ImplicitLiteral {
			tokens[last].Bytes = append(tokens[last].Bytes, char)
		} else {
			tokens = append(tokens, Token{Kind: ImplicitLiteral, Bytes: []byte{char}})
		}
	}

	return tokens, nil
}

// Error reports a pattern which was not valid syntactically.
type Error struct {
	// Pattern is the pattern which could not be analysed.
	Pattern string
}

// Error describes the invalid pattern.
func (e *Error) Error() string {
	return "Invalid pattern: " + e.Pattern
}
