// Syntax tree traversal and the name resolution Chameleon's compiler applies.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import "strings"

// Walk calls fn for every expression node in e, parents first.
func Walk(e Expr, fn func(Expr)) {
	if e == nil {
		return
	}
	fn(e)
	switch t := e.(type) {
	case *TupleExpr:
		walkAll(t.Elts, fn)
	case *ListDisplay:
		walkAll(t.Elts, fn)
	case *SetDisplay:
		walkAll(t.Elts, fn)
	case *DictDisplay:
		walkAll(t.Keys, fn)
		walkAll(t.Values, fn)
	case *UnaryExpr:
		Walk(t.X, fn)
	case *BinOp:
		Walk(t.L, fn)
		Walk(t.R, fn)
	case *BoolOp:
		walkAll(t.Values, fn)
	case *CompareOp:
		Walk(t.Left, fn)
		walkAll(t.Comps, fn)
	case *IfExp:
		Walk(t.Test, fn)
		Walk(t.Body, fn)
		Walk(t.Orelse, fn)
	case *Lambda:
		walkParams(t.Params, fn)
		Walk(t.Body, fn)
	case *CallExpr:
		Walk(t.Func, fn)
		walkAll(t.Args, fn)
		for _, kw := range t.Keywords {
			Walk(kw.Value, fn)
		}
	case *Attribute:
		Walk(t.X, fn)
	case *Subscript:
		Walk(t.X, fn)
		Walk(t.Index, fn)
	case *SliceExpr:
		Walk(t.Lower, fn)
		Walk(t.Upper, fn)
		Walk(t.Step, fn)
	case *Starred:
		Walk(t.X, fn)
	case *DoubleStarred:
		Walk(t.X, fn)
	case *Comp:
		Walk(t.Elt, fn)
		Walk(t.Val, fn)
		for _, g := range t.Generators {
			Walk(g.Target, fn)
			Walk(g.Iter, fn)
			walkAll(g.Ifs, fn)
		}
	case *FStr:
		for _, p := range t.Parts {
			Walk(p.Expr, fn)
			for _, sp := range p.Spec {
				Walk(sp.Expr, fn)
			}
		}
	}
}

func walkAll(es []Expr, fn func(Expr)) {
	for _, e := range es {
		Walk(e, fn)
	}
}

func walkParams(p *Params, fn func(Expr)) {
	if p == nil {
		return
	}
	for _, prm := range p.Params {
		Walk(prm.Default, fn)
	}
}

// WalkStmt calls fn for every expression in a statement tree.
func WalkStmt(s Stmt, fn func(Expr)) {
	switch t := s.(type) {
	case *ExprStmt:
		Walk(t.X, fn)
	case *Assign:
		walkAll(t.Targets, fn)
		Walk(t.Value, fn)
	case *AugAssign:
		Walk(t.Target, fn)
		Walk(t.Value, fn)
	case *If:
		Walk(t.Test, fn)
		walkStmts(t.Body, fn)
		walkStmts(t.Orelse, fn)
	case *For:
		Walk(t.Target, fn)
		Walk(t.Iter, fn)
		walkStmts(t.Body, fn)
		walkStmts(t.Orelse, fn)
	case *While:
		Walk(t.Test, fn)
		walkStmts(t.Body, fn)
		walkStmts(t.Orelse, fn)
	case *FuncDef:
		walkParams(t.Params, fn)
		walkStmts(t.Body, fn)
	case *Return:
		Walk(t.Value, fn)
	case *RaiseStmt:
		Walk(t.Exc, fn)
		Walk(t.Cause, fn)
	case *AssertStmt:
		Walk(t.Test, fn)
		Walk(t.Msg, fn)
	case *DelStmt:
		walkAll(t.Targets, fn)
	case *Try:
		walkStmts(t.Body, fn)
		for _, h := range t.Handlers {
			Walk(h.Type, fn)
			walkStmts(h.Body, fn)
		}
		walkStmts(t.Orelse, fn)
		walkStmts(t.Final, fn)
	}
}

