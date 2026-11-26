package evaluator

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ryanmab/ignored/internal/logfmt"
	"github.com/ryanmab/ignored/internal/regex"
	"github.com/ryanmab/ignored/lexer"
)

// Glob is an individual glob pattern read from a `.gitignore` file.
//
// The glob pattern is represented internally as a regular expression, which is
// used to perform the actual matching against file paths.
//
// The constructed pattern _does not_ handle negating the match itself (i.e.
// glob patterns with a leading "!" character). Instead, a negated pattern
// causes [Glob.IsIgnored] to report the opposite of the match result.
//
// # Empty Globs
//
// Glob patterns can be empty, which is understood to mean "does not match
// anything".
//
// This can occur in two cases:
//  1. When the pattern is an empty string.
//  2. When the pattern is a comment (i.e. starts with a "#" character).
type Glob struct {
	regex     *regex.Regex
	pattern   string
	isNegated bool
}

// NewGlob creates a glob pattern from the pattern as it was written in a
// `.gitignore` file.
//
// It returns an [*InvalidPatternError] when the pattern is not valid
// syntactically, or an [*InvalidRegexError] when it does not compile to a
// valid regular expression.
func NewGlob(pattern string) (*Glob, error) {
	if pattern == "" {
		return &Glob{}, nil
	}

	tokens, err := lexer.Analyse(pattern)
	if err != nil {
		var source *lexer.Error
		errors.As(err, &source)

		return nil, &InvalidPatternError{Pattern: pattern, Source: source}
	}

	return GlobFromTokens(tokens)
}

// GlobFromTokens converts a stream of tokens into a glob that can be used to
// match file paths against the original pattern.
//
// Under the hood this relies on regular expressions, so the token stream is
// converted into an intermediate representation which should always be a valid
// regular expression. This is then compiled into a matcher which is used to
// perform the actual matching against file paths.
//
// It returns an [*InvalidPatternError] when the token stream could not have
// come from a valid pattern, or an [*InvalidRegexError] when the pattern does
// not compile to a valid regular expression.
func GlobFromTokens(tokens lexer.TokenStream) (*Glob, error) {
	if len(tokens) == 0 {
		// No tokens in the stream, which means there's nothing to match.
		return &Glob{}, nil
	}

	if len(tokens) == 1 && tokens[0].Kind == lexer.Comment {
		// A line starting with # serves as a comment.
		return &Glob{}, nil
	}

	expression, isNegated, err := compilePattern(tokens)
	if err != nil {
		return nil, err
	}

	compiled, err := regex.Compile(expression)
	if err != nil {
		failure := &InvalidRegexError{Pattern: tokens.String(), Regex: expression, Cause: err.Error()}

		var exceeded *regex.SizeLimitError
		if errors.As(err, &exceeded) {
			failure.limit = exceeded.Limit
		}

		return nil, failure
	}

	if logging() {
		logTrace(
			"Converted pattern: %s into regex: Regex(%s) (with negation: %t)",
			logfmt.Quote(tokens.String()),
			logfmt.Quote(expression),
			isNegated,
		)
	}

	return &Glob{regex: compiled, pattern: tokens.String(), isNegated: isNegated}, nil
}

