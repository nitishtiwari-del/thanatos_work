package nunjucks

// Node is a node of the template syntax tree. Nodes carry the position of the
// token that started them, in the zero based line and column of the lexer.
type Node interface {
	typename() string
	position() Pos
}

// Pos is the position of a node.
type Pos struct {
	Lineno int
	Colno  int
}

// nodeBase is embedded in every concrete node.
type nodeBase struct {
	Pos
}

func (nodeBase) typename() string { return "Node" }

// position returns the position of the node.
func (n nodeBase) position() Pos { return n.Pos }

// nodePos returns the position of a node, accepting nil for missing fields.
func nodePos(n Node) Pos {
	if n == nil {
		return Pos{}
	}
	return n.position()
}

// NodeList is a list of child nodes.
type NodeList struct {
	nodeBase
	Children []Node
}

func (*NodeList) typename() string { return "NodeList" }

// Root is the root of a template.
type Root struct{ NodeList }

func (*Root) typename() string { return "Root" }

// Literal is a literal value.
type Literal struct {
	nodeBase
	Value Value
}

func (*Literal) typename() string { return "Literal" }

// Symbol is a variable reference.
type Symbol struct {
	nodeBase
	Value string
}

func (*Symbol) typename() string { return "Symbol" }

// Group is a parenthesised expression.
type Group struct{ NodeList }

func (*Group) typename() string { return "Group" }

// ArrayNode is an array literal.
type ArrayNode struct{ NodeList }

func (*ArrayNode) typename() string { return "Array" }

// Pair is a key/value pair of a dict or keyword arguments.
type Pair struct {
	nodeBase
	Key   Node
	Value Node
}

func (*Pair) typename() string { return "Pair" }

// Dict is an object literal.
type Dict struct{ NodeList }

func (*Dict) typename() string { return "Dict" }

// LookupVal is a property or index access.
type LookupVal struct {
	nodeBase
	Target Node
	Val    Node
}

func (*LookupVal) typename() string { return "LookupVal" }

// If is an if block.
type If struct {
	nodeBase
	Cond Node
	Body *NodeList
	Else *NodeList
}

func (*If) typename() string { return "If" }

// InlineIf is a conditional expression.
type InlineIf struct {
	nodeBase
	Cond Node
	Body Node
	Else Node
}

func (*InlineIf) typename() string { return "InlineIf" }

// For is a for loop.
type For struct {
	nodeBase
	Arr  Node
	Name Node
	Body *NodeList
	Else *NodeList
}

func (*For) typename() string { return "For" }

// Macro is a macro definition.
type Macro struct {
	nodeBase
	Name Node
	Args *NodeList
	Body *NodeList
}

func (*Macro) typename() string { return "Macro" }

// Caller is the macro built by a call block.
type Caller struct{ Macro }

func (*Caller) typename() string { return "Caller" }

// Import is an import statement.
type Import struct {
	nodeBase
	Template    Node
	Target      Node
	WithContext *bool
}

func (*Import) typename() string { return "Import" }

// FromImport is a from-import statement.
type FromImport struct {
	nodeBase
	Template    Node
	Names       *NodeList
	WithContext *bool
}

func (*FromImport) typename() string { return "FromImport" }

// FunCall is a function call expression.
type FunCall struct {
	nodeBase
	Name Node
	Args *NodeList
}

func (*FunCall) typename() string { return "FunCall" }

// Filter is a filter application.
type Filter struct {
	FunCall
}

func (*Filter) typename() string { return "Filter" }

// KeywordArgs is the keyword arguments of a call.
type KeywordArgs struct{ NodeList }

func (*KeywordArgs) typename() string { return "KeywordArgs" }

// Block is a template block.
type Block struct {
	nodeBase
	Name Node
	Body *NodeList
}

func (*Block) typename() string { return "Block" }

// Super is the super call hoisted out of a block by the transformer.
type Super struct {
	nodeBase
	BlockName Node
	Symbol    Node
}

func (*Super) typename() string { return "Super" }

