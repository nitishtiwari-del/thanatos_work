package jinja

// validateTemplate performs the checks the code generator does at compile time.
func validateTemplate(e *Environment, tmpl *nTemplate, name string) error {
	v := &validator{env: e, name: name}
	blocks := map[string]bool{}
	var blockList []*nBlock
	for _, b := range findBlocks(tmpl.body) {
		if blocks[b.name] {
			return syntaxError("TemplateAssertionError", "block "+reprStr(b.name)+" defined twice", b.lineno(), name)
		}
		blocks[b.name] = true
		blockList = append(blockList, b)
	}
	if err := v.stmts(tmpl.body, vframe{toplevel: true}); err != nil {
		return err
	}
	for _, b := range blockList {
		if err := v.stmts(b.body, vframe{}); err != nil {
			return err
		}
	}
	return nil
}

type vframe struct {
	toplevel bool
	soft     bool
}

type validator struct {
	env  *Environment
	name string
}

func (v *validator) fail(msg string, lineno int) error {
	return syntaxError("TemplateAssertionError", msg, lineno, v.name)
}

func (v *validator) stmts(nodes []node, fr vframe) error {
	for _, n := range nodes {
		if err := v.stmt(n, fr); err != nil {
			return err
		}
	}
	return nil
}

func (v *validator) stmt(n node, fr vframe) error {
	inner := vframe{}
	switch t := n.(type) {
	case *nOutput:
		for _, child := range t.nodes {
			if err := v.expr(child, fr); err != nil {
				return err
			}
		}
	case *nExtends:
		if !fr.toplevel {
			return v.fail("cannot use extend from a non top-level scope", t.lineno())
		}
		return v.expr(t.template, fr)
	case *nFor:
		var loopErr error
		walk(t, func(c node) bool {
			if nm, ok := c.(*nName); ok && nm.ctx == "store" && nm.name == "loop" && loopErr == nil {
				loopErr = v.fail("Can't assign to special loop variable in for-loop target", nm.lineno())
			}
			return true
		})
		if loopErr != nil {
			return loopErr
		}
		if err := v.expr(t.iter, fr); err != nil {
			return err
		}
		if t.test != nil {
			if err := v.expr(t.test, inner); err != nil {
				return err
			}
		}
		if err := v.stmts(t.body, inner); err != nil {
			return err
		}
		return v.stmts(t.elseBody, inner)
	case *nIf:
		soft := vframe{toplevel: fr.toplevel, soft: true}
		if err := v.expr(t.test, soft); err != nil {
			return err
		}
		if err := v.stmts(t.body, soft); err != nil {
			return err
		}
		for _, elif := range t.elifs {
			if err := v.expr(elif.test, soft); err != nil {
				return err
			}
			if err := v.stmts(elif.body, soft); err != nil {
				return err
			}
		}
		return v.stmts(t.elseBody, soft)
	case *nMacro:
		if err := v.checkCaller(t.args, t.defaults, t.body, t.lineno()); err != nil {
			return err
		}
		for _, d := range t.defaults {
			if err := v.expr(d, inner); err != nil {
				return err
			}
		}
		return v.stmts(t.body, inner)
	case *nCallBlock:
		if err := v.checkCaller(t.args, t.defaults, t.body, t.lineno()); err != nil {
			return err
		}
		for _, d := range t.defaults {
			if err := v.expr(d, inner); err != nil {
				return err
			}
		}
		if err := v.stmts(t.body, inner); err != nil {
			return err
		}
		return v.expr(t.call, fr)
	case *nFilterBlock:
		if err := v.stmts(t.body, inner); err != nil {
			return err
		}
		return v.expr(t.filter, inner)
	case *nWith:
		for _, value := range t.values {
			if err := v.expr(value, fr); err != nil {
				return err
			}
		}
		return v.stmts(t.body, inner)
	case *nBlock:
		return nil
	case *nInclude:
		return v.expr(t.template, fr)
	case *nImport:
		return v.expr(t.template, fr)
	case *nFromImport:
		return v.expr(t.template, fr)
	case *nExprStmt:
		return v.expr(t.node, fr)
	case *nAssign:
		return v.expr(t.value, fr)
	case *nAssignBlock:
		if err := v.stmts(t.body, inner); err != nil {
			return err
		}
		if t.filter != nil {
			return v.expr(t.filter, inner)
		}
	case *nScope:
		return v.stmts(t.body, inner)
	case *nOverlayScope:
		if err := v.expr(t.ctx, fr); err != nil {
			return err
		}
		return v.stmts(t.body, inner)
	case *nScopedEvalCtxModifier:
		for _, o := range t.options {
			if err := v.expr(o.value, fr); err != nil {
				return err
			}
		}
		return v.stmts(t.body, fr)
	}
	return nil
}

func (v *validator) checkCaller(args []*nName, defaults []node, body []node, lineno int) error {
	undeclared := findUndeclared(body, []string{"caller", "kwargs", "varargs"})
	if !undeclared["caller"] {
		return nil
	}
	explicit := -1
	for i, a := range args {
		if a.name == "caller" {
			explicit = i
		}
	}
	if explicit < 0 {
		return nil
	}
	idx := explicit - len(args) + len(defaults)
	if idx < 0 || idx >= len(defaults) {
		return v.fail("When defining macros or call blocks the special \"caller\" argument"+
			" must be omitted or be given a default.", lineno)
	}
	return nil
}

func (v *validator) expr(n node, fr vframe) error {
	if n == nil {
		return nil
	}
	switch t := n.(type) {
	case *nFilter:
		if _, ok := v.env.filters[t.name]; !ok && !fr.soft {
			return v.fail("No filter named "+reprStr(t.name)+".", t.lineno())
		}
	case *nTest:
		if _, ok := v.env.tests[t.name]; !ok && !fr.soft {
			return v.fail("No test named "+reprStr(t.name)+".", t.lineno())
		}
	case *nCondExpr:
		soft := vframe{toplevel: fr.toplevel, soft: true}
		for _, c := range children(t) {
			if err := v.expr(c, soft); err != nil {
				return err
			}
		}
		return nil
	}
	for _, c := range children(n) {
		if err := v.expr(c, fr); err != nil {
			return err
		}
	}
	return nil
}
