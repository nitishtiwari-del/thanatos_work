package latexwalker

// Node is implemented by every node of the parsed LaTeX document.
type Node interface {
	// Base gives access to the fields that every node has.
	Base() *NodeBase
	// LatexVerbatim returns the chunk of LaTeX code that this node represents.
	LatexVerbatim() string
}

// NodeBase carries the fields that are common to all node types.
type NodeBase struct {
	// ParsingState is the parsing state at the time the node was created.
	ParsingState *ParsingState
	// Pos is the position in the parsed string, counted in code points.
	Pos int
	// Len is the number of code points of the parsed string that the node
	// represents, starting at Pos.
	Len int
}

// Base implements Node.
func (n *NodeBase) Base() *NodeBase { return n }

// LatexVerbatim implements Node.  It returns the empty string when the node
// carries no parsing state, where the original raises a TypeError.
func (n *NodeBase) LatexVerbatim() string {
	if n.ParsingState == nil {
		return ""
	}
	rs := n.ParsingState.Runes()
	lo, hi := n.Pos, n.Pos+n.Len
	if lo < 0 {
		lo = 0
	}
	if lo > len(rs) {
		lo = len(rs)
	}
	if hi < lo {
		hi = lo
	}
	if hi > len(rs) {
		hi = len(rs)
	}
	return string(rs[lo:hi])
}

// CharsNode is a string of characters with no special LaTeX meaning.
type CharsNode struct {
	NodeBase
	Chars string
}

// GroupNode is a LaTeX group delimited by braces, `{like this}`.
type GroupNode struct {
	NodeBase
	Nodelist   []Node
	Delimiters [2]string
}

// CommentNode is a LaTeX comment, from a percent sign to the end of the line.
type CommentNode struct {
	NodeBase
	Comment          string
	CommentPostSpace string
}

// MacroNode is a macro invocation, e.g. `\textbf{...}`.
type MacroNode struct {
	NodeBase
	MacroName string
	Nodeargd  *ParsedMacroArgs
	// MacroPostSpace holds the whitespace that immediately followed the macro.
	MacroPostSpace string
	// NodeOptArg and NodeArgs are the original's legacy `nodeoptarg` and
	// `nodeargs` attributes.
	NodeOptArg Node
	NodeArgs   []Node
}

// EnvironmentNode is a `\begin{...} ... \end{...}` block.
type EnvironmentNode struct {
	NodeBase
	EnvironmentName string
	Nodelist        []Node
	Nodeargd        *ParsedMacroArgs
	// OptArgs and Args are the original's legacy `optargs` and `args`
	// attributes.
	OptArgs []Node
	Args    []Node
}

// SpecialsNode is a "latex specials" such as `&` or `~`.
type SpecialsNode struct {
	NodeBase
	SpecialsChars string
	Nodeargd      *ParsedMacroArgs
}

// MathNode is an inline or display math block delimited by math mode
// delimiters (math environments are reported as EnvironmentNode instead).
type MathNode struct {
	NodeBase
	Displaytype string
	Nodelist    []Node
	Delimiters  [2]string
}

func (w *LatexWalker) newCharsNode(ps *ParsingState, pos, length int, chars string) *CharsNode {
	return &CharsNode{
		NodeBase: NodeBase{ParsingState: ps, Pos: pos, Len: length},
		Chars:    chars,
	}
}
