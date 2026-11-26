// Package nunjucks renders nunjucks templates. It is a port of the nunjucks
// template engine: the same template language, the same filters, tests and
// globals, and the same error messages.
//
// A template is rendered through an environment, which holds the loaders that
// find templates and the options that change how they are read and written:
//
//	env := nunjucks.New(nunjucks.DefaultOptions(), nunjucks.NewFileSystemLoader("views"))
//	ctx := nunjucks.NewContext()
//	ctx.Set("username", "james")
//	out, err := env.Render("index.html", ctx)
package nunjucks

import (
	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
	"github.com/mozilla/nunjucks/internal/lexer"
)

// Tags holds the delimiters that open and close the template constructs. An
// empty field keeps the default delimiter.
type Tags struct {
	BlockStart    string
	BlockEnd      string
	VariableStart string
	VariableEnd   string
	CommentStart  string
	CommentEnd    string
}

// Options holds the options of an environment. Use DefaultOptions to get the
// options of a plain environment, which has autoescaping on.
type Options struct {
	// Autoescape escapes the values a template writes.
	Autoescape bool
	// ThrowOnUndefined turns writing an undefined or null value into an
	// error.
	ThrowOnUndefined bool
	// TrimBlocks removes the newline that follows a block tag.
	TrimBlocks bool
	// LstripBlocks removes the whitespace before a block tag.
	LstripBlocks bool
	// Dev keeps the internal trace of an error instead of rewrapping it on
	// its way out of a template.
	Dev bool
	// JinjaCompat installs the Jinja compatibility layer: slice expressions,
	// the Python methods of arrays and objects, and the True, False and None
	// literals.
	JinjaCompat bool
	// Tags holds the delimiters of the template constructs.
	Tags Tags
}

// DefaultOptions returns the options of a plain environment.
func DefaultOptions() Options {
	return Options{Autoescape: true}
}

// Env is a template environment: a set of loaders, a set of options and the
// filters, tests and globals the templates can use.
type Env struct {
	loaders []Loader
	opts    Options

	globals *jsval.Object
	filters map[string]*jsval.Function
	tests   map[string]*jsval.Function

	// caches remembers the templates each loader has already compiled.
	caches []map[string]*Template

	// callDepth counts the calls the templates have entered and not left, so
	// that endless recursion ends with the error the original raises instead
	// of exhausting the stack.
	callDepth int
}

// maxCallDepth is the number of nested calls a render may enter. The original
// is bounded the same way by the stack of the JavaScript engine.
const maxCallDepth = 10000

// enterCall counts one call in, raising the error of a stack that is full.
// The returned function counts it out again.
func (e *Env) enterCall() func() {
	e.callDepth++
	if e.callDepth > maxCallDepth {
		e.callDepth--
		jserr.Throw(&jserr.Err{Name: "RangeError", Message: "Maximum call stack size exceeded"})
	}
	return func() { e.callDepth-- }
}

// New returns an environment that finds its templates with the given loaders.
// With no loader it reads templates from the current directory.
func New(opts Options, loaders ...Loader) *Env {
	if len(loaders) == 0 {
		loaders = []Loader{NewFileSystemLoader()}
	}
	e := &Env{
		loaders: loaders,
		opts:    opts,
		globals: builtinGlobals(),
		filters: map[string]*jsval.Function{},
		tests:   map[string]*jsval.Function{},
		caches:  make([]map[string]*Template, len(loaders)),
	}
	for i := range e.caches {
		e.caches[i] = map[string]*Template{}
	}
	e.addBuiltinFilters()
	e.addBuiltinTests()
	return e
}

// Options returns the options of the environment.
func (e *Env) Options() Options { return e.opts }

// lexerOptions returns the tokenizer options of the environment.
func (e *Env) lexerOptions() lexer.Options {
	return lexer.Options{
		Tags: lexer.Tags{
			BlockStart:    e.opts.Tags.BlockStart,
			BlockEnd:      e.opts.Tags.BlockEnd,
			VariableStart: e.opts.Tags.VariableStart,
			VariableEnd:   e.opts.Tags.VariableEnd,
			CommentStart:  e.opts.Tags.CommentStart,
			CommentEnd:    e.opts.Tags.CommentEnd,
		},
		TrimBlocks:   e.opts.TrimBlocks,
		LstripBlocks: e.opts.LstripBlocks,
	}
}

