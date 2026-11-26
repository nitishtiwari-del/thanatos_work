package latex2text

import "github.com/phfaist/pylatexenc/latexwalker"

// ReplFunc is a callable replacement: it stands for a `simplify_repl` that the
// original specifies as a Python callable.  It is used instead of the
// SimplifyRepl string whenever it is not nil.
type ReplFunc func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error)

// MacroTextSpec specifies how to obtain a textual representation of a macro.
type MacroTextSpec struct {
	// MacroName is the name of the macro, without the backslash.
	MacroName string
	// SimplifyRepl is the replacement text.  It may contain a single '%s'
	// placeholder for the concatenated arguments, or '%(<n>)s' placeholders
	// that refer to the n-th argument (starting at '%(1)s').
	SimplifyRepl string
	// SimplifyFunc is used instead of SimplifyRepl when it is not nil.
	SimplifyFunc ReplFunc
	// Discard converts the macro call to an empty string.
	Discard bool
}

// NewMacroTextSpec returns a macro text specification with the original's
// default `discard`, which is true.
func NewMacroTextSpec(name, simplifyRepl string) *MacroTextSpec {
	return &MacroTextSpec{MacroName: name, SimplifyRepl: simplifyRepl, Discard: true}
}

func (m *MacroTextSpec) hasRepl() bool {
	return m.SimplifyFunc != nil || m.SimplifyRepl != ""
}

// EnvironmentTextSpec specifies how to obtain a textual representation of an
// environment.
type EnvironmentTextSpec struct {
	EnvironmentName string
	// SimplifyRepl may contain a single '%s' placeholder for the environment
	// body, or '%(<n>)s' placeholders for the arguments after
	// `\begin{environment}` together with '%(body)s' for the body.
	SimplifyRepl string
	// SimplifyFunc is used instead of SimplifyRepl when it is not nil.
	SimplifyFunc ReplFunc
	// Discard converts the whole environment to an empty string.
	Discard bool
}

// NewEnvironmentTextSpec returns an environment text specification with the
// original's default `discard`, which is false.
func NewEnvironmentTextSpec(name, simplifyRepl string) *EnvironmentTextSpec {
	return &EnvironmentTextSpec{EnvironmentName: name, SimplifyRepl: simplifyRepl}
}

func (e *EnvironmentTextSpec) hasRepl() bool {
	return e.SimplifyFunc != nil || e.SimplifyRepl != ""
}

// SpecialsTextSpec specifies how to obtain a textual representation of latex
// specials.
type SpecialsTextSpec struct {
	SpecialsChars string
	SimplifyRepl  string
	// SimplifyFunc is used instead of SimplifyRepl when it is not nil.
	SimplifyFunc ReplFunc
}

func (s *SpecialsTextSpec) hasRepl() bool {
	return s.SimplifyFunc != nil || s.SimplifyRepl != ""
}
