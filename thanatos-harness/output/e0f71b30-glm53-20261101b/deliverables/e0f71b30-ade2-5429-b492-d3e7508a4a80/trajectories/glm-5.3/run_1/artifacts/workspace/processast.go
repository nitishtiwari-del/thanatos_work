package jsonata

// This file is the post-parse stage of the parser.  It flattens the parts of
// the parse tree that represent location paths into arrays of steps, which in
// turn may contain arrays of predicates, and binds the ancestor references that
// the % operator creates.

// tailCallOptimize wraps a function call in a thunk so that a tail-recursive
// function can be evaluated without growing the stack.
func (p *parserState) tailCallOptimize(expr *Node) *Node {
	if expr == nil {
		return nil
	}
	switch expr.Type {
	case "function":
		if !expr.has("predicate") {
			thunk := &Node{Type: "lambda", Thunk: true, Arguments: []*Node{}, Position: expr.Position}
			thunk.set("type")
			thunk.set("thunk")
			thunk.set("arguments")
			thunk.set("position")
			thunk.Body = expr
			thunk.set("body")
			return thunk
		}
	case "condition":
		expr.Then = p.tailCallOptimize(expr.Then)
		expr.Else = p.tailCallOptimize(expr.Else)
	case "block":
		if len(expr.Expressions) > 0 {
			expr.Expressions[len(expr.Expressions)-1] = p.tailCallOptimize(expr.Expressions[len(expr.Expressions)-1])
		}
	}
	return expr
}

// seekParent walks a node looking for the step that binds a % ancestor slot.
func (p *parserState) seekParent(node *Node, slot *Slot) (*Slot, *Error) {
	switch node.Type {
	case "name", "wildcard":
		slot.Level--
		if slot.Level == 0 {
			if node.Ancestor == nil {
				node.Ancestor = slot
				node.set("ancestor")
			} else {
				// reuse the existing label
				p.ancestry[slot.Index].Slot.Label = node.Ancestor.Label
				node.Ancestor = slot
				node.set("ancestor")
			}
			node.Tuple = true
			node.set("tuple")
		}
	case "parent":
		slot.Level++
	case "block":
		// look in the last expression in the block
		if len(node.Expressions) > 0 {
			node.Tuple = true
			node.set("tuple")
			return p.seekParent(node.Expressions[len(node.Expressions)-1], slot)
		}
	case "path":
		// the last step in the path
		node.Tuple = true
		node.set("tuple")
		index := len(node.Steps) - 1
		var err *Error
		slot, err = p.seekParent(node.Steps[index], slot)
		if err != nil {
			return nil, err
		}
		index--
		for slot.Level > 0 && index >= 0 {
			slot, err = p.seekParent(node.Steps[index], slot)
			if err != nil {
				return nil, err
			}
			index--
		}
	default:
		// error - can't derive ancestor
		err := newError("S0217").withToken(node.Type)
		if node.has("position") {
			err.withPosition(node.Position)
		}
		return nil, err
	}
	return slot, nil
}

// pushAncestry collects the ancestor slots that a value is still seeking into
// the node that contains it.
func pushAncestry(result *Node, value *Node) {
	if value.has("seekingParent") || value.Type == "parent" {
		var slots []*Slot
		if value.has("seekingParent") {
			slots = append([]*Slot{}, value.SeekingParent...)
		} else {
			slots = []*Slot{}
		}
		if value.Type == "parent" {
			slots = append(slots, value.Slot)
		}
		if !result.has("seekingParent") {
			result.SeekingParent = slots
			result.set("seekingParent")
		} else {
			result.SeekingParent = append(result.SeekingParent, slots...)
		}
	}
}

