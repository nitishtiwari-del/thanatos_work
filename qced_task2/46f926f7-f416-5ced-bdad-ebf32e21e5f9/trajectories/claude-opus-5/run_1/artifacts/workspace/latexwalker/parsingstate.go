package latexwalker

// ParsingState stores the information about the current parsing state that the
// walker carries along, and which every node refers back to.
type ParsingState struct {
	// S is the string that is being parsed.
	S string
	// LatexContext holds the macro, environment and specials specifications.
	LatexContext *LatexContextDb
	// InMathMode tells whether we are inside a chunk of math mode LaTeX.
	InMathMode bool
	// MathModeDelimiter is the delimiter that opened the current math mode, or
	// the empty string outside of math mode.
	MathModeDelimiter string

	runes []rune
}

func newParsingState(s string, latexContext *LatexContextDb) *ParsingState {
	return &ParsingState{
		S:            s,
		LatexContext: latexContext,
		runes:        []rune(s),
	}
}

// Runes returns the parsed string as a slice of code points.
func (p *ParsingState) Runes() []rune {
	if p.runes == nil && p.S != "" {
		p.runes = []rune(p.S)
	}
	return p.runes
}

// SubContext returns a copy of the parsing state with the math mode fields
// replaced; it corresponds to the original's sub_context().
func (p *ParsingState) SubContext(inMathMode bool, mathModeDelimiter string) *ParsingState {
	q := *p
	q.InMathMode = inMathMode
	q.MathModeDelimiter = mathModeDelimiter
	q.sanitize()
	return &q
}

func (p *ParsingState) sanitize() {
	if !p.InMathMode && p.MathModeDelimiter != "" {
		p.MathModeDelimiter = ""
	}
}
