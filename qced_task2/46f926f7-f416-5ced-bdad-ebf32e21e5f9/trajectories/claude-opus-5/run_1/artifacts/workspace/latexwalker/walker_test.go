package latexwalker

import (
	"errors"
	"testing"

	"github.com/phfaist/pylatexenc"
)

func mustNodes(t *testing.T, s string, opts Options) []Node {
	t.Helper()
	w := NewLatexWalker(s, opts)
	nodelist, _, _, err := w.GetLatexNodes(0, NodesOptions{})
	if err != nil {
		t.Fatalf("GetLatexNodes(%q) returned error %v", s, err)
	}
	return nodelist
}

func TestGetTokenMacroWithSpaces(t *testing.T) {
	w := NewLatexWalker(`  \foo  bar`, DefaultOptions())
	tok, err := w.GetToken(0, nil, true, nil)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok.Tok != "macro" || tok.Arg != "foo" || tok.Pos != 2 || tok.Len != 6 ||
		tok.PreSpace != "  " || tok.PostSpace != "  " {
		t.Errorf("unexpected token %+v", tok)
	}
}

func TestGetTokenSpecials(t *testing.T) {
	w := NewLatexWalker("a~b", DefaultOptions())
	tok, err := w.GetToken(1, nil, true, nil)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok.Tok != "specials" || tok.Specials == nil || tok.Specials.SpecialsChars != "~" ||
		tok.Pos != 1 || tok.Len != 1 {
		t.Errorf("unexpected token %+v", tok)
	}
}

func TestGetTokenParagraphBreak(t *testing.T) {
	w := NewLatexWalker("a \n\n b", DefaultOptions())
	tok, err := w.GetToken(1, nil, true, nil)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok.Tok != "char" || tok.Arg != "\n\n" || tok.Pos != 2 || tok.Len != 2 ||
		tok.PreSpace != " " {
		t.Errorf("unexpected token %+v", tok)
	}
}

func TestGetTokenEndOfStream(t *testing.T) {
	w := NewLatexWalker("a  ", DefaultOptions())
	_, err := w.GetToken(1, nil, true, nil)
	var eos *EndOfStreamError
	if !errors.As(err, &eos) {
		t.Fatalf("expected EndOfStreamError, got %v", err)
	}
	if eos.FinalSpace != "  " {
		t.Errorf("FinalSpace = %q, want %q", eos.FinalSpace, "  ")
	}
}

func TestGetTokenDoubleDollarInInlineMath(t *testing.T) {
	w := NewLatexWalker("$a$$b$", DefaultOptions())
	ps := w.MakeParsingState(true, "$")
	tok, err := w.GetToken(2, nil, true, ps)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok.Tok != "mathmode_inline" || tok.Arg != "$" || tok.Len != 1 {
		t.Errorf("unexpected token %+v", tok)
	}
	tok, err = w.GetToken(2, nil, true, w.MakeParsingState(false, ""))
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok.Tok != "mathmode_display" || tok.Arg != "$$" || tok.Len != 2 {
		t.Errorf("unexpected token %+v", tok)
	}
}

