package jinja

import "strings"

// Template is a compiled template.
type Template struct {
	env         *Environment
	name        string
	body        []node
	blocks      map[string]*blockFunc
	globals     *Dict
	module      *Module
	haveExtends bool
}

// Name returns the template's name, empty for templates from strings.
func (t *Template) Name() string { return t.name }

func (t *Template) newContext(vars *Dict, shared bool, locals *Dict) *context {
	return newContext(t.env, t, t.name, t.blocks, vars, shared, t.globals, locals)
}

// renderChunks runs the template and returns the output chunks.
func (t *Template) renderChunks(ctx *context) ([]Value, error) {
	buf := &buffer{}
	if err := t.renderInto(ctx, buf); err != nil {
		return nil, err
	}
	return buf.chunks, nil
}

func (t *Template) renderInto(ctx *context, buf *buffer) error {
	st := &state{env: t.env, ctx: ctx, tmpl: t, haveExtends: t.haveExtends}
	fr := newFrame(nil, newSymbols(nil, 0, false))
	fr.out = buf
	fr.toplevel = true
	fr.rootlevel = true
	fr.requireOutputCheck = t.haveExtends
	if findUndeclared(t.body, []string{"self"})["self"] {
		ident := fr.syms.declareParameter("self")
		fr.slots[ident] = &selfRefVal{ctx: ctx}
	}
	fr.syms.analyzeNode(&nTemplate{base: pos(1), body: t.body}, "")
	if err := st.enterFrame(fr); err != nil {
		return err
	}
	if err := st.execNodes(fr, t.body); err != nil {
		if err == sigBreak || err == sigContinue {
			return nil
		}
		return err
	}
	if st.parentTemplate != nil {
		return st.parentTemplate.renderInto(ctx, buf)
	}
	return nil
}

// Render renders the template to a string.
func (t *Template) Render(vars *Dict) (string, error) {
	v, err := t.RenderValue(vars)
	if err != nil {
		return "", err
	}
	return ToString(v)
}

// RenderValue renders the template, returning the value render() returns.
func (t *Template) RenderValue(vars *Dict) (Value, error) {
	ctx := t.newContext(vars, false, nil)
	chunks, err := t.renderChunks(ctx)
	if err != nil {
		return nil, err
	}
	return t.env.concatValues(chunks)
}

// Module is a rendered template module.
type Module struct {
	name     string
	chunks   []Value
	body     string
	exported *Dict
	val      *moduleVal
}

// String is str(module).
func (m *Module) String() string { return m.body }

// Get reads an exported name.
func (m *Module) Get(name string) (Value, bool) { return m.exported.getStr(name) }

// Value returns the module as a template value.
func (m *Module) Value() Value { return m.val }

func (t *Template) makeModuleFromContext(ctx *context) (*Module, error) {
	chunks, err := t.renderChunks(ctx)
	if err != nil {
		return nil, err
	}
	joined, err := t.env.concatValues(chunks)
	if err != nil {
		return nil, err
	}
	body, err := ToString(joined)
	if err != nil {
		return nil, err
	}
	m := &Module{name: t.name, chunks: chunks, body: body, exported: ctx.getExported()}
	m.val = &moduleVal{name: t.name, body: body, exported: m.exported}
	return m, nil
}

// MakeModule is template.make_module(vars).
func (t *Template) MakeModule(vars *Dict) (*Module, error) {
	return t.makeModuleFromContext(t.newContext(vars, false, nil))
}

// DefaultModule is the template.module property.
func (t *Template) DefaultModule() (*Module, error) {
	return t.defaultModule(nil)
}

func (t *Template) defaultModule(ctx *context) (*Module, error) {
	if ctx != nil {
		extra := NewDict()
		for name := range ctx.globalsKeys {
			if _, ok := t.globals.getStr(name); !ok {
				if v, ok := ctx.parent.getStr(name); ok {
					extra.setStr(name, v)
				}
			}
		}
		if extra.Len() > 0 {
			return t.MakeModule(extra)
		}
	}
	if t.module == nil {
		m, err := t.MakeModule(nil)
		if err != nil {
			return nil, err
		}
		t.module = m
	}
	return t.module, nil
}

// concatValues joins output chunks the way the environment's concat does.
func (e *Environment) concatValues(chunks []Value) (Value, error) {
	if e.native {
		return nativeConcat(chunks)
	}
	var b strings.Builder
	for i, c := range chunks {
		s, ok := asString(c)
		if !ok {
			return nil, typeErrorf("sequence item %d: expected str instance, %s found", i, TypeName(c))
		}
		b.WriteString(s)
	}
	return Str(b.String()), nil
}

// finalizeConstOutput converts a constant for output. The code generator
// escapes constants before passing them to finalize, so the order differs from
// the runtime path.
func (e *Environment) finalizeConstOutput(v Value, autoescape bool) (Value, error) {
	if autoescape {
		escaped, err := escapeValue(v)
		if err != nil {
			return nil, err
		}
		v = escaped
	}
	fv, err := e.finalize(v)
	if err != nil {
		return nil, err
	}
	s, err := ToString(fv)
	if err != nil {
		return nil, err
	}
	// The generated source holds the finalized text as a plain string.
	return Str(s), nil
}

// finalizeOutput converts a value for output.
func (e *Environment) finalizeOutput(v Value, autoescape bool) (Value, error) {
	if e.finalize != nil {
		fv, err := e.finalize(v)
		if err != nil {
			return nil, err
		}
		v = fv
	}
	if e.native {
		return v, nil
	}
	if autoescape {
		return escapeValue(v)
	}
	s, err := ToString(v)
	if err != nil {
		return nil, err
	}
	return Str(s), nil
}
