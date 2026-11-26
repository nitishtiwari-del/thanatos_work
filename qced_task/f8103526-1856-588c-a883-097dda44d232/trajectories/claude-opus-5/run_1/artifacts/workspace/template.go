package nunjucks

import (
	"github.com/mozilla/nunjucks/internal/ast"
	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
	"github.com/mozilla/nunjucks/internal/parser"
)

// Template is one compiled template.
type Template struct {
	env  *Env
	src  string
	path string

	compiled bool
	root     *ast.List
	// blocks holds the block of each name this template defines.
	blocks map[string]*blockFunc
	// blockNames keeps the order in which the blocks were found, the order
	// the original registers them in.
	blockNames []string
}

// blockFunc is the body of one block of one template. The original compiles
// every block to its own function and tells blocks apart by the identity of
// those functions, which is what the pointer to this value stands for.
type blockFunc struct {
	tmpl *Template
	node *ast.Block
}

// newTemplate returns a template that is compiled the first time it renders.
func newTemplate(src string, env *Env, path string) *Template {
	return &Template{env: env, src: src, path: path}
}

// newTemplateWithPath returns a template, compiling it right away when
// eagerCompile is set. A compile error is raised with the path of the
// template, the way the original reports it.
func newTemplateWithPath(src string, env *Env, path string, eagerCompile bool) *Template {
	t := &Template{env: env, src: src, path: path}
	if eagerCompile {
		func() {
			defer func() {
				if r := recover(); r != nil {
					e, ok := r.(*jserr.Err)
					if !ok {
						panic(r)
					}
					jserr.Throw(jserr.Prettify(t.path, t.env.opts.Dev, e))
				}
			}()
			t.doCompile()
		}()
	}
	return t
}

// newEmptyTemplate returns the template that takes the place of a missing
// include.
func newEmptyTemplate(env *Env) *Template {
	t := &Template{env: env, path: ""}
	t.root = ast.NewList(ast.KindRoot, 0, 0)
	t.blocks = map[string]*blockFunc{}
	t.compiled = true
	return t
}

// Path returns the path the template was loaded from. It is the path that
// appears in the message of an error raised while the template renders.
func (t *Template) Path() string { return t.path }

// Render renders the template.
func (t *Template) Render(ctx *Context) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = "", recoverErr(r)
		}
	}()
	return jsval.ToString(t.render(ctx.object(), nil)), nil
}

// compile compiles the template once.
func (t *Template) compile() {
	if !t.compiled {
		t.doCompile()
	}
}

// doCompile parses, transforms and checks the template.
func (t *Template) doCompile() {
	root, err := parser.Parse(t.src, parser.Options{
		Lexer:       t.env.lexerOptions(),
		JinjaCompat: t.env.opts.JinjaCompat,
	})
	if err != nil {
		jserr.Throw(err)
	}
	list, ok := root.(*ast.List)
	if !ok {
		jserr.Throwf("compile: Cannot compile node: %s", root.Typename())
	}
	transform(list)

	t.blocks = map[string]*blockFunc{}
	t.blockNames = nil
	checkTree(list, true)
	for _, block := range ast.FindBlocks(list) {
		name := symbolName(block.Name)
		if _, dup := t.blocks[name]; dup {
			jserr.Throwf("Block %q defined more than once.", name)
		}
		t.blocks[name] = &blockFunc{tmpl: t, node: block}
		t.blockNames = append(t.blockNames, name)
		checkTree(block.Body, false)
	}

	t.root = list
	t.compiled = true
}

// renderCallback receives the result of a template or block function, the way
// the callbacks of the generated code do.
type renderCallback func(err *jserr.Err, res jsval.Value)

// render renders the template and returns its output. Errors are raised,
// which is what the synchronous API of the original does.
func (t *Template) render(ctx *jsval.Object, parentFrame *frame) jsval.Value {
	var result jsval.Value = jsval.Undefined
	t.renderWithCallback(ctx, parentFrame, func(err *jserr.Err, res jsval.Value) {
		if err != nil {
			jserr.Throw(err)
		}
		result = res
	})
	return result
}

// renderWithCallback renders the template, handing the result or the error to
// cb. The error reaches cb with the path of this template already added to
// its message.
func (t *Template) renderWithCallback(ctx *jsval.Object, parentFrame *frame, cb renderCallback) {
	if err := t.compileForRender(); err != nil {
		cb(jserr.Prettify(t.path, t.env.opts.Dev, err), jsval.Undefined)
		return
	}

	context := newRenderContext(ctx, t, t.env)
	fr := newFrame()
	if parentFrame != nil {
		fr = parentFrame.Push(true)
	}
	fr.topLevel = true

	t.rootRender(context, fr, func(err *jserr.Err, res jsval.Value) {
		if err != nil {
			err = jserr.Prettify(t.path, t.env.opts.Dev, err)
		}
		cb(err, res)
	})
}

// getExported runs the template to collect the names it exports, the way an
// import does. Errors reach cb as they are, without the path of the template.
func (t *Template) getExported(ctx *jsval.Object, parentFrame *frame, cb renderCallback) {
	if err := t.compileForRender(); err != nil {
		cb(err, jsval.Undefined)
		return
	}

	fr := newFrame()
	if parentFrame != nil {
		fr = parentFrame.Push(false)
	}
	fr.topLevel = true

	context := newRenderContext(ctx, t, t.env)
	t.rootRender(context, fr, func(err *jserr.Err, _ jsval.Value) {
		if err != nil {
			cb(err, jsval.Null)
			return
		}
		cb(nil, context.getExported())
	})
}

// compileForRender compiles the template, returning the compile error instead
// of raising it.
func (t *Template) compileForRender() (err *jserr.Err) {
	if t.compiled {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*jserr.Err)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	t.doCompile()
	return nil
}

