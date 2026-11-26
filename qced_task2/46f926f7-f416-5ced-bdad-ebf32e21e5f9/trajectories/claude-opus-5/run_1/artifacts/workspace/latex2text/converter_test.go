package latex2text

import (
	"errors"
	"testing"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func convert(t *testing.T, latex string, opts Options) string {
	t.Helper()
	s, err := LatexToText(latex, opts, latexwalker.DefaultOptions())
	if err != nil {
		t.Fatalf("LatexToText(%q): %v", latex, err)
	}
	return s
}

func TestLatexToTextBasics(t *testing.T) {
	cases := []struct {
		latex string
		want  string
	}{
		{`\textbf{Hi there!} Here is \emph{a list}:`, "Hi there! Here is a list:"},
		{`\textbf{caf\"e} \ss{} $\alpha$`, "cafë ß α"},
		{`\section{Intro} Some \emph{text} here.`, "\n\n§ INTRO\n Some text here."},
		{`$\frac{1}{2}$ and \[ x = y \]`, "1/2 and \n    x = y\n"},
		{`\begin{itemize}\item a\item b\end{itemize}`, "\n  * a\n  * b"},
		{"% comment\ntext", "\ntext"},
		{`\begin{pmatrix}a&b\\c&d\end{pmatrix}`, "[ a b; c d ]"},
		{"``quoted'' --- dash~here", "“quoted” — dash\u00a0here"},
		{`\'{e}\^{\i}\c{c}`, "éîç"},
		{`\mathbf{A}\mathbb{R}`, "𝐀ℝ"},
		// The verbatim macro has no text replacement rule, so it is discarded.
		{`\verb+raw $x$+`, ""},
		{`\ref{x} and \cite{y}`, "<ref> and <cit.>"},
		{`\url{http://x.org}`, "<http://x.org>"},
		{`\footnote[2]{note}`, "[note]"},
		{`a \& b \% c`, "a & b % c"},
	}
	for _, c := range cases {
		if got := convert(t, c.latex, DefaultOptions()); got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.latex, got, c.want)
		}
	}
}

func TestMathModeOptions(t *testing.T) {
	latex := `inline $a+b$ and display \[c\]`
	cases := map[string]string{
		"text":            "inline a+b and display \n    c\n",
		"with-delimiters": "inline $a+b$ and display \\[\nc\n\\]",
		"verbatim":        "inline $a+b$ and display \n\\[c\\]\n",
		"remove":          "inline  and display ",
	}
	for mode, want := range cases {
		opts := DefaultOptions()
		opts.MathMode = mode
		if got := convert(t, latex, opts); got != want {
			t.Errorf("math_mode=%s:\n got %q\nwant %q", mode, got, want)
		}
	}
}

