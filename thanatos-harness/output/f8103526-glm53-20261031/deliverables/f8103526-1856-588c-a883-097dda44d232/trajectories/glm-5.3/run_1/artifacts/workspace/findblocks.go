package nunjucks

// findAllBlocks returns every block in the tree, in the order the original's
// findAll collects them. The walk follows the declared fields of each node,
// which is what the original does, so blocks nested where a field is not
// declared are skipped exactly as they are there.
func findAllBlocks(node Node) []*Block {
	var out []*Block
	walkBlocks(node, &out)
	return out
}

// walkBlocks collects the blocks of a subtree.
func walkBlocks(node Node, out *[]*Block) {
	switch t := node.(type) {
	case *Block:
		*out = append(*out, t)
		walkBlocks(t.Name, out)
		walkList(t.Body, out)
	case *NodeList:
		walkList(t, out)
	case *Root:
		walkList(&t.NodeList, out)
	case *Group:
		walkList(&t.NodeList, out)
	case *ArrayNode:
		walkList(&t.NodeList, out)
	case *Dict:
		walkList(&t.NodeList, out)
	case *KeywordArgs:
		walkList(&t.NodeList, out)
	case *Output:
		walkList(&t.NodeList, out)
	case *Capture:
		walkList(t.Body, out)
	case *If:
		walkBlocks(t.Cond, out)
		walkList(t.Body, out)
		if t.Else != nil {
			walkList(t.Else, out)
		}
	case *For:
		walkBlocks(t.Name, out)
		walkBlocks(t.Arr, out)
		walkList(t.Body, out)
		if t.Else != nil {
			walkList(t.Else, out)
		}
	case *Macro:
		walkBlocks(t.Name, out)
		walkList(t.Args, out)
		walkList(t.Body, out)
	case *Caller:
		walkBlocks(t.Name, out)
		walkList(t.Args, out)
		walkList(t.Body, out)
	case *Import:
		walkBlocks(t.Template, out)
		walkBlocks(t.Target, out)
	case *FromImport:
		walkBlocks(t.Template, out)
		walkList(t.Names, out)
	case *FunCall:
		walkBlocks(t.Name, out)
		walkList(t.Args, out)
	case *Filter:
		walkBlocks(t.Name, out)
		walkList(t.Args, out)
	case *LookupVal:
		walkBlocks(t.Target, out)
		walkBlocks(t.Val, out)
	case *InlineIf:
		walkBlocks(t.Cond, out)
		walkBlocks(t.Body, out)
		if t.Else != nil {
			walkBlocks(t.Else, out)
		}
	case *In:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Is:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Or:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *And:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Not:
		walkBlocks(t.Target, out)
	case *Add:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Sub:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Mul:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Div:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Mod:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *FloorDiv:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Pow:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Concat:
		walkBlocks(t.Left, out)
		walkBlocks(t.Right, out)
	case *Neg:
		walkBlocks(t.Target, out)
	case *PosOp:
		walkBlocks(t.Target, out)
	case *Compare:
		walkBlocks(t.Expr, out)
		for _, op := range t.Ops {
			walkBlocks(op.Expr, out)
		}
	case *Pair:
		walkBlocks(t.Key, out)
		walkBlocks(t.Value, out)
	case *Set:
		// The set node declares no body field, so the original's findAll never
		// looks inside the captured body.
		for _, target := range t.Targets {
			walkBlocks(target, out)
		}
		if t.Value != nil {
			walkBlocks(t.Value, out)
		}
	case *Switch:
		walkBlocks(t.Expr, out)
		for _, c := range t.Cases {
			walkBlocks(c.Cond, out)
			walkList(c.Body, out)
		}
		if t.Default != nil {
			walkList(t.Default, out)
		}
	case *Slice:
		walkBlocks(t.Start, out)
		walkBlocks(t.Stop, out)
		walkBlocks(t.Step, out)
	case *Extends:
		walkBlocks(t.Template, out)
	case *Include:
		walkBlocks(t.Template, out)
	case *Super:
		walkBlocks(t.BlockName, out)
		walkBlocks(t.Symbol, out)
	}
}

// walkList collects the blocks inside the children of a node list.
func walkList(list *NodeList, out *[]*Block) {
	if list == nil {
		return
	}
	for _, child := range list.Children {
		walkBlocks(child, out)
	}
}
