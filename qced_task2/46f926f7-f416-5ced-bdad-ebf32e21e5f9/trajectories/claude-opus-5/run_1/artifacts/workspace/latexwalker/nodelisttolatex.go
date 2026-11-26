package latexwalker

import "strings"

// NodelistToLatex reconstructs the LaTeX code of a node list.
//
// It is usually preferable to use Node.LatexVerbatim(); this function exists
// for node structures that were built by hand and carry no parsing state.
func NodelistToLatex(nodelist []Node) string {
	var b strings.Builder
	for _, n := range nodelist {
		if n == nil {
			continue
		}
		switch node := n.(type) {
		case *CharsNode:
			b.WriteString(node.Chars)
		case *MacroNode:
			b.WriteString(`\` + node.MacroName + node.MacroPostSpace + addArgsLatex(node.Nodeargd))
		case *SpecialsNode:
			b.WriteString(node.SpecialsChars + addArgsLatex(node.Nodeargd))
		case *CommentNode:
			b.WriteString("%" + node.Comment + node.CommentPostSpace)
		case *GroupNode:
			b.WriteString(node.Delimiters[0] + NodelistToLatex(node.Nodelist) + node.Delimiters[1])
		case *EnvironmentNode:
			b.WriteString(`\begin{` + node.EnvironmentName + `}` + addArgsLatex(node.Nodeargd))
			b.WriteString(NodelistToLatex(node.Nodelist))
			b.WriteString(`\end{` + node.EnvironmentName + `}`)
		case *MathNode:
			b.WriteString(node.Delimiters[0] + NodelistToLatex(node.Nodelist) + node.Delimiters[1])
		default:
			b.WriteString("<[UNKNOWN LATEX NODE: '" + nodeTypeName(n) + "']>")
		}
	}
	return b.String()
}

func addArgsLatex(nodeargd *ParsedMacroArgs) string {
	if nodeargd == nil || nodeargd.Argnlist == nil {
		return ""
	}
	var b strings.Builder
	spec := []rune(nodeargd.Argspec)
	for i, argt := range spec {
		if i >= len(nodeargd.Argnlist) {
			break
		}
		argn := nodeargd.Argnlist[i]
		switch argt {
		case '*', '[':
			if argn != nil {
				b.WriteString(NodelistToLatex([]Node{argn}))
			}
		case '{':
			b.WriteString(NodelistToLatex([]Node{argn}))
		}
	}
	return b.String()
}

func nodeTypeName(n Node) string {
	switch n.(type) {
	case *CharsNode:
		return "LatexCharsNode"
	case *GroupNode:
		return "LatexGroupNode"
	case *CommentNode:
		return "LatexCommentNode"
	case *MacroNode:
		return "LatexMacroNode"
	case *EnvironmentNode:
		return "LatexEnvironmentNode"
	case *SpecialsNode:
		return "LatexSpecialsNode"
	case *MathNode:
		return "LatexMathNode"
	}
	return "LatexNode"
}
