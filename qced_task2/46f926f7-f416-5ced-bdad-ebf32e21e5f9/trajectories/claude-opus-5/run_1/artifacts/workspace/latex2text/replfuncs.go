package latex2text

import (
	"strconv"
	"strings"
	"time"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func indexError() error {
	return &pylatexenc.BuiltinError{Class: "IndexError", Message: "list index out of range"}
}

// nodeNodeargs returns the node's legacy `nodeargs` list.  Only a macro node
// has one; the original fails with an AttributeError for any other node.
func nodeNodeargs(node latexwalker.Node) ([]latexwalker.Node, error) {
	if n, ok := node.(*latexwalker.MacroNode); ok {
		return n.NodeArgs, nil
	}
	return nil, attributeError(node, "nodeargs")
}

// nodeNodeoptarg returns the node's legacy `nodeoptarg`.
func nodeNodeoptarg(node latexwalker.Node) (latexwalker.Node, error) {
	if n, ok := node.(*latexwalker.MacroNode); ok {
		return n.NodeOptArg, nil
	}
	return nil, attributeError(node, "nodeoptarg")
}

// fmtEquationEnvironment renders a display equation environment.
func fmtEquationEnvironment(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	return l2t.MathNodeToText(n)
}

// fmtInputMacro renders an `\input` or `\include` macro.  Reading input files
// is not part of the ported API, so the replacement is always empty; the
// argument is still converted, exactly as the original does.
func fmtInputMacro(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	args, err := nodeNodeargs(n)
	if err != nil {
		return "", err
	}
	if len(args) == 0 {
		return "", indexError()
	}
	if _, err := l2t.NodelistToText([]latexwalker.Node{args[0]}); err != nil {
		return "", err
	}
	return "", nil
}

// placeholderNodeFormatter returns a replacement function that renders the
// simple placeholder text `< P L A C E H O L D E R >`.
func placeholderNodeFormatter(placeholderText string, block bool) ReplFunc {
	return func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
		return doFmtPlaceholderNode(placeholderText, l2t, block), nil
	}
}

func doFmtPlaceholderNode(placeholderText string, l2t *LatexNodes2Text, block bool) string {
	// The spaces keep database indexing from indexing the word itself.
	chars := make([]string, 0, len(placeholderText))
	for _, c := range placeholderText {
		chars = append(chars, string(c))
	}
	txt := "< " + strings.Join(chars, " ") + " >"
	if block {
		return l2t.fmtIndentedBlock(txt, "    ")
	}
	return " " + txt + " "
}

