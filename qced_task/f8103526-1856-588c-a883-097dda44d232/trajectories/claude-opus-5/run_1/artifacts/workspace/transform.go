package nunjucks

import (
	"strconv"
	"sync/atomic"

	"github.com/mozilla/nunjucks/internal/ast"
)

// holeCounter names the variables that hold the output of a super() call.
var holeCounter atomic.Int64

func gensym() string {
	return "hole_" + strconv.FormatInt(holeCounter.Add(1)-1, 10)
}

// transform prepares a parsed template for running: it turns super() calls
// into a node that runs the overridden block, and marks the statements that
// hold an asynchronous construct.
func transform(root ast.Node) {
	liftSuper(root)
	convertStatements(root)
}

// liftSuper replaces every super() call in the body of a block with a
// reference to a variable, and puts the node that fills that variable at the
// start of the block.
func liftSuper(root ast.Node) {
	ast.Walk(root, func(n ast.Node) ast.Node {
		block, ok := n.(*ast.Block)
		if !ok {
			return nil
		}

		hasSuper := false
		symbol := gensym()

		block.Body = ast.Walk(block.Body, func(child ast.Node) ast.Node {
			call, isCall := child.(*ast.FunCall)
			if !isCall || symbolName(call.Name) != "super" {
				return nil
			}
			hasSuper = true
			lineno, colno := call.Pos()
			return &ast.Symbol{Base: ast.Base{Lineno: lineno, Colno: colno}, Value: symbol}
		})

		if hasSuper {
			if body, isList := block.Body.(*ast.List); isList {
				super := &ast.Super{
					BlockName: block.Name,
					Symbol:    &ast.Symbol{Value: symbol},
				}
				body.Children = append([]ast.Node{super}, body.Children...)
			}
		}
		return nil
	})
}

// convertStatements marks the conditionals and loops that hold an
// asynchronous construct, which the original runs with its asynchronous
// variants.
func convertStatements(root ast.Node) {
	ast.WalkDepthFirst(root, func(n ast.Node) ast.Node {
		switch node := n.(type) {
		case *ast.If:
			if containsAsync(node) {
				node.Async = true
			}
		case *ast.For:
			if node.Kind == ast.LoopFor && containsAsync(node) {
				node.Kind = ast.LoopAsyncEach
			}
		}
		return nil
	})
}

// containsAsync reports whether a subtree holds an asynchronous construct.
func containsAsync(root ast.Node) bool {
	found := false
	ast.Walk(root, func(n ast.Node) ast.Node {
		if found {
			return n
		}
		switch node := n.(type) {
		case *ast.If:
			if node.Async {
				found = true
				return n
			}
		case *ast.For:
			if node.Kind != ast.LoopFor {
				found = true
				return n
			}
		}
		return nil
	})
	return found
}
