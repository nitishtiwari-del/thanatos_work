package latexwalker

import (
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// VerbatimArgs holds the verbatim text of constructs such as
// `\begin{verbatim}...\end{verbatim}` or `\verb|...|`.  Delimiters is empty
// where the original has `None`.
type VerbatimArgs struct {
	Text       string
	Delimiters [2]string
}

// ParsedMacroArgs is the parsed representation of macro, environment or
// specials arguments.  When Verbatim is set, the value corresponds to the
// original's ParsedVerbatimArgs.
type ParsedMacroArgs struct {
	Argspec  string
	Argnlist []Node
	Verbatim *VerbatimArgs
}

// legacyArgs reproduces ParsedMacroArgs.legacy_nodeoptarg_nodeargs.
func (a *ParsedMacroArgs) legacyArgs() (Node, []Node) {
	if a == nil {
		return nil, nil
	}
	spec := a.Argspec
	nskip := 0
	for strings.HasPrefix(spec, "*") {
		spec = spec[1:]
		nskip++
	}
	if strings.HasPrefix(spec, "[") && onlyBraces(spec[1:]) && nskip < len(a.Argnlist) {
		return a.Argnlist[nskip], a.Argnlist[nskip+1:]
	}
	return nil, a.Argnlist
}

func onlyBraces(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '{' {
			return false
		}
	}
	return true
}

// ArgsParser parses the arguments of a macro, an environment or a specials.
type ArgsParser interface {
	// ParseArgs parses the arguments found at position pos and returns the
	// parsed arguments together with the position and length of the parsed
	// expression.
	ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (*ParsedMacroArgs, int, int, error)
	// String is the repr() of the original's parser object.
	String() string
}

// ArgMathMode says in which mode an argument of a macro should be parsed.  It
// stands for the `True`, `False` and `None` entries of the original's
// `args_math_mode` list.
type ArgMathMode int

const (
	// MathModeInherit leaves the mode unchanged (the original's `None`).
	MathModeInherit ArgMathMode = iota
	// MathModeOn parses the argument in math mode (the original's `True`).
	MathModeOn
	// MathModeOff parses the argument in text mode (the original's `False`).
	MathModeOff
)

func (m ArgMathMode) String() string {
	switch m {
	case MathModeOn:
		return "True"
	case MathModeOff:
		return "False"
	default:
		return "None"
	}
}

