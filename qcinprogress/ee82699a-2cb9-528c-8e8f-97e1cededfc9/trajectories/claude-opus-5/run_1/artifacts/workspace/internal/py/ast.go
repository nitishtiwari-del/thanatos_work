// The Python abstract syntax tree used by the evaluator.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

// Node is a syntax tree node.
type Node interface {
	Offset() int
}

type pos struct{ off int }

func (p pos) Offset() int { return p.off }

// Expr is an expression node.
type Expr interface {
	Node
	exprNode()
}

type exprBase struct{ pos }

func (exprBase) exprNode() {}

// Name resolution kinds, assigned by the template compiler.
const (
	// ResolveLocal looks the name up in the interpreter frame.
	ResolveLocal = iota
	// ResolveScope looks the name up in the template scope (getname).
	ResolveScope
	// ResolveBuiltin looks the name up in the scope, then the builtins.
	ResolveBuiltin
	// ResolveAlias refers to an internal compiler variable.
	ResolveAlias
)

// Name is an identifier reference.
type Name struct {
	exprBase
	ID      string
	Resolve int
	Alias   string
}

// Const is a literal value.
type Const struct {
	exprBase
	Val Value
}

// TupleExpr, ListDisplay, SetDisplay and DictDisplay are container displays.
type TupleExpr struct {
	exprBase
	Elts []Expr
}

type ListDisplay struct {
	exprBase
	Elts []Expr
}

type SetDisplay struct {
	exprBase
	Elts []Expr
}

type DictDisplay struct {
	exprBase
	Keys   []Expr // nil key means **expansion
	Values []Expr
}

// UnaryOp is a unary operation.
type UnaryExpr struct {
	exprBase
	Op string
	X  Expr
}

// BinOp is a binary operation.
type BinOp struct {
	exprBase
	Op   string
	L, R Expr
}

// BoolOp is "and"/"or".
type BoolOp struct {
	exprBase
	Op     string
	Values []Expr
}

// CompareOp is a comparison chain.
type CompareOp struct {
	exprBase
	Left  Expr
	Ops   []string
	Comps []Expr
}

// IfExp is a conditional expression.
type IfExp struct {
	exprBase
	Test, Body, Orelse Expr
}

// Lambda is a lambda expression.
type Lambda struct {
	exprBase
	Params *Params
	Body   Expr
}

// KwArg is a keyword argument; an empty name means **kwargs.
type KwArg struct {
	Name  string
	Value Expr
}

// Call is a call expression.
type CallExpr struct {
	exprBase
	Func     Expr
	Args     []Expr // Starred entries expand
	Keywords []KwArg
}

// Attribute is attribute access.
type Attribute struct {
	exprBase
	X    Expr
	Attr string
	// ItemFallback enables Chameleon's fall back to item lookup.
	ItemFallback bool
}

// Subscript is subscription.
type Subscript struct {
	exprBase
	X     Expr
	Index Expr
}

// SliceExpr is a slice.
type SliceExpr struct {
	exprBase
	Lower, Upper, Step Expr
}

// Starred is *x in a call or assignment target.
type Starred struct {
	exprBase
	X Expr
}

// DoubleStarred is **x in a call.
type DoubleStarred struct {
	exprBase
	X Expr
}

// Comprehension is one "for" clause of a comprehension.
type Comprehension struct {
	Target Expr
	Iter   Expr
	Ifs    []Expr
}

// Comp kinds.
const (
	CompList = iota
	CompSet
	CompDict
	CompGen
)

// Comp is a comprehension or generator expression.
type Comp struct {
	exprBase
	Kind       int
	Elt        Expr
	Val        Expr
	Generators []Comprehension
}

// FStr is an f-string.
type FStr struct {
	exprBase
	Parts []FStrPart
}

// FStrPart is a literal or a replacement field of an f-string.
type FStrPart struct {
	Literal string
	Expr    Expr
	Conv    byte
	Spec    []FStrPart
	HasSpec bool
	Debug   string
}

// ---------------------------------------------------------------------------
// statements

// Stmt is a statement node.
type Stmt interface {
	Node
	stmtNode()
}

type stmtBase struct{ pos }

func (stmtBase) stmtNode() {}

// ExprStmt is an expression statement.
type ExprStmt struct {
	stmtBase
	X Expr
}

// Assign is an assignment statement.
type Assign struct {
	stmtBase
	Targets []Expr
	Value   Expr
}

// AugAssign is an augmented assignment.
type AugAssign struct {
	stmtBase
	Target Expr
	Op     string
	Value  Expr
}

// If is a conditional statement.
type If struct {
	stmtBase
	Test   Expr
	Body   []Stmt
	Orelse []Stmt
}

// For is a for loop.
type For struct {
	stmtBase
	Target Expr
	Iter   Expr
	Body   []Stmt
	Orelse []Stmt
}

// While is a while loop.
type While struct {
	stmtBase
	Test   Expr
	Body   []Stmt
	Orelse []Stmt
}

// Break, Continue and Pass are simple statements.
type Break struct{ stmtBase }
type Continue struct{ stmtBase }
type Pass struct{ stmtBase }

// Param is one parameter of a function.
type Param struct {
	Name    string
	Default Expr
	KwOnly  bool
}

// Params describes a parameter list.
type Params struct {
	Params   []Param
	VarArg   string
	KwArg    string
	HasVar   bool
	HasKw    bool
	PosOnly  int
	KwOnlyAt int
}

// FuncDef is a function definition.
type FuncDef struct {
	stmtBase
	Name   string
	Params *Params
	Body   []Stmt
}

// Return is a return statement.
type Return struct {
	stmtBase
	Value Expr
}

// ExceptClause is one except handler.
type ExceptClause struct {
	Type Expr
	Name string
	Body []Stmt
}

// Try is a try statement.
type Try struct {
	stmtBase
	Body     []Stmt
	Handlers []ExceptClause
	Orelse   []Stmt
	Final    []Stmt
}

// RaiseStmt is a raise statement.
type RaiseStmt struct {
	stmtBase
	Exc   Expr
	Cause Expr
}

// AssertStmt is an assert statement.
type AssertStmt struct {
	stmtBase
	Test Expr
	Msg  Expr
}

// DelStmt is a del statement.
type DelStmt struct {
	stmtBase
	Targets []Expr
}
