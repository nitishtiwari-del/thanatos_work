package evaluator

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ryanmab/ignored/lexer"
)

// Glob is an individual glob pattern read from a ".gitignore" file.
//
// The pattern is represented internally as a regular expression, which performs the actual
// matching against file paths.
//
// The pattern does not handle negating the match itself (that is, patterns with a leading
// "!"), which is expressed by the negation of the pattern instead.
//
// # Empty Globs
//
// Glob patterns can be empty, which is understood to mean "does not match anything". This
// occurs in two cases:
//
//  1. When the pattern is an empty string.
//  2. When the pattern is a comment (that is, it starts with a "#").
type Glob struct {
	// prog is the compiled regular expression, and is nil for empty globs.
	prog *reProg
	// pattern is the original pattern, and is empty for empty globs.
	pattern string
	// hasPattern records whether the pattern is present at all.
	hasPattern bool
	// negated records whether the pattern starts with a "!".
	negated bool
	// regex is the regular expression the pattern compiled to.
	regex string
}

// newGlob creates a glob from a compiled regular expression and the original pattern.
func newGlob(prog *reProg, regex, pattern string, negated bool) *Glob {
	return &Glob{prog: prog, regex: regex, pattern: pattern, hasPattern: true, negated: negated}
}

// emptyGlob creates an empty glob, which does not match anything.
func emptyGlob() *Glob {
	return &Glob{}
}

// IsEmpty checks if the glob pattern is empty, which is understood to mean "does not match
// anything".
//
// This occurs in two cases:
//
//  1. When the pattern is an empty string.
//  2. When the pattern is a comment (that is, it starts with a "#").
func (g *Glob) IsEmpty() bool {
	return g.prog == nil
}

// IsIgnored checks if the glob pattern matches the given path.
//
// matched reports whether the pattern matched the path at all: it is false when the
// pattern is empty (see IsEmpty), or when the pattern does not match the path.
//
// Otherwise, ignored reports whether the path is ignored, which is false when the pattern
// matched but is negated.
//
// A path which is not valid UTF-8 is matched as the empty string.
func (g *Glob) IsIgnored(path string) (ignored, matched bool) {
	if g.prog == nil {
		return false, false
	}

	// The original implementation matches on bytes, and matches nothing for paths which
	// are not valid UTF-8.
	var input []byte
	if utf8.ValidString(path) {
		input = []byte(path)
	}

	if !g.prog.matches(input) {
		logTracef("%s did not match %s (via regular expression: %s)",
			displayPath(path), debugPathOption(g.pattern, g.hasPattern), g.regex)
		return false, false
	}

	ignored = !g.negated
	logDebugf("%s matched %s (via regular expression: %s). Is ignored: %t",
		displayPath(path), debugPathOption(g.pattern, g.hasPattern), g.regex, ignored)
	return ignored, true
}

// String returns the original pattern the glob was created from, or "None" for empty
// globs.
func (g *Glob) String() string {
	if !g.hasPattern {
		return "None"
	}
	return g.pattern
}

// Regex returns the regular expression the pattern compiled to, and the empty string for
// empty globs.
func (g *Glob) Regex() string {
	return g.regex
}

// NewGlob creates a glob pattern from a ".gitignore" pattern.
//
// An empty pattern, or a pattern which is a comment, produces an empty glob (see
// [Glob.IsEmpty]).
func NewGlob(pattern string) (*Glob, error) {
	if pattern == "" {
		return emptyGlob(), nil
	}

	tokens, err := lexer.Analyse(pattern)
	if err != nil {
		// Only the lexer reports errors here, so the source of the pattern is always
		// known.
		var source *lexer.Error
		if errors.As(err, &source) {
			return nil, &InvalidPatternError{Pattern: pattern, Source: source}
		}
		return nil, &InvalidPatternError{Pattern: pattern}
	}

	return globFromTokens(tokens)
}

// GlobFromTokens converts a stream of tokens into a Glob which can be used to match file
// paths against the original pattern.
//
// Under the hood this relies on regular expressions, so the token stream is converted into
// an intermediate representation which should always be a valid regular expression. This is
// then compiled into the program which performs the actual matching.
func GlobFromTokens(tokens lexer.TokenStream) (*Glob, error) {
	return globFromTokens(tokens)
}

