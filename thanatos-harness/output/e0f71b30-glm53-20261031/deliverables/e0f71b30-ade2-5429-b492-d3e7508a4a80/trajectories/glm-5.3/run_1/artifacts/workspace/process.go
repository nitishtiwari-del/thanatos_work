/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"errors"
	"strconv"
)

// maxDepth bounds how deeply processAST may recurse into a tree that refers to
// itself. The original implementation runs out of stack and reports the host
// runtime's own failure for such a tree.
const maxDepth = 5000

// processAST adds semantic value to the parse tree: it flattens the parts of the
// tree that represent location paths into arrays of steps, which in turn may
// contain arrays of predicates, and eliminates the nodes that hold the '.' and
// '[' operators.
func (p *parser) processAST(expr *Node) (*Node, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxDepth {
		return nil, newHostError(errors.New("the syntax tree nests too deeply"))
	}
	var result *Node
	switch expr.Type {
	case "binary":
		r, err := p.processBinary(expr)
		if err != nil {
			return nil, err
		}
		result = r
	case "unary":
		r, err := p.processUnary(expr)
		if err != nil {
			return nil, err
		}
		result = r
	case "function", "partial":
		result = &Node{Type: expr.Type, Value: expr.Value}
		result.order = append(result.order, "type", "value")
		if expr.hasMember("position") {
			result.Position = expr.Position
			result.record("position")
		}
		for _, arg := range expr.Arguments {
			argAST, err := p.processAST(arg)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(result, argAST)
			result.Arguments = append(result.Arguments, argAST)
		}
		result.record("arguments")
		procedure, err := p.processAST(expr.Procedure)
		if err != nil {
			return nil, err
		}
		result.Procedure = procedure
		result.record("procedure")
	case "lambda":
		result = &Node{Type: expr.Type, Arguments: expr.Arguments, Position: expr.Position}
		result.order = append(result.order, "type", "arguments")
		if expr.Signature != nil {
			result.Signature = expr.Signature
			result.record("signature")
		}
		result.record("position")
		body, err := p.processAST(expr.Body)
		if err != nil {
			return nil, err
		}
		result.Body = p.tailCallOptimize(body)
		result.record("body")
	case "condition":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.order = append(result.order, "type", "position")
		condition, err := p.processAST(expr.Condition)
		if err != nil {
			return nil, err
		}
		result.Condition = condition
		result.record("condition")
		p.pushAncestry(result, result.Condition)
		then, err := p.processAST(expr.Then)
		if err != nil {
			return nil, err
		}
		result.Then = then
		result.record("then")
		p.pushAncestry(result, result.Then)
		if expr.Else != nil {
			els, err := p.processAST(expr.Else)
			if err != nil {
				return nil, err
			}
			result.Else = els
			result.record("else")
			p.pushAncestry(result, result.Else)
		}
	case "transform":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.order = append(result.order, "type", "position")
		pattern, err := p.processAST(expr.Pattern)
		if err != nil {
			return nil, err
		}
		result.Pattern = pattern
		result.record("pattern")
		update, err := p.processAST(expr.Update)
		if err != nil {
			return nil, err
		}
		result.Update = update
		result.record("update")
		if expr.Delete != nil {
			del, err := p.processAST(expr.Delete)
			if err != nil {
				return nil, err
			}
			result.Delete = del
			result.record("delete")
		}
	case "block":
		result = &Node{Type: expr.Type, Position: expr.Position}
		result.order = append(result.order, "type", "position")
		var expressions []*Node
		for _, item := range expr.Expressions {
			part, err := p.processAST(item)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(result, part)
			if part.ConsArray || (part.Type == "path" && len(part.Steps) > 0 && part.Steps[0].ConsArray) {
				result.ConsArray = true
				result.record("consarray")
			}
			expressions = append(expressions, part)
		}
		result.Expressions = expressions
		result.record("expressions")
	case "name":
		result = &Node{Type: "path", Steps: []*Node{expr}}
		result.order = append(result.order, "type", "steps")
		if expr.KeepArray {
			result.KeepSingletonArray = true
			result.record("keepSingletonArray")
		}
	case "parent":
		slot := &Slot{
			Label: "!" + strconv.Itoa(p.ancestorLabel),
			Level: 1,
			Index: p.ancestorIndex,
		}
		p.ancestorLabel++
		p.ancestorIndex++
		result = &Node{Type: "parent", Slot: slot}
		result.order = append(result.order, "type", "slot")
		p.ancestry = append(p.ancestry, result)
	case "string", "number", "value", "wildcard", "descendant", "variable", "regex":
		result = expr
	case "operator":
		// the tokens 'and', 'or' and 'in' might have been used as names rather
		// than as operators
		switch value, _ := expr.Value.(string); value {
		case "and", "or", "in":
			expr.Type = "name"
			r, err := p.processAST(expr)
			if err != nil {
				return nil, err
			}
			result = r
		case "?":
			// partial application
			result = expr
		default:
			return nil, newError("S0201", "position", expr.Position, "token", expr.Value)
		}
	case "error":
		result = expr
		if expr.LHS != nil {
			r, err := p.processAST(expr.LHS)
			if err != nil {
				return nil, err
			}
			result = r
		}
	default:
		code := "S0206"
		if expr.ID == "(end)" {
			code = "S0207"
		}
		err := newError(code, "position", expr.Position, "token", expr.Value)
		if p.recover {
			p.errors = append(p.errors, err)
			return errorNode(err), nil
		}
		return nil, err
	}
	if expr.KeepArray {
		result.KeepArray = true
		result.record("keepArray")
	}
	return result, nil
}