// resolveAncestry binds the ancestor slots sought by a path's last step to the
// preceding steps of the path.
func (p *parserState) resolveAncestry(path *Node) *Error {
	index := len(path.Steps) - 1
	laststep := path.Steps[index]
	var slots []*Slot
	if laststep.has("seekingParent") {
		slots = append([]*Slot{}, laststep.SeekingParent...)
	}
	if laststep.Type == "parent" {
		slots = append(slots, laststep.Slot)
	}
	for _, slot := range slots {
		index = len(path.Steps) - 2
		for slot.Level > 0 {
			if index < 0 {
				if !path.has("seekingParent") {
					path.SeekingParent = []*Slot{slot}
					path.set("seekingParent")
				} else {
					path.SeekingParent = append(path.SeekingParent, slot)
				}
				break
			}
			// try the previous step
			step := path.Steps[index]
			index--
			// multiple contiguous steps that bind the focus should be skipped
			for index >= 0 && step.has("focus") && path.Steps[index].has("focus") {
				step = path.Steps[index]
				index--
			}
			var err *Error
			slot, err = p.seekParent(step, slot)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// processAST converts a parsed expression into the form the evaluator works
// with, adding as much semantic value as possible to simplify the evaluator.
func (p *parserState) processAST(expr *Node) (*Node, *Error) {
	if expr == nil {
		return nil, nil
	}
	var result *Node
	switch expr.Type {
	case "binary":
		var err *Error
		result, err = p.processBinary(expr)
		if err != nil {
			return nil, err
		}
	case "unary":
		result = &Node{Type: expr.Type, Value: expr.Value, Position: expr.Position}
		result.set("type")
		result.set("value")
		result.set("position")
		var err *Error
		switch value, _ := expr.Value.(string); value {
		case "[":
			// array constructor - process each item
			for _, item := range expr.Expressions {
				var itemNode *Node
				itemNode, err = p.processAST(item)
				if err != nil {
					return nil, err
				}
				pushAncestry(result, itemNode)
				result.Expressions = append(result.Expressions, itemNode)
			}
			result.set("expressions")
		case "{":
			// object constructor - process each pair
			for _, pair := range expr.Pairs {
				var key, itemValue *Node
				key, err = p.processAST(pair[0])
				if err != nil {
					return nil, err
				}
				pushAncestry(result, key)
				itemValue, err = p.processAST(pair[1])
				if err != nil {
					return nil, err
				}
				pushAncestry(result, itemValue)
				result.Pairs = append(result.Pairs, [2]*Node{key, itemValue})
			}
			result.pairsField = "lhs"
			result.set("lhs")
		default:
			// all other unary expressions - just process the expression
			var operand *Node
			operand, err = p.processAST(expr.ExpressionNode)
			if err != nil {
				return nil, err
			}
			result.ExpressionNode = operand
			result.set("expression")
			// a unary minus applied to a number is pre-processed
			if value == "-" && operand.Type == "number" {
				result = operand
				result.Value = -(result.Value.(float64))
			} else {
				pushAncestry(result, operand)
			}
		}
	case "function", "partial":
		result = &Node{Type: expr.Type, Value: expr.Value, Position: expr.Position}
		result.set("type")
		result.set("value")
		result.set("position")
		for _, arg := range expr.Arguments {
			argAST, err := p.processAST(arg)
			if err != nil {
				return nil, err
			}
			pushAncestry(result, argAST)
			result.Arguments = append(result.Arguments, argAST)
		}
		result.set("arguments")
		procedure, err := p.processAST(expr.Procedure)
		if err != nil {
			return nil, err
		}
		result.Procedure = procedure
		result.set("procedure")
	case "lambda":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.set("type")
		result.Arguments = expr.Arguments
		result.set("arguments")
		if expr.Signature != nil {
			result.Signature = expr.Signature
			result.set("signature")
		}
		result.set("position")
		body, err := p.processAST(expr.Body)
		if err != nil {
			return nil, err
		}
		result.Body = p.tailCallOptimize(body)
		result.set("body")
	case "condition":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.set("type")
		result.set("position")
		condition, err := p.processAST(expr.Condition)
		if err != nil {
			return nil, err
		}
		result.Condition = condition
		result.set("condition")
		pushAncestry(result, condition)
		then, err := p.processAST(expr.Then)
		if err != nil {
			return nil, err
		}
		result.Then = then
		result.set("then")
		pushAncestry(result, then)
		if expr.has("else") {
			els, err := p.processAST(expr.Else)
			if err != nil {
				return nil, err
			}
			result.Else = els
			result.set("else")
			pushAncestry(result, els)
		}
	case "transform":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.set("type")
		result.set("position")
		pattern, err := p.processAST(expr.Pattern)
		if err != nil {
			return nil, err
		}
		result.Pattern = pattern
		result.set("pattern")
		update, err := p.processAST(expr.Update)
		if err != nil {
			return nil, err
		}
		result.Update = update
		result.set("update")
		if expr.has("delete") {
			del, err := p.processAST(expr.Delete)
			if err != nil {
				return nil, err
			}
			result.Delete = del
			result.set("delete")
		}
	case "block":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.set("type")
		result.set("position")
		for _, item := range expr.Expressions {
			part, err := p.processAST(item)
			if err != nil {
				return nil, err
			}
			pushAncestry(result, part)
			if part.Consarray || (part.Type == "path" && len(part.Steps) > 0 && part.Steps[0].Consarray) {
				result.Consarray = true
			}
			result.Expressions = append(result.Expressions, part)
		}
		result.set("expressions")
		if result.Consarray {
			result.set("consarray")
		}
	case "name":
		result = &Node{Type: "path"}
		result.set("type")
		result.Steps = append(result.Steps, expr)
		result.set("steps")
		if expr.KeepArray {
			result.KeepSingletonArray = true
			result.set("keepSingletonArray")
		}
	case "parent":
		slot := &Slot{
			Label: "!" + numToString(float64(p.ancestorLabel)),
			Level: 1,
			Index: p.ancestorIndex,
		}
		p.ancestorLabel++
		p.ancestorIndex++
		result = &Node{Type: "parent", Slot: slot}
		result.set("type")
		result.set("slot")
		p.ancestry = append(p.ancestry, result)
	case "string", "number", "value", "wildcard", "descendant", "variable", "regex":
		result = expr
	case "operator":
		// the tokens 'and', 'or' and 'in' might have been used as a name
		// rather than an operator
		switch value, _ := expr.Value.(string); value {
		case "and", "or", "in":
			expr.Type = "name"
			return p.processAST(expr)
		case "?":
			// partial application
			result = expr
		default:
			return nil, newError("S0201").withPosition(expr.Position).withToken(expr.Value)
		}
	case "error":
		result = expr
		if expr.LHS != nil {
			return p.processAST(expr.LHS)
		}
	default:
		code := "S0206"
		if expr.ID == "(end)" {
			code = "S0207"
		}
		err := newError(code)
		if expr.has("position") {
			err.withPosition(expr.Position)
		}
		err.withToken(expr.Value)
		if p.recover {
			p.errors = append(p.errors, err)
			errorNode := &Node{Type: "error", Error: err}
			errorNode.set("type")
			errorNode.set("error")
			return errorNode, nil
		}
		return nil, err
	}
	if expr.KeepArray && result != nil {
		result.KeepArray = true
		result.set("keepArray")
	}
	return result, nil
}

// processBinary handles the binary operators, which include the location path
// forms as well as the ordinary arithmetic and Boolean operators.
func (p *parserState) processBinary(expr *Node) (*Node, *Error) {
	switch value, _ := expr.Value.(string); value {
	case ".":
		lstep, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		var result *Node
		if lstep.Type == "path" {
			result = lstep
		} else {
			result = &Node{Type: "path"}
			result.set("type")
			result.Steps = append(result.Steps, lstep)
			result.set("steps")
		}
		if lstep.Type == "parent" {
			result.SeekingParent = []*Slot{lstep.Slot}
			result.set("seekingParent")
		}
		rest, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		if rest.Type == "path" {
			result.Steps = append(result.Steps, rest.Steps...)
		} else {
			if rest.has("predicate") {
				rest.Stages = rest.Predicate
				rest.set("stages")
				rest.Predicate = nil
				rest.unset("predicate")
			}
			result.Steps = append(result.Steps, rest)
		}
		// any steps within a path that are string literals become 'name'
		// steps; steps that are numbers or true/false/null are not allowed
		for _, step := range result.Steps {
			switch step.Type {
			case "number", "value":
				stepErr := newError("S0213").withPosition(step.Position)
				if step.has("value") {
					stepErr.withValue(step.Value)
				}
				return nil, stepErr
			case "string":
				step.Type = "name"
			}
		}
		// any step that signals keeping a singleton array flags the path
		for _, step := range result.Steps {
			if step.KeepArray {
				result.KeepSingletonArray = true
				result.set("keepSingletonArray")
				break
			}
		}
		// an array constructor as the first or last step needs special
		// handling so that it does not flatten
		if len(result.Steps) > 0 {
			if first := result.Steps[0]; first.Type == "unary" && first.Value == "[" {
				first.Consarray = true
				first.set("consarray")
			}
			if last := result.Steps[len(result.Steps)-1]; last.Type == "unary" && last.Value == "[" {
				last.Consarray = true
				last.set("consarray")
			}
		}
		if err := p.resolveAncestry(result); err != nil {
			return nil, err
		}
		return result, nil
	case "[":
		// predicated step: the LHS is a step or a predicated step, the RHS is
		// the predicate expression
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		kind := "predicate"
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
			kind = "stages"
		}
		if step.has("group") {
			return nil, newError("S0209").withPosition(expr.Position)
		}
		var stages *[]Stage
		if kind == "predicate" {
			if !step.has("predicate") {
				step.Predicate = []Stage{}
				step.set("predicate")
			}
			stages = &step.Predicate
		} else {
			if !step.has("stages") {
				step.Stages = []Stage{}
				step.set("stages")
			}
			stages = &step.Stages
		}
		predicate, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		if predicate.has("seekingParent") {
			for _, slot := range predicate.SeekingParent {
				if slot.Level == 1 {
					if _, err := p.seekParent(step, slot); err != nil {
						return nil, err
					}
				} else {
					slot.Level--
				}
			}
			pushAncestry(step, predicate)
		}
		*stages = append(*stages, Stage{Type: "filter", Expr: predicate, Position: expr.Position})
		return result, nil
	case "{":
		// group-by
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		if result.has("group") {
			return nil, newError("S0210").withPosition(expr.Position)
		}
		group := &GroupDef{Position: expr.Position}
		for _, pair := range expr.Pairs {
			key, err := p.processAST(pair[0])
			if err != nil {
				return nil, err
			}
			itemValue, err := p.processAST(pair[1])
			if err != nil {
				return nil, err
			}
			group.LHS = append(group.LHS, [2]*Node{key, itemValue})
		}
		result.Group = group
		result.set("group")
		return result, nil
	case "^":
		// order-by: the LHS is the array to be ordered, the RHS defines the
		// terms
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		if result.Type != "path" {
			inner := &Node{Type: "path"}
			inner.set("type")
			inner.Steps = append(inner.Steps, result)
			inner.set("steps")
			result = inner
		}
		sortStep := &Node{Type: "sort", Position: expr.Position}
		sortStep.set("type")
		sortStep.set("position")
		for _, term := range expr.Terms {
			expression, err := p.processAST(term.Expression)
			if err != nil {
				return nil, err
			}
			pushAncestry(sortStep, expression)
			sortStep.Terms = append(sortStep.Terms, SortTerm{Descending: term.Descending, Expression: expression})
		}
		sortStep.set("terms")
		result.Steps = append(result.Steps, sortStep)
		result.set("steps")
		if err := p.resolveAncestry(result); err != nil {
			return nil, err
		}
		return result, nil
	case ":=":
		// variable binding
		result := &Node{Type: "bind", Value: expr.Value, Position: expr.Position}
		result.set("type")
		result.set("value")
		result.set("position")
		lhs, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		result.LHS = lhs
		result.set("lhs")
		rhs, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		result.RHS = rhs
		result.set("rhs")
		pushAncestry(result, rhs)
		return result, nil
	case "@":
		// focus variable bind
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
		}
		// an error is thrown if there are any predicates defined at this
		// point; at this point the only type of stages can be predicates
		if step.has("stages") || step.has("predicate") {
			return nil, newError("S0215").withPosition(expr.Position)
		}
		// also thrown if this is applied after an 'order-by' clause
		if step.Type == "sort" {
			return nil, newError("S0216").withPosition(expr.Position)
		}
		if expr.KeepArray {
			step.KeepArray = true
			step.set("keepArray")
		}
		step.Focus = stringValue(expr.RHS.Value)
		step.set("focus")
		step.Tuple = true
		step.set("tuple")
		return result, nil
	case "#":
		// index (position) variable bind
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
		} else {
			inner := &Node{Type: "path"}
			inner.set("type")
			inner.Steps = append(inner.Steps, result)
			inner.set("steps")
			result = inner
			if step.has("predicate") {
				step.Stages = step.Predicate
				step.set("stages")
				step.Predicate = nil
				step.unset("predicate")
			}
		}
		index := stringValue(expr.RHS.Value)
		if !step.has("stages") {
			step.Index = index
			step.set("index")
		} else {
			step.Stages = append(step.Stages, Stage{Type: "index", Value: index, Position: expr.Position})
		}
		step.Tuple = true
		step.set("tuple")
		return result, nil
	case "~>":
		// function application
		result := &Node{Type: "apply", Value: expr.Value, Position: expr.Position}
		result.set("type")
		result.set("value")
		result.set("position")
		lhs, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		result.LHS = lhs
		result.set("lhs")
		rhs, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		result.RHS = rhs
		result.set("rhs")
		if (lhs != nil && lhs.KeepArray) || (rhs != nil && rhs.KeepArray) {
			result.KeepArray = true
			result.set("keepArray")
		}
		return result, nil
	default:
		result := &Node{Type: expr.Type, Value: expr.Value, Position: expr.Position}
		result.set("type")
		result.set("value")
		result.set("position")
		lhs, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		result.LHS = lhs
		result.set("lhs")
		pushAncestry(result, lhs)
		rhs, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		result.RHS = rhs
		result.set("rhs")
		pushAncestry(result, rhs)
		return result, nil
	}
}

// stringValue renders a value as a string where a variable name is expected.
func stringValue(v Value) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
