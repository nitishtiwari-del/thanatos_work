package markdown2

// The italic and bold processors: the GFM flanking-delimiter algorithm and
// the extras that hook into it (code-friendly, middle-word-em, strike,
// underline, telegram spoiler).

import (
	"fmt"
	"strings"
)

var (
	strongRe = mustCompileFlags(`(\*\*|__)(?=\S)(.+?[*_]?)(?<=\S)\1`, pyS)
	emRe     = mustCompileFlags(`(\*|_)(?=\S)(.*?\S)\1`, pyS)
)

// gfmProcessor is a port of markdown2.GFMItalicAndBoldProcessor.
type gfmProcessor struct {
	md         *converter
	hashTable  *orderedStrMap // for the "sub_hash" mechanism
	delimCache map[string][2]bool
	bodyCache  map[string]bool
	// mweOnly, when set, implements MiddleWordEm's hashed-delimiter trick.
	mweRe      *pyRegexp
	mweAllowed bool
	// codeFriendly implements the code-friendly extra's span processing.
	codeFriendly bool
}

func newGFMProcessor(md *converter) *gfmProcessor {
	return &gfmProcessor{md: md}
}

// hashSpanExtra is the processor's own hash (CodeFriendly._hash_text when the
// processor is in code-friendly mode).
func (g *gfmProcessor) hashSpanExtra(text string) string {
	if g.hashTable == nil {
		g.hashTable = newOrderedStrMap()
	}
	// perf: avoid calling _hash_text if we can. Lookup in existing hash table
	for _, kv := range g.hashTable.items() {
		if kv[1] == text {
			return kv[0]
		}
	}
	// add a prefix to it so we don't interfere with escaped/hashed chars
	// from other stages
	prefix := ""
	if g.codeFriendly {
		prefix = "code-friendly"
	}
	hashed := hashText(prefix + text)
	g.hashTable.set(hashed, text)
	return hashed
}

// test mirrors GFMItalicAndBoldProcessor.test (and CodeFriendly.test).
func (g *gfmProcessor) test(text string) bool {
	if strings.Count(text, "*") > 1 || strings.Count(text, "_") > 1 {
		return true
	}
	return g.hashTable != nil && md5TokenLowerRe.search([]rune(text), 0) != nil
}

