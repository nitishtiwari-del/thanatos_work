// Package pytextwrap reproduces CPython 3.12's textwrap.fill() with the
// default options, which is what pylatexenc's latex2text uses for its
// `fill_text` feature.
package pytextwrap

import (
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// tabSize is textwrap's default `tabsize`.
const tabSize = 8

// Fill implements textwrap.fill(text, width, initial_indent=initialIndent)
// with every other option left at its default value.  It returns the
// ValueError that CPython raises for a non-positive width.
func Fill(text string, width int, initialIndent string) (string, error) {
	lines, err := wrap(text, width, initialIndent)
	if err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

func wrap(text string, width int, initialIndent string) ([]string, error) {
	chunks := splitChunks(text)
	return wrapChunks(chunks, width, initialIndent)
}

// mungeWhitespace implements TextWrapper._munge_whitespace with expand_tabs and
// replace_whitespace both enabled: only the six ASCII whitespace characters are
// translated to a plain space.
func mungeWhitespace(text string) string {
	text = pystr.ExpandTabs(text, tabSize)
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		switch r {
		case '\t', '\n', 0x0b, 0x0c, '\r', ' ':
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func splitChunks(text string) []string {
	return splitWordsep([]rune(mungeWhitespace(text)))
}

// The chunk splitting below reproduces TextWrapper.wordsep_re, which Go's
// regexp cannot express because it uses look-behind assertions:
//
//	( ws+
//	| (?<=wp) -{2,} (?=\w)
//	| nws+? ( -(?: (?<=lt{2}-) | (?<=lt-lt-) ) (?= lt -? lt)
//	        | (?=ws|\Z)
//	        | (?<=wp) (?=-{2,}\w) )
//	)
//
// with ws = [\t\n\v\f\r ], nws its complement, wp = [\w!"'&.,?] and
// lt = [^\d\W].  Whitespace has already been folded to plain spaces by
// mungeWhitespace, so `ws` can only match a space here.

func isWs(r rune) bool { return r == ' ' }

func isLt(r rune) bool { return pystr.IsWord(r) && !pystr.IsDecimal(r) }

func isWordPunct(r rune) bool {
	switch r {
	case '!', '"', '\'', '&', '.', ',', '?':
		return true
	}
	return pystr.IsWord(r)
}

// hyphenRunToWord reports whether s[i:] starts with at least two hyphens
// followed by a word character, i.e. whether `-{2,}\w` matches at i.
func hyphenRunToWord(s []rune, i int) bool {
	n := 0
	for i+n < len(s) && s[i+n] == '-' {
		n++
	}
	return n >= 2 && i+n < len(s) && pystr.IsWord(s[i+n])
}

// matchWordsep returns the end offset of the wordsep_re match starting exactly
// at i, or -1 if the pattern does not match there.
func matchWordsep(s []rune, i int) int {
	if i >= len(s) {
		return -1
	}
	// Alternative 1: a run of whitespace.
	if isWs(s[i]) {
		j := i
		for j < len(s) && isWs(s[j]) {
			j++
		}
		return j
	}
	// Alternative 2: an em-dash between words.
	if i > 0 && isWordPunct(s[i-1]) && s[i] == '-' && hyphenRunToWord(s, i) {
		j := i
		for j < len(s) && s[j] == '-' {
			j++
		}
		return j
	}
	// Alternative 3: a word, possibly hyphenated.  `nws+?` is lazy, so try the
	// shortest run of non-whitespace first.
	for k := 1; i+k-1 < len(s); k++ {
		if isWs(s[i+k-1]) {
			break
		}
		j := i + k
		// 3a: a hyphen inside a compound word.
		if j < len(s) && s[j] == '-' && hyphenLookbehind(s, j) && hyphenLookahead(s, j+1) {
			return j + 1
		}
		// 3b: end of word.
		if j >= len(s) || isWs(s[j]) {
			return j
		}
		// 3c: followed by an em-dash.
		if j > 0 && isWordPunct(s[j-1]) && hyphenRunToWord(s, j) {
			return j
		}
	}
	return -1
}

// hyphenLookbehind checks `(?<=lt{2}-)|(?<=lt-lt-)` right after the hyphen at j.
func hyphenLookbehind(s []rune, j int) bool {
	if j >= 2 && isLt(s[j-1]) && isLt(s[j-2]) {
		return true
	}
	if j >= 3 && isLt(s[j-1]) && s[j-2] == '-' && isLt(s[j-3]) {
		return true
	}
	return false
}

// hyphenLookahead checks `(?= lt -? lt)` at position p.
func hyphenLookahead(s []rune, p int) bool {
	if p >= len(s) || !isLt(s[p]) {
		return false
	}
	q := p + 1
	if q < len(s) && s[q] == '-' {
		q++
	}
	return q < len(s) && isLt(s[q])
}

func splitWordsep(s []rune) []string {
	var chunks []string
	pos := 0
	for pos < len(s) {
		end := matchWordsep(s, pos)
		if end <= pos {
			// The pattern matches at every position of a non-empty string, but
			// stay safe against an infinite loop.
			chunks = append(chunks, string(s[pos:pos+1]))
			pos++
			continue
		}
		chunks = append(chunks, string(s[pos:end]))
		pos = end
	}
	return chunks
}

func wrapChunks(chunks []string, width int, initialIndent string) ([]string, error) {
	lines := []string{}
	if width <= 0 {
		return nil, &pylatexenc.BuiltinError{
			Class:   "ValueError",
			Message: "invalid width " + strconv.Itoa(width) + " (must be > 0)",
		}
	}

	// Arrange in reverse order so that items can be popped off the end.
	rev := make([]string, len(chunks))
	for i, c := range chunks {
		rev[len(chunks)-1-i] = c
	}

	for len(rev) > 0 {
		var curLine []string
		curLen := 0

		indent := ""
		if len(lines) == 0 {
			indent = initialIndent
		}

		w := width - pystr.RuneLen(indent)

		if pystr.Strip(rev[len(rev)-1]) == "" && len(lines) > 0 {
			rev = rev[:len(rev)-1]
		}

		for len(rev) > 0 {
			l := pystr.RuneLen(rev[len(rev)-1])
			if curLen+l <= w {
				curLine = append(curLine, rev[len(rev)-1])
				rev = rev[:len(rev)-1]
				curLen += l
			} else {
				break
			}
		}

		if len(rev) > 0 && pystr.RuneLen(rev[len(rev)-1]) > w {
			rev, curLine = handleLongWord(rev, curLine, curLen, w)
			curLen = 0
			for _, c := range curLine {
				curLen += pystr.RuneLen(c)
			}
		}

		if len(curLine) > 0 && pystr.Strip(curLine[len(curLine)-1]) == "" {
			curLine = curLine[:len(curLine)-1]
		}

		if len(curLine) > 0 {
			lines = append(lines, indent+strings.Join(curLine, ""))
		}
	}

	return lines, nil
}

func handleLongWord(rev, curLine []string, curLen, width int) ([]string, []string) {
	spaceLeft := 1
	if width >= 1 {
		spaceLeft = width - curLen
	}

	end := spaceLeft
	chunk := []rune(rev[len(rev)-1])
	if len(chunk) > spaceLeft {
		hyphen := rfindHyphen(chunk, spaceLeft)
		if hyphen > 0 && anyNonHyphen(chunk[:hyphen]) {
			end = hyphen + 1
		}
	}
	if end < 0 {
		end = 0
	}
	if end > len(chunk) {
		end = len(chunk)
	}
	curLine = append(curLine, string(chunk[:end]))
	rev[len(rev)-1] = string(chunk[end:])
	return rev, curLine
}

// rfindHyphen implements chunk.rfind('-', 0, limit).
func rfindHyphen(chunk []rune, limit int) int {
	if limit > len(chunk) {
		limit = len(chunk)
	}
	for i := limit - 1; i >= 0; i-- {
		if chunk[i] == '-' {
			return i
		}
	}
	return -1
}

func anyNonHyphen(rs []rune) bool {
	for _, r := range rs {
		if r != '-' {
			return true
		}
	}
	return false
}
