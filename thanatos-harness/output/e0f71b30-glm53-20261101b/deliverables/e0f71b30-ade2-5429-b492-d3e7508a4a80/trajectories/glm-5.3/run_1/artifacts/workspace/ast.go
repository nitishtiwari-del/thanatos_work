package jsonata

// Node is a node of the JSONata syntax tree.
//
// The reference implementation stores nodes as plain JavaScript objects whose
// properties are written out in the order they were added; nodes therefore
// record that order so that the printed form of the tree is identical.
type Node struct {
	// order records the node's fields in the order they were first set.
	order []string

	// ID is the symbol identity of the node.  It is inherited (and therefore
	// never printed) in the reference implementation.
	ID string
	// lbp is the left binding power of the node's symbol.
	lbp int

	// The node's fields.
	Type        string
	Value       Value
	Position    int
	LHS         *Node
	RHS         *Node
	Expressions []*Node
	Steps       []*Node
	Arguments   []*Node
	Procedure   *Node
	Body        *Node
	// NativeBody is set when a lambda wraps a native function, which the
	// reference implementation does when partially applying one.
	NativeBody *Func
	Signature  *Signature
	Thunk      bool
	Predicate  []Stage
	Stages     []Stage
	Ancestor   *Slot
	Tuple      bool
	Focus      string
	Index      string
	Group      *GroupDef
	Consarray  bool
	KeepArray  bool
	// KeepSingletonArray marks a path whose singleton sequences are kept.
	KeepSingletonArray bool
	SeekingParent      []*Slot
	Slot               *Slot
	Pattern            *Node
	Update             *Node
	Delete             *Node
	Condition          *Node
	Then               *Node
	Else               *Node
	// ExpressionNode is the operand of a unary operator.
	ExpressionNode *Node
	// Error holds the error recorded by an error node.
	Error *Error
	// Remaining holds the tokens left after an error node.
	Remaining []Token
	// Pairs holds the name/value expression pairs of an object constructor.
	Pairs [][2]*Node
	// Terms holds the order-by terms of a sort step.
	Terms []SortTerm
	// pairsField is the field name ("lhs" or "rhs") under which Pairs prints.
	pairsField string
	// rawError marks a node that stands for an error object itself, which the
	// reference implementation produces in recovery mode.
	rawError bool
}

// Stage is a filter or index stage of a path step.
type Stage struct {
	Type     string // "filter" or "index"
	Expr     *Node  // the filter's predicate
	Value    string // the index's variable name
	Position int
}

// GroupDef is the grouping specification of a step.
type GroupDef struct {
	LHS      [][2]*Node
	Position int
}

// SortTerm is one term of an order-by clause.
type SortTerm struct {
	Descending bool
	Expression *Node
}

// Slot identifies the ancestor binding of a % operator.
type Slot struct {
	Label string
	Level int
	Index int
}

// set records that a field is present on the node.
func (n *Node) set(field string) {
	for _, f := range n.order {
		if f == field {
			return
		}
	}
	n.order = append(n.order, field)
}

// unset removes a field from the node.
func (n *Node) unset(field string) {
	for i, f := range n.order {
		if f == field {
			n.order = append(n.order[:i], n.order[i+1:]...)
			return
		}
	}
}

// has reports whether the node has a field.
func (n *Node) has(field string) bool {
	for _, f := range n.order {
		if f == field {
			return true
		}
	}
	return false
}