// processBinary processes a binary operator. The '.' and '[' operators are
// flattened into paths, and the grouping and ordering operators are attached to
// the step they apply to.
func (p *parser) processBinary(expr *Node) (*Node, error) {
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
			result = &Node{Type: "path", Steps: []*Node{lstep}}
			result.order = append(result.order, "type", "steps")
		}
		if lstep.Type == "parent" {
			result.SeekingParent = &SlotList{Slots: []*Slot{lstep.Slot}}
			result.record("seekingParent")
		}
		rest, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		if rest.Type == "path" {
			result.Steps = append(result.Steps, rest.Steps...)
		} else {
			if rest.hasMember("predicate") {
				rest.Stages = rest.Predicate
				rest.record("stages")
				rest.Predicate = nil
				rest.unrecord("predicate")
			}
			result.Steps = append(result.Steps, rest)
		}
		// steps that are string literals become names; numbers and the values
		// true, false and null are not allowed as steps
		for _, step := range result.Steps {
			if step.Type == "number" || step.Type == "value" {
				return nil, newError("S0213", "position", step.Position, "value", step.Value)
			}
		}
		for _, step := range result.Steps {
			if step.Type == "string" {
				step.Type = "name"
			}
		}
		// a step that keeps a singleton array flags the path
		for _, step := range result.Steps {
			if step.KeepArray {
				result.KeepSingletonArray = true
				result.record("keepSingletonArray")
				break
			}
		}
		if len(result.Steps) > 0 {
			// an array constructor as the first or last step of a path does not
			// get flattened
			first := result.Steps[0]
			if first.Type == "unary" && first.Value == "[" {
				first.ConsArray = true
				first.record("consarray")
			}
			last := result.Steps[len(result.Steps)-1]
			if last.Type == "unary" && last.Value == "[" {
				last.ConsArray = true
				last.record("consarray")
			}
		}
		if err := p.resolveAncestry(result); err != nil {
			return nil, err
		}
		return result, nil

	case "[":
		// predicated step
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		member := "predicate"
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
			member = "stages"
		}
		if step.hasMember("group") {
			return nil, newError("S0209", "position", expr.Position)
		}
		if !step.hasMember(member) {
			switch member {
			case "stages":
				step.Stages = []*Node{}
			default:
				step.Predicate = []*Node{}
			}
			step.record(member)
		}
		predicate, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		if predicate.hasMember("seekingParent") {
			for _, slot := range predicate.SeekingParent.Slots {
				if slot.Level == 1 {
					if _, err := p.seekParent(step, slot); err != nil {
						return nil, err
					}
				} else {
					slot.Level--
				}
			}
			p.pushAncestry(step, predicate)
		}
		filter := &Node{Type: "filter", Position: expr.Position, Expr: predicate}
		filter.order = append(filter.order, "type", "expr", "position")
		switch member {
		case "stages":
			step.Stages = append(step.Stages, filter)
		default:
			step.Predicate = append(step.Predicate, filter)
		}
		return result, nil

	case "{":
		// group-by
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		if result.hasMember("group") {
			return nil, newError("S0210", "position", expr.Position)
		}
		group := &Group{Position: expr.Position}
		for _, pair := range expr.RHSPairs {
			name, err := p.processAST(pair.Name)
			if err != nil {
				return nil, err
			}
			value, err := p.processAST(pair.Value)
			if err != nil {
				return nil, err
			}
			group.Pairs = append(group.Pairs, Pair{Name: name, Value: value})
		}
		result.Group = group
		result.record("group")
		return result, nil

	case "^":
		// order-by
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		if result.Type != "path" {
			result = &Node{Type: "path", Steps: []*Node{result}}
			result.order = append(result.order, "type", "steps")
		}
		sortStep := &Node{Type: "sort", Position: expr.Position}
		sortStep.order = append(sortStep.order, "type", "position")
		for _, term := range expr.Terms {
			expression, err := p.processAST(term.Expression)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(sortStep, expression)
			sortStep.Terms = append(sortStep.Terms, Term{Descending: term.Descending, Expression: expression})
		}
		sortStep.record("terms")
		result.Steps = append(result.Steps, sortStep)
		if err := p.resolveAncestry(result); err != nil {
			return nil, err
		}
		return result, nil

	case ":=":
		result := &Node{Type: "bind", Value: expr.Value, Position: expr.Position}
		result.order = append(result.order, "type", "value", "position")
		lhs, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		result.LHS = lhs
		result.record("lhs")
		rhs, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		result.RHS = rhs
		result.record("rhs")
		p.pushAncestry(result, result.RHS)
		return result, nil

	case "@":
		// focus variable binding
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
		}
		// a context variable binding must precede any predicates
		if step.hasMember("stages") || step.hasMember("predicate") {
			return nil, newError("S0215", "position", expr.Position)
		}
		// and the order-by clause
		if step.Type == "sort" {
			return nil, newError("S0216", "position", expr.Position)
		}
		if expr.KeepArray {
			step.KeepArray = true
			step.record("keepArray")
		}
		if focus, ok := expr.RHS.Value.(string); ok {
			step.Focus = focus
			step.record("focus")
		}
		step.Tuple = true
		step.record("tuple")
		return result, nil

	case "#":
		// index variable binding
		result, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		step := result
		if result.Type == "path" {
			step = result.Steps[len(result.Steps)-1]
		} else {
			result = &Node{Type: "path", Steps: []*Node{step}}
			result.order = append(result.order, "type", "steps")
			if step.hasMember("predicate") {
				step.Stages = step.Predicate
				step.record("stages")
				step.Predicate = nil
				step.unrecord("predicate")
			}
		}
		if !step.hasMember("stages") {
			if index, ok := expr.RHS.Value.(string); ok {
				step.Index = index
				step.record("index")
			}
		} else {
			index := &Node{Type: "index", Value: expr.RHS.Value, Position: expr.Position}
			index.order = append(index.order, "type", "value", "position")
			step.Stages = append(step.Stages, index)
		}
		step.Tuple = true
		step.record("tuple")
		return result, nil

	case "~>":
		// function application
		result := &Node{Type: "apply", Value: expr.Value, Position: expr.Position}
		result.order = append(result.order, "type", "value", "position")
		lhs, err := p.processAST(expr.LHS)
		if err != nil {
			return nil, err
		}
		result.LHS = lhs
		result.record("lhs")
		rhs, err := p.processAST(expr.RHS)
		if err != nil {
			return nil, err
		}
		result.RHS = rhs
		result.record("rhs")
		if result.LHS.KeepArray || result.RHS.KeepArray {
			result.KeepArray = true
			result.record("keepArray")
		}
		return result, nil
	}
	// any other binary operator
	result := &Node{Type: expr.Type, Value: expr.Value, Position: expr.Position}
	result.order = append(result.order, "type", "value", "position")
	lhs, err := p.processAST(expr.LHS)
	if err != nil {
		return nil, err
	}
	result.LHS = lhs
	result.record("lhs")
	rhs, err := p.processAST(expr.RHS)
	if err != nil {
		return nil, err
	}
	result.RHS = rhs
	result.record("rhs")
	p.pushAncestry(result, result.LHS)
	p.pushAncestry(result, result.RHS)
	return result, nil
}