// TemplateRef is a reference to another template.
type TemplateRef struct {
	nodeBase
	Template Node
}

func (*TemplateRef) typename() string { return "TemplateRef" }

// Extends is an extends statement.
type Extends struct{ TemplateRef }

func (*Extends) typename() string { return "Extends" }

// Include is an include statement.
type Include struct {
	nodeBase
	Template      Node
	IgnoreMissing bool
}

func (*Include) typename() string { return "Include" }

// Set is a set statement.
type Set struct {
	nodeBase
	Targets []Node
	Value   Node
	Body    *NodeList
}

func (*Set) typename() string { return "Set" }

// Switch is a switch statement.
type Switch struct {
	nodeBase
	Expr    Node
	Cases   []*Case
	Default *NodeList
}

func (*Switch) typename() string { return "Switch" }

// Case is one case of a switch statement.
type Case struct {
	nodeBase
	Cond Node
	Body *NodeList
}

func (*Case) typename() string { return "Case" }

// Output is a run of output expressions.
type Output struct{ NodeList }

func (*Output) typename() string { return "Output" }

// Capture is the captured body of a set or filter block.
type Capture struct {
	nodeBase
	Body *NodeList
}

func (*Capture) typename() string { return "Capture" }

// TemplateData is literal template text.
type TemplateData struct {
	nodeBase
	Value string
}

func (*TemplateData) typename() string { return "TemplateData" }

// UnaryOp is a unary operator.
type UnaryOp struct {
	nodeBase
	Target Node
}

func (*UnaryOp) typename() string { return "UnaryOp" }

// BinOp is a binary operator.
type BinOp struct {
	nodeBase
	Left  Node
	Right Node
}

func (*BinOp) typename() string { return "BinOp" }

// In is the in operator.
type In struct{ BinOp }

func (*In) typename() string { return "In" }

// Is is the is operator.
type Is struct{ BinOp }

func (*Is) typename() string { return "Is" }

// Or is the or operator.
type Or struct{ BinOp }

func (*Or) typename() string { return "Or" }

// And is the and operator.
type And struct{ BinOp }

func (*And) typename() string { return "And" }

// Not is the not operator.
type Not struct{ UnaryOp }

func (*Not) typename() string { return "Not" }

// Add is the + operator.
type Add struct{ BinOp }

func (*Add) typename() string { return "Add" }

// Concat is the ~ operator.
type Concat struct{ BinOp }

func (*Concat) typename() string { return "Concat" }

// Sub is the - operator.
type Sub struct{ BinOp }

func (*Sub) typename() string { return "Sub" }

// Mul is the * operator.
type Mul struct{ BinOp }

func (*Mul) typename() string { return "Mul" }

// Div is the / operator.
type Div struct{ BinOp }

func (*Div) typename() string { return "Div" }

// FloorDiv is the // operator.
type FloorDiv struct{ BinOp }

func (*FloorDiv) typename() string { return "FloorDiv" }

// Mod is the % operator.
type Mod struct{ BinOp }

func (*Mod) typename() string { return "Mod" }

// Pow is the ** operator.
type Pow struct{ BinOp }

func (*Pow) typename() string { return "Pow" }

// Neg is the unary - operator.
type Neg struct{ UnaryOp }

func (*Neg) typename() string { return "Neg" }

// PosOp is the unary + operator.
type PosOp struct{ UnaryOp }

func (*PosOp) typename() string { return "Pos" }

// Compare is a comparison chain.
type Compare struct {
	nodeBase
	Expr Node
	Ops  []*CompareOperand
}

func (*Compare) typename() string { return "Compare" }

// CompareOperand is one comparison of a chain.
type CompareOperand struct {
	nodeBase
	Expr Node
	Type string
}

func (*CompareOperand) typename() string { return "CompareOperand" }

// Slice is a Python style slice, produced with jinja compatibility.
type Slice struct {
	nodeBase
	Start Node
	Stop  Node
	Step  Node
}

func (*Slice) typename() string { return "Slice" }
