package latexwalker

import (
	"sort"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// Options holds the keyword arguments of the original's LatexWalker
// constructor.  A nil LatexContext means the default database.
type Options struct {
	LatexContext    *LatexContextDb
	TolerantParsing bool
	StrictBraces    bool
}

// DefaultOptions returns the original's default options.
func DefaultOptions() Options {
	return Options{TolerantParsing: true}
}

// LatexWalker parses a string as LaTeX markup.
type LatexWalker struct {
	// S is the string that is being parsed.  Do not modify it.
	S string
	// TolerantParsing makes the parser ignore syntax errors rather than
	// reporting them.
	TolerantParsing bool
	// StrictBraces reports a closing brace encountered where an expression was
	// expected.
	StrictBraces bool
	// DefaultParsingState is the parsing state that the methods use when they
	// are given none.
	DefaultParsingState *ParsingState

	runes      []rune
	lineStarts []int
}

// NewLatexWalker returns a walker for the given LaTeX code.
func NewLatexWalker(s string, opts Options) *LatexWalker {
	latexContext := opts.LatexContext
	if latexContext == nil {
		latexContext = GetDefaultLatexContextDb()
	}
	ps := newParsingState(s, latexContext)
	return &LatexWalker{
		S:                   s,
		TolerantParsing:     opts.TolerantParsing,
		StrictBraces:        opts.StrictBraces,
		DefaultParsingState: ps,
		runes:               ps.Runes(),
	}
}

// MakeParsingState returns a new parsing state for the string and the latex
// context of this walker, with the given math mode fields.
func (w *LatexWalker) MakeParsingState(inMathMode bool, mathModeDelimiter string) *ParsingState {
	return w.DefaultParsingState.SubContext(inMathMode, mathModeDelimiter)
}

func (w *LatexWalker) parsingStateOrDefault(ps *ParsingState) *ParsingState {
	if ps == nil {
		return w.MakeParsingState(false, "")
	}
	return ps
}

// PosToLinenoColno returns the line and column number of the given position.
// Line numbers start at 1 and column numbers at 0.
func (w *LatexWalker) PosToLinenoColno(pos int) (int, int) {
	if w.lineStarts == nil {
		starts := []int{0}
		for i, r := range w.runes {
			if r == '\n' {
				starts = append(starts, i+1)
			}
		}
		w.lineStarts = starts
	}
	if pos < 0 {
		pos = 0
	}
	lineNo := sort.SearchInts(w.lineStarts, pos+1) - 1
	if lineNo < 0 {
		lineNo = 0
	}
	return 1 + lineNo, pos - w.lineStarts[lineNo]
}

func (w *LatexWalker) parseError(msg string, pos int) *ParseError {
	lineno, colno := w.PosToLinenoColno(pos)
	return &ParseError{
		Msg:    msg,
		S:      w.S,
		Pos:    pos,
		Lineno: lineno,
		Colno:  colno,
	}
}

// GetToken parses a single token at position pos.
//
// includeBraceChars gives additional pairs of single characters to treat as
// braces; the pair ("{", "}") is always considered.  If environments is false,
// `\begin` and `\end` are reported as plain macro tokens.
func (w *LatexWalker) GetToken(pos int, includeBraceChars [][2]string, environments bool,
	ps *ParsingState) (*Token, error) {

	ps = w.parsingStateOrDefault(ps)

	braceChars := make([][2]string, 0, 1+len(includeBraceChars))
	braceChars = append(braceChars, [2]string{"{", "}"})
	braceChars = append(braceChars, includeBraceChars...)

	s := w.runes

	spaceStart := pos
	for pos < len(s) && pystr.IsSpace(s[pos]) {
		pos++
		// Two newlines indicate a new paragraph.
		if pos-spaceStart >= 2 && s[pos-1] == '\n' && s[pos-2] == '\n' {
			return &Token{
				Tok:      "char",
				Arg:      "\n\n",
				Pos:      pos - 2,
				Len:      2,
				PreSpace: sub(s, spaceStart, pos-2),
			}, nil
		}
	}
	preSpace := sub(s, spaceStart, pos)

	if pos >= len(s) {
		return nil, &EndOfStreamError{FinalSpace: preSpace}
	}

	// In tolerant parsing mode this method must not report a parse error;
	// instead it returns a placeholder chars token so that the caller can
	// recover as early as possible.
	tokenParseError := func(msg string, length int, placeholder string) (*Token, error) {
		e := w.parseError(msg, pos)
		if w.TolerantParsing {
			return &Token{
				Tok:      "char",
				Arg:      placeholder,
				Pos:      pos,
				Len:      length,
				PreSpace: preSpace,
			}, nil
		}
		return nil, e
	}

	if s[pos] == '\\' {
		if pos+1 >= len(s) {
			return nil, &EndOfStreamError{}
		}
		macro := string(s[pos+1])
		isalphamacro := false
		i := 2
		if pystr.IsAlpha(s[pos+1]) {
			isalphamacro = true
			var b strings.Builder
			b.WriteString(macro)
			for pos+i < len(s) && pystr.IsAlpha(s[pos+i]) {
				b.WriteRune(s[pos+i])
				i++
			}
			macro = b.String()
		}

		// Special treatment for \( ... \) and \[ ... \]
		if macro == "[" || macro == "]" {
			return &Token{Tok: "mathmode_display", Arg: "\\" + macro,
				Pos: pos, Len: i, PreSpace: preSpace}, nil
		}
		if macro == "(" || macro == ")" {
			return &Token{Tok: "mathmode_inline", Arg: "\\" + macro,
				Pos: pos, Len: i, PreSpace: preSpace}, nil
		}

		if environments && (macro == "begin" || macro == "end") {
			envName, matchEnd, ok := matchEnvironmentName(s, pos+i)
			if !ok {
				return tokenParseError(
					`Bad \`+macro+` macro: expected {environmentname}`, i, "\\"+macro)
			}
			tok := "begin_environment"
			if macro == "end" {
				tok = "end_environment"
			}
			return &Token{Tok: tok, Arg: envName, Pos: pos, Len: i + matchEnd,
				PreSpace: preSpace}, nil
		}

		postSpace := ""
		if isalphamacro {
			// LaTeX does not consume space after non-alpha macros, like \&.
			start := pos + i
			for pos+i < len(s) && pystr.IsSpace(s[pos+i]) {
				i++
				if pos+i-start >= 2 && s[pos+i-1] == '\n' && s[pos+i-2] == '\n' {
					// Two newlines signal a new paragraph, so they are not part
					// of the macro's post space.
					i -= 2
					break
				}
			}
			postSpace = sub(s, start, pos+i)
		}

		return &Token{Tok: "macro", Arg: macro, Pos: pos, Len: i,
			PreSpace: preSpace, PostSpace: postSpace}, nil
	}

	if s[pos] == '%' {
		start, end, extraSpaceIsNewline, found := searchCommentEnd(s, pos)
		var arglen, mlen int
		var mspace string
		if found {
			if extraSpaceIsNewline {
				// A newline immediately following the first one starts a new
				// paragraph.
				arglen = start - pos
				mlen = start - pos
				mspace = ""
			} else {
				arglen = start - pos
				mlen = end - pos
				mspace = sub(s, start, end)
			}
		} else {
			arglen = len(s) - pos
			mlen = arglen
			mspace = ""
		}
		return &Token{Tok: "comment", Arg: sub(s, pos+1, pos+arglen),
			Pos: pos, Len: mlen, PreSpace: preSpace, PostSpace: mspace}, nil
	}

	for _, bc := range braceChars {
		if bc[0] != "" && string(s[pos]) == bc[0] {
			return &Token{Tok: "brace_open", Arg: string(s[pos]), Pos: pos, Len: 1,
				PreSpace: preSpace}, nil
		}
	}
	for _, bc := range braceChars {
		if bc[1] != "" && string(s[pos]) == bc[1] {
			return &Token{Tok: "brace_close", Arg: string(s[pos]), Pos: pos, Len: 1,
				PreSpace: preSpace}, nil
		}
	}

	if hasPrefixRunes(s, pos, "$$") {
		// Inside an open '$'-delimited math mode, '$$' is two single '$'s.
		if !(ps.InMathMode && ps.MathModeDelimiter == "$") {
			return &Token{Tok: "mathmode_display", Arg: "$$", Pos: pos, Len: 2,
				PreSpace: preSpace}, nil
		}
	}
	if hasPrefixRunes(s, pos, "$") {
		return &Token{Tok: "mathmode_inline", Arg: "$", Pos: pos, Len: 1,
			PreSpace: preSpace}, nil
	}

	if sspec := ps.LatexContext.testForSpecialsRunes(s, pos); sspec != nil {
		return &Token{Tok: "specials", Arg: sspec.SpecialsChars, Specials: sspec,
			Pos: pos, Len: pystr.RuneLen(sspec.SpecialsChars), PreSpace: preSpace}, nil
	}

	return &Token{Tok: "char", Arg: string(s[pos]), Pos: pos, Len: 1, PreSpace: preSpace}, nil
}

// matchEnvironmentName implements re.match(r'^\s*\{([\w* ._-]+)\}', s[at:]).  It
// returns the environment name and the length of the match.
func matchEnvironmentName(s []rune, at int) (string, int, bool) {
	i := at
	for i < len(s) && pystr.IsSpace(s[i]) {
		i++
	}
	if i >= len(s) || s[i] != '{' {
		return "", 0, false
	}
	i++
	start := i
	for i < len(s) && isEnvNameChar(s[i]) {
		i++
	}
	if i == start || i >= len(s) || s[i] != '}' {
		return "", 0, false
	}
	return string(s[start:i]), i + 1 - at, true
}

func isEnvNameChar(r rune) bool {
	switch r {
	case '*', ' ', '.', '_', '-':
		return true
	}
	return pystr.IsWord(r)
}

// searchCommentEnd implements the search of r'(\n|\r|\n\r)(?P<extraspace>\s*)'
// from position pos.  It returns the start and end of the whole match, and
// whether the extra space itself starts with a newline.
func searchCommentEnd(s []rune, pos int) (start, end int, extraSpaceIsNewline, found bool) {
	for i := pos; i < len(s); i++ {
		if s[i] != '\n' && s[i] != '\r' {
			continue
		}
		j := i + 1
		for j < len(s) && pystr.IsSpace(s[j]) {
			j++
		}
		isNl := i+1 < len(s) && (s[i+1] == '\n' || s[i+1] == '\r')
		return i, j, isNl, true
	}
	return 0, 0, false, false
}

func hasPrefixRunes(s []rune, pos int, prefix string) bool {
	p := []rune(prefix)
	if pos < 0 || pos+len(p) > len(s) {
		return false
	}
	for i, r := range p {
		if s[pos+i] != r {
			return false
		}
	}
	return true
}

// GetLatexExpression parses a single LaTeX expression (a single character, an
// escape sequence, or a braced group) at position pos.
func (w *LatexWalker) GetLatexExpression(pos int, ps *ParsingState) (Node, int, int, error) {
	return w.getLatexExpressionStrictBraces(pos, ps, w.StrictBraces)
}

func (w *LatexWalker) getLatexExpressionStrictBraces(pos int, ps *ParsingState,
	strictBraces bool) (Node, int, int, error) {

	ps = w.parsingStateOrDefault(ps)

	tok, err := w.GetToken(pos, nil, false, ps)
	if err != nil {
		return nil, 0, 0, err
	}

	switch tok.Tok {
	case "macro":
		if tok.Arg == "end" {
			if !w.TolerantParsing {
				return nil, 0, 0, w.parseError(`Expected expression, got \end`, pos)
			}
			n := w.newCharsNode(ps, tok.Pos, 0, "")
			return n, tok.Pos, 0, nil
		}
		n := &MacroNode{
			NodeBase:       NodeBase{ParsingState: ps, Pos: tok.Pos, Len: tok.Len},
			MacroName:      tok.Arg,
			MacroPostSpace: tok.PostSpace,
		}
		return n, tok.Pos, tok.Len, nil

	case "specials":
		n := &SpecialsNode{
			NodeBase:      NodeBase{ParsingState: ps, Pos: tok.Pos, Len: tok.Len},
			SpecialsChars: tok.Specials.SpecialsChars,
		}
		return n, tok.Pos, tok.Len, nil

	case "comment":
		return w.getLatexExpressionStrictBraces(tok.Pos+tok.Len, ps, strictBraces)

	case "brace_open":
		return w.getLatexBracedGroup(tok.Pos, "{", ps)

	case "brace_close":
		// Stray closing braces are still reported by GetLatexNodes when
		// tolerant parsing is off, because the brace is left in the input.
		if strictBraces && !w.TolerantParsing {
			return nil, 0, 0, w.parseError(
				"Expected expression, got closing brace '"+tok.Arg+"'", pos)
		}
		n := w.newCharsNode(ps, tok.Pos, 0, "")
		return n, tok.Pos, 0, nil

	case "char":
		n := w.newCharsNode(ps, tok.Pos, tok.Len, tok.Arg)
		return n, tok.Pos, tok.Len, nil

	case "mathmode_inline", "mathmode_display":
		// Do not report a math mode token; treat it as a char or a macro.
		if strings.HasPrefix(tok.Arg, "\\") {
			// Note: unlike the 'macro' case above, the original does not pass
			// `nodeargd=None` here, so the node gets the default empty
			// ParsedMacroArgs.
			n := &MacroNode{
				NodeBase:       NodeBase{ParsingState: ps, Pos: tok.Pos, Len: tok.Len},
				MacroName:      tok.Arg,
				Nodeargd:       &ParsedMacroArgs{Argnlist: []Node{}},
				MacroPostSpace: tok.PostSpace,
			}
			return n, tok.Pos, tok.Len, nil
		}
		n := w.newCharsNode(ps, tok.Pos, tok.Len, tok.Arg)
		return n, tok.Pos, tok.Len, nil
	}

	return nil, 0, 0, w.parseError("Unknown token type: "+tok.Tok, pos)
}

// GetLatexMaybeOptionalArg attempts to parse an optional argument at position
// pos.  It returns a nil group when there is none.
func (w *LatexWalker) GetLatexMaybeOptionalArg(pos int, ps *ParsingState) (
	*GroupNode, int, int, error) {

	ps = w.parsingStateOrDefault(ps)

	tok, err := w.GetToken(pos, [][2]string{{"[", "]"}}, false, ps)
	if err != nil {
		if _, ok := err.(*EndOfStreamError); ok {
			// At the end of the stream, report no optional argument and let the
			// caller detect the end of stream when it calls GetToken again.
			return nil, 0, 0, nil
		}
		return nil, 0, 0, err
	}

	if tok.Tok == "brace_open" && tok.Arg == "[" {
		return w.getLatexBracedGroup(pos, "[", ps)
	}

	return nil, 0, 0, nil
}

// GetLatexBracedGroup reads a LaTeX group delimited by braces at position pos.
// braceType is one of "{", "[", "(" or "<", or a two-character string giving
// the opening and closing delimiters.
func (w *LatexWalker) GetLatexBracedGroup(pos int, braceType string, ps *ParsingState) (
	*GroupNode, int, int, error) {
	return w.getLatexBracedGroup(pos, braceType, ps)
}

func (w *LatexWalker) getLatexBracedGroup(pos int, braceType string, ps *ParsingState) (
	*GroupNode, int, int, error) {

	ps = w.parsingStateOrDefault(ps)

	open, closing, err := braceTypePair(braceType)
	if err != nil {
		return nil, 0, 0, err
	}

	var includeBraceChars [][2]string
	if open != "" && open != "{" {
		includeBraceChars = [][2]string{{open, closing}}
	}

	firsttok, err := w.GetToken(pos, includeBraceChars, true, ps)
	if err != nil {
		return nil, 0, 0, err
	}
	if firsttok.Tok != "brace_open" || firsttok.Arg != open {
		return nil, 0, 0, w.parseError(
			"get_latex_braced_group: not an opening brace/bracket: "+w.charAt(pos), pos)
	}

	nodelist, npos, nlen, err := w.GetLatexNodes(firsttok.Pos+firsttok.Len, NodesOptions{
		StopUponClosingBrace: open + closing,
		ParsingState:         ps,
	})
	if err != nil {
		return nil, 0, 0, err
	}

	n := &GroupNode{
		NodeBase:   NodeBase{ParsingState: ps, Pos: firsttok.Pos, Len: npos + nlen - firsttok.Pos},
		Nodelist:   nodelist,
		Delimiters: [2]string{open, closing},
	}
	return n, n.Pos, n.Len, nil
}

func (w *LatexWalker) charAt(pos int) string {
	if pos < 0 || pos >= len(w.runes) {
		return ""
	}
	return string(w.runes[pos])
}

func braceTypePair(braceType string) (string, string, error) {
	switch braceType {
	case "{":
		return "{", "}", nil
	case "[":
		return "[", "]", nil
	case "(":
		return "(", ")", nil
	case "<":
		return "<", ">", nil
	}
	rs := []rune(braceType)
	if len(rs) == 2 {
		return string(rs[0]), string(rs[1]), nil
	}
	return "", "", &pylatexenc.BuiltinError{
		Class:   "ValueError",
		Message: "Invalid brace type for get_latex_braced_group(): " + braceType,
	}
}

// GetLatexEnvironment reads a `\begin{environment} ... \end{environment}` block
// at position pos.  If environmentName is non-empty, the environment found in
// the input must match it.
func (w *LatexWalker) GetLatexEnvironment(pos int, environmentName string, ps *ParsingState) (
	*EnvironmentNode, int, int, error) {

	ps = w.parsingStateOrDefault(ps)

	startpos := pos

	firsttok, err := w.GetToken(pos, nil, true, ps)
	if err != nil {
		return nil, 0, 0, err
	}
	if firsttok.Tok != "begin_environment" ||
		(environmentName != "" && firsttok.Arg != environmentName) {
		name := environmentName
		if name == "" {
			name = "<environment name>"
		}
		return nil, 0, 0, w.parseError(
			`get_latex_environment: expected \begin{`+name+`}: `+tokenArgStr(firsttok), pos)
	}
	if environmentName == "" {
		environmentName = firsttok.Arg
	}

	pos = firsttok.Pos + firsttok.Len

	envSpec := ps.LatexContext.GetEnvironmentSpec(environmentName)
	if envSpec == nil {
		envSpec = &EnvironmentSpec{}
	}

	argd, apos, alen, err := envSpec.parser().ParseArgs(w, pos, ps)
	if err != nil {
		e, handled := w.exchandleParseSubexpression(err, firsttok,
			`arguments of environment "\begin{`+environmentName+`}"`)
		if !handled {
			return nil, 0, 0, err
		}
		if e != nil {
			return nil, 0, 0, e
		}
		argd, apos, alen = nil, pos, 0
	}

	pos = apos + alen

	parsingStateInner := ps
	if envSpec.IsMathMode {
		parsingStateInner = ps.SubContext(true, "{"+environmentName+"}")
	}

	nodelist, npos, nlen, err := w.GetLatexNodes(pos, NodesOptions{
		StopUponEndEnvironment: environmentName,
		ParsingState:           parsingStateInner,
	})
	if err != nil {
		return nil, 0, 0, err
	}

	legNodeOptArg, legNodeArgs := argd.legacyArgs()
	if argd == nil {
		legNodeArgs = []Node{}
	}

	n := &EnvironmentNode{
		NodeBase:        NodeBase{ParsingState: ps, Pos: startpos, Len: npos + nlen - startpos},
		EnvironmentName: environmentName,
		Nodelist:        nodelist,
		Nodeargd:        argd,
		OptArgs:         []Node{legNodeOptArg},
		Args:            legNodeArgs,
	}
	return n, n.Pos, n.Len, nil
}

// exchandleParseSubexpression handles an error raised while parsing macro or
// environment arguments.  It returns the error to report, if any, and whether
// the error was one that the original handles here at all.
func (w *LatexWalker) exchandleParseSubexpression(err error, tok *Token, what string) (
	error, bool) {

	var e *ParseError
	switch v := err.(type) {
	case *EndOfStreamError:
		e = w.parseError("End of input while parsing "+what, tok.Pos)
	case *ParseError:
		e = v
		if e.Lineno == 0 && e.Colno == 0 {
			e.Lineno, e.Colno = w.PosToLinenoColno(e.Pos)
		}
	default:
		return nil, false
	}

	lineno, colno := w.PosToLinenoColno(tok.Pos)
	e.OpenContexts = append(e.OpenContexts, OpenContext{
		What: what, Pos: tok.Pos, Lineno: lineno, Colno: colno,
	})

	if w.TolerantParsing {
		return nil, true
	}
	return e, true
}

// NodesOptions holds the keyword arguments of the original's
// get_latex_nodes().
type NodesOptions struct {
	// StopUponClosingBrace stops the parsing at the given closing brace.  It is
	// either the closing brace alone ("}", "]", ")" or ">") or a
	// two-character string giving the opening and the closing brace.
	StopUponClosingBrace string
	// StopUponEndEnvironment stops the parsing once the given environment is
	// closed.
	StopUponEndEnvironment string
	// StopUponClosingMathmode stops the parsing at the given closing math mode
	// delimiter, which is assumed to be already open.
	StopUponClosingMathmode string
	// ReadMaxNodes limits the number of top-level nodes to read; zero means no
	// limit.
	ReadMaxNodes int
	// ParsingState is the parsing state to parse with; nil means the default.
	ParsingState *ParsingState
}

type posPointer struct {
	pos          int
	parsingState *ParsingState
	lastchars    string
	lastcharsPos int
	hasLastchars bool
}

func (p *posPointer) pushLastchars(pos int, chars string) {
	p.lastchars += chars
	if !p.hasLastchars {
		p.lastcharsPos = pos
		p.hasLastchars = true
	}
}

func (p *posPointer) flushLastchars() (int, string) {
	pos, chars := p.lastcharsPos, p.lastchars
	p.lastchars = ""
	p.lastcharsPos = 0
	p.hasLastchars = false
	return pos, chars
}

// GetLatexNodes parses the LaTeX code starting at position pos into a list of
// nodes.
func (w *LatexWalker) GetLatexNodes(pos int, opts NodesOptions) ([]Node, int, int, error) {
	ps := w.parsingStateOrDefault(opts.ParsingState)

	nodelist := []Node{}

	stopUponClosingBrace := opts.StopUponClosingBrace
	var includeBraceChars [][2]string
	openingBraceForStop := ""
	if stopUponClosingBrace != "" {
		switch stopUponClosingBrace {
		case "}":
			openingBraceForStop = "{"
		case "]":
			openingBraceForStop = "["
		case ")":
			openingBraceForStop = "("
		case ">":
			openingBraceForStop = "<"
		default:
			if rs := []rune(stopUponClosingBrace); len(rs) == 2 {
				openingBraceForStop = string(rs[0])
				stopUponClosingBrace = string(rs[1])
			}
		}
		if stopUponClosingBrace != "}" {
			includeBraceChars = [][2]string{{openingBraceForStop, stopUponClosingBrace}}
		}
	}

	origpos := pos
	p := &posPointer{pos: pos, parsingState: ps}

	for {
		stop, eos, err := w.doRead(&nodelist, p, opts, includeBraceChars, stopUponClosingBrace)
		if err != nil {
			switch e := err.(type) {
			case *EndOfStreamError:
				if stopUponClosingBrace != "" || opts.StopUponEndEnvironment != "" ||
					opts.StopUponClosingMathmode != "" {
					expecting := ""
					switch {
					case stopUponClosingBrace != "":
						expecting = "'" + stopUponClosingBrace + "'"
					case opts.StopUponEndEnvironment != "":
						expecting = `\end{` + opts.StopUponEndEnvironment + "}"
					default:
						expecting = "'" + opts.StopUponClosingMathmode + "'"
					}
					lineno, colno := w.PosToLinenoColno(len(w.runes))
					pe := &ParseError{
						Msg:    "Unexpected end of stream, was expecting " + expecting,
						S:      w.S,
						Pos:    p.pos,
						Lineno: lineno,
						Colno:  colno,
					}
					if w.TolerantParsing {
						stop = true
					} else {
						return nil, 0, 0, pe
					}
				} else {
					eos = e
					stop = true
				}
			case *ParseError:
				if w.TolerantParsing {
					stop = false
				} else {
					return nil, 0, 0, e
				}
			default:
				return nil, 0, 0, err
			}
		}

		if stop || eos != nil {
			if eos != nil {
				p.pushLastchars(p.pos, eos.FinalSpace)
				p.pos += pystr.RuneLen(eos.FinalSpace)
			}
			if p.lastchars != "" {
				charspos, chars := p.flushLastchars()
				nodelist = append(nodelist,
					w.newCharsNode(p.parsingState, charspos, pystr.RuneLen(chars), chars))
			}
			return nodelist, origpos, p.pos - origpos, nil
		}
	}
}

// doRead reads a single token and processes it, recursing into groups and
// environments as needed.  It reports whether the caller should stop reading.
func (w *LatexWalker) doRead(nodelist *[]Node, p *posPointer, opts NodesOptions,
	includeBraceChars [][2]string, stopUponClosingBrace string) (bool, *EndOfStreamError, error) {

	readMaxNodes := opts.ReadMaxNodes

	tok, err := w.GetToken(p.pos, includeBraceChars, true, p.parsingState)
	if err != nil {
		if e, ok := err.(*EndOfStreamError); ok && w.TolerantParsing {
			return false, e, nil
		}
		return false, nil, err
	}

	p.pos = tok.Pos + tok.Len

	// A chars token is just appended to the stream of pending characters.
	if tok.Tok == "char" {
		p.pushLastchars(tok.Pos-pystr.RuneLen(tok.PreSpace), tok.PreSpace+tok.Arg)
		return false, nil, nil
	}

	// Otherwise flush the pending characters into the node list first.
	if p.lastchars != "" {
		charspos, chars := p.flushLastchars()
		strnode := w.newCharsNode(p.parsingState, charspos, tok.Pos-charspos, chars+tok.PreSpace)
		*nodelist = append(*nodelist, strnode)
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			p.pos = tok.Pos
			return true, nil, nil
		}
	} else if tok.PreSpace != "" {
		// Report pre-space as a separate chars node so that latex2text can
		// ignore it and implement strict_latex_spaces correctly.
		n := pystr.RuneLen(tok.PreSpace)
		spacestrnode := w.newCharsNode(p.parsingState, tok.Pos-n, n, tok.PreSpace)
		*nodelist = append(*nodelist, spacestrnode)
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			p.pos = tok.Pos
			return true, nil, nil
		}
	}

	switch tok.Tok {
	case "brace_close":
		if tok.Arg != stopUponClosingBrace {
			return false, nil, w.parseError(
				"Unexpected mismatching closing brace: '"+tok.Arg+"'", tok.Pos)
		}
		return true, nil, nil

	case "end_environment":
		if opts.StopUponEndEnvironment == "" {
			return false, nil, w.parseError(
				"Unexpected closing environment: '"+tok.Arg+"'", tok.Pos)
		}
		if tok.Arg != opts.StopUponEndEnvironment {
			return false, nil, w.parseError(
				"Unexpected mismatching closing environment: '"+tok.Arg+
					"', was expecting '"+opts.StopUponEndEnvironment+"'", tok.Pos)
		}
		return true, nil, nil

	case "mathmode_inline", "mathmode_display":
		if opts.StopUponClosingMathmode != "" {
			if tok.Arg == opts.StopUponClosingMathmode {
				return true, nil, nil
			}
			if tok.Arg == `\)` || tok.Arg == `\]` {
				return false, nil, w.parseError(
					"Mismatching closing math mode: '"+tok.Arg+"', expected '"+
						opts.StopUponClosingMathmode+"'", tok.Pos)
			}
		} else if tok.Arg == `\)` || tok.Arg == `\]` {
			return false, nil, w.parseError(
				"Unexpected closing math mode: '"+tok.Arg+"'", tok.Pos)
		}

		closing := tok.Arg
		switch tok.Arg {
		case `\(`:
			closing = `\)`
		case `\[`:
			closing = `\]`
		}
		displaytype := "display"
		if tok.Arg == `\(` || tok.Arg == "$" {
			displaytype = "inline"
		}

		parsingStateInner := p.parsingState.SubContext(true, tok.Arg)

		mathNodelist, mpos, mlen, err := w.GetLatexNodes(p.pos, NodesOptions{
			StopUponClosingMathmode: closing,
			ParsingState:            parsingStateInner,
		})
		if err != nil {
			if pe, ok := err.(*ParseError); ok {
				lineno, colno := w.PosToLinenoColno(tok.Pos)
				pe.OpenContexts = append(pe.OpenContexts, OpenContext{
					What: `math mode "` + tok.Arg + `"`, Pos: tok.Pos,
					Lineno: lineno, Colno: colno,
				})
			}
			return false, nil, err
		}
		p.pos = mpos + mlen

		*nodelist = append(*nodelist, &MathNode{
			NodeBase: NodeBase{ParsingState: p.parsingState, Pos: tok.Pos,
				Len: mpos + mlen - tok.Pos},
			Displaytype: displaytype,
			Nodelist:    mathNodelist,
			Delimiters:  [2]string{tok.Arg, closing},
		})
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil

	case "comment":
		*nodelist = append(*nodelist, &CommentNode{
			NodeBase:         NodeBase{ParsingState: p.parsingState, Pos: tok.Pos, Len: tok.Len},
			Comment:          tok.Arg,
			CommentPostSpace: tok.PostSpace,
		})
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil

	case "brace_open":
		groupnode, bpos, blen, err := w.getLatexBracedGroup(tok.Pos, tok.Arg, p.parsingState)
		if err != nil {
			if pe, ok := err.(*ParseError); ok {
				lineno, colno := w.PosToLinenoColno(tok.Pos)
				pe.OpenContexts = append(pe.OpenContexts, OpenContext{
					What: "open brace", Pos: tok.Pos, Lineno: lineno, Colno: colno,
				})
			}
			return false, nil, err
		}
		p.pos = bpos + blen
		*nodelist = append(*nodelist, groupnode)
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil

	case "begin_environment":
		envnode, epos, elen, err := w.GetLatexEnvironment(tok.Pos, tok.Arg, p.parsingState)
		if err != nil {
			if pe, ok := err.(*ParseError); ok {
				lineno, colno := w.PosToLinenoColno(tok.Pos)
				pe.OpenContexts = append(pe.OpenContexts, OpenContext{
					What: `begin environment "` + tok.Arg + `"`, Pos: tok.Pos,
					Lineno: lineno, Colno: colno,
				})
			}
			return false, nil, err
		}
		p.pos = epos + elen
		*nodelist = append(*nodelist, envnode)
		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil

	case "macro":
		macroname := tok.Arg
		mspec := p.parsingState.LatexContext.GetMacroSpec(macroname)
		if mspec == nil {
			mspec = &MacroSpec{}
		}

		nodeargd, mapos, malen, err := mspec.parser().ParseArgs(w, tok.Pos+tok.Len, p.parsingState)
		if err != nil {
			e, handled := w.exchandleParseSubexpression(err, tok,
				`arguments of macro "`+macroname+`"`)
			if !handled {
				return false, nil, err
			}
			if e != nil {
				return false, nil, e
			}
			nodeargd, mapos, malen = nil, tok.Pos+tok.Len, 0
		}

		p.pos = mapos + malen

		nodeoptarg, nodeargs := nodeargd.legacyArgs()
		if nodeargd == nil {
			nodeargs = []Node{}
		}

		*nodelist = append(*nodelist, &MacroNode{
			NodeBase: NodeBase{ParsingState: p.parsingState, Pos: tok.Pos,
				Len: p.pos - tok.Pos},
			MacroName:      tok.Arg,
			Nodeargd:       nodeargd,
			MacroPostSpace: tok.PostSpace,
			NodeOptArg:     nodeoptarg,
			NodeArgs:       nodeargs,
		})

		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil

	case "specials":
		sspec := tok.Specials

		p.pos = tok.Pos + tok.Len
		var nodeargd *ParsedMacroArgs

		if sspec.ArgsParser != nil {
			argd, mapos, malen, err := sspec.ArgsParser.ParseArgs(w, p.pos, p.parsingState)
			if err != nil {
				e, handled := w.exchandleParseSubexpression(err, tok,
					`arguments of specials "`+sspec.SpecialsChars+`"`)
				if !handled {
					return false, nil, err
				}
				if e != nil {
					return false, nil, e
				}
				argd, mapos, malen = nil, p.pos, 0
			}
			nodeargd = argd
			p.pos = mapos + malen
		}

		*nodelist = append(*nodelist, &SpecialsNode{
			NodeBase: NodeBase{ParsingState: p.parsingState, Pos: tok.Pos,
				Len: p.pos - tok.Pos},
			SpecialsChars: sspec.SpecialsChars,
			Nodeargd:      nodeargd,
		})

		if readMaxNodes != 0 && len(*nodelist) >= readMaxNodes {
			return true, nil, nil
		}
		return false, nil, nil
	}

	return false, nil, w.parseError("Unknown token: "+tok.Tok, p.pos)
}

// sub slices a rune slice the way Python slices a string, clamping the bounds
// instead of failing.
func sub(s []rune, lo, hi int) string {
	if lo < 0 {
		lo = 0
	}
	if lo > len(s) {
		lo = len(s)
	}
	if hi > len(s) {
		hi = len(s)
	}
	if hi < lo {
		hi = lo
	}
	return string(s[lo:hi])
}