// run mirrors GFMItalicAndBoldProcessor.run.
func (g *gfmProcessor) run(text string) string {
	nesting := true
	prevText := ""
	for nesting && prevText != text {
		prevText = text
		nesting = false

		opens := map[byte][]*pyMatch{'*': {}, '_': {}}
		unusedOpens := map[byte]map[*pyMatch]int{'*': {}, '_': {}}
		unusedCloses := map[byte][]*pyMatch{'*': {}, '_': {}}
		var tokens []string
		index := 0

		iter := newDelimRunIter(text)
		nextDelimRun := g.nextRun(iter)

		for nextDelimRun != nil {
			delimRun, left, right := nextDelimRun.m, nextDelimRun.left, nextDelimRun.rightFlk
			nextDelimRun = g.nextRun(iter)

			syntax := delimRun.groupStr(1)
			emType := syntax[0]

			// if not a closing run, or there are no opens to consume
			if !right || len(opens[emType]) == 0 {
				// if it can also be an opening run
				if left {
					opens[emType] = append(opens[emType], delimRun)
				}
				continue
			}

			// grab the open run. If it crosses a span, keep looking backwards
			for len(opens[emType]) > 0 && g.bodyCrossesSpanBorders(opens[emType][len(opens[emType])-1], delimRun) {
				opens[emType] = opens[emType][:len(opens[emType])-1]
			}
			if len(opens[emType]) == 0 {
				if left {
					opens[emType] = append(opens[emType], delimRun)
				}
				continue
			}
			open := opens[emType][len(opens[emType])-1]
			opens[emType] = opens[emType][:len(opens[emType])-1]

			if open.start < index {
				// this happens with things like `*(**foo**)*`. We process LTR so the strong gets
				// processed first (since that has the first closing delimiter). We now have
				// `*(<strong>foo</strong>)*` and now we get round to processing the em.
				// It's hard compare the match (against the original text var) to the processed text
				// so it's easier to just note down that nesting is detected and re-run the loop
				nesting = true
				continue
			}

			// if the opening run was joined to a previous closing run (eg: **strong***em*)
			// then re-use that previous closing run, but ignore the part that was used to
			// close the previous emphasis
			openOffset := 0
			if v, ok := unusedOpens[emType][open]; ok {
				openOffset = v
				delete(unusedOpens[emType], open)
			}
			openSyntax := open.groupStr(1)[openOffset:]

			var middle *pyMatch

			// if the delimiter runs don't match then we need to figure out how to resolve this
			if openSyntax != syntax {
				opensList := opens[emType]
				hasMiddle := g.hasMiddle(open, delimRun, &opensList, unusedOpens[emType], unusedCloses[emType])
				opens[emType] = opensList
				if hasMiddle != nil {
					middle = hasMiddle.middle
					if hasMiddle.open != open {
						// only re-assign and re-calc opening offsets if that run HAS changed
						open = hasMiddle.open
						openOffset = 0
						if v, ok := unusedOpens[emType][open]; ok {
							openOffset = v
							delete(unusedOpens[emType], open)
						}
						openSyntax = open.groupStr(1)[openOffset:]
					}
				} else if !g.shouldProcessImbalanced(open, delimRun, unusedOpens[emType], nextDelimRun) {
					// if we shouldn't process them now, save these opens for a future pass
					unusedOpens[emType][open] = openOffset
					opens[emType] = append(opens[emType], open)
					if left {
						unusedOpens[emType][delimRun] = 0
						opens[emType] = append(opens[emType], delimRun)
					} else {
						unusedCloses[emType] = append(unusedCloses[emType], delimRun)
					}
					continue
				}
			}

			// add all the text leading up to the opening delimiter
			tokens = append(tokens, string(delimRun.text()[index:open.start+openOffset]))

			span, closeSyntaxUsedChars := g.processSpan(open, delimRun, middle, openSyntax, syntax)

			tokens = append(tokens, span...)

			if closeSyntaxUsedChars < 0 {
				closeSyntaxUsedChars = len(syntax)
			} else if closeSyntaxUsedChars < len(syntax) {
				// if we didn't use up the entire closing delimiter, mark it as unused
				unusedOpens[emType][delimRun] = closeSyntaxUsedChars
				opens[emType] = append(opens[emType], delimRun)
			} else if closeSyntaxUsedChars < len(openSyntax) && len(opens[emType]) > 0 {
				// if we skipped an open before, perhaps it wasn't a close at the time but now is?
				// eg: *a->***b**
				prevOpen := opens[emType][len(opens[emType])-1]
				prevOpenSyntax := prevOpen.groupStr(1)
				if len(prevOpenSyntax) >= len(openSyntax)-closeSyntaxUsedChars {
					nesting = true
				}
			}

			// Move index to end of the used delim run
			index = delimRun.start + closeSyntaxUsedChars
		}

		if rs := []rune(text); index < len(rs) {
			// index counts runes, not bytes.
			tokens = append(tokens, string(rs[index:]))
		}

		text = strings.Join(tokens, "")
	}

	return text
}

// delimRunT is a delimiter run plus its flanking status.
type delimRunT struct {
	m        *pyMatch
	left     bool
	rightFlk bool
}

type delimRunIter struct {
	matches []*pyMatch
	pos     int
}

func newDelimRunIter(text string) *delimRunIter {
	return &delimRunIter{matches: delimiterRunRe.findAll([]rune(text), 0)}
}

var delimiterRunRe = mustCompile(`(\*+|_+)`)

func (it *delimRunIter) next() *pyMatch {
	if it.pos >= len(it.matches) {
		return nil
	}
	m := it.matches[it.pos]
	it.pos++
	return m
}

// nextRun mirrors GFMItalicAndBoldProcessor._next_run.
func (g *gfmProcessor) nextRun(iter *delimRunIter) *delimRunT {
	for {
		delimRun := iter.next()
		if delimRun == nil {
			return nil
		}
		left, right := g.delimiterLeftOrRight(delimRun)
		if left || right {
			return &delimRunT{m: delimRun, left: left, rightFlk: right}
		}
	}
}

