package jsonata

import "regexp"

// Regex is a regular expression value: the pattern of a regex literal together
// with the flags that follow its closing slash. Every regex literal is compiled
// with the global flag, as the original implementation does.
type Regex struct {
	Source  string
	Flags   string
	matcher *regexp.Regexp
}

// newRegex builds a regular expression value from its source and flags, without
// compiling it: an expression is compiled when it is evaluated, with the
// configured regex engine.
func newRegex(source, flags string) (*Regex, error) {
	return &Regex{Source: source, Flags: flags}, nil
}

// Token is a token of an expression: the type, its value and the position
// within the expression. The nodes that the parser recovers with carry no
// position of their own, so the position is left out of the reported token
// when HasPosition is false.
type Token struct {
	Type        string
	Value       Value
	Position    int
	HasPosition bool
}

// Slot identifies an ancestor binding created by the parent operator: a label
// for the tuple member that carries the ancestor, the level of the ancestor,
// and the index of its binding.
type Slot struct {
	Label string
	Level int
	Index int
}

// Term is a term of an order-by clause.
type Term struct {
	Descending bool
	Expression *Node
}

// Pair is a name/value pair of an object constructor.
type Pair struct {
	Name  *Node
	Value *Node
}

// Group is the grouping expression applied to a step.
type Group struct {
	Pairs    []Pair
	Position int
}

// Node is a node of the JSONata syntax tree. Its members are written in the
// order in which they were assigned, as they are in the original
// implementation, so that the tree is reported exactly as the original
// reports it.
//
// The members that a node has depend on its type: a path has steps, a binary
// operator has a left and a right side, and so on. Where a member can be
// absent, the field is a pointer or a nil slice, or it is accompanied by a
// flag; members that are absent are not written.
type Node struct {
	// Type is the type of the node, e.g. "path" or "binary".
	Type string
	// Value is the value of the node's token: an operator, a name, a number
	// and so on.
	Value Value
	// Position is the node's position within the expression.
	Position int
	// ID identifies the parser symbol the node was created from, e.g. "(end)".
	// It is not part of the reported tree.
	ID string

	// LHS and RHS are the left and right sides of an operator.
	LHS, RHS *Node
	// LHSPairs and RHSPairs are the name/value pairs of an object constructor.
	LHSPairs, RHSPairs []Pair
	// Terms are the terms of an order-by clause.
	Terms []Term
	// Expression is the operand of a unary operator.
	Expression *Node
	// Expressions are the expressions of a block or an array constructor.
	Expressions []*Node
	// Steps are the steps of a path.
	Steps []*Node
	// Stages are the predicates of a step within a path.
	Stages []*Node
	// Predicate is the predicate of a step that stands alone.
	Predicate []*Node
	// Group is the grouping expression of a step.
	Group *Group
	// Procedure is the function of an invocation.
	Procedure *Node
	// Arguments are the arguments of an invocation, or the parameters of a
	// lambda. A partially applied argument is represented by the placeholder
	// operator node.
	Arguments []*Node
	// Signature is the declared signature of a lambda.
	Signature *Signature
	// Condition, Then and Else are the parts of a conditional expression.
	Condition, Then, Else *Node
	// Pattern, Update and Delete are the parts of a transform expression.
	Pattern, Update, Delete *Node
	// Body is the body of a lambda.
	Body *Node
	// Slot is the ancestor binding of a parent node.
	Slot *Slot
	// Ancestor is the ancestor binding of a step.
	Ancestor *Slot
	// SeekingParent records the ancestor bindings that a step still has to
	// resolve. The parser shares one list between the nodes it carries the
	// bindings up through, so a node that has contributed its bindings to an
	// enclosing node reports the whole list.
	SeekingParent *SlotList
	// Focus is the name of the focus variable bound by @.
	Focus string
	// Index is the name of the index variable bound by #.
	Index string
	// Thunk marks a lambda that wraps a tail call.
	Thunk bool
	// KeepArray marks a step whose singleton array is kept in the result.
	KeepArray bool
	// KeepSingletonArray marks a path whose singleton array is kept.
	KeepSingletonArray bool
	// ConsArray marks an array constructor within a path.
	ConsArray bool
	// Tuple marks a step that contributes to the tuple stream of a path.
	Tuple bool
	// Errors are the syntax errors recovered by the parser.
	Errors []*Error

	// Code, Token, Err and Remaining are the members of an error node.
	Code      string
	Token     Value
	Err       *Error
	Remaining []Token

	// Expr is the predicate of a filter stage.
	Expr *Node

	// sym is the parser symbol the node was created from, and errObject marks
	// a node that stands in for an error object; neither is part of the
	// reported tree.
	sym       *symbol
	errObject bool

	// order records the members that have been assigned, in order.
	order []string
}

