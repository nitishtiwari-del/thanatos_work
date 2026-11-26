package jinja

import "strings"

// macroBody mirrors CodeGenerator.macro_body.
func (l *lowerer) macroBody(node Node, args []*Name, defaults []Expr, body []Node,
	f *frame) (*frame, *macroRef) {
	macroFrame := l.innerOf(f)
	macroFrame.funcBoundary = true
	ref := &macroRef{node: node}
	explicitCaller := -1
	skipSpecial := map[string]bool{}
	for idx, arg := range args {
		if arg.name == "caller" {
			explicitCaller = idx
		}
		if arg.name == "kwargs" || arg.name == "varargs" {
			skipSpecial[arg.name] = true
		}
	}

	undeclared := findUndeclared(body, []string{"caller", "kwargs", "varargs"})

	if _, ok := undeclared["caller"]; ok {
		if explicitCaller >= 0 {
			if len(args)-explicitCaller > len(defaults) {
				l.fail("When defining macros or call blocks the special "+
					"\"caller\" argument must be omitted or be given a default.",
					linenoOf(node))
				return macroFrame, ref
			}
		} else {
			macroFrame.symbols.declareParameter("caller")
		}
		ref.accessesCaller = true
	}
	if _, ok := undeclared["kwargs"]; ok && !skipSpecial["kwargs"] {
		macroFrame.symbols.declareParameter("kwargs")
		ref.accessesKwargs = true
	}
	if _, ok := undeclared["varargs"]; ok && !skipSpecial["varargs"] {
		macroFrame.symbols.declareParameter("varargs")
		ref.accessesVarargs = true
	}

	macroFrame.requireOutputCheck = false
	macroFrame.symbols.analyzeNode(node, "body")

	cf := &compiledFunc{level: macroFrame.symbols.level}
	bufRef := l.buffer(macroFrame, macroFrame)
	pre := []execFn{l.bufferInit(bufRef)}
	pre = append(pre, l.enterFrame(macroFrame)...)

	// the function parameter order: args, caller, kwargs, varargs
	var paramSlots []refKey
	for _, arg := range args {
		paramSlots = append(paramSlots, macroFrame.symbols.ref(arg.name))
	}
	if _, ok := undeclared["caller"]; ok && explicitCaller < 0 {
		paramSlots = append(paramSlots, macroFrame.symbols.ref("caller"))
	}
	if _, ok := undeclared["kwargs"]; ok && !skipSpecial["kwargs"] {
		paramSlots = append(paramSlots, macroFrame.symbols.ref("kwargs"))
	}
	if _, ok := undeclared["varargs"]; ok && !skipSpecial["varargs"] {
		paramSlots = append(paramSlots, macroFrame.symbols.ref("varargs"))
	}
	ref.paramSlots = paramSlots

	// parameter defaults
	var defaultSteps []execFn
	for idx, arg := range args {
		argRef := macroFrame.symbols.ref(arg.name)
		if len(args)-idx <= len(defaults) {
			def := defaults[len(defaults)-(len(args)-idx)]
			defVal := l.lowerExpr(def, macroFrame, macroFrame)
			defaultSteps = append(defaultSteps, func(fr *frameInst, out *[]Value) *Error {
				if slotGet(fr, argRef) == missingV {
					v, err := defVal(fr)
					if err != nil {
						return err
					}
					slotSet(fr, argRef, v)
				}
				return nil
			})
		} else {
			name := arg.name
			defaultSteps = append(defaultSteps, func(fr *frameInst, out *[]Value) *Error {
				if slotGet(fr, argRef) == missingV {
					slotSet(fr, argRef, l.env.undefined2("parameter "+quoteStr(name)+" was not provided", nil, false, nil))
				}
				return nil
			})
		}
	}
	pre = append(pre, defaultSteps...)

	savedDepth := l.loopDepth
	l.loopDepth = 0
	macroBodySteps := l.blockvisit(body, macroFrame, nil, macroFrame)
	l.loopDepth = savedDepth
	if l.failErr != nil {
		return macroFrame, ref
	}
	steps := append([]execFn{}, macroBodySteps...)
	steps = append(steps, func(fr *frameInst, out *[]Value) *Error {
		appendOut(fr, out, refKey{}, mkStr(concatItems(readBuffer(fr, bufRef))))
		return errReturnSignal
	})
	cf.slots = l.slotsOf(macroFrame)
	cf.pre = pre
	cf.body = steps
	ref.fn = cf
	return macroFrame, ref
}