// delimiterLeftOrRight mirrors GFMItalicAndBoldProcessor.delimiter_left_or_right.
func (g *gfmProcessor) delimiterLeftOrRight(delimRun *pyMatch) (bool, bool) {
	text := delimRun.text()
	lo := delimRun.start - 1
	if lo < 0 {
		lo = 0
	}
	hi := delimRun.end + 1
	if hi > len(text) {
		hi = len(text)
	}
	run := string(text[lo:hi])
	syntax := delimRun.groupStr(1)
	return g.delimiterLeftOrRightCached(run, syntax)
}

func (g *gfmProcessor) delimiterLeftOrRightCached(run, syntax string) (bool, bool) {
	if g.delimCache == nil {
		g.delimCache = map[string][2]bool{}
	}
	if v, ok := g.delimCache[run+"\x00"+syntax]; ok {
		return v[0], v[1]
	}
	l, r := g.delimiterLeftOrRightImpl(run, syntax)
	g.delimCache[run+"\x00"+syntax] = [2]bool{l, r}
	return l, r
}

// delimiterLeftOrRightImpl mirrors the cached _delimiter_left_or_right.
func (g *gfmProcessor) delimiterLeftOrRightImpl(run, syntax string) (bool, bool) {
	syntaxRe := strings.ReplaceAll(syntax, "*", `\*`)

	m1 := mustCompileFlags(`.*`+syntaxRe+`\S`, pyS).match([]rune(run), 0) != nil
	var left bool
	if m1 {
		m2 := mustCompileFlags(`.*`+syntaxRe+`[\s\w]`, pyS).match([]rune(run), 0) != nil
		m3 := mustCompileFlags(`(^|[\s\W])`+syntaxRe+`([^\s\w]|$)`, pyS|pyM).match([]rune(run), 0) != nil
		left = m2 || m3
	}

	var right bool
	r1 := mustCompileFlags(`\S`+syntaxRe+`.*`, pyS).match([]rune(run), 0) != nil
	if r1 {
		r2 := mustCompileFlags(`[\s\w]`+syntaxRe+`.*`, pyS).match([]rune(run), 0) != nil
		r3 := mustCompileFlags(`[^\s\w]`+syntaxRe+`(\s|[^\s\w]|$)`, pyS|pyM).match([]rune(run), 0) != nil
		right = r2 || r3
	}

	return left, right
}

// bodyCrossesSpanBorders mirrors GFMItalicAndBoldProcessor.body_crosses_span_borders.
func (g *gfmProcessor) bodyCrossesSpanBorders(open, close *pyMatch) bool {
	text := string(open.text()[open.end:close.start])
	if len(text) < 7 {
		// 7 chars min is needed for '</a><a>'
		return false
	}
	if g.bodyCache == nil {
		g.bodyCache = map[string]bool{}
	}
	if v, ok := g.bodyCache[text]; ok {
		return v
	}
	result := false
	tags := map[string]bool{}
	for _, m := range spanTagRe.findAll([]rune(text), 0) {
		tags[m.groupStr(1)] = true
	}
	for tag := range tags {
		if !g.md.tagIsClosed(tag, text) {
			result = true
			break
		}
	}
	g.bodyCache[text] = result
	return result
}

var spanTagRe = mustCompile(fmt.Sprintf(`</?(%s)`, spanTags))

