// Source tokens, ported from chameleon/tokenize.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"strings"
	"unicode/utf8"
)

// Token is a str subclass that remembers where in the source it came from.
type Token struct {
	text     string
	pos      int
	source   string
	hasSrc   bool
	filename string
}

// NewToken returns a token for a string with no source position.
func NewToken(s string) *Token {
	return &Token{text: s}
}

func newToken(s string, pos int, source string, hasSrc bool, filename string) *Token {
	return &Token{text: s, pos: pos, source: source, hasSrc: hasSrc, filename: filename}
}

// String returns the token text.
func (t *Token) String() string {
	if t == nil {
		return ""
	}
	return t.text
}

// Pos returns the code point offset of the token in its source.
func (t *Token) Pos() int {
	if t == nil {
		return 0
	}
	return t.pos
}

// Filename returns the file the token came from.
func (t *Token) Filename() string {
	if t == nil {
		return ""
	}
	return t.filename
}

// Source returns the source the token came from, if any.
func (t *Token) Source() (string, bool) {
	if t == nil {
		return "", false
	}
	return t.source, t.hasSrc
}

// SetFilename sets the token's file name.
func (t *Token) SetFilename(name string) {
	if t != nil {
		t.filename = name
	}
}

// Location returns the one-based line and zero-based column of the token.
func (t *Token) Location() (int, int) {
	if t == nil {
		return 0, 0
	}
	if !t.hasSrc {
		return 0, t.pos
	}
	rs := []rune(t.source)
	n := t.pos
	if n > len(rs) {
		n = len(rs)
	}
	line := 0
	last := -1
	for i := 0; i < n; i++ {
		if rs[i] == '\n' {
			line++
			last = i
		}
	}
	return line + 1, t.pos - last - 1
}

// derive returns a token for a substring, given byte offsets into the text.
func (t *Token) derive(text string, byteOff int) *Token {
	if t == nil {
		return NewToken(text)
	}
	return &Token{
		text:     text,
		pos:      t.pos + utf8.RuneCountInString(t.text[:byteOff]),
		source:   t.source,
		hasSrc:   t.hasSrc,
		filename: t.filename,
	}
}

// SliceBytes returns the token for text[i:j], with byte offsets.
func (t *Token) SliceBytes(i, j int) *Token {
	if t == nil {
		return nil
	}
	if i < 0 {
		i = 0
	}
	if j > len(t.text) {
		j = len(t.text)
	}
	if j < i {
		j = i
	}
	return t.derive(t.text[i:j], i)
}

// Add returns the token with another string appended, keeping the position.
func (t *Token) Add(other string) *Token {
	if t == nil {
		return NewToken(other)
	}
	return &Token{text: t.text + other, pos: t.pos, source: t.source,
		hasSrc: t.hasSrc, filename: t.filename}
}

// Replace returns the token with all occurrences of old replaced.
func (t *Token) Replace(old, new string) *Token {
	if t == nil {
		return nil
	}
	return &Token{text: strings.ReplaceAll(t.text, old, new), pos: t.pos,
		source: t.source, hasSrc: t.hasSrc, filename: t.filename}
}

// WithText returns the token with different text at the same position.
func (t *Token) WithText(text string) *Token {
	if t == nil {
		return NewToken(text)
	}
	return &Token{text: text, pos: t.pos, source: t.source, hasSrc: t.hasSrc,
		filename: t.filename}
}

// Strip returns the token with surrounding whitespace removed.
func (t *Token) Strip() *Token {
	return t.LStrip().RStrip()
}

// LStrip returns the token with leading whitespace removed, moving the
// position forward as the original does.
func (t *Token) LStrip() *Token {
	if t == nil {
		return nil
	}
	s := strings.TrimLeft(t.text, " \t\n\r\x0b\x0c")
	skipped := utf8.RuneCountInString(t.text) - utf8.RuneCountInString(s)
	return &Token{text: s, pos: t.pos + skipped, source: t.source,
		hasSrc: t.hasSrc, filename: t.filename}
}

// RStrip returns the token with trailing whitespace removed.
func (t *Token) RStrip() *Token {
	if t == nil {
		return nil
	}
	s := strings.TrimRight(t.text, " \t\n\r\x0b\x0c")
	return &Token{text: s, pos: t.pos, source: t.source, hasSrc: t.hasSrc,
		filename: t.filename}
}

// Split splits the token on a separator, tracking positions.
func (t *Token) Split(sep string) []*Token {
	if t == nil {
		return nil
	}
	parts := strings.Split(t.text, sep)
	out := make([]*Token, 0, len(parts))
	pos := t.pos
	for _, p := range parts {
		out = append(out, &Token{text: p, pos: pos, source: t.source,
			hasSrc: t.hasSrc, filename: t.filename})
		pos += utf8.RuneCountInString(p)
	}
	return out
}

// Empty reports whether the token has no text.
func (t *Token) Empty() bool { return t == nil || t.text == "" }
