// Package ast holds the syntax tree the parser builds and the interpreter
// walks. The node set and the order of the fields of every node mirror the
// nodes of the original implementation, because the order decides how the tree
// is traversed.
package ast

import (
	"reflect"

	"github.com/mozilla/nunjucks/internal/jsval"
)

// Node is one node of the syntax tree.
type Node interface {
	// Pos returns the zero based line and column the node starts at.
	Pos() (lineno, colno int)
	// Typename returns the name the original gives the node, which appears in
	// error messages.
	Typename() string
}

// Base carries the position shared by every node.
type Base struct {
	Lineno int
	Colno  int
}

// Pos returns the position of the node.
func (b Base) Pos() (int, int) { return b.Lineno, b.Colno }

// ListKind tells the kinds of node list apart.
type ListKind int

// The kinds of node list.
const (
	KindNodeList ListKind = iota
	KindRoot
	KindGroup
	KindArray
	KindDict
	KindKeywordArgs
	KindOutput
)

// List is a node with a list of children: the root, a group, an array, a
// dictionary, a set of keyword arguments, an output or a plain node list.
type List struct {
	Base
	Kind     ListKind
	Children []Node
}

// Typename returns the name of the node.
func (l *List) Typename() string {
	switch l.Kind {
	case KindRoot:
		return "Root"
	case KindGroup:
		return "Group"
	case KindArray:
		return "Array"
	case KindDict:
		return "Dict"
	case KindKeywordArgs:
		return "KeywordArgs"
	case KindOutput:
		return "Output"
	}
	return "NodeList"
}

// AddChild appends a child to the list.
func (l *List) AddChild(n Node) { l.Children = append(l.Children, n) }

// NewList returns a list of the given kind.
func NewList(kind ListKind, lineno, colno int, children ...Node) *List {
	return &List{Base: Base{lineno, colno}, Kind: kind, Children: children}
}

// Literal is a constant value. Template data, the text between the tags, is a
// literal that is never autoescaped.
type Literal struct {
	Base
	Value        jsval.Value
	TemplateData bool
}

// Typename returns the name of the node.
func (l *Literal) Typename() string {
	if l.TemplateData {
		return "TemplateData"
	}
	return "Literal"
}

// Symbol is a name looked up in the context or in the current frame.
type Symbol struct {
	Base
	Value string
}

// Typename returns the name of the node.
func (*Symbol) Typename() string { return "Symbol" }

// Pair is one key and value of a dictionary or one keyword argument.
type Pair struct {
	Base
	Key   Node
	Value Node
}

// Typename returns the name of the node.
func (*Pair) Typename() string { return "Pair" }

// LookupVal is a property access, written a.b or a[b].
type LookupVal struct {
	Base
	Target Node
	Val    Node
}

// Typename returns the name of the node.
func (*LookupVal) Typename() string { return "LookupVal" }

// If is a conditional statement. Async marks the ifAsync form, and the form
// the transformer produces for conditions holding asynchronous nodes.
type If struct {
	Base
	Cond  Node
	Body  Node
	Else  Node
	Async bool
}

// Typename returns the name of the node.
func (i *If) Typename() string {
	if i.Async {
		return "IfAsync"
	}
	return "If"
}

// InlineIf is the conditional expression "a if cond else b".
type InlineIf struct {
	Base
	Cond Node
	Body Node
	Else Node
}

// Typename returns the name of the node.
func (*InlineIf) Typename() string { return "InlineIf" }

// LoopKind tells the three loop statements apart.
type LoopKind int

// The kinds of loop.
const (
	LoopFor LoopKind = iota
	LoopAsyncEach
	LoopAsyncAll
)

// For is a loop statement.
type For struct {
	Base
	Arr  Node
	Name Node
	Body Node
	Else Node
	Kind LoopKind
}

// Typename returns the name of the node.
func (f *For) Typename() string {
	switch f.Kind {
	case LoopAsyncEach:
		return "AsyncEach"
	case LoopAsyncAll:
		return "AsyncAll"
	}
	return "For"
}

// Macro is a macro definition. Caller marks the anonymous macro a call block
// passes to the macro it calls.
type Macro struct {
	Base
	Name   Node
	Args   Node
	Body   Node
	Caller bool
}

// Typename returns the name of the node.
func (m *Macro) Typename() string {
	if m.Caller {
		return "Caller"
	}
	return "Macro"
}

// Import is an "import x as y" statement.
type Import struct {
	Base
	Template    Node
	Target      Node
	WithContext jsval.Value
}

// Typename returns the name of the node.
func (*Import) Typename() string { return "Import" }

// FromImport is a "from x import a, b" statement.
type FromImport struct {
	Base
	Template    Node
	Names       Node
	WithContext jsval.Value
}

// Typename returns the name of the node.
func (*FromImport) Typename() string { return "FromImport" }

// FunCall is a call expression.
type FunCall struct {
	Base
	Name Node
	Args Node
}

// Typename returns the name of the node.
func (*FunCall) Typename() string { return "FunCall" }

// Filter applies a filter to its first argument.
type Filter struct {
	Base
	Name Node
	Args Node
}

// Typename returns the name of the node.
func (*Filter) Typename() string { return "Filter" }

// Block is a named block that a child template can override.
type Block struct {
	Base
	Name Node
	Body Node
}

// Typename returns the name of the node.
func (*Block) Typename() string { return "Block" }

// Super holds the result of the super() call of a block; the transformer adds
// it to the body of every block that calls super.
type Super struct {
	Base
	BlockName Node
	Symbol    Node
}

// Typename returns the name of the node.
func (*Super) Typename() string { return "Super" }

// Extends names the parent template.
type Extends struct {
	Base
	Template Node
}