func TestGetLatexNodesSimpleDocument(t *testing.T) {
	w := NewLatexWalker(`\textbf{Hi} $x$`, DefaultOptions())
	nodelist, pos, length, err := w.GetLatexNodes(0, NodesOptions{})
	if err != nil {
		t.Fatalf("GetLatexNodes: %v", err)
	}
	if pos != 0 || length != 15 {
		t.Errorf("pos,len = %d,%d want 0,15", pos, length)
	}
	if len(nodelist) != 3 {
		t.Fatalf("got %d nodes, want 3", len(nodelist))
	}
	m, ok := nodelist[0].(*MacroNode)
	if !ok {
		t.Fatalf("node 0 is %T, want *MacroNode", nodelist[0])
	}
	if m.MacroName != "textbf" || m.Pos != 0 || m.Len != 11 {
		t.Errorf("unexpected macro node %+v", m)
	}
	if m.Nodeargd == nil || m.Nodeargd.Argspec != "{" || len(m.Nodeargd.Argnlist) != 1 {
		t.Fatalf("unexpected macro args %+v", m.Nodeargd)
	}
	g, ok := m.Nodeargd.Argnlist[0].(*GroupNode)
	if !ok {
		t.Fatalf("argument is %T, want *GroupNode", m.Nodeargd.Argnlist[0])
	}
	if g.Delimiters != [2]string{"{", "}"} || g.Pos != 7 || g.Len != 4 {
		t.Errorf("unexpected group node %+v", g)
	}
	c, ok := nodelist[1].(*CharsNode)
	if !ok || c.Chars != " " || c.Pos != 11 || c.Len != 1 {
		t.Errorf("unexpected chars node %v", nodelist[1])
	}
	mn, ok := nodelist[2].(*MathNode)
	if !ok {
		t.Fatalf("node 2 is %T, want *MathNode", nodelist[2])
	}
	if mn.Displaytype != "inline" || mn.Delimiters != [2]string{"$", "$"} ||
		mn.Pos != 12 || mn.Len != 3 {
		t.Errorf("unexpected math node %+v", mn)
	}
	if len(mn.Nodelist) != 1 {
		t.Fatalf("math node has %d children, want 1", len(mn.Nodelist))
	}
	inner := mn.Nodelist[0].Base()
	if !inner.ParsingState.InMathMode || inner.ParsingState.MathModeDelimiter != "$" {
		t.Errorf("inner parsing state = %+v", inner.ParsingState)
	}
}

func TestGetLatexNodesParseErrors(t *testing.T) {
	cases := []struct {
		input string
		msg   string
	}{
		{"{unclosed", "Unexpected end of stream, was expecting '}' @(1,9)\n" +
			"Open LaTeX blocks:\n            @(1,0)  open brace\n"},
		{"unexpected }", "Unexpected mismatching closing brace: '}' @(1,11)"},
		{`\begin{env}no end`, "Unexpected end of stream, was expecting \\end{env} @(1,17)\n" +
			"Open LaTeX blocks:\n            @(1,0)  begin environment \"env\"\n"},
		{"$unclosed", "Unexpected end of stream, was expecting '$' @(1,9)\n" +
			"Open LaTeX blocks:\n            @(1,0)  math mode \"$\"\n"},
		{`\end{x}`, "Unexpected closing environment: 'x' @(1,0)"},
		{`a$b\)`, "Mismatching closing math mode: '\\)', expected '$' @(1,3)\n" +
			"Open LaTeX blocks:\n            @(1,1)  math mode \"$\"\n"},
	}
	opts := DefaultOptions()
	opts.TolerantParsing = false
	for _, c := range cases {
		w := NewLatexWalker(c.input, opts)
		_, _, _, err := w.GetLatexNodes(0, NodesOptions{})
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("%q: expected a ParseError, got %v", c.input, err)
			continue
		}
		if pe.Error() != c.msg {
			t.Errorf("%q:\n got %q\nwant %q", c.input, pe.Error(), c.msg)
		}
	}
}

func TestTolerantParsingRecovers(t *testing.T) {
	nodelist := mustNodes(t, "{unclosed", DefaultOptions())
	if len(nodelist) != 1 {
		t.Fatalf("got %d nodes, want 1", len(nodelist))
	}
	g, ok := nodelist[0].(*GroupNode)
	if !ok {
		t.Fatalf("node is %T, want *GroupNode", nodelist[0])
	}
	if g.Pos != 0 || g.Len != 9 {
		t.Errorf("group pos,len = %d,%d want 0,9", g.Pos, g.Len)
	}
}

func TestPosToLinenoColno(t *testing.T) {
	w := NewLatexWalker("line1\nline2\n\nline4", DefaultOptions())
	cases := [][3]int{{0, 1, 0}, {5, 1, 5}, {6, 2, 0}, {12, 3, 0}, {13, 4, 0}, {18, 4, 5}}
	for _, c := range cases {
		lineno, colno := w.PosToLinenoColno(c[0])
		if lineno != c[1] || colno != c[2] {
			t.Errorf("pos %d: got (%d,%d) want (%d,%d)", c[0], lineno, colno, c[1], c[2])
		}
	}
}

