package latex2text

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pyfmt"
	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/internal/pytextwrap"
	"github.com/phfaist/pylatexenc/latexwalker"
)

// Options holds the keyword arguments of the original's LatexNodes2Text
// constructor.
type Options struct {
	// LatexContext is the database of text replacement rules; nil means the
	// default database.
	LatexContext *LatexContextDb
	// MathMode is one of "text", "with-delimiters", "verbatim" or "remove".
	// The empty string means the default, "text".
	MathMode string
	// KeepComments keeps LaTeX comments, including the percent sign.
	KeepComments bool
	// StrictLatexSpaces holds what the original's `strict_latex_spaces`
	// accepts: nil, a bool, a string, an int, or a map[string]any whose values
	// are of these kinds again.
	StrictLatexSpaces any
	// KeepBracedGroups keeps the braces of braced groups.
	KeepBracedGroups bool
	// KeepBracedGroupsMinlen is the minimum contents length for which braces
	// are kept.
	KeepBracedGroupsMinlen int
	// FillText is the column width to fill the text to; zero means no filling.
	FillText int
}

// DefaultOptions returns the original's default options.
func DefaultOptions() Options {
	return Options{
		MathMode:               "text",
		StrictLatexSpaces:      false,
		KeepBracedGroupsMinlen: 2,
	}
}

// LatexNodes2Text converts a node structure produced by latexwalker into a
// text-only approximation.
type LatexNodes2Text struct {
	LatexContext           *LatexContextDb
	MathMode               string
	KeepComments           bool
	KeepBracedGroups       bool
	KeepBracedGroupsMinlen int
	FillText               int

	strictLatexSpaces strictSpaces

	docTitle     string
	hasDocTitle  bool
	docAuthor    string
	hasDocAuthor bool
	docDate      string
	hasDocDate   bool
}

// NewLatexNodes2Text returns a converter for the given options.
func NewLatexNodes2Text(opts Options) (*LatexNodes2Text, error) {
	latexContext := opts.LatexContext
	if latexContext == nil {
		latexContext = GetDefaultLatexContextDb()
	}

	mathMode := opts.MathMode
	if mathMode == "" {
		mathMode = "text"
	}
	switch mathMode {
	case "text", "with-delimiters", "verbatim", "remove":
	default:
		return nil, valueErr("math_mode= option must be one of 'text', " +
			"'with-delimiters', 'verbatim', 'remove'")
	}

	sls, err := parseStrictLatexSpaces(opts.StrictLatexSpaces)
	if err != nil {
		return nil, err
	}

	return &LatexNodes2Text{
		LatexContext:           latexContext,
		MathMode:               mathMode,
		KeepComments:           opts.KeepComments,
		KeepBracedGroups:       opts.KeepBracedGroups,
		KeepBracedGroupsMinlen: opts.KeepBracedGroupsMinlen,
		FillText:               opts.FillText,
		strictLatexSpaces:      sls,
	}, nil
}

// LatexToText parses the given LaTeX code and returns its textual
// representation.
func (l *LatexNodes2Text) LatexToText(latex string, walkerOpts latexwalker.Options) (string, error) {
	w := latexwalker.NewLatexWalker(latex, walkerOpts)
	nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
	if err != nil {
		return "", err
	}
	return l.NodelistToText(nodelist)
}

// LatexToText builds a converter with the given options and returns the textual
// representation of the given LaTeX code.
func LatexToText(latex string, opts Options, walkerOpts latexwalker.Options) (string, error) {
	l, err := NewLatexNodes2Text(opts)
	if err != nil {
		return "", err
	}
	return l.LatexToText(latex, walkerOpts)
}

