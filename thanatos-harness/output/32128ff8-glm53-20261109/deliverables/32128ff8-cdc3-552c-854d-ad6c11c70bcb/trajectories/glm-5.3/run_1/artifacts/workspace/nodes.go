package jinja

// Node is a template syntax tree node.
type Node interface{ node() }

// Expr is an expression node.
type Expr interface {
	Node
	expr()
}

// Stmt is a statement node.
type Stmt interface {
	Node
	stmt()
}

type nodeT struct{ lineno int }

func (nodeT) node() {}

type exprT struct{ nodeT }

func (exprT) expr() {}

type stmtT struct{ nodeT }

func (stmtT) stmt() {}

func linenoOf(n Node) int { return n.(interface{ line() int }).line() }

func (n nodeT) line() int { return n.lineno }

// node is embedded in every node; keep the method set.
func (n exprT) line() int { return n.nodeT.lineno }

// TemplateNode is the root node.
type TemplateNode struct {
	nodeT
	body []Node
}

// Output prints its expressions.
type Output struct {
	stmtT
	nodes []Expr
}

// Extends extends another template.
type Extends struct {
	stmtT
	template Expr
}

// For is a for loop.
type For struct {
	stmtT
	target    Expr
	iter      Expr
	body      []Node
	elseBody  []Node
	test      Expr
	recursive bool
}

// If is an if statement.
type If struct {
	stmtT
	test     Expr
	body     []Node
	elifs    []*If
	elseBody []Node
}

// Macro defines a macro.
type Macro struct {
	stmtT
	name     string
	args     []*Name
	defaults []Expr
	body     []Node
}

// CallBlock calls a macro with a caller.
type CallBlock struct {
	stmtT
	call     *CallNode
	args     []*Name
	defaults []Expr
	body     []Node
}

// FilterBlock applies a filter to a block.
type FilterBlock struct {
	stmtT
	body   []Node
	filter *Filter
}

// With introduces scoped variables.
type With struct {
	stmtT
	targets []Expr
	values  []Expr
	body    []Node
}

// Block is a block definition.
type Block struct {
	stmtT
	name     string
	body     []Node
	scoped   bool
	required bool
}

// Include includes another template.
type Include struct {
	stmtT
	template      Expr
	withContext   bool
	ignoreMissing bool
}

// Import imports a template module.
type Import struct {
	stmtT
	template    Expr
	target      string
	withContext bool
}

// ImportName is a name imported from a module.
type ImportName struct {
	name  string
	alias string
}

// FromImport imports names from a template module.
type FromImport struct {
	stmtT
	template    Expr
	names       []ImportName
	withContext bool
}

// ExprStmt evaluates and discards an expression.
type ExprStmt struct {
	stmtT
	target Expr
}

// Assign assigns an expression to a target.
type Assign struct {
	stmtT
	target Expr
	value  Expr
}

// AssignBlock assigns a block to a target.
type AssignBlock struct {
	stmtT
	target Expr
	filter *Filter
	body   []Node
}

// BinExpr is a binary expression.
type BinExpr struct {
	exprT
	left, right Expr
	op          string
}

// UnaryExpr is a unary expression.
type UnaryExpr struct {
	exprT
	target Expr
	op     string
}

// Name refers to a variable.
type Name struct {
	exprT
	name string
	ctx  string
}

// NSRef is a namespace attribute reference.
type NSRef struct {
	exprT
	name string
	attr string
}

// Const is a constant value.
type Const struct {
	exprT
	value Value
}

// TemplateData is literal template text.
type TemplateData struct {
	exprT
	data string
}

// Tuple is a tuple literal or unpacking target.
type TupleNode struct {
	exprT
	items []Expr
	ctx   string
}

// List is a list literal.
type ListNode struct {
	exprT
	items []Expr
}

// DictLit is a dict literal.
type DictLit struct {
	exprT
	items []*Pair
}

// Pair is a dict key-value pair.
type Pair struct {
	exprT
	key, value Expr
}

// Keyword is a keyword argument.
type Keyword struct {
	exprT
	key   string
	value Expr
}

// CondExpr is an inline conditional expression.
type CondExpr struct {
	exprT
	test  Expr
	expr1 Expr
	expr2 Expr
}

// Filter applies a filter.
type Filter struct {
	exprT
	target             Expr
	name               string
	args               []Expr
	kwargs             []*Keyword
	dynArgs, dynKwargs Expr
}

// Test applies a test.
type Test struct {
	exprT
	target             Expr
	name               string
	args               []Expr
	kwargs             []*Keyword
	dynArgs, dynKwargs Expr
}

// Call calls a callable.
type CallNode struct {
	exprT
	target             Expr
	args               []Expr
	kwargs             []*Keyword
	dynArgs, dynKwargs Expr
}

// Getitem is a subscript.
type Getitem struct {
	exprT
	target Expr
	arg    Expr
	ctx    string
}

// Getattr is an attribute access.
type Getattr struct {
	exprT
	target Expr
	attr   string
	ctx    string
}

// Slice is a slice object.
type Slice struct {
	exprT
	start, stop, step Expr
}

// Concat concatenates stringified values.
type Concat struct {
	exprT
	nodes []Expr
}

// Compare is a comparison chain.
type Compare struct {
	exprT
	first Expr
	ops   []*Operand
}

// Operand is one comparison in a chain.
type Operand struct {
	exprT
	op      string
	operand Expr
}

// MarkSafe wraps as Markup.
type MarkSafe struct {
	exprT
	target Expr
}

// MarkSafeIfAutoescape wraps as Markup when autoescaping.
type MarkSafeIfAutoescape struct {
	exprT
	target Expr
}

// ContextReference refers to the context.
type ContextReference struct{ exprT }

// DerivedContextReference refers to the derived context.
type DerivedContextReference struct{ exprT }

// Continue continues a loop.
type Continue struct{ stmtT }

// Break breaks a loop.
type Break struct{ stmtT }

// Scope introduces a plain scope.
type Scope struct {
	stmtT
	body []Node
}

// OverlayScope introduces an overlay scope.
type OverlayScope struct {
	stmtT
	context Expr
	body    []Node
}

// EvalContextModifier modifies the eval context.
type EvalContextModifier struct {
	stmtT
	options []*Keyword
}

// ScopedEvalContextModifier modifies and restores the eval context.
type ScopedEvalContextModifier struct {
	stmtT
	options []*Keyword
	body    []Node
}

// stmtAt and exprAt build the embedded node base of statements and
// expressions.
func stmtAt(lineno int) stmtT { return stmtT{nodeT{lineno}} }

func exprAt(lineno int) exprT { return exprT{nodeT{lineno}} }