func TestNodelistToLatexRoundTrip(t *testing.T) {
	input := "\\textbf{a} ~ \\begin{x}y\\end{x} $z$ %c\n"
	nodelist := mustNodes(t, input, DefaultOptions())
	if got := NodelistToLatex(nodelist); got != input {
		t.Errorf("NodelistToLatex = %q, want %q", got, input)
	}
}

func TestLatexVerbatim(t *testing.T) {
	input := `caf\'e $x^2$`
	nodelist := mustNodes(t, input, DefaultOptions())
	var all string
	for _, n := range nodelist {
		all += n.LatexVerbatim()
	}
	if all != input {
		t.Errorf("LatexVerbatim concatenation = %q, want %q", all, input)
	}
}

func TestVerbatimArgs(t *testing.T) {
	nodelist := mustNodes(t, `\verb+a$b+`, DefaultOptions())
	if len(nodelist) != 1 {
		t.Fatalf("got %d nodes, want 1", len(nodelist))
	}
	m, ok := nodelist[0].(*MacroNode)
	if !ok {
		t.Fatalf("node is %T, want *MacroNode", nodelist[0])
	}
	if m.Nodeargd == nil || m.Nodeargd.Verbatim == nil {
		t.Fatalf("no verbatim args: %+v", m.Nodeargd)
	}
	if m.Nodeargd.Verbatim.Text != "a$b" {
		t.Errorf("verbatim text = %q, want %q", m.Nodeargd.Verbatim.Text, "a$b")
	}
	if m.Nodeargd.Verbatim.Delimiters != [2]string{"+", "+"} {
		t.Errorf("verbatim delimiters = %v", m.Nodeargd.Verbatim.Delimiters)
	}

	nodelist = mustNodes(t, "\\begin{verbatim}x$y\\end{verbatim}", DefaultOptions())
	env, ok := nodelist[0].(*EnvironmentNode)
	if !ok {
		t.Fatalf("node is %T, want *EnvironmentNode", nodelist[0])
	}
	if env.Nodeargd == nil || env.Nodeargd.Verbatim == nil ||
		env.Nodeargd.Verbatim.Text != "x$y" {
		t.Fatalf("unexpected verbatim env args %+v", env.Nodeargd)
	}
	if env.Nodeargd.Verbatim.Delimiters != [2]string{"", ""} {
		t.Errorf("verbatim env delimiters = %v, want empty", env.Nodeargd.Verbatim.Delimiters)
	}
}

func TestGetLatexExpression(t *testing.T) {
	w := NewLatexWalker(`{abc}x`, DefaultOptions())
	n, pos, length, err := w.GetLatexExpression(0, nil)
	if err != nil {
		t.Fatalf("GetLatexExpression: %v", err)
	}
	if _, ok := n.(*GroupNode); !ok {
		t.Errorf("node is %T, want *GroupNode", n)
	}
	if pos != 0 || length != 5 {
		t.Errorf("pos,len = %d,%d want 0,5", pos, length)
	}

	n, pos, length, err = w.GetLatexExpression(5, nil)
	if err != nil {
		t.Fatalf("GetLatexExpression: %v", err)
	}
	c, ok := n.(*CharsNode)
	if !ok || c.Chars != "x" || pos != 5 || length != 1 {
		t.Errorf("unexpected result %v %d %d", n, pos, length)
	}
}

func TestGetLatexMaybeOptionalArg(t *testing.T) {
	w := NewLatexWalker(`[opt]{x}`, DefaultOptions())
	g, pos, length, err := w.GetLatexMaybeOptionalArg(0, nil)
	if err != nil {
		t.Fatalf("GetLatexMaybeOptionalArg: %v", err)
	}
	if g == nil || g.Delimiters != [2]string{"[", "]"} || pos != 0 || length != 5 {
		t.Errorf("unexpected optional arg %v %d %d", g, pos, length)
	}

	g, _, _, err = w.GetLatexMaybeOptionalArg(5, nil)
	if err != nil {
		t.Fatalf("GetLatexMaybeOptionalArg: %v", err)
	}
	if g != nil {
		t.Errorf("expected no optional argument, got %v", g)
	}
}