// compilePattern translates a stream of tokens into a regular expression which
// matches the paths the pattern covers, reporting whether the pattern was
// negated.
func compilePattern(tokens lexer.TokenStream) (string, bool, error) {
	var expression strings.Builder

	at := 0
	nextIf := func(kind lexer.Kind) bool {
		if at < len(tokens) && tokens[at].Kind == kind {
			at++
			return true
		}
		return false
	}

	isNegated := nextIf(lexer.Negation)
	isRelativeToRoot := false
	isDirectoryOnly := false

	for at < len(tokens) {
		token := tokens[at]
		at++

		if token.Kind == lexer.DirectorySeparator && at < len(tokens) {
			// If there is a separator at the beginning or middle (or both) of
			// the pattern, then the pattern is relative to the directory level
			// of the particular `.gitignore` file itself.
			isRelativeToRoot = true

			if expression.Len() == 0 {
				// If there's a separator at the beginning we should not include
				// it as a literal in the expression, as the input file path
				// will always have any leading separators stripped off before
				// matching.
				continue
			}
		} else if token.Kind == lexer.DirectorySeparator && at >= len(tokens) {
			// If there is a separator at the end of the pattern then the
			// pattern will only match directories, otherwise the pattern can
			// match both files and directories.
			isDirectoryOnly = true
		}

		switch token.Kind {
		case lexer.ExplicitLiteral:
			expression.WriteString(regex.Escape(token.AsStr()))
		case lexer.ImplicitLiteral:
			literal := token.AsStr()
			if at >= len(tokens) {
				// Trailing spaces are ignored unless they are quoted with a
				// backslash ("\"), in which case they'd be an explicit literal.
				literal = strings.TrimRightFunc(literal, unicode.IsSpace)
			}

			// An implicit literal might still contain regular expression meta
			// characters (namely `.`). These need to be escaped so the
			// compiled expression behaves like a literal.
			expression.WriteString(regex.Escape(literal))
		case lexer.Range:
			// The range notation, e.g. [a-zA-Z], can be used to match one of
			// the characters in a range.
			expression.WriteString("[" + token.AsStr() + "]")
		case lexer.Comment, lexer.Negation:
			// Negations and comments should only be present at the start of
			// the pattern, so if we encounter them here then the pattern is
			// invalid.
			return "", false, &InvalidPatternError{Pattern: tokens.String()}
		case lexer.Asterisk:
			// An asterisk "*" matches anything except a slash.
			expression.WriteString(`[^\\/]+`)
		case lexer.DoubleAsterisk:
			// A leading "**" followed by a slash means match in all
			// directories, which falls out of the separator that follows it
			// anchoring the pattern to the root.
			expression.WriteString(`.*`)
		case lexer.DirectorySeparator:
			if !nextIf(lexer.DoubleAsterisk) {
				// Directory separators differ between operating systems, so we
				// match either separator here (matching git's behaviour), as
				// opposed to the raw operating system specific separator.
				expression.WriteString(`[\\/]`)
				break
			}

			if at >= len(tokens) {
				// A trailing "/**" matches everything inside. For example,
				// "abc/**" matches all files inside directory "abc", relative
				// to the location of the `.gitignore` file, with infinite
				// depth.
				expression.WriteString(`[\\/].*`)
				break
			}

			// A slash followed by two consecutive asterisks then a slash
			// matches zero or more directories. For example, "a/**/b" matches
			// "a/b", "a/x/b", "a/x/y/b" and so on.
			if nextIf(lexer.DirectorySeparator) {
				expression.WriteString(`[\\/]([^\\/]+[\\/])*`)
			}
		case lexer.QuestionMark:
			// The character "?" matches any one character except "/".
			expression.WriteString(`[^\\/]`)
		}
	}

	prefix := `(?:^|[\\/])`
	if isRelativeToRoot {
		// If there is a separator at the beginning or middle (or both) of the
		// pattern, then the pattern is relative to the directory level of the
		// particular `.gitignore` file itself.
		//
		// Otherwise the pattern may match at any level (i.e. directory or
		// filename) below the `.gitignore` level.
		prefix = "^"
	}

	suffix := ""
	if !isDirectoryOnly {
		// If there is a separator at the end of the pattern then the pattern
		// will only match directories, otherwise the pattern can match both
		// files and directories.
		//
		// For example, a pattern `doc/frotz/` matches the `doc/frotz`
		// directory, but not the `a/doc/frotz` directory; however `frotz/`
		// matches `frotz` and `a/frotz` that is a directory (all paths are
		// relative from the `.gitignore` file).
		suffix = `(?:$|[\\/])`
	}

	return prefix + expression.String() + suffix, isNegated, nil
}

// IsEmpty reports whether the glob pattern is empty, which is understood to
// mean "does not match anything".
//
// This can occur in two cases:
//  1. When the pattern is an empty string.
//  2. When the pattern is a comment (i.e. starts with a "#" character).
func (g *Glob) IsEmpty() bool {
	return g.regex == nil
}

// IsIgnored checks if the glob pattern matches the given path.
//
// The second result reports whether the pattern matched the path at all, and
// is false when the pattern is empty ([Glob.IsEmpty]) or does not match.
//
// Otherwise the first result is true when the path **is** ignored, or false
// when the pattern matches the path but is negated (i.e. the path **is not**
// ignored).
//
// A path which is not valid UTF-8 has no representation to match against, and
// is matched as an empty path.
func (g *Glob) IsIgnored(path string) (bool, bool) {
	if g.regex == nil {
		return false, false
	}

	haystack := path
	if !utf8.ValidString(haystack) {
		haystack = ""
	}

	if !g.regex.Match([]byte(haystack)) {
		if logging() {
			logTrace(
				"%s did not match Some(%s) (via regular expression: %s)",
				logfmt.Display(path),
				logfmt.Quote(g.pattern),
				g.regex,
			)
		}

		return false, false
	}

	if logging() {
		logDebug(
			"%s matched Some(%s) (via regular expression: %s). Is ignored: %t",
			logfmt.Display(path),
			logfmt.Quote(g.pattern),
			g.regex,
			!g.isNegated,
		)
	}

	return !g.isNegated, true
}

// String returns the pattern the glob was built from, or "None" when the glob
// is empty.
func (g *Glob) String() string {
	if g.regex == nil {
		return "None"
	}

	return g.pattern
}

// Regex returns the regular expression the glob matches paths with, or an
// empty string when the glob is empty.
func (g *Glob) Regex() string {
	if g.regex == nil {
		return ""
	}

	return g.regex.String()
}