// Typename returns the name of the node.
func (*Extends) Typename() string { return "Extends" }

// Include renders another template in place.
type Include struct {
	Base
	Template      Node
	IgnoreMissing jsval.Value
}

// Typename returns the name of the node.
func (*Include) Typename() string { return "Include" }

// Set assigns to one or more names. Body holds the captured output of the
// block form of the tag; like the original, it is not a traversed field.
type Set struct {
	Base
	Targets []Node
	Value   Node

	Body Node `nunjucks:"notfield"`
}

// Typename returns the name of the node.
func (*Set) Typename() string { return "Set" }

// Switch is a switch statement.
type Switch struct {
	Base
	Expr    Node
	Cases   []Node
	Default Node
}

// Typename returns the name of the node.
func (*Switch) Typename() string { return "Switch" }

// Case is one case of a switch statement.
type Case struct {
	Base
	Cond Node
	Body Node
}

// Typename returns the name of the node.
func (*Case) Typename() string { return "Case" }

// Capture renders a body into a string instead of the output.
type Capture struct {
	Base
	Body Node
}

// Typename returns the name of the node.
func (*Capture) Typename() string { return "Capture" }

// UnaryKind names the unary operators.
type UnaryKind int

// The unary operators.
const (
	UnaryNot UnaryKind = iota
	UnaryNeg
	UnaryPos
)

// UnaryOp applies a unary operator.
type UnaryOp struct {
	Base
	Op     UnaryKind
	Target Node
}

// Typename returns the name of the node.
func (u *UnaryOp) Typename() string {
	switch u.Op {
	case UnaryNeg:
		return "Neg"
	case UnaryPos:
		return "Pos"
	}
	return "Not"
}

// BinOpKind names the binary operators.
type BinOpKind int

// The binary operators.
const (
	OpIn BinOpKind = iota
	OpIs
	OpOr
	OpAnd
	OpAdd
	OpConcat
	OpSub
	OpMul
	OpDiv
	OpFloorDiv
	OpMod
	OpPow
)

// BinOp applies a binary operator.
type BinOp struct {
	Base
	Op    BinOpKind
	Left  Node
	Right Node
}

// Typename returns the name of the node.
func (b *BinOp) Typename() string {
	switch b.Op {
	case OpIn:
		return "In"
	case OpIs:
		return "Is"
	case OpOr:
		return "Or"
	case OpAnd:
		return "And"
	case OpAdd:
		return "Add"
	case OpConcat:
		return "Concat"
	case OpSub:
		return "Sub"
	case OpMul:
		return "Mul"
	case OpDiv:
		return "Div"
	case OpFloorDiv:
		return "FloorDiv"
	case OpMod:
		return "Mod"
	}
	return "Pow"
}

// Compare is a chain of comparisons.
type Compare struct {
	Base
	Expr Node
	Ops  []Node
}

// Typename returns the name of the node.
func (*Compare) Typename() string { return "Compare" }

// CompareOperand is one operator and operand of a comparison chain.
type CompareOperand struct {
	Base
	Expr Node
	Type string
}

// Typename returns the name of the node.
func (*CompareOperand) Typename() string { return "CompareOperand" }

// Slice is the slice expression the Jinja compatibility layer adds.
type Slice struct {
	Base
	Start Node
	Stop  Node
	Step  Node
}

// Typename returns the name of the node.
func (*Slice) Typename() string { return "Slice" }

// Walk calls fn on n and, unless fn returns a replacement, on every child of n
// in field order. When fn returns a node that node replaces the visited one
// and its children are not visited, which is how the original walks a tree.
func Walk(n Node, fn func(Node) Node) Node {
	if n == nil {
		return nil
	}
	if repl := fn(n); repl != nil && repl != n {
		return repl
	}
	walkChildren(n, func(child Node) Node { return Walk(child, fn) })
	return n
}

// WalkDepthFirst walks the children of n before calling fn on n itself.
func WalkDepthFirst(n Node, fn func(Node) Node) Node {
	if n == nil {
		return nil
	}
	walkChildren(n, func(child Node) Node { return WalkDepthFirst(child, fn) })
	if repl := fn(n); repl != nil {
		return repl
	}
	return n
}

// walkChildren replaces every child node of n with the result of fn, keeping
// the order of the fields.
func walkChildren(n Node, fn func(Node) Node) {
	v := reflect.ValueOf(n)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	v = v.Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Tag.Get("nunjucks") == "notfield" {
			continue
		}
		fv := v.Field(i)
		switch {
		case fv.Type() == nodeType:
			if fv.IsNil() {
				continue
			}
			child, _ := fv.Interface().(Node)
			if repl := fn(child); repl != nil && repl != child {
				fv.Set(reflect.ValueOf(repl))
			}
		case fv.Type() == nodeSliceType:
			for j := 0; j < fv.Len(); j++ {
				elem := fv.Index(j)
				if elem.IsNil() {
					continue
				}
				child, _ := elem.Interface().(Node)
				if repl := fn(child); repl != nil && repl != child {
					elem.Set(reflect.ValueOf(repl))
				}
			}
		}
	}
}

var (
	nodeType      = reflect.TypeOf((*Node)(nil)).Elem()
	nodeSliceType = reflect.TypeOf([]Node(nil))
)

// FindBlocks returns every block of the tree in the order the original finds
// them.
func FindBlocks(n Node) []*Block {
	var res []*Block
	var visit func(Node)
	visit = func(node Node) {
		if node == nil {
			return
		}
		if b, ok := node.(*Block); ok {
			res = append(res, b)
		}
		walkChildren(node, func(child Node) Node {
			visit(child)
			return nil
		})
	}
	visit(n)
	return res
}