// memberValue returns the value of one of the node's members.
func (n *Node) memberValue(name string) Value {
	switch name {
	case "type":
		return n.Type
	case "value":
		return n.Value
	case "position":
		return float64(n.Position)
	case "lhs":
		if n.LHS != nil {
			return n.LHS
		}
		return pairsValue(n.LHSPairs)
	case "rhs":
		if n.RHS != nil {
			return n.RHS
		}
		return pairsValue(n.RHSPairs)
	case "terms":
		return termsValue(n.Terms)
	case "expression":
		return n.Expression
	case "expr":
		return n.Expr
	case "expressions":
		return nodesValue(n.Expressions)
	case "steps":
		return nodesValue(n.Steps)
	case "stages":
		return nodesValue(n.Stages)
	case "predicate":
		return nodesValue(n.Predicate)
	case "group":
		if n.Group != nil {
			return groupValue(n.Group)
		}
	case "procedure":
		return n.Procedure
	case "arguments":
		return nodesValue(n.Arguments)
	case "signature":
		return n.Signature
	case "condition":
		return n.Condition
	case "then":
		return n.Then
	case "else":
		return n.Else
	case "pattern":
		return n.Pattern
	case "update":
		return n.Update
	case "delete":
		return n.Delete
	case "body":
		return n.Body
	case "slot":
		return slotValue(n.Slot)
	case "ancestor":
		return slotValue(n.Ancestor)
	case "seekingParent":
		return slotsValue(n.SeekingParent.Slots)
	case "focus":
		return n.Focus
	case "index":
		return n.Index
	case "thunk":
		return n.Thunk
	case "keepArray":
		return n.KeepArray
	case "keepSingletonArray":
		return n.KeepSingletonArray
	case "consarray":
		return n.ConsArray
	case "tuple":
		return n.Tuple
	case "errors":
		return errorsValue(n.Errors)
	case "code":
		return n.Code
	case "token":
		return n.Token
	case "error":
		if n.Err == nil {
			// the error the node carries is undefined, and is left out
			return Undefined{}
		}
		return n.Err
	case "remaining":
		return remainingValue(n.Remaining)
	}
	return Undefined{}
}

// nodeValue converts a node into a value so that it can be encoded as JSON.
func nodeValue(n *Node) Value {
	if n == nil {
		return Undefined{}
	}
	return n
}

func pairsValue(pairs []Pair) Value {
	arr := &Array{}
	for _, p := range pairs {
		// each pair is an array of a name and a value expression
		arr.Items = append(arr.Items, &Array{Items: []Value{nodeValue(p.Name), nodeValue(p.Value)}})
	}
	return arr
}

func termsValue(terms []Term) Value {
	arr := &Array{}
	for _, t := range terms {
		obj := NewObject()
		obj.Set("descending", t.Descending)
		obj.Set("expression", nodeValue(t.Expression))
		arr.Items = append(arr.Items, obj)
	}
	return arr
}

func nodesValue(nodes []*Node) Value {
	arr := &Array{}
	for _, n := range nodes {
		arr.Items = append(arr.Items, nodeValue(n))
	}
	return arr
}

func slotValue(slot *Slot) Value {
	if slot == nil {
		return Undefined{}
	}
	obj := NewObject()
	obj.Set("label", slot.Label)
	obj.Set("level", float64(slot.Level))
	obj.Set("index", float64(slot.Index))
	return obj
}

func slotsValue(slots []*Slot) Value {
	arr := &Array{}
	for _, s := range slots {
		arr.Items = append(arr.Items, slotValue(s))
	}
	return arr
}

func groupValue(g *Group) Value {
	obj := NewObject()
	obj.Set("lhs", pairsValue(g.Pairs))
	obj.Set("position", float64(g.Position))
	return obj
}

func errorsValue(errors []*Error) Value {
	arr := &Array{}
	for _, e := range errors {
		arr.Items = append(arr.Items, e)
	}
	return arr
}

// hasMember reports whether the node has the given member.
func (n *Node) hasMember(name string) bool {
	for _, m := range n.order {
		if m == name {
			return true
		}
	}
	return false
}

// record appends a member to the node's recorded order if it is new.
func (n *Node) record(name string) {
	if !n.hasMember(name) {
		n.order = append(n.order, name)
	}
}

// unrecord removes a member from the node's recorded order.
func (n *Node) unrecord(name string) {
	for i, m := range n.order {
		if m == name {
			n.order = append(n.order[:i], n.order[i+1:]...)
			return
		}
	}
}

// nodeObject converts a node into an object with its members in the order in
// which they were assigned, so that it can be encoded as JSON. Members that
// were not assigned are not written.
func (n *Node) nodeObject() *Object {
	if n.errObject {
		// the node stands in for an error object, whose members it takes, and
		// any members that the tree adds to it follow them
		obj := errorObject(n.Err)
		for _, name := range n.order {
			if !obj.Has(name) {
				obj.Set(name, n.memberValue(name))
			}
		}
		return obj
	}
	obj := NewObject()
	for _, name := range n.order {
		obj.Set(name, n.memberValue(name))
	}
	return obj
}

// Signature is a parsed function signature: its definition and the validation
// it applies to the arguments of a call.
type Signature struct {
	Definition string
	params     []signatureParam
	regex      *regexp.Regexp
}