// NodelistToText extracts the text of a node list.
func (l *LatexNodes2Text) NodelistToText(nodelist []latexwalker.Node) (string, error) {
	var b strings.Builder
	// The running number of code points written and the index of the last
	// newline, so that the text column can be computed like Python's
	// len(s)-s.rfind('\n')-1.
	n := 0
	lastNL := -1

	var prevNode latexwalker.Node
	for _, node := range nodelist {
		if m, ok := isBareMacroNode(prevNode); ok {
			if _, isChars := node.(*latexwalker.CharsNode); isChars {
				if !l.strictLatexSpaces.betweenMacroAndChars {
					// After a macro with no argument at all, keep the post
					// space when other characters follow.  This is not LaTeX's
					// own behaviour, so it only happens when the corresponding
					// strict_latex_spaces flag is off.
					n, lastNL = writeChunk(&b, m.MacroPostSpace, n, lastNL)
				}
			}
		}

		textcol := n
		if lastNL != -1 {
			textcol = n - lastNL - 1
		}

		chunk, err := l.NodeToText(node, textcol)
		if err != nil {
			return "", err
		}
		n, lastNL = writeChunk(&b, chunk, n, lastNL)

		prevNode = node
	}
	return b.String(), nil
}

func writeChunk(b *strings.Builder, chunk string, n, lastNL int) (int, int) {
	for _, r := range chunk {
		if r == '\n' {
			lastNL = n
		}
		n++
	}
	b.WriteString(chunk)
	return n, lastNL
}

func isBareMacroNode(node latexwalker.Node) (*latexwalker.MacroNode, bool) {
	m, ok := node.(*latexwalker.MacroNode)
	if !ok {
		return nil, false
	}
	if m.NodeOptArg == nil && len(m.NodeArgs) == 0 {
		return m, true
	}
	return nil, false
}

// NodeToText returns the textual representation of a single node.  `textcol` is
// the column at which the node's text starts, which matters for text filling.
func (l *LatexNodes2Text) NodeToText(node latexwalker.Node, textcol int) (string, error) {
	if node == nil {
		return "", nil
	}
	switch n := node.(type) {
	case *latexwalker.CharsNode:
		return l.charsNodeToText(n, textcol)
	case *latexwalker.CommentNode:
		return l.commentNodeToText(n), nil
	case *latexwalker.GroupNode:
		return l.groupNodeToText(n)
	case *latexwalker.MacroNode:
		return l.macroNodeToText(n)
	case *latexwalker.EnvironmentNode:
		return l.environmentNodeToText(n)
	case *latexwalker.SpecialsNode:
		return l.specialsNodeToText(n)
	case *latexwalker.MathNode:
		return l.MathNodeToText(n)
	}
	// Anything else is discarded.
	return "", nil
}

func (l *LatexNodes2Text) charsNodeToText(node *latexwalker.CharsNode, textcol int) (string, error) {
	content := node.Chars
	if l.FillText != 0 {
		filled, err := l.DoFillText(content, textcol)
		if err != nil {
			return "", err
		}
		content = filled
	}
	// Unless in strict latex spaces mode, nodes made only of whitespace are
	// ignored, as they tend to produce too much space.
	if !l.strictLatexSpaces.betweenLatexConstructs && pystr.Strip(content) == "" {
		return "", nil
	}
	return content, nil
}

func (l *LatexNodes2Text) commentNodeToText(node *latexwalker.CommentNode) string {
	if l.KeepComments {
		if l.strictLatexSpaces.afterComment {
			nl := "\n"
			if node.CommentPostSpace == "" {
				// This happens when two newlines follow a comment: the post
				// space is empty and the paragraph break is reported as a
				// separate chars node.
				nl = ""
			}
			return "%" + node.Comment + nl
		}
		return "%" + node.Comment + node.CommentPostSpace
	}
	if l.strictLatexSpaces.afterComment {
		return ""
	}
	// Keep whatever space was there after the comment; this preserves e.g. the
	// indentation of the next line.
	return node.CommentPostSpace
}

