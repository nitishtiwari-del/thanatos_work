package jinja

import (
	"strings"
	"unicode"
)

// The textwrap port implements the parts of CPython's textwrap the
// wordwrap filter reaches: wrap with expand_tabs=False,
// replace_whitespace=False, drop_whitespace=True, no indents and no
// max_lines.

// textwrapWhitespace is textwrap's _whitespace.
const textwrapWhitespace = " \t\n\r\v\f"

// textwrapWrapChunks implements _wrap_chunks with the settings the
// wordwrap filter passes: no indents, drop_whitespace=True, no
// max_lines.
func textwrapWrapChunks(chunks []string, width int, breakLongWords bool, breakOnHyphens bool) ([]string, *Error) {
	var lines []string
	if width <= 0 {
		return nil, valueError("invalid width %s (must be > 0)", pyReprOfInt(width))
	}
	// Arrange in reverse order so items can be popped from the end of
	// the stack as they are consumed.
	stack := make([]string, len(chunks))
	for i, c := range chunks {
		stack[len(chunks)-1-i] = c
	}
	for len(stack) > 0 {
		var curLine []string
		curLen := 0
		// First chunk on the line is whitespace -- drop it, unless
		// this is the very beginning of the text.
		if twIsAllWhitespace(stack[len(stack)-1]) && len(lines) > 0 {
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				break
			}
		}
		for len(stack) > 0 {
			l := twLen(stack[len(stack)-1])
			if curLen+l <= width {
				curLine = append(curLine, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
				curLen += l
			} else {
				break
			}
		}
		if len(stack) > 0 && twLen(stack[len(stack)-1]) > width {
			twHandleLongWord(&stack, &curLine, curLen, width, breakLongWords, breakOnHyphens)
			curLen = 0
			for _, c := range curLine {
				curLen += twLen(c)
			}
		}
		if len(curLine) > 0 && twIsAllWhitespace(curLine[len(curLine)-1]) {
			curLen -= twLen(curLine[len(curLine)-1])
			curLine = curLine[:len(curLine)-1]
		}
		if len(curLine) > 0 {
			lines = append(lines, strings.Join(curLine, ""))
		}
	}
	return lines, nil
}

// twLen is the length of a string in characters, the way len() measures
// the chunks _wrap_chunks works with.
func twLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

// twIsAllWhitespace reports whether the chunk is only whitespace, the
// way chunk.strip() == ” behaves for the character sets textwrap uses.
func twIsAllWhitespace(s string) bool {
	for _, r := range s {
		if !isPySpaceRune(r) {
			return false
		}
	}
	return true
}

// twHandleLongWord implements _handle_long_word.
func twHandleLongWord(stack *[]string, curLine *[]string, curLen, width int, breakLongWords, breakOnHyphens bool) {
	spaceLeft := 1
	if width >= 1 {
		spaceLeft = width - curLen
	}
	if breakLongWords {
		end := spaceLeft
		chunk := (*stack)[len(*stack)-1]
		if breakOnHyphens && twLen(chunk) > spaceLeft {
			// Break after the last hyphen, but only if there are
			// non-hyphens before it.
			hyphen := -1
			for i, r := range []rune(chunk) {
				if i >= spaceLeft {
					break
				}
				if r == '-' {
					hyphen = i
				}
			}
			if hyphen > 0 {
				if hyphen > twLen(chunk) {
					hyphen = twLen(chunk)
				}
				if twAnyNonHyphenRune([]rune(chunk)[:hyphen]) {
					end = hyphen + 1
				}
			}
		}
		*curLine = append(*curLine, twSlice(chunk, 0, end))
		(*stack)[len(*stack)-1] = twSlice(chunk, end, twLen(chunk))
	} else if len(*curLine) == 0 {
		*curLine = append(*curLine, (*stack)[len(*stack)-1])
		*stack = (*stack)[:len(*stack)-1]
	}
}