// Get returns the value of a field of the node by name, or nil if the field is
// absent or undefined.
func (n *Node) Get(field string) Value {
	switch field {
	case "type":
		return n.Type
	case "value":
		return n.Value
	case "position":
		return float64(n.Position)
	case "lhs":
		if n.pairsField == "lhs" {
			return pairsValue(n.Pairs)
		}
		if n.LHS == nil {
			return nil
		}
		return nodeValue(n.LHS)
	case "rhs":
		if n.pairsField == "rhs" {
			return pairsValue(n.Pairs)
		}
		if n.RHS == nil {
			return nil
		}
		return nodeValue(n.RHS)
	case "expressions":
		return nodesValue(n.Expressions)
	case "steps":
		return nodesValue(n.Steps)
	case "arguments":
		return nodesValue(n.Arguments)
	case "procedure":
		if n.Procedure == nil {
			return nil
		}
		return nodeValue(n.Procedure)
	case "body":
		if n.Body == nil {
			return nil
		}
		return nodeValue(n.Body)
	case "signature":
		if n.Signature == nil {
			return nil
		}
		return n.Signature.Definition
	case "thunk":
		return n.Thunk
	case "predicate":
		return stagesValue(n.Predicate)
	case "stages":
		return stagesValue(n.Stages)
	case "ancestor":
		if n.Ancestor == nil {
			return nil
		}
		return slotValue(n.Ancestor)
	case "tuple":
		return n.Tuple
	case "focus":
		return n.Focus
	case "index":
		return n.Index
	case "group":
		if n.Group == nil {
			return nil
		}
		return groupValue(n.Group)
	case "consarray":
		return n.Consarray
	case "keepArray":
		return n.KeepArray
	case "keepSingletonArray":
		return n.KeepSingletonArray
	case "seekingParent":
		return slotsValue(n.SeekingParent)
	case "slot":
		if n.Slot == nil {
			return nil
		}
		return slotValue(n.Slot)
	case "pattern":
		return nodeOrNil(n.Pattern)
	case "update":
		return nodeOrNil(n.Update)
	case "delete":
		return nodeOrNil(n.Delete)
	case "condition":
		return nodeOrNil(n.Condition)
	case "then":
		return nodeOrNil(n.Then)
	case "else":
		return nodeOrNil(n.Else)
	case "expression":
		return nodeOrNil(n.ExpressionNode)
	case "error":
		if n.Error == nil {
			return nil
		}
		return errorObject(n.Error)
	case "remaining":
		return tokensValue(n.Remaining)
	}
	return nil
}

// nodeValue converts a node into the object form in which the syntax tree is
// printed.  Fields that hold the undefined value are omitted, exactly as
// JSON.stringify omits them.
func nodeValue(n *Node) Value {
	if n.rawError {
		return errorObject(n.Error)
	}
	obj := NewObject()
	for _, field := range n.order {
		v := n.Get(field)
		if v == nil {
			continue
		}
		obj.Set(field, v)
	}
	return obj
}

// errorObject converts an error into the object the reference implementation
// attaches to nodes and reports in recovery mode.
func errorObject(err *Error) Value {
	obj := NewObject()
	for _, field := range err.order {
		v := errFieldValue(err, field)
		if v == nil {
			continue
		}
		obj.Set(field, v)
	}
	return obj
}

// errFieldValue returns the printed value of one field of an error object.
func errFieldValue(err *Error, field string) Value {
	switch field {
	case "code":
		return err.Code
	case "position":
		if err.Position == nil {
			return nil
		}
		return float64(*err.Position)
	case "token":
		if !err.Token.Present {
			return nil
		}
		return err.Token.Value
	case "value":
		if !err.Value.Present {
			return nil
		}
		return err.Value.Value
	case "value2":
		if !err.Value2.Present {
			return nil
		}
		return err.Value2.Value
	case "index":
		if err.Index == nil {
			return nil
		}
		return float64(*err.Index)
	case "type":
		return err.Type
	case "message":
		return err.Message
	case "exp":
		if !err.Exp.Present {
			return nil
		}
		return err.Exp.Value
	case "functionName":
		return err.FunctionName
	case "remaining":
		return tokensValue(err.Remaining)
	case "error":
		if inner, ok := err.Inner.(*Error); ok {
			return errorObject(inner)
		}
		return nil
	case "offset":
		return float64(err.offset)
	}
	return nil
}

func nodeOrNil(n *Node) Value {
	if n == nil {
		return nil
	}
	return nodeValue(n)
}

func nodesValue(nodes []*Node) Value {
	seq := &Sequence{}
	for _, n := range nodes {
		seq.Push(nodeValue(n))
	}
	return seq
}

func stagesValue(stages []Stage) Value {
	seq := &Sequence{}
	for _, s := range stages {
		obj := NewObject()
		obj.Set("type", s.Type)
		if s.Type == "filter" {
			obj.Set("expr", nodeValue(s.Expr))
		} else {
			obj.Set("value", s.Value)
		}
		obj.Set("position", float64(s.Position))
		seq.Push(obj)
	}
	return seq
}

func pairsValue(pairs [][2]*Node) Value {
	seq := &Sequence{}
	for _, pair := range pairs {
		item := &Sequence{}
		item.Push(nodeValue(pair[0]))
		item.Push(nodeValue(pair[1]))
		seq.Push(item)
	}
	return seq
}