func walkStmts(ss []Stmt, fn func(Expr)) {
	for _, s := range ss {
		WalkStmt(s, fn)
	}
}

// ---------------------------------------------------------------------------
// name resolution

// Resolver assigns a resolution kind to every name in a tree, reproducing
// Chameleon's NameLookupRewriteVisitor together with its NameTransform. Its
// scope state is deliberately shared across every expression of one template,
// as it is in the original.
type Resolver struct {
	// IsBuiltin reports whether a name resolves to a builtin.
	IsBuiltin func(string) bool
	// Alias returns the internal variable a name is aliased to.
	Alias func(string) (string, bool)
	// IsInternal reports whether a name is a compiler internal.
	IsInternal func(string) bool

	scopes []map[string]bool
	err    error
}

// NewResolver returns a resolver with one scope.
func NewResolver() *Resolver {
	return &Resolver{scopes: []map[string]bool{{}}}
}

func (r *Resolver) inScope(name string) bool {
	return r.scopes[len(r.scopes)-1][name]
}

func (r *Resolver) declare(name string) {
	r.scopes[len(r.scopes)-1][name] = true
}

// ResolveExpr annotates the names of an expression.
func (r *Resolver) ResolveExpr(e Expr) error {
	r.err = nil
	r.visitExpr(e, false)
	return r.err
}

// ResolveStmts annotates the names of a statement list.
func (r *Resolver) ResolveStmts(stmts []Stmt) error {
	r.err = nil
	for _, s := range stmts {
		r.visitStmt(s)
	}
	return r.err
}

func (r *Resolver) transform(n *Name, store bool) {
	name := n.ID
	if strings.HasPrefix(name, "__") || (r.IsInternal != nil && r.IsInternal(name)) {
		n.Resolve = ResolveLocal
		return
	}
	if r.inScope(name) {
		n.Resolve = ResolveLocal
		return
	}
	if store {
		n.Resolve = ResolveScope
		return
	}
	if r.Alias != nil {
		if alias, ok := r.Alias(name); ok {
			n.Resolve = ResolveAlias
			n.Alias = alias
			return
		}
	}
	if r.IsBuiltin != nil && r.IsBuiltin(name) {
		n.Resolve = ResolveBuiltin
		return
	}
	n.Resolve = ResolveScope
}

func (r *Resolver) visitExpr(e Expr, store bool) {
	if e == nil {
		return
	}
	switch t := e.(type) {
	case *Name:
		r.transform(t, store)
	case *TupleExpr:
		for _, el := range t.Elts {
			r.visitExpr(el, store)
		}
	case *ListDisplay:
		for _, el := range t.Elts {
			r.visitExpr(el, store)
		}
	case *SetDisplay:
		for _, el := range t.Elts {
			r.visitExpr(el, false)
		}
	case *DictDisplay:
		for i := range t.Values {
			r.visitExpr(t.Keys[i], false)
			r.visitExpr(t.Values[i], false)
		}
	case *UnaryExpr:
		r.visitExpr(t.X, false)
	case *BinOp:
		r.visitExpr(t.L, false)
		r.visitExpr(t.R, false)
	case *BoolOp:
		for _, v := range t.Values {
			r.visitExpr(v, false)
		}
	case *CompareOp:
		r.visitExpr(t.Left, false)
		for _, c := range t.Comps {
			r.visitExpr(c, false)
		}
	case *IfExp:
		r.visitExpr(t.Test, false)
		r.visitExpr(t.Body, false)
		r.visitExpr(t.Orelse, false)
	case *Lambda:
		r.scopes = append(r.scopes, map[string]bool{})
		r.declareParams(t.Params)
		for _, prm := range t.Params.Params {
			r.visitExpr(prm.Default, false)
		}
		r.visitExpr(t.Body, false)
		r.scopes = r.scopes[:len(r.scopes)-1]
	case *CallExpr:
		r.visitExpr(t.Func, false)
		for _, a := range t.Args {
			r.visitExpr(a, false)
		}
		for _, kw := range t.Keywords {
			r.visitExpr(kw.Value, false)
		}
	case *Attribute:
		r.visitExpr(t.X, false)
	case *Subscript:
		r.visitExpr(t.X, false)
		r.visitExpr(t.Index, false)
	case *SliceExpr:
		r.visitExpr(t.Lower, false)
		r.visitExpr(t.Upper, false)
		r.visitExpr(t.Step, false)
	case *Starred:
		r.visitExpr(t.X, store)
	case *DoubleStarred:
		r.visitExpr(t.X, false)
	case *Comp:
		r.visitExpr(t.Elt, false)
		r.visitExpr(t.Val, false)
		for _, g := range t.Generators {
			r.visitExpr(g.Target, true)
			r.visitExpr(g.Iter, false)
			for _, c := range g.Ifs {
				r.visitExpr(c, false)
			}
		}
	case *FStr:
		for _, p := range t.Parts {
			r.visitExpr(p.Expr, false)
			for _, sp := range p.Spec {
				r.visitExpr(sp.Expr, false)
			}
		}
	}
}

