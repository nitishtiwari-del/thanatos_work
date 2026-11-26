package latexwalker

// Token represents a token read from the LaTeX input.
//
// Tok identifies the kind of token; it is one of "char", "macro",
// "begin_environment", "end_environment", "comment", "brace_open",
// "brace_close", "mathmode_inline", "mathmode_display" or "specials".
//
// Arg describes the actual input: the characters themselves for a "char"
// token, the macro name for a "macro" token, the environment name for
// "begin_environment" and "end_environment", the comment text for "comment",
// the brace or delimiter for the brace and math mode tokens, and the special
// character sequence for "specials".  For a "specials" token, Specials
// additionally holds the matching specification, which is what the original
// stores in its `arg` attribute.
type Token struct {
	Tok       string
	Arg       string
	Specials  *SpecialsSpec
	Pos       int
	Len       int
	PreSpace  string
	PostSpace string
}

// tokenArgStr renders the token's argument the way the original's `'%s' % arg`
// does: for a specials token the argument is the specification object, so what
// gets interpolated is its repr().
func tokenArgStr(t *Token) string {
	if t.Tok == "specials" && t.Specials != nil {
		return t.Specials.String()
	}
	return t.Arg
}
