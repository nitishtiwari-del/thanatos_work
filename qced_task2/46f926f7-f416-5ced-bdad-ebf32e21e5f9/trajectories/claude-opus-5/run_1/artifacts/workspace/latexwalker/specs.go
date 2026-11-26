package latexwalker

import (
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
)

// MacroSpec stores the specification of a macro: its name and how to parse its
// arguments.  A nil ArgsParser is the original's default parser, a
// MacroStandardArgsParser with an empty argspec.
type MacroSpec struct {
	MacroName  string
	ArgsParser ArgsParser
}

func (m *MacroSpec) String() string {
	return "MacroSpec(macroname=" + pystr.Repr(m.MacroName) +
		", args_parser=" + parserRepr(m.ArgsParser) + ")"
}

func (m *MacroSpec) parser() ArgsParser {
	if m.ArgsParser == nil {
		return defaultArgsParser
	}
	return m.ArgsParser
}

// EnvironmentSpec stores the specification of a LaTeX environment.
type EnvironmentSpec struct {
	EnvironmentName string
	ArgsParser      ArgsParser
	IsMathMode      bool
}

func (e *EnvironmentSpec) String() string {
	return "EnvironmentSpec(environmentname=" + pystr.Repr(e.EnvironmentName) +
		", args_parser=" + parserRepr(e.ArgsParser) +
		", is_math_mode=" + boolRepr(e.IsMathMode) + ")"
}

func (e *EnvironmentSpec) parser() ArgsParser {
	if e.ArgsParser == nil {
		return defaultArgsParser
	}
	return e.ArgsParser
}

// SpecialsSpec is the specification of a LaTeX "special char sequence" such as
// `&`, `~` or “ “ “.  A nil ArgsParser means that the specials takes no
// argument at all.
type SpecialsSpec struct {
	SpecialsChars string
	ArgsParser    ArgsParser
}

func (s *SpecialsSpec) String() string {
	parser := "None"
	if s.ArgsParser != nil {
		parser = s.ArgsParser.String()
	}
	return "SpecialsSpec(specials_chars=" + pystr.Repr(s.SpecialsChars) +
		", args_parser=" + parser + ")"
}

func parserRepr(p ArgsParser) string {
	if p == nil {
		return defaultArgsParser.String()
	}
	return p.String()
}

// StdMacro returns the specification of a macro that takes an optional
// bracket-delimited argument (if optarg is true) followed by numargs mandatory
// arguments.
func StdMacro(name string, optarg bool, numargs int) *MacroSpec {
	return &MacroSpec{MacroName: name, ArgsParser: mustStdArgsParser(stdArgspec(optarg, numargs), false, nil)}
}

// StdEnvironment returns the specification of an environment that takes an
// optional bracket-delimited argument (if optarg is true) followed by numargs
// mandatory arguments.
func StdEnvironment(name string, optarg bool, numargs int, isMathMode bool) *EnvironmentSpec {
	return &EnvironmentSpec{
		EnvironmentName: name,
		ArgsParser:      mustStdArgsParser(stdArgspec(optarg, numargs), false, nil),
		IsMathMode:      isMathMode,
	}
}

// StdSpecials returns the specification of a simple specials that takes no
// argument.
func StdSpecials(chars string) *SpecialsSpec {
	return &SpecialsSpec{SpecialsChars: chars}
}

func stdArgspec(optarg bool, numargs int) string {
	argspec := ""
	if optarg {
		argspec = "["
	}
	if numargs > 0 {
		argspec += strings.Repeat("{", numargs)
	}
	return argspec
}