// processSpan mirrors GFMItalicAndBoldProcessor.process_span.
func (g *gfmProcessor) processSpan(open, close *pyMatch, middle *pyMatch, openSyntax, closeSyntax string) ([]string, int) {
	if g.codeFriendly {
		// CodeFriendly.process_span
		text := string(open.text()[open.start:close.end])

		if strings.Contains(openSyntax, "_") {
			// if using _this_ syntax, hash it to avoid processing, but don't hash the
			// contents incase of nested syntax
			text = string(underscoreRunRe.sub([]rune(text), func(m *pyMatch) []rune {
				return []rune(g.hashSpanExtra(m.subtext()))
			}))
			return []string{text}, -1
		} else if strings.Contains(text, "_") {
			// if the text within the bold/em markers contains '_' then hash those chars to
			// protect them from em_re
			// Python slices text[len(open_syntax):-len(close_syntax)].
			bodyStart := len(openSyntax)
			bodyEnd := len(text) - len(closeSyntax)
			if bodyEnd < bodyStart {
				bodyEnd = bodyStart
			}
			body := text[bodyStart:bodyEnd]
			body = strings.ReplaceAll(body, "__", g.hashSpanExtra("__"))
			body = strings.ReplaceAll(body, "_", g.hashSpanExtra("_"))
			return []string{openSyntax, body, closeSyntax}, -1
		}
	}

	middleSyntax := ""
	if middle != nil {
		middleSyntax = middle.groupStr(1)
	}

	// calculate what em type the inner and outer emphasis is
	outerSyntaxLength := len(pyMin(openSyntax, closeSyntax))
	innerSyntaxLength := 0
	if middle != nil {
		innerSyntaxLength = len(pyMin(pyMax(openSyntax, closeSyntax), middleSyntax))
	}

	tokens := []string{
		// add anything from the opening syntax that will not be consumed
		// eg: **one*
		pySliceEnd(openSyntax, -(outerSyntaxLength + innerSyntaxLength)),
		// add opening tags
		strings.Repeat("<em>", outerSyntaxLength%2),
		strings.Repeat("<strong>", outerSyntaxLength/2),
	}

	if middle != nil {
		// if there is a middle em (eg: ***abc*def**) then do some wrangling to figure
		// out where to put the opening/closing inner tags depending on the size of the
		// opening delim run
		innerTag := "em"
		if len(middleSyntax) == 2 {
			innerTag = "strong"
		}
		if openSyntax > closeSyntax {
			tokens = append(tokens, fmt.Sprintf("<%s>", innerTag))
		}

		tokens = append(tokens, string(close.text()[open.end:middle.start]))

		if openSyntax > closeSyntax {
			tokens = append(tokens, fmt.Sprintf("</%s>", innerTag))
		} else {
			tokens = append(tokens, fmt.Sprintf("<%s>", innerTag))
		}

		tokens = append(tokens, string(close.text()[middle.end:close.start]))

		if openSyntax < closeSyntax {
			tokens = append(tokens, fmt.Sprintf("</%s>", innerTag))
		}
	} else {
		// if no middle em then it's easy. Just add the whole text body
		tokens = append(tokens, string(close.text()[open.end:close.start]))
	}

	// now add closing tags
	tokens = append(tokens,
		strings.Repeat("</strong>", outerSyntaxLength/2)+
			strings.Repeat("</em>", outerSyntaxLength%2))

	// figure out how many chars from the closing delimiter we've actually used
	closeDelimCharsUsed := outerSyntaxLength
	if middle != nil && openSyntax < closeSyntax {
		// if there's a middle part and it's right-aligned then add that on
		closeDelimCharsUsed += innerSyntaxLength
	}

	return tokens, closeDelimCharsUsed
}

var underscoreRunRe = mustCompile(`_+`)