// twAnyNonHyphenRune reports whether any character is not a hyphen.
func twAnyNonHyphenRune(rs []rune) bool {
	for _, c := range rs {
		if c != '-' {
			return true
		}
	}
	return false
}

// twSlice slices a string by character position the way chunk[:end]
// does, clamping like a Python slice.
func twSlice(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > twLen(s) {
		end = twLen(s)
	}
	if end < start {
		end = start
	}
	i, n := 0, 0
	for n < start {
		_, size := decodeRune(s[i:])
		i += size
		n++
	}
	startByte := i
	for n < end {
		_, size := decodeRune(s[i:])
		i += size
		n++
	}
	return s[startByte:i]
}

// twAnyNonHyphen reports whether any character is not a hyphen.
func twAnyNonHyphen(s string) bool {
	for _, c := range s {
		if c != '-' {
			return true
		}
	}
	return false
}

// pyReprOfInt renders %r of an int for the error message.
func pyReprOfInt(n int) string {
	return itoa(n)
}

// textwrapWrap implements textwrap.wrap.
func textwrapWrap(text string, width int, breakLongWords, breakOnHyphens bool) ([]string, *Error) {
	chunks := textwrapSplitChunks(text, breakOnHyphens)
	return textwrapWrapChunks(chunks, width, breakLongWords, breakOnHyphens)
}

// filterWordwrap implements do_wordwrap.
func filterWordwrap(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	width := 79
	if v, ok := kw.Get(mkStr("width")); ok && v != nil && !isNone(v) {
		if n, err2 := indexValue(v); err2 == nil {
			width = int(n)
		}
	}
	breakLongWords := true
	if v, ok := kw.Get(mkStr("break_long_words")); ok && v != nil {
		breakLongWords = truthyOf(v)
	}
	breakOnHyphens := true
	if v, ok := kw.Get(mkStr("break_on_hyphens")); ok && v != nil {
		breakOnHyphens = truthyOf(v)
	}
	wrapstring := c.env.newlineSequence
	if v, ok := kw.Get(mkStr("wrapstring")); ok && v != nil && !isNone(v) {
		if sv, err2 := softStrValue(v); err2 == nil {
			wrapstring = sv.(strT).s
		}
	}
	// Wrap each paragraph separately and join the wrapped lines of
	// every paragraph with the wrap string.
	var parts []string
	for _, line := range pySplitLines(s.(strT).s, false) {
		wrapped, werr := textwrapWrap(line, width, breakLongWords, breakOnHyphens)
		if werr != nil {
			return nil, werr
		}
		parts = append(parts, strings.Join(wrapped, wrapstring))
	}
	return mkStr(strings.Join(parts, wrapstring)), nil
}

// twIsSpace reports the \s class of Python's re for str patterns.
func twIsSpace(c rune) bool { return isPySpaceRune(c) }

// twIsAsciiSpace reports textwrap's hardcoded ASCII whitespace set,
// the one the word characters are negated against.
func twIsAsciiSpace(c rune) bool { return strings.ContainsRune(textwrapWhitespace, c) }

// twIsWord reports the \w class: str.isalnum or underscore.
func twIsWord(c rune) bool {
	if c == '_' {
		return true
	}
	return isAlnumRune(c)
}

// twIsDigit reports the \d class: decimal digits.
func twIsDigit(c rune) bool { return unicode.Is(unicode.Nd, c) }

// twIsLetter reports the [^\d\W] class: word characters minus digits.
func twIsLetter(c rune) bool { return twIsWord(c) && !twIsDigit(c) }

// twIsWordPunct reports the [\w!"'&.,?] class.
func twIsWordPunct(c rune) bool {
	if twIsWord(c) {
		return true
	}
	switch c {
	case '!', '"', '\'', '&', '.', ',', '?':
		return true
	}
	return false
}

// textwrapSplitChunks implements _split_chunks then _split.
func textwrapSplitChunks(text string, breakOnHyphens bool) []string {
	var chunks []string
	if breakOnHyphens {
		chunks = twSplitHyphenated(text)
	} else {
		chunks = twSplitSimple(text)
	}
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}