type macroRef struct {
	node            Node
	fn              *compiledFunc
	paramSlots      []refKey
	accessesCaller  bool
	accessesKwargs  bool
	accessesVarargs bool
}

// lowerMacro mirrors visit_Macro.
func (l *lowerer) lowerMacro(node *Macro, f *frame, body []execFn, ff *frame) []execFn {
	_, ref := l.macroBody(node, node.args, node.defaults, node.body, f)
	if l.failErr != nil {
		return body
	}
	name := node.name
	argNames := make([]string, 0, len(node.args))
	for _, a := range node.args {
		argNames = append(argNames, a.name)
	}
	targetRef := f.symbols.ref(node.name)
	explicitCaller := false
	for _, a := range node.args {
		if a.name == "caller" {
			explicitCaller = true
		}
	}
	mfn := &macroFn{
		fn:             ref.fn,
		name:           name,
		args:           argNames,
		paramSlots:     ref.paramSlots,
		catchKwargs:    ref.accessesKwargs,
		catchVarargs:   ref.accessesVarargs,
		caller:         ref.accessesCaller,
		explicitCaller: explicitCaller,
	}
	exported := f.toplevel && !strings.HasPrefix(name, "_")
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		m := &macroT{
			env:               l.env,
			mfn:               mfn,
			fr:                fr,
			name:              name,
			arguments:         argNames,
			argumentCount:     len(argNames),
			catchKwargs:       ref.accessesKwargs,
			catchVarargs:      ref.accessesVarargs,
			caller:            ref.accessesCaller,
			explicitCaller:    explicitCaller,
			defaultAutoescape: fr.ctx.evalCtx.autoescape(),
		}
		slotSet(fr, targetRef, m)
		if f.toplevel {
			fr.ctx.vars[name] = m
			if exported {
				fr.ctx.exportedVars[name] = true
			}
		}
		return nil
	})
	return body
}

// lowerCallBlock mirrors visit_CallBlock.
func (l *lowerer) lowerCallBlock(node *CallBlock, f *frame, body []execFn, ff *frame) []execFn {
	_, ref := l.macroBody(node, node.args, node.defaults, node.body, f)
	if l.failErr != nil {
		return body
	}
	callerSlot := l.funcSlot(ff, "caller")
	argNames := make([]string, 0, len(node.args))
	for _, a := range node.args {
		argNames = append(argNames, a.name)
	}
	explicitCaller := false
	for _, a := range node.args {
		if a.name == "caller" {
			explicitCaller = true
		}
	}
	mfn := &macroFn{
		fn:             ref.fn,
		name:           "",
		args:           argNames,
		paramSlots:     ref.paramSlots,
		catchKwargs:    ref.accessesKwargs,
		catchVarargs:   ref.accessesVarargs,
		caller:         ref.accessesCaller,
		explicitCaller: explicitCaller,
	}
	createCaller := func(fr *frameInst) {
		m := &macroT{
			env:               l.env,
			mfn:               mfn,
			fr:                fr,
			nameNone:          true,
			arguments:         argNames,
			argumentCount:     len(argNames),
			catchKwargs:       ref.accessesKwargs,
			catchVarargs:      ref.accessesVarargs,
			caller:            ref.accessesCaller,
			explicitCaller:    explicitCaller,
			defaultAutoescape: fr.ctx.evalCtx.autoescape(),
		}
		slotSet(fr, callerSlot, m)
	}
	callVal := l.lowerCallExpr(node.call, f, ff, true, callerSlot)
	buf := f.bufferRef
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		createCaller(fr)
		v, err := callVal(fr)
		if err != nil {
			return err
		}
		appendOut(fr, out, buf, v)
		return nil
	})
	return body
}
