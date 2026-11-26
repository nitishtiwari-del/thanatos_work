package nunjucks

// liftSuper walks the tree and moves every super() call of a block into a
// hoisted Super node at the start of the block body, which is how the
// original makes super work in its generated code.
func liftSuper(node Node) {
	if block, ok := node.(*Block); ok {
		symbol := gensym()
		hasSuper := false
		block.Body.Children = replaceSuperCalls(block.Body.Children, symbol, &hasSuper)
		if hasSuper {
			block.Body.Children = append([]Node{&Super{
				nodeBase:  nodeBase{Pos{0, 0}},
				BlockName: block.Name,
				Symbol:    &Symbol{nodeBase: nodeBase{Pos{0, 0}}, Value: symbol},
			}}, block.Body.Children...)
		}
	}
	switch t := node.(type) {
	case *Root:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *NodeList:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *Group:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *ArrayNode:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *Dict:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *KeywordArgs:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *Output:
		for _, child := range t.Children {
			liftSuper(child)
		}
	case *If:
		liftSuper(t.Cond)
		for _, child := range t.Body.Children {
			liftSuper(child)
		}
		if t.Else != nil {
			for _, child := range t.Else.Children {
				liftSuper(child)
			}
		}
	case *For:
		liftSuper(t.Arr)
		for _, child := range t.Body.Children {
			liftSuper(child)
		}
		if t.Else != nil {
			for _, child := range t.Else.Children {
				liftSuper(child)
			}
		}
	case *Macro:
		for _, child := range t.Args.Children {
			liftSuper(child)
		}
		for _, child := range t.Body.Children {
			liftSuper(child)
		}
	case *Caller:
		for _, child := range t.Args.Children {
			liftSuper(child)
		}
		for _, child := range t.Body.Children {
			liftSuper(child)
		}
	case *Import:
		liftSuper(t.Template)
		liftSuper(t.Target)
	case *FromImport:
		liftSuper(t.Template)
		for _, child := range t.Names.Children {
			liftSuper(child)
		}
	case *FunCall:
		liftSuper(t.Name)
		for _, child := range t.Args.Children {
			liftSuper(child)
		}
	case *Filter:
		liftSuper(t.Name)
		for _, child := range t.Args.Children {
			liftSuper(child)
		}
	case *LookupVal:
		liftSuper(t.Target)
		liftSuper(t.Val)
	case *InlineIf:
		liftSuper(t.Cond)
		liftSuper(t.Body)
		if t.Else != nil {
			liftSuper(t.Else)
		}
	case *In:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Is:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Or:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *And:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Not:
		liftSuper(t.Target)
	case *Add:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Sub:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Mul:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Div:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Mod:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *FloorDiv:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Pow:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Concat:
		liftSuper(t.Left)
		liftSuper(t.Right)
	case *Neg:
		liftSuper(t.Target)
	case *PosOp:
		liftSuper(t.Target)
	case *Compare:
		liftSuper(t.Expr)
		for _, op := range t.Ops {
			liftSuper(op.Expr)
		}
	case *Set:
		for _, target := range t.Targets {
			liftSuper(target)
		}
		if t.Value != nil {
			liftSuper(t.Value)
		}
		if t.Body != nil {
			for _, child := range t.Body.Children {
				liftSuper(child)
			}
		}
	case *Switch:
		liftSuper(t.Expr)
		for _, item := range t.Cases {
			liftSuper(item.Cond)
			for _, child := range item.Body.Children {
				liftSuper(child)
			}
		}
		if t.Default != nil {
			for _, child := range t.Default.Children {
				liftSuper(child)
			}
		}
	case *Block:
		// Handled at the top of the function.
	case *Extends:
		liftSuper(t.Template)
	case *Include:
		liftSuper(t.Template)
	}
}

// replaceSuperCalls replaces super() calls in a list of nodes with a symbol
// that the hoisted Super node assigns.
func replaceSuperCalls(nodes []Node, symbol string, hasSuper *bool) []Node {
	out := make([]Node, 0, len(nodes))
	for _, node := range nodes {
		out = append(out, replaceSuperCall(node, symbol, hasSuper))
	}
	return out
}

// replaceSuperCall replaces super() calls in one node.
func replaceSuperCall(node Node, symbol string, hasSuper *bool) Node {
	switch t := node.(type) {
	case *FunCall:
		if sym, ok := t.Name.(*Symbol); ok && sym.Value == "super" {
			*hasSuper = true
			return &Symbol{nodeBase: nodeBase{t.Pos}, Value: symbol}
		}
		t.Name = replaceSuperCall(t.Name, symbol, hasSuper)
		t.Args.Children = replaceSuperCalls(t.Args.Children, symbol, hasSuper)
		return t
	case *Filter:
		t.Name = replaceSuperCall(t.Name, symbol, hasSuper)
		t.Args.Children = replaceSuperCalls(t.Args.Children, symbol, hasSuper)
		return t
	case *Output:
		t.Children = replaceSuperCalls(t.Children, symbol, hasSuper)
		return t
	case *If:
		t.Cond = replaceSuperCall(t.Cond, symbol, hasSuper)
		t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		if t.Else != nil {
			t.Else.Children = replaceSuperCalls(t.Else.Children, symbol, hasSuper)
		}
		return t
	case *For:
		t.Arr = replaceSuperCall(t.Arr, symbol, hasSuper)
		t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		if t.Else != nil {
			t.Else.Children = replaceSuperCalls(t.Else.Children, symbol, hasSuper)
		}
		return t
	case *Macro:
		t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		return t
	case *Caller:
		t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		return t
	case *Capture:
		t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		return t
	case *Set:
		if t.Value != nil {
			t.Value = replaceSuperCall(t.Value, symbol, hasSuper)
		}
		if t.Body != nil {
			t.Body.Children = replaceSuperCalls(t.Body.Children, symbol, hasSuper)
		}
		return t
	case *Switch:
		for _, item := range t.Cases {
			item.Cond = replaceSuperCall(item.Cond, symbol, hasSuper)
			item.Body.Children = replaceSuperCalls(item.Body.Children, symbol, hasSuper)
		}
		if t.Default != nil {
			t.Default.Children = replaceSuperCalls(t.Default.Children, symbol, hasSuper)
		}
		return t
	case *LookupVal:
		t.Target = replaceSuperCall(t.Target, symbol, hasSuper)
		return t
	case *InlineIf:
		t.Cond = replaceSuperCall(t.Cond, symbol, hasSuper)
		t.Body = replaceSuperCall(t.Body, symbol, hasSuper)
		if t.Else != nil {
			t.Else = replaceSuperCall(t.Else, symbol, hasSuper)
		}
		return t
	case *Compare:
		t.Expr = replaceSuperCall(t.Expr, symbol, hasSuper)
		for _, op := range t.Ops {
			op.Expr = replaceSuperCall(op.Expr, symbol, hasSuper)
		}
		return t
	case *ArrayNode:
		t.Children = replaceSuperCalls(t.Children, symbol, hasSuper)
		return t
	case *Group:
		t.Children = replaceSuperCalls(t.Children, symbol, hasSuper)
		return t
	case *Dict:
		t.Children = replaceSuperCalls(t.Children, symbol, hasSuper)
		return t
	}
	return node
}

// gensymCounter generates unique names for hoisted super symbols.
var gensymCounter int

// gensym returns a fresh symbol name.
func gensym() string {
	gensymCounter++
	return "hole_" + itoa(gensymCounter)
}