// twSplitSimple splits on whitespace runs, keeping them.
func twSplitSimple(text string) []string {
	var out []string
	i := 0
	for i < len(text) {
		r, _ := decodeRuneAt(text, i)
		if twIsAsciiSpace(r) {
			j := i
			for j < len(text) {
				r2, s2 := decodeRuneAt(text, j)
				if !twIsAsciiSpace(r2) {
					break
				}
				j += s2
			}
			out = append(out, text[i:j])
			i = j
		} else {
			j := i
			for j < len(text) {
				r2, s2 := decodeRuneAt(text, j)
				if twIsAsciiSpace(r2) {
					break
				}
				j += s2
			}
			out = append(out, text[i:j])
			i = j
		}
	}
	return out
}

// decodeRuneAt decodes the rune at a byte index.
func decodeRuneAt(s string, i int) (rune, int) {
	if i < 0 || i >= len(s) {
		return 0, 0
	}
	r, size := decodeRune(s[i:])
	return r, size
}

// twSplitHyphenated implements the wordsep_re split: at every position
// the first of the three alternatives that matches wins, and the lazy
// word part extends until one of its terminators holds.
func twSplitHyphenated(text string) []string {
	runes := []rune(text)
	n := len(runes)
	var out []string
	pos := 0
	for pos < n {
		end, ok := twMatchAt(runes, pos)
		if !ok {
			// A non-whitespace run always matches; this only guards.
			j := pos + 1
			for j < n && !twIsSpace(runes[j]) {
				j++
			}
			out = append(out, string(runes[pos:j]))
			pos = j
			continue
		}
		out = append(out, string(runes[pos:end]))
		pos = end
	}
	return out
}

// twMatchAt returns the end index of the chunk starting at pos.
func twMatchAt(runes []rune, pos int) (int, bool) {
	n := len(runes)
	// Alternative 1: a whitespace run, \s+.
	if twIsSpace(runes[pos]) {
		j := pos + 1
		for j < n && twIsSpace(runes[j]) {
			j++
		}
		return j, true
	}
	// Alternative 2: an em-dash between words,
	// (?<=[\w!"'&.,?]) -{2,} (?=\w).
	if runes[pos] == '-' {
		j := pos
		for j < n && runes[j] == '-' {
			j++
		}
		if j-pos >= 2 && j < n && twIsWord(runes[j]) &&
			pos > 0 && twIsWordPunct(runes[pos-1]) {
			return j, true
		}
	}
	// Alternative 3: a word, possibly hyphenated. The lazy part
	// extends until one of its terminators matches.
	for p := pos + 1; p <= n; p++ {
		// A: hyphenated word break.
		if p < n && runes[p] == '-' {
			hy := p
			lookbehind := (hy-2 >= 0 && twIsLetter(runes[hy-2]) && twIsLetter(runes[hy-1])) ||
				(hy-3 >= 0 && twIsLetter(runes[hy-3]) && runes[hy-2] == '-' &&
					twIsLetter(runes[hy-1]))
			lookahead := hy+1 < n && twIsLetter(runes[hy+1]) &&
				((hy+2 < n && twIsLetter(runes[hy+2])) ||
					(hy+2 < n && runes[hy+2] == '-' && hy+3 < n && twIsLetter(runes[hy+3])))
			if lookbehind && lookahead {
				return hy + 1, true
			}
		}
		// B: end of the word.
		if p == n || twIsSpace(runes[p]) {
			return p, true
		}
		// C: em-dash after a word character,
		// (?<=[\w!"'&.,?]) (?=-{2,}\w).
		if p > pos && twIsWordPunct(runes[p-1]) && p < n && runes[p] == '-' {
			j := p
			for j < n && runes[j] == '-' {
				j++
			}
			if j-p >= 2 && j < n && twIsWord(runes[j]) {
				return p, true
			}
		}
	}
	return 0, false
}
