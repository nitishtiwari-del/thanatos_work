package jinja

// Func is a Go callable used as a filter, test or global.
type Func func(args []Value, kwargs *Dict) (Value, error)

// NewFunc makes a Go function callable from templates.
func NewFunc(name string, fn Func) Value {
	return &pyFuncT{name: name, fn: fn}
}

// newSigFunc builds a callable value whose argument errors match the
// Python function with the given signature.
func newSigFunc(name string, s *pySignature, fn Func) Value {
	return &pyFuncT{name: name, fn: fn, sig: s}
}

// callable is anything the environment can call as a filter, test or
// callable value.
type callable interface {
	call(c *Context, pos []Value, kw *Dict) (Value, *Error)
}

// customFunc wraps a Go Func added through AddFilter or AddTest.
type customFunc struct {
	fn Func
}

func (c *customFunc) call(ctx *Context, pos []Value, kw *Dict) (Value, *Error) {
	if kw == nil {
		kw = NewDict()
	}
	v, err := c.fn(pos, kw)
	if err != nil {
		return nil, err2Error(err)
	}
	return v, nil
}

// builtinFunc wraps a built-in filter or test with its Python signature.
type builtinFunc struct {
	name string
	impl func(c *Context, pos []Value, kw *Dict) (Value, *Error)
	sig  *pySignature
}

func (b *builtinFunc) call(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	if b.sig != nil {
		if err := checkCallArgs(b.sig, pos, kw); err != nil {
			return nil, err
		}
	}
	if kw == nil {
		kw = NewDict()
	}
	if b.sig != nil && !b.sig.hasVarargs {
		// Bind positional arguments to their parameter names and fill
		// in the defaults of the parameters left unbound, so the
		// implementation reads everything from the keyword mapping.
		// The bound mapping is a copy: the caller's keyword arguments
		// stay its own, like a Python call builds a fresh mapping.
		// Filters with *args receive the arguments as passed, like
		// prepare_map and prepare_select_or_reject forward them.
		bound := NewDict()
		for _, e := range kw.entries {
			bound.Set(e.key, e.val)
		}
		kw = bound
		params := b.sig.positional()
		nImpl := b.sig.implicit
		for i, p := range params {
			if i < nImpl {
				continue
			}
			if i-nImpl < len(pos) {
				if _, ok := kw.Get(mkStr(p.name)); !ok {
					kw.Set(mkStr(p.name), pos[i-nImpl])
				}
				continue
			}
			if _, ok := kw.Get(mkStr(p.name)); !ok {
				if p.hasDef || p.isKwOnly {
					kw.Set(mkStr(p.name), p.def)
				}
			}
		}
		for _, p := range b.sig.kwOnly() {
			if _, ok := kw.Get(mkStr(p.name)); !ok && p.hasDef {
				kw.Set(mkStr(p.name), p.def)
			}
		}
		if len(pos)+nImpl > len(params) {
			pos = pos[len(params)-nImpl:]
		} else {
			pos = nil
		}
		// The first positional argument of a filter is the value; keep
		// it first in the list the implementation sees.
		if len(params) > nImpl {
			v, _ := kw.Get(mkStr(params[nImpl].name))
			pos = append([]Value{v}, pos...)
		}
	}
	return b.impl(c, pos, kw)
}

// callCallable invokes a filter, test or callable value.
func callCallable(ctx *Context, fn callable, pos []Value, kw *Dict) (Value, *Error) {
	return fn.call(ctx, pos, kw)
}

// Loader loads template sources.
type Loader interface {
	loadSource(name string) (string, bool)
}

type dictLoaderT struct {
	templates map[string]string
}

func (d *dictLoaderT) loadSource(name string) (string, bool) {
	s, ok := d.templates[name]
	return s, ok
}

// DictLoader mirrors jinja2.DictLoader.
func DictLoader(templates map[string]string) Loader {
	return &dictLoaderT{templates: templates}
}

type functionLoaderT struct {
	load func(name string) (string, bool)
}

func (f *functionLoaderT) loadSource(name string) (string, bool) {
	return f.load(name)
}

// FunctionLoader mirrors jinja2.FunctionLoader.
func FunctionLoader(load func(name string) (source string, ok bool)) Loader {
	return &functionLoaderT{load: load}
}

type choiceLoaderT struct {
	loaders []Loader
}

func (c *choiceLoaderT) loadSource(name string) (string, bool) {
	for _, l := range c.loaders {
		if s, ok := l.loadSource(name); ok {
			return s, true
		}
	}
	return "", false
}

// ChoiceLoader mirrors jinja2.ChoiceLoader.
func ChoiceLoader(loaders ...Loader) Loader {
	return &choiceLoaderT{loaders: loaders}
}

type prefixLoaderT struct {
	mapping   map[string]Loader
	delimiter string
}

func (p *prefixLoaderT) loadSource(name string) (string, bool) {
	i := indexOf(p.delimiter, name)
	if i < 0 {
		return "", false
	}
	l, ok := p.mapping[name[:i]]
	if !ok {
		return "", false
	}
	return l.loadSource(name[i+len(p.delimiter):])
}

func indexOf(sep, s string) int {
	for i := 0; i+len(sep) <= len(s); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}

// PrefixLoader mirrors jinja2.PrefixLoader.
func PrefixLoader(mapping map[string]Loader, delimiter string) Loader {
	if delimiter == "" {
		delimiter = "/"
	}
	return &prefixLoaderT{mapping: mapping, delimiter: delimiter}
}