// processUnary processes a unary operator: an array constructor, an object
// constructor, or an operator with a single operand.
func (p *parser) processUnary(expr *Node) (*Node, error) {
	result := &Node{Type: expr.Type, Value: expr.Value}
	result.order = append(result.order, "type", "value")
	if expr.hasMember("position") {
		result.Position = expr.Position
		result.record("position")
	}
	switch value, _ := expr.Value.(string); value {
	case "[":
		// array constructor
		for _, item := range expr.Expressions {
			part, err := p.processAST(item)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(result, part)
			result.Expressions = append(result.Expressions, part)
		}
		result.record("expressions")
		return result, nil
	case "{":
		// object constructor
		for _, pair := range expr.LHSPairs {
			key, err := p.processAST(pair.Name)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(result, key)
			value, err := p.processAST(pair.Value)
			if err != nil {
				return nil, err
			}
			p.pushAncestry(result, value)
			result.LHSPairs = append(result.LHSPairs, Pair{Name: key, Value: value})
		}
		result.record("lhs")
		return result, nil
	}
	part, err := p.processAST(expr.Expression)
	if err != nil {
		return nil, err
	}
	result.Expression = part
	result.record("expression")
	if value, _ := expr.Value.(string); value == "-" && result.Expression.Type == "number" {
		// unary minus on a number: negate the number
		result = result.Expression
		if num, ok := result.Value.(float64); ok {
			result.Value = -num
		}
	} else {
		p.pushAncestry(result, result.Expression)
	}
	return result, nil
}