func argsMathModeRepr(l []ArgMathMode) string {
	if l == nil {
		return "None"
	}
	parts := make([]string, len(l))
	for i, m := range l {
		parts[i] = m.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// MacroStandardArgsParser parses a simple arrangement of optional and
// mandatory arguments described by an argspec.
type MacroStandardArgsParser struct {
	// Argspec contains one character per argument: '{' for a mandatory
	// argument, '[' for an optional bracket-delimited one and '*' for an
	// optional star.
	Argspec string
	// OptionalArgNoSpace forbids whitespace before the '[' of an optional
	// argument.
	OptionalArgNoSpace bool
	// ArgsMathMode, if non-nil, must have one entry per argspec character.
	ArgsMathMode []ArgMathMode
}

// NewMacroStandardArgsParser builds a standard argument parser.  It returns the
// TypeError that the original's constructor raises for an invalid argspec.
func NewMacroStandardArgsParser(argspec string, optionalArgNoSpace bool,
	argsMathMode []ArgMathMode) (*MacroStandardArgsParser, error) {

	for _, c := range argspec {
		if c != '*' && c != '[' && c != '{' {
			return nil, &pylatexenc.BuiltinError{
				Class: "TypeError",
				Message: "argspec must be a string containing chars '*', '[', '{' only: " +
					pystr.Repr(argspec),
			}
		}
	}
	return &MacroStandardArgsParser{
		Argspec:            argspec,
		OptionalArgNoSpace: optionalArgNoSpace,
		ArgsMathMode:       argsMathMode,
	}, nil
}

// mustStdArgsParser is for internal construction of parsers whose argspec is
// known to be valid.
func mustStdArgsParser(argspec string, optionalArgNoSpace bool,
	argsMathMode []ArgMathMode) *MacroStandardArgsParser {
	p, err := NewMacroStandardArgsParser(argspec, optionalArgNoSpace, argsMathMode)
	if err != nil {
		panic(err)
	}
	return p
}

func (p *MacroStandardArgsParser) String() string {
	return "MacroStandardArgsParser(argspec=" + pystr.Repr(p.Argspec) +
		", optional_arg_no_space=" + boolRepr(p.OptionalArgNoSpace) +
		", args_math_mode=" + argsMathModeRepr(p.ArgsMathMode) + ")"
}

func boolRepr(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// defaultArgsParser is the parser that a nil ArgsParser stands for in a
// MacroSpec or an EnvironmentSpec.
var defaultArgsParser = &MacroStandardArgsParser{}

// ParseArgs implements ArgsParser.
func (p *MacroStandardArgsParser) ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (
	*ParsedMacroArgs, int, int, error) {

	if ps == nil {
		ps = w.MakeParsingState(false, "")
	}

	argnlist := []Node{}

	if p.ArgsMathMode != nil && len(p.ArgsMathMode) != len(p.Argspec) {
		return nil, 0, 0, &pylatexenc.BuiltinError{
			Class: "ValueError",
			Message: "Invalid args_math_mode=" + argsMathModeRepr(p.ArgsMathMode) +
				" for argspec=" + pystr.Repr(p.Argspec) + "!",
		}
	}

	innerParsingState := func(j int) *ParsingState {
		if p.ArgsMathMode == nil {
			return ps
		}
		switch p.ArgsMathMode[j] {
		case MathModeOn:
			if ps.InMathMode {
				return ps
			}
			return ps.SubContext(true, ps.MathModeDelimiter)
		case MathModeOff:
			if !ps.InMathMode {
				return ps
			}
			return ps.SubContext(false, "")
		default:
			return ps
		}
	}

	pp := pos
	s := w.runes

	for j, argt := range p.Argspec {
		switch argt {
		case '{':
			node, np, nl, err := w.getLatexExpressionStrictBraces(pp, innerParsingState(j), false)
			if err != nil {
				return nil, 0, 0, err
			}
			pp = np + nl
			argnlist = append(argnlist, node)

		case '[':
			if p.OptionalArgNoSpace && pp < len(s) && pystr.IsSpace(s[pp]) {
				argnlist = append(argnlist, nil)
				continue
			}
			node, np, nl, err := w.GetLatexMaybeOptionalArg(pp, innerParsingState(j))
			if err != nil {
				return nil, 0, 0, err
			}
			if node == nil {
				argnlist = append(argnlist, nil)
				continue
			}
			pp = np + nl
			argnlist = append(argnlist, node)

		case '*':
			tok, err := w.GetToken(pp, nil, true, nil)
			if err != nil {
				return nil, 0, 0, err
			}
			if tok.Tok == "char" && strings.HasPrefix(tok.Arg, "*") {
				argnlist = append(argnlist, w.newCharsNode(innerParsingState(j), tok.Pos, 1, "*"))
				pp = tok.Pos + 1
			} else {
				argnlist = append(argnlist, nil)
			}
		}
	}

	parsed := &ParsedMacroArgs{Argspec: p.Argspec, Argnlist: argnlist}
	return parsed, pos, pp - pos, nil
}

// VerbatimArgsParser parses the argument of LaTeX verbatim constructs.
type VerbatimArgsParser struct {
	// VerbatimArgType is either "verbatim-environment" or "verb-macro".
	VerbatimArgType string
}

func (p *VerbatimArgsParser) String() string {
	return "VerbatimArgsParser(verbatim_arg_type=" + pystr.Repr(p.VerbatimArgType) + ")"
}

// ParseArgs implements ArgsParser.
func (p *VerbatimArgsParser) ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (
	*ParsedMacroArgs, int, int, error) {

	s := w.runes

	switch p.VerbatimArgType {
	case "verbatim-environment":
		endverbpos := findRunes(s, []rune(`\end{verbatim}`), pos)
		if endverbpos == -1 {
			return nil, 0, 0, &ParseError{
				Msg: `Cannot find matching \end{verbatim}`,
				S:   w.S,
				Pos: pos,
			}
		}
		length := endverbpos - pos
		node := w.newCharsNode(ps, pos, length, string(s[pos:pos+length]))
		argd := &ParsedMacroArgs{
			Argspec:  "{",
			Argnlist: []Node{node},
			Verbatim: &VerbatimArgs{Text: node.Chars},
		}
		return argd, pos, length, nil

	case "verb-macro":
		if pos >= len(s) {
			return nil, 0, 0, &pylatexenc.BuiltinError{
				Class:   "IndexError",
				Message: "string index out of range",
			}
		}
		for pystr.IsSpace(s[pos]) {
			pos++
			if pos >= len(s) {
				return nil, 0, 0, &ParseError{
					Msg: `Missing argument to \verb command`,
					S:   w.S,
					Pos: pos,
				}
			}
		}
		verbdelimchar := s[pos]
		beginpos := pos + 1
		endpos := indexRune(s, verbdelimchar, beginpos)
		if endpos == -1 {
			return nil, 0, 0, &ParseError{
				Msg: `End of stream reached while reading argument to \verb command`,
				S:   w.S,
				Pos: pos,
			}
		}
		verbarg := string(s[beginpos:endpos])
		node := w.newCharsNode(ps, beginpos, endpos-beginpos, verbarg)
		argd := &ParsedMacroArgs{
			Argspec:  "{",
			Argnlist: []Node{node},
			Verbatim: &VerbatimArgs{
				Text:       verbarg,
				Delimiters: [2]string{string(verbdelimchar), string(verbdelimchar)},
			},
		}
		return argd, pos, endpos + 1 - pos, nil
	}

	// The original returns None here, and the caller then fails with a
	// TypeError when it takes the length of that None.
	return nil, 0, 0, &pylatexenc.BuiltinError{
		Class:   "TypeError",
		Message: "object of type 'NoneType' has no len()",
	}
}

func findRunes(s, sub []rune, from int) int {
	if from < 0 {
		from = 0
	}
	for i := from; i+len(sub) <= len(s); i++ {
		match := true
		for j := range sub {
			if s[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func indexRune(s []rune, r rune, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == r {
			return i
		}
	}
	return -1
}