func TestGetLatexBracedGroupInvalidBraceType(t *testing.T) {
	w := NewLatexWalker("{x}", DefaultOptions())
	_, _, _, err := w.GetLatexBracedGroup(0, "|", nil)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" ||
		be.Message != "Invalid brace type for get_latex_braced_group(): |" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestGetLatexEnvironment(t *testing.T) {
	w := NewLatexWalker(`\begin{figure}[h]body\end{figure}`, DefaultOptions())
	env, pos, length, err := w.GetLatexEnvironment(0, "figure", nil)
	if err != nil {
		t.Fatalf("GetLatexEnvironment: %v", err)
	}
	if env.EnvironmentName != "figure" || pos != 0 || length != 33 {
		t.Errorf("unexpected environment %+v (pos=%d len=%d)", env, pos, length)
	}
	if env.Nodeargd == nil || env.Nodeargd.Argspec != "[" {
		t.Fatalf("unexpected args %+v", env.Nodeargd)
	}
	if len(env.OptArgs) != 1 || env.OptArgs[0] == nil {
		t.Errorf("unexpected legacy optargs %v", env.OptArgs)
	}

	opts := DefaultOptions()
	opts.TolerantParsing = false
	w = NewLatexWalker(`\begin{figure}x\end{figure}`, opts)
	_, _, _, err = w.GetLatexEnvironment(0, "table", nil)
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected a ParseError, got %v", err)
	}
	want := `get_latex_environment: expected \begin{table}: figure @(1,0)`
	if pe.Error() != want {
		t.Errorf("error = %q, want %q", pe.Error(), want)
	}
}

func TestReadMaxNodes(t *testing.T) {
	w := NewLatexWalker(`a\textbf{b}c`, DefaultOptions())
	nodelist, _, length, err := w.GetLatexNodes(0, NodesOptions{ReadMaxNodes: 2})
	if err != nil {
		t.Fatalf("GetLatexNodes: %v", err)
	}
	if len(nodelist) != 2 {
		t.Fatalf("got %d nodes, want 2", len(nodelist))
	}
	if length != 11 {
		t.Errorf("len = %d, want 11", length)
	}
}

func TestStopUponClosingBrace(t *testing.T) {
	w := NewLatexWalker(`abc}def`, DefaultOptions())
	nodelist, pos, length, err := w.GetLatexNodes(0, NodesOptions{StopUponClosingBrace: "}"})
	if err != nil {
		t.Fatalf("GetLatexNodes: %v", err)
	}
	if len(nodelist) != 1 || pos != 0 || length != 4 {
		t.Errorf("unexpected result %v %d %d", nodelist, pos, length)
	}
}

func TestMathModeDelimiterForms(t *testing.T) {
	cases := []struct {
		input       string
		displaytype string
		delims      [2]string
	}{
		{`$x$`, "inline", [2]string{"$", "$"}},
		{`$$x$$`, "display", [2]string{"$$", "$$"}},
		{`\(x\)`, "inline", [2]string{`\(`, `\)`}},
		{`\[x\]`, "display", [2]string{`\[`, `\]`}},
	}
	for _, c := range cases {
		nodelist := mustNodes(t, c.input, DefaultOptions())
		if len(nodelist) != 1 {
			t.Errorf("%q: got %d nodes, want 1", c.input, len(nodelist))
			continue
		}
		m, ok := nodelist[0].(*MathNode)
		if !ok {
			t.Errorf("%q: node is %T, want *MathNode", c.input, nodelist[0])
			continue
		}
		if m.Displaytype != c.displaytype || m.Delimiters != c.delims {
			t.Errorf("%q: got %q %v, want %q %v", c.input, m.Displaytype, m.Delimiters,
				c.displaytype, c.delims)
		}
	}
}