// hasMiddle mirrors GFMItalicAndBoldProcessor.has_middle. opens is a pointer
// because the original pops from the caller's list.
func (g *gfmProcessor) hasMiddle(open, close *pyMatch, opens *[]*pyMatch, unusedOpens map[*pyMatch]int, unusedCloses []*pyMatch) *hasMiddleT {
	openOffset := 0
	if v, ok := unusedOpens[open]; ok {
		openOffset = v
	}
	openSyntax := open.groupStr(1)[openOffset:]

	syntax := close.groupStr(1)

	var middle *pyMatch
	if openSyntax < syntax && len(*opens) > 0 {
		// expand the em span to the left, meaning we're covering additional chars.
		// check we don't cross an existing span border
		if g.bodyCrossesSpanBorders((*opens)[len(*opens)-1], open) {
			return nil
		}

		middle = open

		open = (*opens)[len(*opens)-1]
		*opens = (*opens)[:len(*opens)-1]
		openOffset = 0
		if v, ok := unusedOpens[open]; ok {
			openOffset = v
			delete(unusedOpens, open)
		}
		openSyntax = open.groupStr(1)[openOffset:]

		if openSyntax == syntax {
			// if it turns out the previous open is a perfect match then ignore the middle part
			// eg: **foo*bar**
			middle = nil
		}
	} else if openSyntax > syntax && len(unusedCloses) > 0 {
		// check if there is a previous closing delim run in the current body
		// since this is already within the body we don't need to do a cross-span border check
		// as we're not expanding into new ground and that is covered later
		for _, i := range unusedCloses {
			if open.end < i.start && i.start < close.start {
				middle = i
				break
			}
		}
	} else {
		return nil
	}

	return &hasMiddleT{open: open, middle: middle}
}

// hasMiddleT is the (open, middle) pair returned by hasMiddle.
type hasMiddleT struct {
	open   *pyMatch
	middle *pyMatch
}

// shouldProcessImbalanced mirrors
// GFMItalicAndBoldProcessor.should_process_imbalanced_delimiter_runs.
func (g *gfmProcessor) shouldProcessImbalanced(open, close *pyMatch, unusedOpens map[*pyMatch]int, nextDelimRun *delimRunT) bool {
	// if no delimiter run after then close span immediately
	if nextDelimRun == nil {
		return true
	}

	openOffset := 0
	if v, ok := unusedOpens[open]; ok {
		openOffset = v
	}
	openSyntax := open.groupStr(1)[openOffset:]
	syntax := close.groupStr(1)

	if openSyntax < syntax && len(syntax) >= 3 {
		// if closing syntax is bigger and its >= three long then focus on closing any
		// open em spans
		return true
	}

	emType := syntax[0]
	nextDelimRunSyntax := nextDelimRun.m.groupStr(1)
	// if next run is of a different syntax
	if nextDelimRunSyntax[0] != emType {
		return true
	}

	left, right := g.delimiterLeftOrRight(close)

	if openSyntax < syntax && (
	// if this run can be an opener, but the next run won't close both of them
	(left && (!nextDelimRun.rightFlk || len(nextDelimRunSyntax) < len(openSyntax)+len(syntax))) &&
		// if the next run is not an opener and won't consume this run
		!nextDelimRun.left) {
		return true
	}

	if openSyntax > syntax && (
	// if this run can be a closer, but the next run is not a fresh opener
	(right && !nextDelimRun.left) &&
		// if the next run is not a closer
		!nextDelimRun.rightFlk) {
		return true
	}

	// if there are no unused opens or closes to use up then this is just imbalanced.
	// mark as unused and leave for later processing
	return false
}

func pyMin(a, b string) string {
	if a < b {
		return a
	}
	return b
}

func pyMax(a, b string) string {
	if a > b {
		return a
	}
	return b
}

// doItalicsAndBold mirrors Markdown._do_italics_and_bold.
func (c *converter) doItalicsAndBold(text string) string {
	return c.markStage(stageItalicAndBold, func(s string) string {
		if c.iab == nil {
			c.iab = newGFMProcessor(c)
		}
		if c.iab.test(s) {
			s = c.iab.run(s)
		}
		return s
	}, text)
}

// iabPushHashes pushes the italic/bold processor's hashed values back.
func (c *converter) iabPushHashes(text string) string {
	if c.iab == nil || c.iab.hashTable == nil {
		return text
	}
	origText := ""
	for text != origText {
		origText = text
		for _, kv := range c.iab.hashTable.items() {
			text = strings.ReplaceAll(text, kv[0], kv[1])
		}
	}
	return text
}

// iabTestPost mirrors ItalicAndBoldProcessor.test for the post-stage.
func (c *converter) iabTestPost(text string) bool {
	return c.iab != nil && c.iab.hashTable != nil &&
		md5TokenLowerRe.search([]rune(text), 0) != nil
}

var md5TokenLowerRe = mustCompile(`md5-[0-9a-z]{32}`)