// AddGlobal makes a value available to every template of the environment.
func (e *Env) AddGlobal(name string, value any) {
	e.globals.Set(name, toValue(value))
}

// getFilter returns a filter, raising an error when it is not there.
func (e *Env) getFilter(name string) *jsval.Function {
	fn := e.filters[name]
	if fn == nil {
		jserr.Throwf("filter not found: %s", name)
	}
	return fn
}

// getTest returns a test, raising an error when it is not there.
func (e *Env) getTest(name string) *jsval.Function {
	fn := e.tests[name]
	if fn == nil {
		jserr.Throwf("test not found: %s", name)
	}
	return fn
}

// Render renders the named template.
func (e *Env) Render(name string, ctx *Context) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = "", recoverErr(r)
		}
	}()
	tmpl, loadErr := e.getTemplate(name, false, "", false)
	if loadErr != nil {
		jserr.Throw(loadErr)
	}
	return jsval.ToString(tmpl.render(ctx.object(), nil)), nil
}

// GetTemplate returns the named template, which the environment keeps so that
// rendering it again does not read it again.
func (e *Env) GetTemplate(name string) (tmpl *Template, err error) {
	defer func() {
		if r := recover(); r != nil {
			tmpl, err = nil, recoverErr(r)
		}
	}()
	tmpl, loadErr := e.getTemplate(name, false, "", false)
	if loadErr != nil {
		return nil, loadErr
	}
	return tmpl, nil
}

// RenderString renders a template given as source text.
func (e *Env) RenderString(src string, ctx *Context) (out string, err error) {
	return e.renderStringAtPath(src, "", ctx)
}

// renderStringAtPath renders template source as if it had been loaded from
// path, which relative template names resolve against.
func (e *Env) renderStringAtPath(src, path string, ctx *Context) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = "", recoverErr(r)
		}
	}()
	tmpl := newTemplate(src, e, path)
	return jsval.ToString(tmpl.render(ctx.object(), nil)), nil
}

// recoverErr turns a recovered panic into an error, letting through the
// panics that are not template errors.
func recoverErr(r any) error {
	if e, ok := r.(*jserr.Err); ok {
		return e
	}
	panic(r)
}

// resolveTemplate resolves a template name against the template that refers
// to it.
func (e *Env) resolveTemplate(loader Loader, parentName, filename string) string {
	rel, ok := loader.(RelativeLoader)
	if !ok || parentName == "" || !rel.IsRelative(filename) {
		return filename
	}
	return rel.Resolve(parentName, filename)
}

// getTemplate finds a template, compiling it right away when eagerCompile is
// set. A template that cannot be found is reported as an error unless
// ignoreMissing is set, in which case an empty template takes its place.
func (e *Env) getTemplate(name string, eagerCompile bool, parentName string, ignoreMissing bool) (*Template, *jserr.Err) {
	for i, loader := range e.loaders {
		if tmpl, ok := e.caches[i][e.resolveTemplate(loader, parentName, name)]; ok && tmpl != nil {
			if eagerCompile {
				tmpl.compile()
			}
			return tmpl, nil
		}
	}

	resolved := name
	for i, loader := range e.loaders {
		resolved = e.resolveTemplate(loader, parentName, resolved)
		src, err := loader.GetSource(resolved)
		if err != nil {
			// A loader that fails to read a template it has found raises the
			// error where it is, it does not report it to the caller.
			jserr.Throwf("%s", err.Error())
		}
		if src == nil {
			continue
		}
		tmpl := newTemplateWithPath(src.Src, e, src.Path, eagerCompile)
		if !src.NoCache {
			e.caches[i][resolved] = tmpl
		}
		return tmpl, nil
	}

	if ignoreMissing {
		return newEmptyTemplate(e), nil
	}
	return nil, jserr.New("template not found: %s", resolved)
}

// getTemplateValue resolves a template reference written in a template, which
// must be a string.
func (e *Env) getTemplateValue(name jsval.Value, eagerCompile bool, parentName string, ignoreMissing bool) (*Template, *jserr.Err) {
	str, ok := name.(string)
	if !ok {
		jserr.Throwf("template names must be a string: %s", jsval.ToString(name))
	}
	return e.getTemplate(str, eagerCompile, parentName, ignoreMissing)
}