func groupValue(g *GroupDef) Value {
	obj := NewObject()
	obj.Set("lhs", pairsValue(g.LHS))
	obj.Set("position", float64(g.Position))
	return obj
}

func slotValue(s *Slot) Value {
	obj := NewObject()
	obj.Set("label", s.Label)
	obj.Set("level", float64(s.Level))
	obj.Set("index", float64(s.Index))
	return obj
}

func slotsValue(slots []*Slot) Value {
	seq := &Sequence{}
	for _, s := range slots {
		seq.Push(slotValue(s))
	}
	return seq
}

func tokensValue(tokens []Token) Value {
	seq := &Sequence{}
	for _, t := range tokens {
		obj := NewObject()
		obj.Set("type", t.Type)
		obj.Set("value", t.Value)
		obj.Set("position", float64(t.Position))
		seq.Push(obj)
	}
	return seq
}

// cloneNode deep copies a node.  The reference implementation uses
// JSON.parse(JSON.stringify(node)) for the same purpose.
func cloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := &Node{}
	c.order = append([]string(nil), n.order...)
	c.ID = n.ID
	c.lbp = n.lbp
	c.Type = n.Type
	c.Value = n.Value
	c.Position = n.Position
	c.LHS = cloneNode(n.LHS)
	c.RHS = cloneNode(n.RHS)
	c.Expressions = cloneNodes(n.Expressions)
	c.Steps = cloneNodes(n.Steps)
	c.Arguments = cloneNodes(n.Arguments)
	c.Procedure = cloneNode(n.Procedure)
	c.Body = cloneNode(n.Body)
	c.NativeBody = n.NativeBody
	c.Signature = n.Signature
	c.Thunk = n.Thunk
	c.Predicate = cloneStages(n.Predicate)
	c.Stages = cloneStages(n.Stages)
	c.Ancestor = cloneSlot(n.Ancestor)
	c.Tuple = n.Tuple
	c.Focus = n.Focus
	c.Index = n.Index
	if n.Group != nil {
		c.Group = &GroupDef{LHS: clonePairs(n.Group.LHS), Position: n.Group.Position}
	}
	c.Consarray = n.Consarray
	c.KeepArray = n.KeepArray
	c.KeepSingletonArray = n.KeepSingletonArray
	c.SeekingParent = cloneSlots(n.SeekingParent)
	c.Slot = cloneSlot(n.Slot)
	c.Pattern = cloneNode(n.Pattern)
	c.Update = cloneNode(n.Update)
	c.Delete = cloneNode(n.Delete)
	c.Condition = cloneNode(n.Condition)
	c.Then = cloneNode(n.Then)
	c.Else = cloneNode(n.Else)
	c.ExpressionNode = cloneNode(n.ExpressionNode)
	c.Error = n.Error
	c.Remaining = n.Remaining
	c.Pairs = clonePairs(n.Pairs)
	if n.Terms != nil {
		c.Terms = make([]SortTerm, len(n.Terms))
		for i, t := range n.Terms {
			c.Terms[i] = SortTerm{Descending: t.Descending, Expression: cloneNode(t.Expression)}
		}
	}
	c.pairsField = n.pairsField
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

func cloneStages(stages []Stage) []Stage {
	if stages == nil {
		return nil
	}
	out := make([]Stage, len(stages))
	for i, s := range stages {
		out[i] = Stage{Type: s.Type, Expr: cloneNode(s.Expr), Value: s.Value, Position: s.Position}
	}
	return out
}

func clonePairs(pairs [][2]*Node) [][2]*Node {
	if pairs == nil {
		return nil
	}
	out := make([][2]*Node, len(pairs))
	for i, p := range pairs {
		out[i] = [2]*Node{cloneNode(p[0]), cloneNode(p[1])}
	}
	return out
}

func cloneSlots(slots []*Slot) []*Slot {
	if slots == nil {
		return nil
	}
	out := make([]*Slot, len(slots))
	for i, s := range slots {
		out[i] = &Slot{Label: s.Label, Level: s.Level, Index: s.Index}
	}
	return out
}

func cloneSlot(s *Slot) *Slot {
	if s == nil {
		return nil
	}
	return &Slot{Label: s.Label, Level: s.Level, Index: s.Index}
}