func TestMathModeInvalid(t *testing.T) {
	opts := DefaultOptions()
	opts.MathMode = "bogus"
	_, err := NewLatexNodes2Text(opts)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	want := "math_mode= option must be one of 'text', 'with-delimiters', 'verbatim', 'remove'"
	if be.Class != "ValueError" || be.Message != want {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestKeepComments(t *testing.T) {
	latex := "a % hello\nb"
	opts := DefaultOptions()
	if got, want := convert(t, latex, opts), "a \nb"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	opts.KeepComments = true
	if got, want := convert(t, latex, opts), "a % hello\nb"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStrictLatexSpaces(t *testing.T) {
	latex := `\textbf{a} \item x`
	cases := []struct {
		value any
		want  string
	}{
		{false, "a \n  * x"},
		{true, "a \n  * x"},
		{nil, "a\n  *  x"},
		{"based-on-source", "a\n  *  x"},
		{"except-in-equations", "a \n  * x"},
	}
	for _, c := range cases {
		opts := DefaultOptions()
		opts.StrictLatexSpaces = c.value
		if got := convert(t, latex, opts); got != c.want {
			t.Errorf("strict_latex_spaces=%v: got %q, want %q", c.value, got, c.want)
		}
	}
}

func TestStrictLatexSpacesMacroSpace(t *testing.T) {
	latex := `\alpha x`
	opts := DefaultOptions()
	opts.StrictLatexSpaces = nil
	if got, want := convert(t, latex, opts), "α x"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	opts.StrictLatexSpaces = true
	if got, want := convert(t, latex, opts), "αx"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStrictLatexSpacesInvalid(t *testing.T) {
	for _, v := range []any{"bogus", "default", 5} {
		opts := DefaultOptions()
		opts.StrictLatexSpaces = v
		_, err := NewLatexNodes2Text(opts)
		var be *pylatexenc.BuiltinError
		if !errors.As(err, &be) || be.Class != "ValueError" {
			t.Errorf("strict_latex_spaces=%v: expected a ValueError, got %v", v, err)
		}
	}
}

func TestKeepBracedGroups(t *testing.T) {
	latex := `{abc} {z}`
	opts := DefaultOptions()
	opts.KeepBracedGroups = true
	if got, want := convert(t, latex, opts), "{abc} z"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	opts.KeepBracedGroupsMinlen = 1
	if got, want := convert(t, latex, opts), "{abc} {z}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFillText(t *testing.T) {
	latex := "one two three four five six seven eight nine ten eleven twelve"
	opts := DefaultOptions()
	opts.FillText = 20
	want := "one two three four\nfive six seven eight\nnine ten eleven\ntwelve"
	if got := convert(t, latex, opts); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFillTextInvalidWidth(t *testing.T) {
	opts := DefaultOptions()
	opts.FillText = -5
	_, err := LatexToText("some text", opts, latexwalker.DefaultOptions())
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" || be.Message != "invalid width -5 (must be > 0)" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestCustomMacroTextSpecs(t *testing.T) {
	lw := latexwalker.GetDefaultLatexContextDb()
	if err := lw.AddContextCategory("custom", []*latexwalker.MacroSpec{
		latexwalker.StdMacro("mymacro", false, 1),
		latexwalker.StdMacro("mytwo", false, 2),
	}, nil, nil, latexwalker.Placement{Prepend: true}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	wopts := latexwalker.DefaultOptions()
	wopts.LatexContext = lw

	run := func(specs []*MacroTextSpec, latex string) (string, error) {
		db := GetDefaultLatexContextDb()
		if err := db.AddContextCategory("custom", specs, nil, nil,
			Placement{Prepend: true}); err != nil {
			return "", err
		}
		opts := DefaultOptions()
		opts.LatexContext = db
		return LatexToText(latex, opts, wopts)
	}

	cases := []struct {
		spec  *MacroTextSpec
		latex string
		want  string
	}{
		{NewMacroTextSpec("mymacro", "<%s>"), `\mymacro{x}`, "<x>"},
		{NewMacroTextSpec("mytwo", "%(2)s/%(1)s"), `\mytwo{a}{b}`, "b/a"},
		{NewMacroTextSpec("mytwo", "%s and %s"), `\mytwo{a}{b}`, "a and b"},
		{NewMacroTextSpec("mymacro", "100%% sure"), `\mymacro{x}`, "100% sure"},
		{NewMacroTextSpec("mymacro", "%"), `\mymacro{x}`, "%"},
		// A format that cannot be substituted is kept as it is.
		{NewMacroTextSpec("mymacro", "%s %s"), `\mymacro{x}`, "%s %s"},
		{&MacroTextSpec{MacroName: "mymacro", Discard: false}, `\mymacro{x}`, "x"},
		{&MacroTextSpec{MacroName: "mymacro", Discard: true}, `\mymacro{x}`, ""},
	}
	for _, c := range cases {
		got, err := run([]*MacroTextSpec{c.spec}, c.latex)
		if err != nil {
			t.Errorf("%q: %v", c.latex, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q with %q: got %q, want %q", c.latex, c.spec.SimplifyRepl, got, c.want)
		}
	}

	// A missing key in a %(n)s format is a KeyError.
	_, err := run([]*MacroTextSpec{NewMacroTextSpec("mymacro", "%(3)s")}, `\mymacro{x}`)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "KeyError" || be.Message != "'3'" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestCustomReplFunc(t *testing.T) {
	db := GetDefaultLatexContextDb()
	spec := &MacroTextSpec{
		MacroName: "textbf",
		SimplifyFunc: func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
			s, err := l2t.NodeArgToText(n, 0)
			if err != nil {
				return "", err
			}
			return "**" + s + "**", nil
		},
		Discard: true,
	}
	if err := db.AddContextCategory("custom", []*MacroTextSpec{spec}, nil, nil,
		Placement{Prepend: true}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	opts := DefaultOptions()
	opts.LatexContext = db
	got, err := LatexToText(`\textbf{bold}`, opts, latexwalker.DefaultOptions())
	if err != nil {
		t.Fatalf("LatexToText: %v", err)
	}
	if got != "**bold**" {
		t.Errorf("got %q, want %q", got, "**bold**")
	}
}

func TestSpecialsWithoutReplIsAttributeError(t *testing.T) {
	db := GetDefaultLatexContextDb()
	if err := db.AddContextCategory("custom", nil, nil,
		[]*SpecialsTextSpec{{SpecialsChars: "&"}},
		Placement{Prepend: true}); err != nil {
		t.Fatalf("AddContextCategory: %v", err)
	}
	opts := DefaultOptions()
	opts.LatexContext = db
	_, err := LatexToText("a & b", opts, latexwalker.DefaultOptions())
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "AttributeError" ||
		be.Message != "'SpecialsTextSpec' object has no attribute 'discard'" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestEmptyMatrixIsValueError(t *testing.T) {
	_, err := LatexToText(`\begin{pmatrix}\end{pmatrix}`, DefaultOptions(),
		latexwalker.DefaultOptions())
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" || be.Message != "max() arg is an empty sequence" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestFmtMathTextStyle(t *testing.T) {
	cases := []struct {
		text, style, want string
	}{
		{"Ab1", "bold", "𝐀𝐛1"},
		{"h", "italic", "ℎ"},
		{"R", "doublestruck", "ℝ"},
		{"BC", "script", "ℬ𝒞"},
		{"HI", "fraktur", "ℌℑ"},
		{"Ab", "bogus", "Ab"},
	}
	for _, c := range cases {
		if got := FmtMathTextStyle(c.text, c.style); got != c.want {
			t.Errorf("FmtMathTextStyle(%q,%q) = %q, want %q", c.text, c.style, got, c.want)
		}
	}
}

func TestNodeToTextAndNodeArgToText(t *testing.T) {
	w := latexwalker.NewLatexWalker(`\textbf{bold}`, latexwalker.DefaultOptions())
	nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
	if err != nil {
		t.Fatalf("GetLatexNodes: %v", err)
	}
	l2t, err := NewLatexNodes2Text(DefaultOptions())
	if err != nil {
		t.Fatalf("NewLatexNodes2Text: %v", err)
	}
	got, err := l2t.NodeToText(nodelist[0], 0)
	if err != nil {
		t.Fatalf("NodeToText: %v", err)
	}
	if got != "bold" {
		t.Errorf("NodeToText = %q, want %q", got, "bold")
	}
	got, err = l2t.NodeArgToText(nodelist[0], 0)
	if err != nil {
		t.Fatalf("NodeArgToText: %v", err)
	}
	if got != "bold" {
		t.Errorf("NodeArgToText = %q, want %q", got, "bold")
	}
	_, err = l2t.NodeArgToText(nodelist[0], 3)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) || be.Class != "IndexError" {
		t.Errorf("expected an IndexError, got %v", err)
	}
}

func TestMathNodeToText(t *testing.T) {
	w := latexwalker.NewLatexWalker(`$a+b$`, latexwalker.DefaultOptions())
	nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
	if err != nil {
		t.Fatalf("GetLatexNodes: %v", err)
	}
	opts := DefaultOptions()
	opts.MathMode = "with-delimiters"
	l2t, err := NewLatexNodes2Text(opts)
	if err != nil {
		t.Fatalf("NewLatexNodes2Text: %v", err)
	}
	got, err := l2t.MathNodeToText(nodelist[0])
	if err != nil {
		t.Fatalf("MathNodeToText: %v", err)
	}
	if got != "$a+b$" {
		t.Errorf("MathNodeToText = %q, want %q", got, "$a+b$")
	}
}

func TestDefaultContextDbCategories(t *testing.T) {
	want := []string{"latex-base", "latex-approximations", "latex-placeholders",
		"nonascii-specials", "advanced-symbols", "latex-ethuebung", "nonstandard-qit"}
	got := GetDefaultLatexContextDb().Categories()
	if len(got) != len(want) {
		t.Fatalf("Categories = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Categories[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestTitleAuthorMaketitle(t *testing.T) {
	latex := `\title{T}\author{A}\date{D}\maketitle`
	want := "T\n    A\n    D\n=====\n\n"
	if got := convert(t, latex, DefaultOptions()); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