func (l *LatexNodes2Text) groupNodeToText(node *latexwalker.GroupNode) (string, error) {
	contents, err := l.groupnodecontentsToText(node)
	if err != nil {
		return "", err
	}
	if l.KeepBracedGroups && pystr.RuneLen(contents) >= l.KeepBracedGroupsMinlen {
		return node.Delimiters[0] + contents + node.Delimiters[1], nil
	}
	return contents, nil
}

func (l *LatexNodes2Text) macroNodeToText(node *latexwalker.MacroNode) (string, error) {
	macroname := node.MacroName
	mac := l.LatexContext.GetMacroSpec(macroname)
	if mac == nil {
		// Default for unknown macros.
		mac = &MacroTextSpec{Discard: true}
	}

	if mac.hasRepl() {
		return l.applySimplifyRepl(node, mac.SimplifyRepl, mac.SimplifyFunc,
			`macro '\`+macroname+`'`)
	}
	if mac.Discard {
		return "", nil
	}
	return l.joinArgs(node.Nodeargd)
}

func (l *LatexNodes2Text) joinArgs(argd *latexwalker.ParsedMacroArgs) (string, error) {
	var b strings.Builder
	if argd != nil && len(argd.Argnlist) > 0 {
		for _, n := range argd.Argnlist {
			s, err := l.groupnodecontentsToTextNode(n)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		}
	}
	return b.String(), nil
}

func (l *LatexNodes2Text) environmentNodeToText(node *latexwalker.EnvironmentNode) (string, error) {
	environmentname := node.EnvironmentName
	envdef := l.LatexContext.GetEnvironmentSpec(environmentname)
	if envdef == nil {
		// Default for unknown environments.
		envdef = &EnvironmentTextSpec{}
	}

	if envdef.hasRepl() {
		return l.applySimplifyRepl(node, envdef.SimplifyRepl, envdef.SimplifyFunc,
			"environment '"+environmentname+"'")
	}
	if envdef.Discard {
		return "", nil
	}
	return l.NodelistToText(node.Nodelist)
}

func (l *LatexNodes2Text) specialsNodeToText(node *latexwalker.SpecialsNode) (string, error) {
	specialsChars := node.SpecialsChars
	sspec := l.LatexContext.GetSpecialsSpec(specialsChars)
	if sspec == nil {
		// No corresponding rule: leave the special characters unchanged.
		return specialsChars, nil
	}

	if sspec.hasRepl() {
		return l.applySimplifyRepl(node, sspec.SimplifyRepl, sspec.SimplifyFunc,
			"specials '"+specialsChars+"'")
	}
	// The original then reads `spec.discard`, which SpecialsTextSpec does not
	// define, so it fails with an AttributeError.
	return "", &pylatexenc.BuiltinError{
		Class:   "AttributeError",
		Message: "'SpecialsTextSpec' object has no attribute 'discard'",
	}
}

// MathNodeToText returns the textual representation of a block of math mode
// LaTeX.  The node is either a MathNode or an EnvironmentNode.
func (l *LatexNodes2Text) MathNodeToText(node latexwalker.Node) (string, error) {
	_, isEnv := node.(*latexwalker.EnvironmentNode)

	switch l.MathMode {
	case "verbatim":
		if isEnv {
			return l.fmtIndentedBlock(node.LatexVerbatim(), ""), nil
		}
		displaytype, err := nodeDisplaytype(node)
		if err != nil {
			return "", err
		}
		if displaytype == "display" {
			return l.fmtIndentedBlock(node.LatexVerbatim(), ""), nil
		}
		return node.LatexVerbatim(), nil

	case "remove":
		return "", nil

	case "with-delimiters":
		content, err := l.equationContent(node)
		if err != nil {
			return "", err
		}
		var delims [2]string
		if m, ok := node.(*latexwalker.MathNode); ok {
			delims = m.Delimiters
		} else if env, ok := node.(*latexwalker.EnvironmentNode); ok {
			delims = [2]string{`\begin{` + env.EnvironmentName + `}`,
				`\end{` + env.EnvironmentName + `}`}
		} else {
			return "", attributeError(node, "environmentname")
		}
		isDisplay, err := l.isDisplayMath(node, isEnv)
		if err != nil {
			return "", err
		}
		if isDisplay {
			return delims[0] + l.fmtIndentedBlock(content, "") + delims[1], nil
		}
		return delims[0] + content + delims[1], nil

	case "text":
		content, err := l.equationContent(node)
		if err != nil {
			return "", err
		}
		isDisplay, err := l.isDisplayMath(node, isEnv)
		if err != nil {
			return "", err
		}
		if isDisplay {
			return l.fmtIndentedBlock(content, "    "), nil
		}
		return content, nil
	}

	return "", &pylatexenc.BuiltinError{
		Class:   "RuntimeError",
		Message: "unknown math_mode=" + l.MathMode + " !",
	}
}

func (l *LatexNodes2Text) equationContent(node latexwalker.Node) (string, error) {
	nodelist, err := nodeNodelist(node)
	if err != nil {
		return "", err
	}
	restore := l.pushEquationContext()
	content, err := l.NodelistToText(nodelist)
	restore()
	if err != nil {
		return "", err
	}
	return pystr.Strip(content), nil
}

func (l *LatexNodes2Text) isDisplayMath(node latexwalker.Node, isEnv bool) (bool, error) {
	if isEnv {
		return true, nil
	}
	displaytype, err := nodeDisplaytype(node)
	if err != nil {
		return false, err
	}
	return displaytype == "display", nil
}

func nodeDisplaytype(node latexwalker.Node) (string, error) {
	if m, ok := node.(*latexwalker.MathNode); ok {
		return m.Displaytype, nil
	}
	return "", attributeError(node, "displaytype")
}

func nodeNodelist(node latexwalker.Node) ([]latexwalker.Node, error) {
	switch n := node.(type) {
	case *latexwalker.MathNode:
		return n.Nodelist, nil
	case *latexwalker.EnvironmentNode:
		return n.Nodelist, nil
	case *latexwalker.GroupNode:
		return n.Nodelist, nil
	}
	return nil, attributeError(node, "nodelist")
}

func attributeError(node latexwalker.Node, attr string) error {
	return &pylatexenc.BuiltinError{
		Class:   "AttributeError",
		Message: "'" + pythonNodeClassName(node) + "' object has no attribute '" + attr + "'",
	}
}

func pythonNodeClassName(node latexwalker.Node) string {
	switch node.(type) {
	case *latexwalker.CharsNode:
		return "LatexCharsNode"
	case *latexwalker.GroupNode:
		return "LatexGroupNode"
	case *latexwalker.CommentNode:
		return "LatexCommentNode"
	case *latexwalker.MacroNode:
		return "LatexMacroNode"
	case *latexwalker.EnvironmentNode:
		return "LatexEnvironmentNode"
	case *latexwalker.SpecialsNode:
		return "LatexSpecialsNode"
	case *latexwalker.MathNode:
		return "LatexMathNode"
	}
	return "LatexNode"
}

// pushEquationContext overrides the strict latex spaces settings for the
// duration of an equation, and returns a function that restores them.
func (l *LatexNodes2Text) pushEquationContext() func() {
	if !l.strictLatexSpaces.hasInEquations {
		return func() {}
	}
	newSpaces, err := parseStrictLatexSpaces(l.strictLatexSpaces.inEquations)
	if err != nil {
		// The original would raise here; the value has however already been
		// validated when it was a preset name, and any other value simply
		// yields the default settings.
		return func() {}
	}
	old := l.strictLatexSpaces
	l.strictLatexSpaces = newSpaces
	return func() { l.strictLatexSpaces = old }
}

var reLeadingSpace = regexp.MustCompile(`^\s*`)

// DoFillText wraps and fills a chunk of text, like the original's
// do_fill_text().
func (l *LatexNodes2Text) DoFillText(text string, textcol int) (string, error) {
	// Keep the trailing whitespace so that macros stay separated in text like
	// "see \ref{...} and blah blah".
	headWs := leadingWhitespace(text)
	headPar := ""
	if strings.Contains(headWs, "\n\n") {
		headPar = "\n\n"
	}
	trailWs := trailingWhitespace(text)
	trailPar := ""
	if strings.Contains(trailWs, "\n\n") {
		trailPar = "\n\n"
	}
	text = pystr.Strip(text)

	fillChunk := func(x string, textcol int) (string, error) {
		x = pystr.Strip(x)
		if textcol >= l.FillText-4 {
			filled, err := pytextwrap.Fill(x, l.FillText, "")
			if err != nil {
				return "", err
			}
			return "\n" + filled, nil
		}
		filled, err := pytextwrap.Fill(x, l.FillText, strings.Repeat("X", textcol))
		if err != nil {
			return "", err
		}
		rs := []rune(filled)
		if textcol > len(rs) {
			textcol = len(rs)
		}
		return string(rs[textcol:]), nil
	}

	rawchunks := splitBlankLines(text)
	var chunks []string
	for j, x := range rawchunks {
		col := 0
		if j == 0 {
			col = textcol
		}
		thechunk, err := fillChunk(x, col)
		if err != nil {
			return "", err
		}
		if pystr.Strip(thechunk) != "" {
			chunks = append(chunks, thechunk)
		}
	}

	out := headPar
	if textcol > 0 && headWs != "" && headPar == "" {
		out += " "
	}
	out += strings.Join(chunks, "\n\n")
	if trailWs != "" && trailPar == "" {
		out += " "
	}
	out += trailPar
	return out, nil
}

func leadingWhitespace(s string) string {
	return reLeadingSpace.FindString(s)
}

func trailingWhitespace(s string) string {
	rs := []rune(s)
	i := len(rs)
	for i > 0 && pystr.IsSpace(rs[i-1]) {
		i--
	}
	return string(rs[i:])
}

// splitBlankLines implements re.compile(r'\n{2,}').split(text).
func splitBlankLines(text string) []string {
	rs := []rune(text)
	var out []string
	start := 0
	for i := 0; i < len(rs); {
		if rs[i] != '\n' {
			i++
			continue
		}
		j := i
		for j < len(rs) && rs[j] == '\n' {
			j++
		}
		if j-i >= 2 {
			out = append(out, string(rs[start:i]))
			start = j
		}
		i = j
	}
	out = append(out, string(rs[start:]))
	return out
}

var rePercentS = regexp.MustCompile(`(^|[^%])(%%)*%s`)

// applySimplifyRepl computes the replacement text associated with a node.
func (l *LatexNodes2Text) applySimplifyRepl(node latexwalker.Node, simplifyRepl string,
	simplifyFunc ReplFunc, what string) (string, error) {

	if simplifyFunc != nil {
		return simplifyFunc(node, l)
	}

	if strings.Contains(simplifyRepl, "%") && pystr.RuneLen(simplifyRepl) != 1 {
		// A '%' sign means that we look for %-formatting placeholders, except
		// when simplify_repl is the string '%' itself, which is a literal
		// percent symbol.
		nodeargs, err := nodeArgnlist(node)
		if err != nil {
			return "", err
		}

		hasPercentS := rePercentS.MatchString(simplifyRepl)

		var args pyfmt.Args
		if env, ok := node.(*latexwalker.EnvironmentNode); ok {
			if hasPercentS {
				body, err := l.NodelistToText(env.Nodelist)
				if err != nil {
					return "", err
				}
				args = pyfmt.Tuple{body}
			} else {
				d, err := l.argsDict(nodeargs)
				if err != nil {
					return "", err
				}
				body, err := l.NodelistToText(env.Nodelist)
				if err != nil {
					return "", err
				}
				d.Set("body", body)
				args = d
			}
		} else if hasPercentS {
			t := pyfmt.Tuple{}
			for _, nn := range nodeargs {
				s, err := l.groupnodecontentsToTextNode(nn)
				if err != nil {
					return "", err
				}
				t = append(t, s)
			}
			args = t
		} else {
			d, err := l.argsDict(nodeargs)
			if err != nil {
				return "", err
			}
			args = d
		}

		out, err := pyfmt.Format(simplifyRepl, args)
		if err != nil {
			var be *pylatexenc.BuiltinError
			if ok := asBuiltin(err, &be); ok && (be.Class == "TypeError" || be.Class == "ValueError") {
				// The original reports a configuration error and keeps the
				// percent signs as they are.
				return simplifyRepl, nil
			}
			return "", err
		}
		return out, nil
	}
	return simplifyRepl, nil
}

func asBuiltin(err error, target **pylatexenc.BuiltinError) bool {
	be, ok := err.(*pylatexenc.BuiltinError)
	if ok {
		*target = be
	}
	return ok
}

func (l *LatexNodes2Text) argsDict(nodeargs []latexwalker.Node) (*pyfmt.Dict, error) {
	d := pyfmt.NewDict()
	for j, nn := range nodeargs {
		s, err := l.groupnodecontentsToTextNode(nn)
		if err != nil {
			return nil, err
		}
		d.Set(strconv.Itoa(1+j), s)
	}
	return d, nil
}

func nodeArgnlist(node latexwalker.Node) ([]latexwalker.Node, error) {
	switch n := node.(type) {
	case *latexwalker.MacroNode:
		if n.Nodeargd != nil && len(n.Nodeargd.Argnlist) > 0 {
			return n.Nodeargd.Argnlist, nil
		}
		return nil, nil
	case *latexwalker.EnvironmentNode:
		if n.Nodeargd != nil && len(n.Nodeargd.Argnlist) > 0 {
			return n.Nodeargd.Argnlist, nil
		}
		return nil, nil
	case *latexwalker.SpecialsNode:
		if n.Nodeargd != nil && len(n.Nodeargd.Argnlist) > 0 {
			return n.Nodeargd.Argnlist, nil
		}
		return nil, nil
	}
	return nil, attributeError(node, "nodeargd")
}

func (l *LatexNodes2Text) fmtIndentedBlock(contents, indent string) string {
	block := "\n" + indent + strings.ReplaceAll(contents, "\n", "\n"+indent) + "\n"
	if l.FillText != 0 {
		// Additional newlines, because neighbouring text gets trimmed.
		block = "\n" + block + "\n"
	}
	return block
}

func (l *LatexNodes2Text) groupnodecontentsToText(groupnode *latexwalker.GroupNode) (string, error) {
	if groupnode == nil {
		return "", nil
	}
	return l.NodelistToText(groupnode.Nodelist)
}

func (l *LatexNodes2Text) groupnodecontentsToTextNode(node latexwalker.Node) (string, error) {
	if node == nil {
		return "", nil
	}
	if g, ok := node.(*latexwalker.GroupNode); ok {
		return l.NodelistToText(g.Nodelist)
	}
	return l.NodeToText(node, 0)
}

// NodeArgToText returns the textual representation of the k-th argument of the
// given node.
func (l *LatexNodes2Text) NodeArgToText(node latexwalker.Node, k int) (string, error) {
	args, err := nodeArgnlist(node)
	if err != nil {
		return "", err
	}
	if len(args) > 0 {
		if k < 0 {
			k += len(args)
		}
		if k < 0 || k >= len(args) {
			return "", &pylatexenc.BuiltinError{
				Class:   "IndexError",
				Message: "list index out of range",
			}
		}
		return l.groupnodecontentsToTextNode(args[k])
	}
	return "", nil
}