func TestMathEnvironmentParsingState(t *testing.T) {
	nodelist := mustNodes(t, `\begin{align}x\end{align}`, DefaultOptions())
	env, ok := nodelist[0].(*EnvironmentNode)
	if !ok {
		t.Fatalf("node is %T, want *EnvironmentNode", nodelist[0])
	}
	if len(env.Nodelist) == 0 {
		t.Fatal("environment has no contents")
	}
	ps := env.Nodelist[0].Base().ParsingState
	if !ps.InMathMode || ps.MathModeDelimiter != "{align}" {
		t.Errorf("inner parsing state = %+v", ps)
	}
	if env.Base().ParsingState.InMathMode {
		t.Error("the environment node itself should not be in math mode")
	}
}

func TestSpecRepr(t *testing.T) {
	cases := []struct {
		spec interface{ String() string }
		want string
	}{
		{StdMacro("foo", true, 2),
			"MacroSpec(macroname='foo', args_parser=MacroStandardArgsParser(argspec='[{{', " +
				"optional_arg_no_space=False, args_math_mode=None))"},
		{&MacroSpec{MacroName: "bar"},
			"MacroSpec(macroname='bar', args_parser=MacroStandardArgsParser(argspec='', " +
				"optional_arg_no_space=False, args_math_mode=None))"},
		{StdEnvironment("eq", false, 0, true),
			"EnvironmentSpec(environmentname='eq', args_parser=MacroStandardArgsParser(" +
				"argspec='', optional_arg_no_space=False, args_math_mode=None), " +
				"is_math_mode=True)"},
		{StdSpecials("&"), "SpecialsSpec(specials_chars='&', args_parser=None)"},
		{&VerbatimArgsParser{VerbatimArgType: "verb-macro"},
			"VerbatimArgsParser(verbatim_arg_type='verb-macro')"},
		{mustStdArgsParser("{", true, []ArgMathMode{MathModeOff}),
			"MacroStandardArgsParser(argspec='{', optional_arg_no_space=True, " +
				"args_math_mode=[False])"},
	}
	for _, c := range cases {
		if got := c.spec.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

func TestArgMathModeString(t *testing.T) {
	cases := map[ArgMathMode]string{
		MathModeInherit: "None",
		MathModeOn:      "True",
		MathModeOff:     "False",
	}
	for m, want := range cases {
		if got := m.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", int(m), got, want)
		}
	}
}

func TestNewMacroStandardArgsParserInvalidArgspec(t *testing.T) {
	_, err := NewMacroStandardArgsParser("{x", false, nil)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	want := "argspec must be a string containing chars '*', '[', '{' only: '{x'"
	if be.Class != "TypeError" || be.Message != want {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestContextDbCategoriesAndLookup(t *testing.T) {
	db := NewLatexContextDb()
	if err := db.AddContextCategory("a",
		[]*MacroSpec{StdMacro("m1", false, 1)}, nil, nil, Placement{}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	if err := db.AddContextCategory("b",
		[]*MacroSpec{StdMacro("m1", false, 2), StdMacro("m2", false, 0)},
		nil, nil, Placement{}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	if got := db.Categories(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("Categories = %v", got)
	}
	// The first category wins.
	if spec := db.GetMacroSpec("m1"); spec == nil ||
		spec.ArgsParser.(*MacroStandardArgsParser).Argspec != "{" {
		t.Errorf("GetMacroSpec(m1) = %v", spec)
	}
	if spec := db.GetMacroSpec("nope"); spec != nil {
		t.Errorf("GetMacroSpec(nope) = %v, want nil", spec)
	}
	db.SetUnknownMacroSpec(StdMacro("", false, 1))
	if spec := db.GetMacroSpec("nope"); spec == nil {
		t.Error("GetMacroSpec(nope) = nil after SetUnknownMacroSpec")
	}

	// Prepending a category changes which definition wins.
	if err := db.AddContextCategory("c",
		[]*MacroSpec{StdMacro("m1", false, 3)}, nil, nil,
		Placement{Prepend: true}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	if got := db.Categories(); got[0] != "c" {
		t.Errorf("Categories = %v, want c first", got)
	}
	if spec := db.GetMacroSpec("m1"); spec.ArgsParser.(*MacroStandardArgsParser).Argspec != "{{{" {
		t.Errorf("GetMacroSpec(m1) did not pick up the prepended category")
	}
}

func TestContextDbDuplicateCategory(t *testing.T) {
	db := NewLatexContextDb()
	if err := db.AddContextCategory("a", nil, nil, nil, Placement{}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	err := db.AddContextCategory("a", nil, nil, nil, Placement{})
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" ||
		be.Message != "Category a is already registered in the context database" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestContextDbTwoPlacements(t *testing.T) {
	db := NewLatexContextDb()
	err := db.AddContextCategory("a", nil, nil, nil,
		Placement{Prepend: true, InsertAfter: "x"})
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "TypeError" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestContextDbIterInvalidCategory(t *testing.T) {
	db := NewLatexContextDb()
	if err := db.AddContextCategory("a", nil, nil, nil, Placement{}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	_, err := db.IterMacroSpecs([]string{"nope"})
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	want := "Invalid latex macro spec db category: 'nope' (Expected one of ['a'])"
	if be.Class != "ValueError" || be.Message != want {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestDefaultContextDbIsFresh(t *testing.T) {
	a := GetDefaultLatexContextDb()
	b := GetDefaultLatexContextDb()
	if a == b {
		t.Fatal("GetDefaultLatexContextDb returned the same database twice")
	}
	if err := a.AddContextCategory("extra", nil, nil, nil, Placement{}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	for _, c := range b.Categories() {
		if c == "extra" {
			t.Fatal("the two databases share state")
		}
	}
	want := []string{"latex-base", "nonascii-specials", "verbatim", "theorems",
		"enumitem", "natbib", "latex-ethuebung"}
	got := b.Categories()
	if len(got) != len(want) {
		t.Fatalf("Categories = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Categories[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFilterContext(t *testing.T) {
	db := GetDefaultLatexContextDb()
	only := db.FilterContext([]string{"latex-base"}, nil, nil)
	if got := only.Categories(); len(got) != 1 || got[0] != "latex-base" {
		t.Errorf("Categories = %v", got)
	}
	if only.GetSpecialsSpec("~") != nil {
		t.Error("the nonascii-specials category should have been filtered out")
	}
	noSpecials := db.FilterContext(nil, nil, []string{"macros"})
	if noSpecials.GetSpecialsSpec("&") != nil {
		t.Error("specials should have been filtered out")
	}
	if noSpecials.GetMacroSpec("textbf") == nil {
		t.Error("macros should have been kept")
	}
}

func TestTestForSpecialsLongestMatch(t *testing.T) {
	db := GetDefaultLatexContextDb()
	if spec := db.TestForSpecials("a---b", 1); spec == nil || spec.SpecialsChars != "---" {
		t.Errorf("TestForSpecials = %v, want ---", spec)
	}
	if spec := db.TestForSpecials("a--b", 1); spec == nil || spec.SpecialsChars != "--" {
		t.Errorf("TestForSpecials = %v, want --", spec)
	}
	if spec := db.TestForSpecials("abc", 1); spec != nil {
		t.Errorf("TestForSpecials = %v, want nil", spec)
	}
}

func TestOptionalArgNoSpace(t *testing.T) {
	// The AMS patch: a bracket on a new line after \\ is not an optional
	// argument.
	nodelist := mustNodes(t, "a \\\\ [x]", DefaultOptions())
	var macro *MacroNode
	for _, n := range nodelist {
		if m, ok := n.(*MacroNode); ok && m.MacroName == `\` {
			macro = m
		}
	}
	if macro == nil {
		t.Fatal("no \\\\ macro node found")
	}
	if macro.Nodeargd == nil || len(macro.Nodeargd.Argnlist) != 2 {
		t.Fatalf("unexpected args %+v", macro.Nodeargd)
	}
	if macro.Nodeargd.Argnlist[1] != nil {
		t.Error("the optional argument should not have been read across the space")
	}
}
