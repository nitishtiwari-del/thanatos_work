package nunjucks

import (
	"os"
	"path/filepath"
	"strings"
)

// Environment is a collection of templates, filters, tests and globals that
// renders templates.
type Environment struct {
	opts    Options
	autoesc bool
	Loaders []Loader
	globals map[string]Value
	filters map[string]filterFn
	tests   map[string]filterFn
	cache   map[string]*Template
	jinja   bool
}

// filterFn is a filter or a test. The context gives access to the
// environment, which some filters use.
type filterFn func(ctx *Context, args []Value) (Value, *jsError)

// autoescape reports whether autoescaping is on.
func (o *Options) autoescape() bool {
	if o.Autoescape == nil {
		return true
	}
	return *o.Autoescape
}

// Loader loads template sources.
type Loader interface {
	// getSource returns the source of a template, or nil when the loader does
	// not know it.
	getSource(name string) (*sourceInfo, error)
	// isRelative reports whether a template name is relative.
	isRelative(name string) bool
	// resolve resolves a relative template name against a parent template.
	resolve(from, to string) string
}

// sourceInfo is the source of a template as a loader reports it.
type sourceInfo struct {
	src     string
	path    string
	noCache bool
	loader  Loader
}

// FileSystemLoader loads templates from a list of directories.
type FileSystemLoader struct {
	SearchPaths []string
}

// NewFileSystemLoader builds a loader for the given directories, defaulting to
// the current directory.
func NewFileSystemLoader(paths []string) *FileSystemLoader {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	norm := make([]string, 0, len(paths))
	for _, p := range paths {
		norm = append(norm, filepath.Clean(p))
	}
	return &FileSystemLoader{SearchPaths: norm}
}

