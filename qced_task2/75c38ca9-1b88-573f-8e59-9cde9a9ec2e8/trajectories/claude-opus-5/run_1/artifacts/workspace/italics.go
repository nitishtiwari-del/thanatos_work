package markdown2

import (
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

var (
	delimRunRe    = pyre.MustCompile(`(\*+|_+)`, 0)
	hashAnyRe     = pyre.MustCompile(`md5-[0-9a-z]{32}`, 0)
	spanTagOpenRe = pyre.MustCompile(`</?(`+spanTags+`)`, 0)
)

// delimRun is a run of emphasis delimiters with its flanking information.
type delimRun struct {
	m           *pyre.Match
	left, right bool
}

// gfmItalicAndBoldProcessor converts emphasis syntax, covering the edge cases
// of GitHub Flavoured Markdown.
type gfmItalicAndBoldProcessor struct {
	md        *Converter
	options   map[string]any
	hashTable *ordMap

	// processSpan builds the tokens for one emphasis span. Subclasses
	// override it; it returns the tokens and the number of characters of the
	// closing delimiter that were consumed (ok is false for "all of them").
	processSpan func(open, close, middle *pyre.Match, openSyntax, closeSyntax string) (tokens []string, used int, ok bool)

	flankCache map[string][2]bool
	crossCache map[string]bool
}

func newGFMItalicAndBoldProcessor(md *Converter, options any) *gfmItalicAndBoldProcessor {
	p := &gfmItalicAndBoldProcessor{
		md:         md,
		options:    extraOptions(options),
		hashTable:  newOrdMap(),
		flankCache: map[string][2]bool{},
		crossCache: map[string]bool{},
	}
	p.processSpan = p.defaultProcessSpan
	return p
}

func (p *gfmItalicAndBoldProcessor) test(text string) bool {
	return strings.Count(text, "*") > 1 || strings.Count(text, "_") > 1
}

func (p *gfmItalicAndBoldProcessor) run(text string) string {
	nesting := true
	origText := ""
	first := true
	for nesting && (first || origText != text) {
		first = false
		origText = text
		nesting = false

		// Mapping of em type to the list of opening runs of that type.
		opens := map[byte][]*pyre.Match{'*': nil, '_': nil}
		// Unused opening runs mapped to the number of characters of the run
		// that have been consumed so far.
		unusedOpens := map[byte]map[*pyre.Match]int{'*': {}, '_': {}}
		// Closing delimiter runs that have not been fully consumed.
		unusedCloses := map[byte][]*pyre.Match{'*': nil, '_': nil}

		var tokens []string
		index := 0

		runs := p.delimiterRuns(text)
		runIdx := 0
		nextRun := func() *delimRun {
			for runIdx < len(runs) {
				r := runs[runIdx]
				runIdx++
				return r
			}
			return nil
		}

		cur := nextRun()
		for cur != nil {
			delim, left, right := cur.m, cur.left, cur.right
			next := nextRun()
			cur = next

			syntax := delim.Group(1)
			emType := syntax[0]

			// If this is not a closing run, or there are no opens to consume.
			if !right || len(opens[emType]) == 0 {
				if left {
					opens[emType] = append(opens[emType], delim)
				}
				continue
			}

			// Grab the open run; if it crosses a span, keep looking back.
			for len(opens[emType]) > 0 && p.bodyCrossesSpanBorders(opens[emType][len(opens[emType])-1], delim) {
				opens[emType] = opens[emType][:len(opens[emType])-1]
			}
			if len(opens[emType]) == 0 {
				if left {
					opens[emType] = append(opens[emType], delim)
				}
				continue
			}
			open := opens[emType][len(opens[emType])-1]
			opens[emType] = opens[emType][:len(opens[emType])-1]

			if open.Start() < index {
				// Happens with things like `*(**foo**)*`: the strong is
				// processed first, so note the nesting and re-run the loop.
				nesting = true
				continue
			}

			// If the opening run was joined to a previous closing run then
			// re-use it, ignoring the part already used.
			openOffset := popOffset(unusedOpens[emType], open)
			openSyntax := open.Group(1)[openOffset:]

			var middle *pyre.Match

			if openSyntax != syntax {
				newOpen, mid, ok := p.hasMiddle(open, delim, &opens, unusedOpens[emType], unusedCloses[emType], emType)
				if ok {
					middle = mid
					if newOpen != open {
						open = newOpen
						openOffset = popOffset(unusedOpens[emType], open)
						openSyntax = open.Group(1)[openOffset:]
					}
				} else if !p.shouldProcessImbalanced(open, delim, unusedOpens[emType], next) {
					// Save these opens for a future pass.
					unusedOpens[emType][open] = openOffset
					opens[emType] = append(opens[emType], open)
					if left {
						unusedOpens[emType][delim] = 0
						opens[emType] = append(opens[emType], delim)
					} else {
						unusedCloses[emType] = append(unusedCloses[emType], delim)
					}
					continue
				}
			}

			// Add all the text leading up to the opening delimiter.
			tokens = append(tokens, pySliceStr(delim.Str, index, open.Start()+openOffset))

			span, closeUsed, ok := p.processSpan(open, delim, middle, openSyntax, syntax)
			tokens = append(tokens, span...)

			switch {
			case !ok:
				closeUsed = len(syntax)
			case closeUsed < len(syntax):
				// Part of the closing delimiter is unused.
				unusedOpens[emType][delim] = closeUsed
				opens[emType] = append(opens[emType], delim)
			case closeUsed < len(openSyntax) && len(opens[emType]) > 0:
				// If we skipped an open before, perhaps it wasn't a close at
				// the time but now is (eg: `*a->***b**`).
				prevOpen := opens[emType][len(opens[emType])-1]
				if len(prevOpen.Group(1)) >= len(openSyntax)-closeUsed {
					nesting = true
				}
			}

			index = delim.Start() + closeUsed
		}

		if index < len(text) {
			tokens = append(tokens, text[index:])
		}
		text = strings.Join(tokens, "")
	}
	return text
}

func popOffset(m map[*pyre.Match]int, key *pyre.Match) int {
	v, ok := m[key]
	if !ok {
		return 0
	}
	delete(m, key)
	return v
}

// defaultProcessSpan builds the tokens for an emphasis span.
func (p *gfmItalicAndBoldProcessor) defaultProcessSpan(open, close, middle *pyre.Match, openSyntax, closeSyntax string) ([]string, int, bool) {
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

	// Work out the em type of the inner and outer emphasis.
	outerLen := len(pyMin(openSyntax, closeSyntax))
	innerLen := 0
	if middle != nil {
		innerLen = len(pyMin(pyMax(openSyntax, closeSyntax), middleSyntax))
	}

	tokens := []string{
		// Anything from the opening syntax that will not be consumed.
		pySliceStr(openSyntax, 0, len(openSyntax)-(outerLen+innerLen)),
		strings.Repeat("<em>", outerLen%2),
		strings.Repeat("<strong>", outerLen/2),
	}

	if middle != nil {
		// Work out where to put the inner tags depending on the size of the
		// opening delimiter run.
		innerTag := "em"
		if len(middleSyntax) == 2 {
			innerTag = "strong"
		}
		if openSyntax > closeSyntax {
			tokens = append(tokens, "<"+innerTag+">")
		}
		tokens = append(tokens, pySliceStr(close.Str, open.End(), middle.Start()))
		if openSyntax > closeSyntax {
			tokens = append(tokens, "</"+innerTag+">")
		} else {
			tokens = append(tokens, "<"+innerTag+">")
		}
		tokens = append(tokens, pySliceStr(close.Str, middle.End(), close.Start()))
		if openSyntax < closeSyntax {
			tokens = append(tokens, "</"+innerTag+">")
		}
	} else {
		tokens = append(tokens, pySliceStr(close.Str, open.End(), close.Start()))
	}

	tokens = append(tokens, strings.Repeat("</strong>", outerLen/2)+strings.Repeat("</em>", outerLen%2))

	closeUsed := outerLen
	if middle != nil && openSyntax < closeSyntax {
		closeUsed += innerLen
	}
	return tokens, closeUsed, true
}

func pyMin(a, b string) string {
	if a <= b {
		return a
	}
	return b
}

func pyMax(a, b string) string {
	if a >= b {
		return a
	}
	return b
}

// hasMiddle checks whether an emphasis span has a middle delimiter run, which
// may change the outer tags. It reports false when there is none.
func (p *gfmItalicAndBoldProcessor) hasMiddle(
	open, close *pyre.Match, opens *map[byte][]*pyre.Match,
	unusedOpens map[*pyre.Match]int, unusedCloses []*pyre.Match, emType byte,
) (*pyre.Match, *pyre.Match, bool) {
	openOffset := unusedOpens[open]
	openSyntax := open.Group(1)[openOffset:]
	syntax := close.Group(1)

	list := (*opens)[emType]
	var middle *pyre.Match
	switch {
	case openSyntax < syntax && len(list) > 0:
		// Expand the em span to the left: check we don't cross a span border.
		if p.bodyCrossesSpanBorders(list[len(list)-1], open) {
			return nil, nil, false
		}
		middle = open
		open = list[len(list)-1]
		(*opens)[emType] = list[:len(list)-1]
		openOffset = popOffset(unusedOpens, open)
		openSyntax = open.Group(1)[openOffset:]
		if openSyntax == syntax {
			// The previous open is a perfect match, ignore the middle part.
			middle = nil
		}
	case openSyntax > syntax && len(unusedCloses) > 0:
		// Check if there is a previous closing delim run in the current body.
		for _, i := range unusedCloses {
			if open.End() < i.Start() && i.Start() < close.Start() {
				middle = i
				break
			}
		}
	default:
		return nil, nil, false
	}

	return open, middle, true
}

// shouldProcessImbalanced reports whether an imbalanced delimiter run should
// be consumed now rather than left for a later pass.
func (p *gfmItalicAndBoldProcessor) shouldProcessImbalanced(
	open, close *pyre.Match, unusedOpens map[*pyre.Match]int, next *delimRun,
) bool {
	// If there is no delimiter run after then close the span immediately.
	if next == nil {
		return true
	}

	openOffset := unusedOpens[open]
	openSyntax := open.Group(1)[openOffset:]
	syntax := close.Group(1)

	if openSyntax < syntax && len(syntax) >= 3 {
		// The closing syntax is bigger and at least three long, so focus on
		// closing any open em spans.
		return true
	}

	emType := syntax[0]
	nextSyntax := next.m.Group(1)
	if nextSyntax[0] != emType {
		return true
	}

	left, right := p.delimiterLeftOrRight(close)

	if openSyntax < syntax &&
		// This run can be an opener, but the next run won't close both.
		(left && (!next.right || nextSyntax < openSyntax+syntax)) &&
		// The next run is not an opener and won't consume this run.
		!next.left {
		return true
	}

	if openSyntax > syntax &&
		// This run can be a closer, but the next run is not a fresh opener.
		(right && !next.left) &&
		// The next run is not a closer.
		!next.right {
		return true
	}

	// Just imbalanced: mark as unused and leave for later processing.
	return false
}

// delimiterLeftOrRight reports whether a delimiter run is left and/or right
// flanking.
func (p *gfmItalicAndBoldProcessor) delimiterLeftOrRight(delim *pyre.Match) (bool, bool) {
	start := delim.Start() - 1
	if start < 0 {
		start = 0
	}
	end := delim.End() + 1
	if end > len(delim.Str) {
		end = len(delim.Str)
	}
	return p.flanking(delim.Str[start:end], delim.Group(1))
}

// flanking is the cached core of delimiterLeftOrRight.
func (p *gfmItalicAndBoldProcessor) flanking(run, syntax string) (bool, bool) {
	key := run + "\x00" + syntax
	if v, ok := p.flankCache[key]; ok {
		return v[0], v[1]
	}
	syntaxRe := strings.ReplaceAll(syntax, "*", `\*`)

	left := match(`.*`+syntaxRe+`\S`, pyre.DotAll, run) &&
		(match(`.*`+syntaxRe+`[\s\w]`, pyre.DotAll, run) ||
			match(`(^|[\s\W])`+syntaxRe+`([^\s\w]|$)`, pyre.DotAll|pyre.Multiline, run))

	right := match(`\S`+syntaxRe+`.*`, pyre.DotAll, run) &&
		(match(`[\s\w]`+syntaxRe+`.*`, pyre.DotAll, run) ||
			match(`[^\s\w]`+syntaxRe+`(\s|[^\s\w]|$)`, pyre.DotAll|pyre.Multiline, run))

	p.flankCache[key] = [2]bool{left, right}
	return left, right
}

var matchCache = map[string]*pyre.Regexp{}

// match compiles (and caches) a pattern and anchors it at the start of s.
func match(pattern string, flags pyre.Flags, s string) bool {
	key := string(rune(flags)) + pattern
	re, ok := matchCache[key]
	if !ok {
		re = pyre.MustCompile(pattern, flags)
		matchCache[key] = re
	}
	return re.MatchAt(s, 0) != nil
}

// bodyCrossesSpanBorders reports whether the body of an emphasis crosses an
// HTML span border, which would make it invalid.
func (p *gfmItalicAndBoldProcessor) bodyCrossesSpanBorders(open, close *pyre.Match) bool {
	text := pySliceStr(open.Str, open.End(), close.Start())
	if len(text) < 7 {
		// 7 chars min is needed for '</a><a>'
		return false
	}
	if v, ok := p.crossCache[text]; ok {
		return v
	}
	result := false
	seen := map[string]bool{}
	for _, m := range spanTagOpenRe.FindAll(text) {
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
	p.crossCache[text] = result
	return result
}

// delimiterRuns returns the flanking delimiter runs of the text.
func (p *gfmItalicAndBoldProcessor) delimiterRuns(text string) []*delimRun {
	var out []*delimRun
	for _, m := range delimRunRe.FindAll(text) {
		left, right := p.delimiterLeftOrRight(m)
		if left || right {
			out = append(out, &delimRun{m: m, left: left, right: right})
		}
	}
	return out
}