// signatureObject converts a signature into a value for encoding: the
// definition, and its validation, which is a function and so encodes as an
// empty string.
func signatureObject(s *Signature) *Object {
	obj := NewObject()
	obj.Set("definition", s.Definition)
	obj.Set("validate", "")
	return obj
}

// cloneNode returns a deep copy of a node, as the JSON round trip that the
// original implementation performs does: members whose value is undefined are
// dropped, and values that have no JSON representation become empty objects.
func cloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := &Node{
		Type:      n.Type,
		Value:     cloneValue(n.Value),
		Position:  n.Position,
		ID:        n.ID,
		errObject: n.errObject,
	}
	c.order = append(c.order, n.order...)
	c.LHS = cloneNode(n.LHS)
	c.RHS = cloneNode(n.RHS)
	c.LHSPairs = clonePairs(n.LHSPairs)
	c.RHSPairs = clonePairs(n.RHSPairs)
	c.Terms = cloneTerms(n.Terms)
	c.Expression = cloneNode(n.Expression)
	c.Expr = cloneNode(n.Expr)
	c.Expressions = cloneNodes(n.Expressions)
	c.Steps = cloneNodes(n.Steps)
	c.Stages = cloneNodes(n.Stages)
	c.Predicate = cloneNodes(n.Predicate)
	c.Procedure = cloneNode(n.Procedure)
	c.Arguments = cloneNodes(n.Arguments)
	c.Signature = n.Signature
	c.Condition = cloneNode(n.Condition)
	c.Then = cloneNode(n.Then)
	c.Else = cloneNode(n.Else)
	c.Pattern = cloneNode(n.Pattern)
	c.Update = cloneNode(n.Update)
	c.Delete = cloneNode(n.Delete)
	c.Body = cloneNode(n.Body)
	c.Group = cloneGroup(n.Group)
	c.Slot = cloneSlot(n.Slot)
	c.Ancestor = cloneSlot(n.Ancestor)
	c.SeekingParent = cloneSlots(n.SeekingParent)
	c.Focus = n.Focus
	c.Index = n.Index
	c.Thunk = n.Thunk
	c.KeepArray = n.KeepArray
	c.KeepSingletonArray = n.KeepSingletonArray
	c.ConsArray = n.ConsArray
	c.Tuple = n.Tuple
	c.Errors = n.Errors
	c.Code = n.Code
	c.Token = cloneValue(n.Token)
	c.Err = n.Err
	c.Remaining = append([]Token(nil), n.Remaining...)
	return c
}

func cloneNodes(nodes []*Node) []*Node {
	if nodes == nil {
		return nil
	}
	out := make([]*Node, len(nodes))
	for i, n := range nodes {
		out[i] = cloneNode(n)
	}
	return out
}

func clonePairs(pairs []Pair) []Pair {
	if pairs == nil {
		return nil
	}
	out := make([]Pair, len(pairs))
	for i, p := range pairs {
		out[i] = Pair{Name: cloneNode(p.Name), Value: cloneNode(p.Value)}
	}
	return out
}

func cloneTerms(terms []Term) []Term {
	if terms == nil {
		return nil
	}
	out := make([]Term, len(terms))
	for i, t := range terms {
		out[i] = Term{Descending: t.Descending, Expression: cloneNode(t.Expression)}
	}
	return out
}

func cloneGroup(g *Group) *Group {
	if g == nil {
		return nil
	}
	return &Group{Pairs: clonePairs(g.Pairs), Position: g.Position}
}

func cloneSlot(s *Slot) *Slot {
	if s == nil {
		return nil
	}
	slot := *s
	return &slot
}

// SlotList is a list of ancestor bindings that the parser shares between the
// nodes it carries them up through.
type SlotList struct {
	Slots []*Slot
}

func cloneSlots(slots *SlotList) *SlotList {
	if slots == nil {
		return nil
	}
	out := &SlotList{Slots: make([]*Slot, len(slots.Slots))}
	for i, s := range slots.Slots {
		out.Slots[i] = cloneSlot(s)
	}
	return out
}

// cloneValue returns a copy of a value as a JSON round trip makes it: a value
// with no JSON representation becomes an empty object, and undefined values are
// dropped.
func cloneValue(v Value) Value {
	switch t := v.(type) {
	case *Node:
		return cloneNode(t)
	case *Array:
		arr := &Array{Sequence: t.Sequence, KeepSingleton: t.KeepSingleton, TupleStream: t.TupleStream, OuterWrapper: t.OuterWrapper, Cons: t.Cons}
		for _, item := range t.Items {
			arr.Items = append(arr.Items, cloneValue(item))
		}
		return arr
	case *Object:
		obj := NewObject()
		for _, k := range t.Keys() {
			if val, ok := t.Get(k); ok {
				obj.Set(k, cloneValue(val))
			}
		}
		return obj
	case *Regex:
		// a regular expression has no JSON representation
		return NewObject()
	case *Function:
		return ""
	}
	return v
}