// getSource finds the first search path that holds the template.
func (l *FileSystemLoader) getSource(name string) (*sourceInfo, error) {
	for _, dir := range l.SearchPaths {
		basePath, err := filepath.Abs(dir)
		if err != nil {
			basePath = dir
		}
		p := resolvePath(dir, name)
		if !strings.HasPrefix(p, basePath) {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		return &sourceInfo{src: string(data), path: p, loader: l}, nil
	}
	return nil, nil
}

// resolvePath joins and cleans a template path, resolving it against the
// working directory the way path.resolve does.
func resolvePath(base, name string) string {
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	if !filepath.IsAbs(base) {
		if abs, err := filepath.Abs(base); err == nil {
			base = abs
		}
	}
	return filepath.Clean(filepath.Join(base, name))
}

// isRelative reports whether a template name starts with ./ or ../.
func (l *FileSystemLoader) isRelative(name string) bool {
	return strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../")
}

// resolve resolves a relative name against a parent template.
func (l *FileSystemLoader) resolve(from, to string) string {
	return resolvePath(filepath.Dir(from), to)
}

// NewEnvironment builds an environment with the built in filters, tests and
// globals.
func NewEnvironment(loaders []Loader, opts Options) *Environment {
	env := &Environment{
		opts:    opts,
		autoesc: opts.autoescape(),
		globals: map[string]Value{},
		filters: map[string]filterFn{},
		tests:   map[string]filterFn{},
		cache:   map[string]*Template{},
	}
	if loaders == nil {
		loaders = []Loader{NewFileSystemLoader(nil)}
	}
	env.Loaders = loaders
	for name, fn := range builtinGlobals() {
		env.globals[name] = fn
	}
	for _, entry := range builtinFilters() {
		env.filters[entry.name] = entry.fn
	}
	for _, entry := range builtinTests() {
		env.tests[entry.name] = entry.fn
	}
	return env
}

// hasGlobal reports whether a global exists.
func (e *Environment) hasGlobal(name string) bool {
	if _, ok := e.globals[name]; ok {
		return true
	}
	return isObjectPrototypeName(name)
}

// global returns a global by name.
func (e *Environment) global(name string) Value {
	if v, ok := e.globals[name]; ok {
		return v
	}
	return objectPrototypeLookup(name)
}

// getFilter returns a filter by name.
func (e *Environment) getFilter(name string) (filterFn, *jsError) {
	if fn, ok := e.filters[name]; ok {
		return fn, nil
	}
	return nil, newJSError("Error", "filter not found: "+name)
}

// getTest returns a test by name.
func (e *Environment) getTest(name string) (filterFn, *jsError) {
	if fn, ok := e.tests[name]; ok {
		return fn, nil
	}
	return nil, newJSError("Error", "test not found: "+name)
}

// getTemplate loads a template by name, caching it by resolved name per
// loader. Templates compile on their first render, as the original does,
// so that compile errors are reported by the render that asked for them.
func (e *Environment) getTemplate(name string, eagerCompile bool, parentName string, ignoreMissing bool) (*Template, *jsError) {
	for _, loader := range e.Loaders {
		resolved := e.resolveTemplate(loader, parentName, name)
		if tmpl, ok := e.cache[resolved]; ok {
			return tmpl, nil
		}
	}
	for _, loader := range e.Loaders {
		resolved := e.resolveTemplate(loader, parentName, name)
		info, err := loader.getSource(resolved)
		if err != nil {
			return nil, newJSError("Error", err.Error())
		}
		if info == nil {
			continue
		}
		tmpl := newTemplate(info)
		tmpl.env = e
		tmpl.dev = e.opts.Dev
		e.cache[resolved] = tmpl
		return tmpl, nil
	}
	if ignoreMissing {
		// A missing template that is ignored renders as an empty string,
		// which is what the noop template of the original does.
		tmpl := newTemplate(&sourceInfo{src: "", path: "", loader: nil})
		tmpl.env = e
		tmpl.dev = e.opts.Dev
		tmpl.compiled = true
		return tmpl, nil
	}
	return nil, newJSError("Error", "template not found: "+name)
}

// resolveTemplate resolves a template name against its parent, for relative
// includes.
func (e *Environment) resolveTemplate(loader Loader, parentName, filename string) string {
	if parentName == "" {
		return filename
	}
	if loader.isRelative(filename) {
		return loader.resolve(parentName, filename)
	}
	return filename
}

// Render renders a template by name with a context.
func (e *Environment) Render(name string, vars *Obj) (string, *jsError) {
	tmpl, err := e.getTemplate(name, false, "", false)
	if err != nil {
		return "", err
	}
	return tmpl.render(vars, nil)
}

// Template is a compiled template.
type Template struct {
	env  *Environment
	path string
	dev  bool
	// src holds the source of a template that has not compiled yet, which
	// is how the original defers compilation to the first render.
	src      string
	compiled bool
	blocks   map[string]*blockFunc
	// blockNames holds the blocks in the order they are defined, which is
	// the order an extends statement registers them in.
	blockNames []string
	rootFn     func(env *Environment, ctx *Context, frame *Frame) (string, *jsError)
}

// newTemplate builds a template from its source. Compilation happens on
// the first render, so that the render reports compile errors with the path
// of the template, exactly as the original does.
func newTemplate(info *sourceInfo) *Template {
	// rootFn renders nothing until the template compiles, which is what
	// the noop template of an ignored missing include does.
	return &Template{path: info.path, src: info.src,
		blocks: map[string]*blockFunc{}, rootFn: emptyRootFn}
}

// emptyRootFn renders an empty string.
func emptyRootFn(env *Environment, ctx *Context, frame *Frame) (string, *jsError) {
	return "", nil
}

// ensureCompiled compiles the template on its first use.
func (t *Template) ensureCompiled() *jsError {
	if t.compiled {
		return nil
	}
	tmpl, err := compile(t.src, t.env, t.path)
	if err != nil {
		return err
	}
	t.rootFn = tmpl.rootFn
	t.blocks = tmpl.blocks
	t.blockNames = tmpl.blockNames
	t.env = tmpl.env
	t.dev = tmpl.dev
	t.compiled = true
	return nil
}

// rootRender compiles the template and runs its root function, which is
// how an extends statement runs the template it extends, with the
// context and frame of the child.
func (t *Template) rootRender(env *Environment, ctx *Context, frame *Frame) (string, *jsError) {
	if err := t.ensureCompiled(); err != nil {
		return "", err
	}
	return t.rootFn(env, ctx, frame)
}

// render renders the template with a context, prettifying errors with the
// template path as the original does.
func (t *Template) render(vars *Obj, parentFrame *Frame) (string, *jsError) {
	if err := t.ensureCompiled(); err != nil {
		// The original compiles inside the render, which is what reports
		// compile errors with the template path.
		return "", prettifyError(t.path, t.dev, err)
	}
	ctx := NewContext(vars, t.blocksForContext(), t.env)
	frame := NewFrame()
	if parentFrame != nil {
		frame = parentFrame.Push(true)
	}
	frame.topLevel = true

	out, err := t.rootFn(t.env, ctx, frame)
	if err != nil {
		// The callback of this render prefixes the template path.
		return "", prettifyError(t.path, t.dev, err)
	}
	return out, nil
}

// blocksForContext returns the blocks registered in the context, keeping the
// order of the template.
func (t *Template) blocksForContext() map[string][]*blockFunc {
	blocks := make(map[string][]*blockFunc, len(t.blocks))
	for name, fn := range t.blocks {
		blocks[name] = []*blockFunc{fn}
	}
	return blocks
}

// blockOrder returns the names of the blocks in definition order.
func (t *Template) blockOrder() []string {
	return t.blockNames
}

// getExported runs the template to collect its exported variables, which is
// what imports use. The rendered output is discarded.
func (t *Template) getExported(parentCtx *Context, parentFrame *Frame, withContext bool) (*Obj, *jsError) {
	if err := t.ensureCompiled(); err != nil {
		return nil, err
	}
	// The original only passes the context and frame along when the import
	// asks for them, so an imported template starts from scratch without
	// them.
	var vars *Obj
	var parent *Frame
	if withContext {
		vars = parentCtx.getVariables()
		parent = parentFrame
	}
	frame := NewFrame()
	if parent != nil {
		frame = parent.Push(false)
	}
	frame.topLevel = true
	ctx := NewContext(vars, t.blocksForContext(), t.env)
	if _, err := t.rootFn(t.env, ctx, frame); err != nil {
		return nil, err
	}
	return ctx.getExported(), nil
}

// installJinjaCompat enables the jinja compatibility layer, which patches
// lookups and parsing process wide, exactly as the original does. It returns
// the function that undoes the patch.
func installJinjaCompat() (uninstall func()) {
	was := jinjaCompatInstalled
	jinjaCompatInstalled = true
	return func() { jinjaCompatInstalled = was }
}