// tailCallOptimize analyses a lambda function to see whether it makes a tail
// call. If it does, the call is replaced by a thunk that the trampoline loop
// invokes during function application, so that tail recursive functions do not
// grow the stack.
func (p *parser) tailCallOptimize(expr *Node) *Node {
	switch expr.Type {
	case "function":
		if expr.hasMember("predicate") {
			return expr
		}
		thunk := &Node{Type: "lambda", Thunk: true, Arguments: []*Node{}, Position: expr.Position}
		thunk.order = append(thunk.order, "type", "thunk", "arguments", "position")
		thunk.Body = expr
		thunk.record("body")
		return thunk
	case "condition":
		expr.Then = p.tailCallOptimize(expr.Then)
		if expr.Else != nil {
			expr.Else = p.tailCallOptimize(expr.Else)
		}
	case "block":
		// only the last expression in the block can be a tail call
		if len(expr.Expressions) > 0 {
			expr.Expressions[len(expr.Expressions)-1] = p.tailCallOptimize(expr.Expressions[len(expr.Expressions)-1])
		}
	}
	return expr
}

// seekParent walks the tree to find the step that an ancestor binding refers to,
// adjusting the level of the binding as it goes.
func (p *parser) seekParent(node *Node, slot *Slot) (*Slot, error) {
	switch node.Type {
	case "name", "wildcard":
		slot.Level--
		if slot.Level == 0 {
			if node.Ancestor == nil {
				node.Ancestor = slot
				node.record("ancestor")
			} else {
				// reuse the label of the binding already on this step
				p.ancestry[slot.Index].Slot.Label = node.Ancestor.Label
				node.Ancestor = slot
			}
			node.Tuple = true
			node.record("tuple")
		}
	case "parent":
		slot.Level++
	case "block":
		// look in the last expression in the block
		if len(node.Expressions) > 0 {
			node.Tuple = true
			node.record("tuple")
			var err error
			slot, err = p.seekParent(node.Expressions[len(node.Expressions)-1], slot)
			if err != nil {
				return nil, err
			}
		}
	case "path":
		// the last step in the path, then the steps before it
		node.Tuple = true
		node.record("tuple")
		index := len(node.Steps) - 1
		var err error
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
		return nil, newError("S0217", "token", node.Type, "position", node.Position)
	}
	return slot, nil
}

// pushAncestry carries the ancestor bindings of a value up to the node that
// contains it. The list of bindings is shared with the value, as the original
// implementation shares its array, so a value that contributes its bindings to
// an enclosing node reports the whole list.
func (p *parser) pushAncestry(result, value *Node) {
	if !value.hasMember("seekingParent") && value.Type != "parent" {
		return
	}
	var list *SlotList
	if value.hasMember("seekingParent") {
		list = value.SeekingParent
	}
	if value.Type == "parent" {
		if list == nil {
			list = &SlotList{}
		}
		list.Slots = append(list.Slots, value.Slot)
		if value.hasMember("seekingParent") {
			value.SeekingParent = list
		}
	}
	if list == nil {
		return
	}
	if !result.hasMember("seekingParent") {
		result.SeekingParent = list
		result.record("seekingParent")
		return
	}
	result.SeekingParent.Slots = append(result.SeekingParent.Slots, list.Slots...)
}

// resolveAncestry resolves the ancestor bindings that a path's last step
// carries, referring them to the steps that precede it. The list of bindings is
// shared with the step, as pushAncestry shares it.
func (p *parser) resolveAncestry(path *Node) error {
	index := len(path.Steps) - 1
	laststep := path.Steps[index]
	var slots *SlotList
	if laststep.hasMember("seekingParent") {
		slots = laststep.SeekingParent
	}
	if laststep.Type == "parent" {
		if slots == nil {
			slots = &SlotList{}
		}
		slots.Slots = append(slots.Slots, laststep.Slot)
		if laststep.hasMember("seekingParent") {
			laststep.SeekingParent = slots
		}
	}
	if slots != nil {
		for _, slot := range slots.Slots {
			index = len(path.Steps) - 2
			for slot.Level > 0 {
				if index < 0 {
					// the binding refers to a step before the start of the path
					if !path.hasMember("seekingParent") {
						path.SeekingParent = &SlotList{Slots: []*Slot{slot}}
						path.record("seekingParent")
					} else {
						path.SeekingParent.Slots = append(path.SeekingParent.Slots, slot)
					}
					break
				}
				step := path.Steps[index]
				index--
				// skip contiguous steps that bind the focus
				for index >= 0 && step.Focus != "" && path.Steps[index].Focus != "" {
					step = path.Steps[index]
					index--
				}
				var err error
				slot, err = p.seekParent(step, slot)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}