func (r *Resolver) declareParams(p *Params) {
	if p == nil {
		return
	}
	for _, prm := range p.Params {
		r.declare(prm.Name)
	}
	if p.HasVar {
		r.declare(p.VarArg)
	}
	if p.HasKw {
		r.declare(p.KwArg)
	}
}

func (r *Resolver) visitStmt(s Stmt) {
	switch t := s.(type) {
	case *ExprStmt:
		r.visitExpr(t.X, false)
	case *Assign:
		for _, tg := range t.Targets {
			r.visitExpr(tg, true)
		}
		r.visitExpr(t.Value, false)
	case *AugAssign:
		r.visitExpr(t.Target, true)
		r.visitExpr(t.Value, false)
	case *If:
		r.visitExpr(t.Test, false)
		r.visitStmts(t.Body)
		r.visitStmts(t.Orelse)
	case *For:
		r.visitExpr(t.Target, true)
		r.visitExpr(t.Iter, false)
		r.visitStmts(t.Body)
		r.visitStmts(t.Orelse)
	case *While:
		r.visitExpr(t.Test, false)
		r.visitStmts(t.Body)
		r.visitStmts(t.Orelse)
	case *FuncDef:
		// The original adds the function name and its parameters to the
		// current scope without pushing a new one.
		r.declare(t.Name)
		r.declareParams(t.Params)
		for _, prm := range t.Params.Params {
			r.visitExpr(prm.Default, false)
		}
		r.visitStmts(t.Body)
	case *Return:
		r.visitExpr(t.Value, false)
	case *RaiseStmt:
		r.visitExpr(t.Exc, false)
		r.visitExpr(t.Cause, false)
	case *AssertStmt:
		r.visitExpr(t.Test, false)
		r.visitExpr(t.Msg, false)
	case *DelStmt:
		for _, tg := range t.Targets {
			r.visitExpr(tg, false)
			if n, ok := tg.(*Name); ok && n.Resolve != ResolveLocal {
				// The name compiles to a function call, which cannot be
				// deleted.
				if r.err == nil {
					r.err = SyntaxErrorf("cannot delete function call")
				}
			}
		}
	case *Try:
		r.visitStmts(t.Body)
		for _, h := range t.Handlers {
			r.visitExpr(h.Type, false)
			r.visitStmts(h.Body)
		}
		r.visitStmts(t.Orelse)
		r.visitStmts(t.Final)
	}
}

func (r *Resolver) visitStmts(ss []Stmt) {
	for _, s := range ss {
		r.visitStmt(s)
	}
}