// globFromTokens implements the conversion of a token stream into a glob.
func globFromTokens(tokens lexer.TokenStream) (*Glob, error) {
	if len(tokens) == 0 {
		// No tokens in the stream, which means there's nothing to match.
		return emptyGlob(), nil
	}

	if len(tokens) == 1 && tokens[0].Kind == lexer.Comment {
		// A line starting with # serves as a comment.
		return emptyGlob(), nil
	}

	var regex []byte

	index := 0

	// An optional "!" prefix negates the pattern.
	negated := false
	if tokens[index].Kind == lexer.Negation {
		negated = true
		index++
	}

	isRelativeToRoot := false
	isDirectoryOnly := false

	// peekKind reports the kind of the token following the current one.
	peekKind := func() (lexer.Kind, bool) {
		if index+1 < len(tokens) {
			return tokens[index+1].Kind, true
		}
		return 0, false
	}

	// nextIf consumes the token following the current one when it has the given kind.
	nextIf := func(kind lexer.Kind) bool {
		if peeked, ok := peekKind(); ok && peeked == kind {
			index++
			return true
		}
		return false
	}

loop:
	for index < len(tokens) {
		token := tokens[index]

		if token.Kind == lexer.DirectorySeparator {
			if _, hasNext := peekKind(); hasNext {
				// If there is a separator at the beginning or middle (or both) of the
				// pattern, then the pattern is relative to the directory level of the
				// particular ".gitignore" file itself.
				isRelativeToRoot = true

				if len(regex) == 0 {
					// If there's a separator at the beginning we should not include it as
					// a literal in the regex, as the input file path will always have any
					// leading separators stripped off before matching.
					index++
					continue
				}
			} else {
				// If there is a separator at the end of the pattern then the pattern will
				// only match directories, otherwise the pattern can match both files and
				// directories.
				isDirectoryOnly = true
			}
		}

		switch token.Kind {
		case lexer.ExplicitLiteral:
			regex = append(regex, escapeRegex(token.AsStr())...)

		case lexer.ImplicitLiteral:
			literal := token.AsStr()
			if _, hasNext := peekKind(); !hasNext {
				// Trailing spaces are ignored unless they are quoted with backslash ("\\"),
				// in which case they'd be an explicit literal.
				literal = strings.TrimRightFunc(literal, unicode.IsSpace)
			}

			// Implicit literals might still contain regular expression meta characters
			// (namely "."), which need escaping so the compiled regular expression text
			// behaves like a literal.
			regex = append(regex, escapeRegex(literal)...)

		case lexer.Range:
			// The range notation, e.g. [a-zA-Z], can be used to match one of the characters
			// in a range.
			regex = append(regex, '[')
			regex = append(regex, token.AsStr()...)
			regex = append(regex, ']')

		case lexer.Comment, lexer.Negation:
			// Negations and comments should only be present at the start of the pattern, so
			// if we encounter them here then the pattern is invalid (likely because of
			// invalid parsing behavior).
			return nil, &InvalidPatternError{Pattern: tokens.String()}

		case lexer.Asterisk:
			// An asterisk "*" matches anything except a slash.
			regex = append(regex, `[^\\/]+`...)

		case lexer.DoubleAsterisk:
			regex = append(regex, ".*"...)

			if len(regex) == 0 && nextIf(lexer.DirectorySeparator) {
				isRelativeToRoot = true

				// A leading "**" followed by a slash means match in all directories. For
				// example, "**/foo" matches file or directory "foo" anywhere, the same as
				// pattern "foo".
				regex = append(regex, '/')
			}

		case lexer.DirectorySeparator:
			if nextIf(lexer.DoubleAsterisk) {
				if _, hasNext := peekKind(); !hasNext {
					// A trailing "/**" matches everything inside. For example, "abc/**"
					// matches all files inside directory "abc", relative to the location of
					// the ".gitignore" file, with infinite depth.
					regex = append(regex, `[\\/].*`...)
					break loop
				}

				// A slash followed by two consecutive asterisks then a slash matches zero or
				// more directories. For example, "a/**/b" matches "a/b", "a/x/b",
				// "a/x/y/b" and so on.
				if nextIf(lexer.DirectorySeparator) {
					regex = append(regex, `[\\/]([^\\/]+[\\/])*`...)
				}
			} else {
				// Directory separators differ between operating systems, so either
				// separator is matched here, as opposed to the raw string (which is the
				// operating system specific separator).
				regex = append(regex, `[\\/]`...)
			}

		case lexer.QuestionMark:
			// The character "?" matches any one character except "/".
			regex = append(regex, `[^\\/]`...)
		}

		index++
	}

	if isRelativeToRoot {
		// If there is a separator at the beginning or middle (or both) of the pattern, then
		// the pattern is relative to the directory level of the particular ".gitignore"
		// file itself.
		regex = append([]byte{'^'}, regex...)
	} else {
		// When there is no separator, the pattern may match at any level (i.e. directory or
		// filename) below the ".gitignore" level.
		regex = append([]byte(`(?:^|[\\/])`), regex...)
	}

	if !isDirectoryOnly {
		// If there is a separator at the end of the pattern then the pattern will only
		// match directories, otherwise the pattern can match both files and directories.
		//
		// For example, a pattern `doc/frotz/` matches `doc/frotz` directory, but not
		// `a/doc/frotz` directory; however `frotz/` matches `frotz` and `a/frotz` that is a
		// directory (all paths are relative from the `.gitignore` file).
		regex = append(regex, `(?:$|[\\/])`...)
	}

	pattern := string(regex)

	node, err := parseRegex(pattern)
	if err != nil {
		return nil, &InvalidRegexError{
			Pattern: tokens.String(),
			Regex:   pattern,
			Cause:   err.Error(),
		}
	}

	logTracef("Converted pattern: %s into regex: %s (with negation: %t)",
		debugStr(tokens.String()), debugRegex(pattern), negated)

	return newGlob(compileRegex(node), pattern, tokens.String(), negated), nil
}

// escapeRegex escapes the regular expression meta characters of a literal.
func escapeRegex(literal string) string {
	var out []byte
	for _, char := range literal {
		if isMetaCharacter(char) {
			out = append(out, '\\')
		}
		out = utf8.AppendRune(out, char)
	}
	return string(out)
}

// debugRegex renders a compiled regular expression as the original implementation's debug
// representation of one.
func debugRegex(pattern string) string {
	return "Regex(" + debugStr(pattern) + ")"
}