// fmtMatrixEnvironmentNode renders a matrix-like environment in the form
// `[  a11  a12  ;  a21  a22  ]`.
func fmtMatrixEnvironmentNode(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	nodelist, err := nodeNodelist(n)
	if err != nil {
		return "", err
	}

	var matrixRows [][]string
	var bufferThisColumn []string
	var bufferNodes []latexwalker.Node

	newColumn := func() error {
		if len(bufferNodes) > 0 {
			s, err := l2t.NodelistToText(bufferNodes)
			if err != nil {
				return err
			}
			bufferThisColumn = append(bufferThisColumn, pystr.Strip(s))
		}
		bufferNodes = nil
		return nil
	}
	newRow := func() error {
		if err := newColumn(); err != nil {
			return err
		}
		matrixRows = append(matrixRows, bufferThisColumn)
		bufferThisColumn = nil
		return nil
	}

	for _, nn := range nodelist {
		if sp, ok := nn.(*latexwalker.SpecialsNode); ok && sp.SpecialsChars == "&" {
			if err := newColumn(); err != nil {
				return "", err
			}
			continue
		}
		if m, ok := nn.(*latexwalker.MacroNode); ok && m.MacroName == `\` {
			if err := newRow(); err != nil {
				return "", err
			}
			continue
		}
		bufferNodes = append(bufferNodes, nn)
	}
	if err := newRow(); err != nil {
		return "", err
	}

	maxCharWidth := 0
	haveAny := false
	for _, row := range matrixRows {
		for _, x := range row {
			n := pystr.RuneLen(x)
			if !haveAny || n > maxCharWidth {
				maxCharWidth = n
				haveAny = true
			}
		}
	}
	if !haveAny {
		// The original calls max() on an empty sequence here.
		return "", &pylatexenc.BuiltinError{
			Class:   "ValueError",
			Message: "max() arg is an empty sequence",
		}
	}

	rows := make([]string, 0, len(matrixRows))
	for _, row := range matrixRows {
		cells := make([]string, 0, len(row))
		for _, x := range row {
			cells = append(cells, pystr.Rjust(x, maxCharWidth, ' '))
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	return "[ " + strings.Join(rows, "; ") + " ]", nil
}

// mathxxFormatter returns a replacement function that renders the argument of
// a math alphabet macro in the given style.
func mathxxFormatter(style string) ReplFunc {
	return func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
		argText, err := l2t.NodeArgToText(n, 0)
		if err != nil {
			return "", err
		}
		return FmtMathTextStyle(argText, style), nil
	}
}

// setDocFieldFormatter returns a replacement function that records the document
// title, author or date and expands to nothing.
func setDocFieldFormatter(field string) ReplFunc {
	return func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
		argd, err := nodeNodeargd(n)
		if err != nil {
			return "", err
		}
		var first []latexwalker.Node
		if len(argd.Argnlist) > 0 {
			first = argd.Argnlist[0:1]
		} else {
			first = []latexwalker.Node{}
		}
		s, err := l2t.NodelistToText(first)
		if err != nil {
			return "", err
		}
		switch field {
		case "title":
			l2t.docTitle, l2t.hasDocTitle = s, true
		case "author":
			l2t.docAuthor, l2t.hasDocAuthor = s, true
		case "date":
			l2t.docDate, l2t.hasDocDate = s, true
		}
		// The original's lambda returns the result of setattr(), i.e. None.
		return "", nil
	}
}

func nodeNodeargd(node latexwalker.Node) (*latexwalker.ParsedMacroArgs, error) {
	var argd *latexwalker.ParsedMacroArgs
	switch n := node.(type) {
	case *latexwalker.MacroNode:
		argd = n.Nodeargd
	case *latexwalker.EnvironmentNode:
		argd = n.Nodeargd
	case *latexwalker.SpecialsNode:
		argd = n.Nodeargd
	default:
		return nil, attributeError(node, "nodeargd")
	}
	if argd == nil {
		return nil, &pylatexenc.BuiltinError{
			Class:   "AttributeError",
			Message: "'NoneType' object has no attribute 'argnlist'",
		}
	}
	return argd, nil
}

// fmtMaketitle renders `\maketitle`.
func fmtMaketitle(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	title := `[NO \title GIVEN]`
	if l2t.hasDocTitle {
		title = l2t.docTitle
	}
	author := `[NO \author GIVEN]`
	if l2t.hasDocAuthor {
		author = l2t.docAuthor
	}
	date := latexToday()
	if l2t.hasDocDate {
		date = l2t.docDate
	}

	s := title + "\n"
	s += "    " + author + "\n"
	s += "    " + date + "\n"
	width := pystr.RuneLen(title)
	if w := 4 + pystr.RuneLen(author); w > width {
		width = w
	}
	if w := 4 + pystr.RuneLen(date); w > width {
		width = w
	}
	s += strings.Repeat("=", width) + "\n\n"
	return s, nil
}

var monthNames = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// latexToday renders the current date the way `\today` does.
func latexToday() string {
	now := time.Now()
	return monthNames[int(now.Month())-1] + " " + strconv.Itoa(now.Day()) + ", " +
		strconv.Itoa(now.Year())
}

func fmtToday(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	return latexToday(), nil
}

// fmtItem renders an `\item` macro.
func fmtItem(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	optarg, err := nodeNodeoptarg(n)
	if err != nil {
		return "", err
	}
	if optarg != nil {
		s, err := l2t.NodelistToText([]latexwalker.Node{optarg})
		if err != nil {
			return "", err
		}
		return "\n  " + s, nil
	}
	return "\n  * ", nil
}

// fmtHref renders an `\href` macro.
func fmtHref(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	argd, err := nodeNodeargd(n)
	if err != nil {
		return "", err
	}
	if len(argd.Argnlist) < 2 {
		return "", indexError()
	}
	text, err := l2t.NodelistToText([]latexwalker.Node{argd.Argnlist[1]})
	if err != nil {
		return "", err
	}
	url, err := l2t.NodelistToText([]latexwalker.Node{argd.Argnlist[0]})
	if err != nil {
		return "", err
	}
	return text + " <" + url + ">", nil
}

// sectionFormatter returns a replacement function for a sectioning macro,
// which renders the macro's third argument between the given strings.
func sectionFormatter(before, after string, upper bool) ReplFunc {
	return func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
		s, err := l2t.NodeArgToText(n, 2)
		if err != nil {
			return "", err
		}
		if upper {
			s = pystr.Upper(s)
		}
		return before + s + after, nil
	}
}

// fmtTexorpdfstring renders `\texorpdfstring` by keeping its second argument.
func fmtTexorpdfstring(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	args, err := nodeNodeargs(n)
	if err != nil {
		return "", err
	}
	var slice []latexwalker.Node
	if len(args) > 1 {
		slice = args[1:2]
	} else {
		slice = []latexwalker.Node{}
	}
	return l2t.NodelistToText(slice)
}

// fmtPercent renders the `\%` macro.  The original uses a callable here,
// because a plain '%' replacement string would be read as a format placeholder.
func fmtPercent(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	return "%", nil
}

// fmtUebung renders the `\exercise` and `\uebung` macros.
func fmtUebung(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
	args, err := nodeNodeargs(n)
	if err != nil {
		return "", err
	}
	if len(args) < 2 {
		return "", indexError()
	}
	first, err := l2t.NodelistToText([]latexwalker.Node{args[0]})
	if err != nil {
		return "", err
	}
	s := "\n" + first + "\n"
	if args[1] != nil {
		opt, err := l2t.NodelistToText([]latexwalker.Node{args[1]})
		if err != nil {
			return "", err
		}
		s += "[" + opt + "]\n"
	}
	return s, nil
}

// accentFormatter returns a replacement function that combines the macro's
// argument with the given combining character.
func accentFormatter(combining string) ReplFunc {
	return func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error) {
		return makeAccentedChar(n, combining, l2t)
	}
}

func makeAccentedChar(node latexwalker.Node, combining string,
	l2t *LatexNodes2Text) (string, error) {

	args, err := nodeNodeargs(node)
	if err != nil {
		return "", err
	}
	c := " "
	if len(args) > 0 {
		s, err := l2t.NodelistToText([]latexwalker.Node{args[0]})
		if err != nil {
			return "", err
		}
		c = pystr.Strip(s)
	}

	var b strings.Builder
	for _, ch := range c {
		switch ch {
		case 0x0131: // LATIN SMALL LETTER DOTLESS I
			ch = 'i'
		case 0x0237: // LATIN SMALL LETTER DOTLESS J
			ch = 'j'
		}
		b.WriteString(pystr.NFC(string(ch) + combining))
	}
	return b.String(), nil
}
