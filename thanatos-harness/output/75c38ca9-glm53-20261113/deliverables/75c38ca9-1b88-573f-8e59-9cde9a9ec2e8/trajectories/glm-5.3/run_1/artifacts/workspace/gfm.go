package markdown2

import (
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

var delimRunsRe = pyre.MustCompile(`(\*+|_+)`, 0)

// test mirrors GFMItalicAndBoldProcessor.test.
func (p *gfmItalicAndBoldProcessor) test(text string) bool {
	return strings.Count(text, "*") > 1 || strings.Count(text, "_") > 1
}

var bodyTagRes = pyre.MustCompile(`</?(`+spanTags+`)`, pyre.DotAll)

// gfmItalicAndBoldProcessor mirrors GFMItalicAndBoldProcessor. Subclasses
// override processSpan (CodeFriendly) or sub.
type gfmItalicAndBoldProcessor struct {
	md        *Converter
	hashTable *orderedMap

	leftRightCache map[string][2]bool
	bodyCrossCache map[string]bool
	resCache       map[string]*delimRes

	// spanHook lets a subclass replace processSpan, the way Python's
	// subclasses override the method (CodeFriendly hashes _ spans).
	spanHook func(open, close, middle *pyre.Match, openSyntax, closeSyntax string) ([]string, int)
}

// delimRes holds the compiled flanking regexes for one delimiter syntax.
type delimRes struct {
	follow, notPunct, punct, preWS, preNotPunct, prePunct *pyre.Regexp
}

func (p *gfmItalicAndBoldProcessor) resFor(syntax string) *delimRes {
	if p.resCache == nil {
		p.resCache = map[string]*delimRes{}
	}
	if r, ok := p.resCache[syntax]; ok {
		return r
	}
	s := strings.ReplaceAll(syntax, "*", `\*`)
	r := &delimRes{
		follow:      pyre.MustCompile(strings.ReplaceAll(`.*%s\S`, "%s", s), pyre.DotAll),
		notPunct:    pyre.MustCompile(strings.ReplaceAll(`.*%s[\s\w]`, "%s", s), pyre.DotAll),
		punct:       pyre.MustCompile(strings.ReplaceAll(`(^|[\s\W])%s([^\s\w]|$)`, "%s", s), pyre.DotAll|pyre.MultiLine),
		preWS:       pyre.MustCompile(strings.ReplaceAll(`\S%s.*`, "%s", s), pyre.DotAll),
		preNotPunct: pyre.MustCompile(strings.ReplaceAll(`[\s\w]%s.*`, "%s", s), pyre.DotAll),
		prePunct:    pyre.MustCompile(strings.ReplaceAll(`[^\s\w]%s(\s|[^\s\w]|$)`, "%s", s), pyre.DotAll|pyre.MultiLine),
	}
	p.resCache[syntax] = r
	return r
}

// iabHashText hashes a span, recording it in the hash table. It mirrors
// Extra._hash_text of the italic-and-bold processors.
func (p *gfmItalicAndBoldProcessor) hashTextPrefixed(text string) string {
	hashed := hashText("italic-and-bold-processor" + text)
	p.hashTable.Set(hashed, text)
	return hashed
}

// run mirrors GFMItalicAndBoldProcessor.run.
func (p *gfmItalicAndBoldProcessor) run(text string) (string, error) {
	if p.hashTable == nil {
		p.hashTable = newOrderedMap()
	}
	nesting := true
	origText := ""
	for nesting && origText != hashText(text) {
		origText = hashText(text)
		nesting = false

		opens := map[string][]*pyre.Match{}
		unusedOpens := map[string]map[*pyre.Match]int{}
		unusedCloses := map[string][]*pyre.Match{}
		var tokens []string
		index := 0

		runs := delimRunsRe.FindAll(text, 0, -1)
		runIdx := 0
		nextRun := p.nextRun(runs, &runIdx)

		for nextRun != nil {
			delimRun, left, right := nextRun.run, nextRun.left, nextRun.right
			nextRun = p.nextRun(runs, &runIdx)

			syntax := delimRun.Group(1)
			emType := syntax[:1]
			if unusedOpens[emType] == nil {
				unusedOpens[emType] = map[*pyre.Match]int{}
			}

			// if not a closing run, or there are no opens to consume
			if !right || len(opens[emType]) == 0 {
				if left {
					opens[emType] = append(opens[emType], delimRun)
				}
				continue
			}

			// grab the open run. If it crosses a span, keep looking backwards
			openList := opens[emType]
			for len(openList) > 0 && p.bodyCrossesSpanBorders(openList[len(openList)-1], delimRun) {
				openList = openList[:len(openList)-1]
			}
			opens[emType] = openList
			if len(opens[emType]) == 0 {
				if left {
					opens[emType] = append(opens[emType], delimRun)
				}
				continue
			}
			popped := opens[emType][len(opens[emType])-1]
			opens[emType] = opens[emType][:len(opens[emType])-1]
			open := popped

			if open.Start() < index {
				nesting = true
				continue
			}

			openOffset := unusedOpens[emType][open]
			delete(unusedOpens[emType], open)
			openSyntax := open.Group(1)[openOffset:]

			var middle *pyre.Match

			if openSyntax != syntax {
				hasMiddle, newOpens := p.hasMiddle(opens[emType], open, delimRun,
					unusedOpens[emType], unusedCloses[emType])
				opens[emType] = newOpens
				if hasMiddle != nil {
					middle = hasMiddle.middle
					if hasMiddle.open != open {
						open = hasMiddle.open
						openOffset = unusedOpens[emType][open]
						delete(unusedOpens[emType], open)
						openSyntax = open.Group(1)[openOffset:]
					}
				} else if !p.shouldProcessImbalancedDelimiterRuns(open, delimRun,
					unusedOpens[emType], nextRun) {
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
			tokens = append(tokens, text[index:open.Start()+openOffset])

			spanFn := p.processSpan
			if p.spanHook != nil {
				spanFn = p.spanHook
			}
			span, closeSyntaxUsedChars := spanFn(open, delimRun, middle, openSyntax, syntax)
			tokens = append(tokens, span...)

			if closeSyntaxUsedChars < 0 {
				closeSyntaxUsedChars = len(syntax)
			} else if closeSyntaxUsedChars < len(syntax) {
				// if we didn't use up the entire closing delimiter, mark it as unused
				unusedOpens[emType][delimRun] = closeSyntaxUsedChars
				opens[emType] = append(opens[emType], delimRun)
			} else if closeSyntaxUsedChars < len(openSyntax) && len(opens[emType]) > 0 {
				// if we skipped an open before, perhaps it wasn't a close at the time but now is?
				prevOpen := opens[emType][len(opens[emType])-1]
				prevOpenSyntax := prevOpen.Group(1)
				if len(prevOpenSyntax) >= len(openSyntax)-closeSyntaxUsedChars {
					nesting = true
				}
			}

			// Move index to end of the used delim run
			index = delimRun.Start() + closeSyntaxUsedChars
		}

		if index < len(text) {
			tokens = append(tokens, text[index:])
		}
		text = strings.Join(tokens, "")
	}
	return text, nil
}

// middleResult is the return value of hasMiddle.
type middleResult struct {
	open   *pyre.Match
	middle *pyre.Match
}

// hasMiddle mirrors GFMItalicAndBoldProcessor.has_middle. The updated opens
// list is returned because the Python version pops from the caller's list.
func (p *gfmItalicAndBoldProcessor) hasMiddle(opens []*pyre.Match, open, close *pyre.Match,
	unusedOpens map[*pyre.Match]int, unusedCloses []*pyre.Match) (*middleResult, []*pyre.Match) {
	openOffset := unusedOpens[open]
	openSyntax := open.Group(1)[openOffset:]
	syntax := close.Group(1)

	if openSyntax < syntax && len(opens) > 0 {
		// expand the em span to the left
		if p.bodyCrossesSpanBorders(opens[len(opens)-1], open) {
			return nil, opens
		}
		middle := open
		open = opens[len(opens)-1]
		opens = opens[:len(opens)-1]
		openOffset = unusedOpens[open]
		delete(unusedOpens, open)
		openSyntax = open.Group(1)[openOffset:]
		if openSyntax == syntax {
			middle = nil
		}
		return &middleResult{open: open, middle: middle}, opens
	} else if openSyntax > syntax && len(unusedCloses) > 0 {
		var middle *pyre.Match
		for _, i := range unusedCloses {
			if open.End() < i.Start() && i.Start() < close.Start() {
				middle = i
				break
			}
		}
		return &middleResult{open: open, middle: middle}, opens
	}
	return nil, opens
}

// shouldProcessImbalancedDelimiterRuns mirrors the method of the same name.
func (p *gfmItalicAndBoldProcessor) shouldProcessImbalancedDelimiterRuns(open, close *pyre.Match,
	unusedOpens map[*pyre.Match]int, nextDelimRun *delimRun) bool {
	if nextDelimRun == nil {
		return true
	}
	openOffset := unusedOpens[open]
	openSyntax := open.Group(1)[openOffset:]
	syntax := close.Group(1)

	if openSyntax < syntax && len(syntax) >= 3 {
		return true
	}
	emType := syntax[:1]
	nextDelimRunSyntax := nextDelimRun.run.Group(1)
	if nextDelimRunSyntax[:1] != emType {
		return true
	}
	left, right := p.delimiterLeftOrRight(close)

	if openSyntax < syntax && left &&
		(!nextDelimRun.right || nextDelimRunSyntax < openSyntax+syntax) &&
		!nextDelimRun.left {
		return true
	}
	if openSyntax > syntax && right && !nextDelimRun.left && !nextDelimRun.right {
		return true
	}
	return false
}

type delimRun struct {
	run   *pyre.Match
	left  bool
	right bool
}

// nextRun mirrors _next_run.
func (p *gfmItalicAndBoldProcessor) nextRun(runs []*pyre.Match, idx *int) *delimRun {
	for *idx < len(runs) {
		run := runs[*idx]
		*idx++
		left, right := p.delimiterLeftOrRight(run)
		if left || right {
			return &delimRun{run: run, left: left, right: right}
		}
	}
	return nil
}

// delimiterLeftOrRight mirrors delimiter_left_or_right.
func (p *gfmItalicAndBoldProcessor) delimiterLeftOrRight(delimRun *pyre.Match) (bool, bool) {
	start := delimRun.Start() - 1
	if start < 0 {
		start = 0
	}
	run := pySubstr(delimRun.String(), start, delimRun.End()+1)
	return p.delimLeftOrRightCached(run, delimRun.Group(1))
}

func (p *gfmItalicAndBoldProcessor) delimLeftOrRightCached(run, syntax string) (bool, bool) {
	key := run + "\x00" + syntax
	if p.leftRightCache == nil {
		p.leftRightCache = map[string][2]bool{}
	}
	if v, ok := p.leftRightCache[key]; ok {
		return v[0], v[1]
	}
	r := p.resFor(syntax)
	left := false
	right := false
	if r.follow.MatchString(run) != nil {
		if r.notPunct.MatchString(run) != nil || r.punct.MatchString(run) != nil {
			left = true
		}
	}
	if r.preWS.MatchString(run) != nil {
		if r.preNotPunct.MatchString(run) != nil || r.prePunct.MatchString(run) != nil {
			right = true
		}
	}
	p.leftRightCache[key] = [2]bool{left, right}
	return left, right
}

// bodyCrossesSpanBorders mirrors body_crosses_span_borders.
func (p *gfmItalicAndBoldProcessor) bodyCrossesSpanBorders(open, close *pyre.Match) bool {
	text := pySubstr(open.String(), open.End(), close.Start())
	if len(text) < 7 {
		// 7 chars min is needed for '</a><a>'
		return false
	}
	if p.bodyCrossCache == nil {
		p.bodyCrossCache = map[string]bool{}
	}
	if v, ok := p.bodyCrossCache[text]; ok {
		return v
	}
	result := false
	seen := map[string]bool{}
	for _, m := range bodyTagRes.FindAll(text, 0, -1) {
		tag := m.Group(1)
		if seen[tag] {
			continue
		}
		seen[tag] = true
		if !p.md.tagIsClosed(tag, text) {
			result = true
			break
		}
	}
	p.bodyCrossCache[text] = result
	return result
}

// processSpan mirrors process_span. A returned used-chars value of -1 stands
// for the Python None.
func (p *gfmItalicAndBoldProcessor) processSpan(open, close *pyre.Match, middle *pyre.Match,
	openSyntax, closeSyntax string) ([]string, int) {
	if openSyntax == "" {
		openSyntax = open.Group(1)
	}
	middleSyntax := ""
	if middle != nil {
		middleSyntax = middle.Group(1)
	}
	if closeSyntax == "" {
		closeSyntax = close.Group(1)
	}

	// calculate what em type the inner and outer emphasis is
	outerSyntaxLength := len(pyMin2(openSyntax, closeSyntax))
	innerSyntaxLength := 0
	if middle != nil {
		innerSyntaxLength = len(pyMin2(pyMax2(openSyntax, closeSyntax), middleSyntax))
	}

	tokens := []string{
		// add anything from the opening syntax that will not be consumed
		pySliceStr(openSyntax, -(outerSyntaxLength + innerSyntaxLength)),
	}
	for i := 0; i < outerSyntaxLength%2; i++ {
		tokens = append(tokens, "<em>")
	}
	for i := 0; i < outerSyntaxLength/2; i++ {
		tokens = append(tokens, "<strong>")
	}

	if middle != nil {
		// if there is a middle em then figure out where to put the opening/closing
		// inner tags depending on the size of the opening delim run
		innerTag := "em"
		if len(middleSyntax) == 2 {
			innerTag = "strong"
		}
		if openSyntax > closeSyntax {
			tokens = append(tokens, "<"+innerTag+">")
		}
		tokens = append(tokens, pySubstr(close.String(), open.End(), middle.Start()))
		if openSyntax > closeSyntax {
			tokens = append(tokens, "</"+innerTag+">")
		} else {
			tokens = append(tokens, "<"+innerTag+">")
		}
		tokens = append(tokens, pySubstr(close.String(), middle.End(), close.Start()))
		if openSyntax < closeSyntax {
			tokens = append(tokens, "</"+innerTag+">")
		}
	} else {
		// if no middle em then it's easy. Just add the whole text body
		tokens = append(tokens, pySubstr(close.String(), open.End(), close.Start()))
	}

	// now add closing tags
	closing := ""
	for i := 0; i < outerSyntaxLength/2; i++ {
		closing += "</strong>"
	}
	for i := 0; i < outerSyntaxLength%2; i++ {
		closing += "</em>"
	}
	tokens = append(tokens, closing)

	// figure out how many chars from the closing delimiter we've actually used
	closeDelimCharsUsed := outerSyntaxLength
	if middle != nil && openSyntax < closeSyntax {
		closeDelimCharsUsed += innerSyntaxLength
	}
	return tokens, closeDelimCharsUsed
}

func pyMin2(a, b string) string {
	if a < b {
		return a
	}
	return b
}

func pyMax2(a, b string) string {
	if a > b {
		return a
	}
	return b
}

// pySliceStr slices s with a Python-style (possibly negative) stop index.
func pySliceStr(s string, stop int) string {
	if stop < 0 {
		stop += len(s)
		if stop < 0 {
			return ""
		}
	}
	if stop > len(s) {
		stop = len(s)
	}
	return s[:stop]
}

// pySubstr returns s[start:stop] with Python slice semantics: negative
// indices count from the end and both ends are clamped to the string.
func pySubstr(s string, start, stop int) string {
	n := len(s)
	if start < 0 {
		start += n
		if start < 0 {
			start = 0
		}
	}
	if stop < 0 {
		stop += n
		if stop < 0 {
			stop = 0
		}
	}
	if start > n {
		start = n
	}
	if stop > n {
		stop = n
	}
	if start >= stop {
		return ""
	}
	return s[start:stop]
}