// renderContext is the context one render runs with: the values the template
// can read, the blocks it can call and the names it exports.
type renderContext struct {
	env    *Env
	ctx    *jsval.Object
	blocks map[string][]*blockFunc
	// blockOrder keeps the order the blocks were added in, for the exported
	// names of a template.
	exported []string
}

// newRenderContext returns the context of one render, registering the blocks
// of the template that is about to run.
func newRenderContext(ctx *jsval.Object, tmpl *Template, env *Env) *renderContext {
	c := &renderContext{env: env, blocks: map[string][]*blockFunc{}}
	if ctx == nil {
		ctx = jsval.NewObject()
	}
	c.ctx = ctx.Clone()
	for _, name := range tmpl.blockNames {
		c.addBlock(name, tmpl.blocks[name])
	}
	return c
}

// lookup returns the value of a name, preferring the context over the
// globals.
func (c *renderContext) lookup(name string) jsval.Value {
	if c.env.globals.Has(name) && !c.ctx.Has(name) {
		return c.env.globals.Get(name)
	}
	return c.ctx.Get(name)
}

// setVariable stores a value in the context.
func (c *renderContext) setVariable(name string, val jsval.Value) {
	c.ctx.Set(name, val)
}

// getVariables returns the values of the context, which an include or an
// import passes on.
func (c *renderContext) getVariables() *jsval.Object { return c.ctx }

// addBlock registers one more implementation of a block.
func (c *renderContext) addBlock(name string, block *blockFunc) {
	c.blocks[name] = append(c.blocks[name], block)
}

// getBlock returns the block to run for a name.
func (c *renderContext) getBlock(name string) *blockFunc {
	blocks := c.blocks[name]
	if len(blocks) == 0 {
		jserr.Throwf("unknown block %q", name)
	}
	return blocks[0]
}

// getSuper returns the block the given one overrides.
func (c *renderContext) getSuper(name string, block *blockFunc) *blockFunc {
	blocks := c.blocks[name]
	idx := -1
	for i, b := range blocks {
		if b == block {
			idx = i
			break
		}
	}
	if idx == -1 || idx+1 >= len(blocks) {
		jserr.Throwf("no super block available for %q", name)
	}
	return blocks[idx+1]
}

// addExport marks a name as exported.
func (c *renderContext) addExport(name string) {
	c.exported = append(c.exported, name)
}

// getExported returns the exported names and their values.
func (c *renderContext) getExported() *jsval.Object {
	exported := jsval.NewObject()
	for _, name := range c.exported {
		exported.Set(name, c.ctx.Get(name))
	}
	return exported
}

// symbolName returns the name a node stands for where the original reads the
// value field of a symbol.
func symbolName(n ast.Node) string {
	switch node := n.(type) {
	case *ast.Symbol:
		return node.Value
	case *ast.Literal:
		return jsval.ToString(node.Value)
	case nil:
		return "undefined"
	}
	return "undefined"
}

// checkTree reports the errors the original raises while it compiles a tree:
// a dictionary key that is not a name, a macro argument that is not a name and
// an assignment to something that has no name.
//
// The body of a block is checked on its own, because the original compiles it
// into its own function, so a walk over the body of a template stops at the
// blocks it holds.
func checkTree(n ast.Node, skipBlockBodies bool) {
	ast.Walk(n, func(node ast.Node) ast.Node {
		switch x := node.(type) {
		case *ast.List:
			if x.Kind == ast.KindDict || x.Kind == ast.KindKeywordArgs {
				for _, child := range x.Children {
					if pair, ok := child.(*ast.Pair); ok {
						checkDictKey(pair.Key)
					}
				}
			}
		case *ast.Macro:
			checkMacroArgs(x)
		case *ast.Set:
			for _, target := range x.Targets {
				checkSetTarget(target)
			}
		case *ast.Block:
			if skipBlockBodies && node != n {
				// Returning the node stops the walk from entering it.
				return node
			}
		}
		return nil
	})
}

// checkMacroArgs raises the error the original raises for an argument that is
// not a name. The last argument may be the dictionary of the default values.
func checkMacroArgs(node *ast.Macro) {
	args, ok := node.Args.(*ast.List)
	if !ok {
		return
	}
	for i, arg := range args.Children {
		if i == len(args.Children)-1 {
			if list, isList := arg.(*ast.List); isList &&
				(list.Kind == ast.KindDict || list.Kind == ast.KindKeywordArgs) {
				continue
			}
		}
		if _, isSymbol := arg.(*ast.Symbol); !isSymbol {
			lineno, colno := arg.Pos()
			jserr.Throw(jserr.Template("assertType: invalid type: "+arg.Typename(), lineno+1, colno+1))
		}
	}
}

// checkSetTarget raises the error the original raises for an assignment to
// something that has no name, which it hits while reading the first character
// of the name.
func checkSetTarget(target ast.Node) {
	switch t := target.(type) {
	case *ast.Symbol:
		return
	case *ast.Literal:
		if _, ok := t.Value.(string); ok {
			return
		}
		jserr.ThrowType("name.charAt is not a function")
	}
	jserr.ThrowType("Cannot read properties of undefined (reading 'charAt')")
}

// checkDictKey raises the error the original raises for a key that is not a
// string or a name.
func checkDictKey(key ast.Node) {
	switch k := key.(type) {
	case *ast.Symbol:
		return
	case *ast.Literal:
		if _, ok := k.Value.(string); ok {
			return
		}
	}
	lineno, colno := key.Pos()
	jserr.Throw(jserr.Template("compilePair: Dict keys must be strings or names", lineno+1, colno+1))
}
