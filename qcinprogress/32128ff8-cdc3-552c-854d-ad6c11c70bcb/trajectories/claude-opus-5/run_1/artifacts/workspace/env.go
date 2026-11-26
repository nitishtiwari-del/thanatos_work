package jinja

import (
	"strings"
)

// SelectAutoescape mirrors jinja2.select_autoescape.
type SelectAutoescape struct {
	EnabledExtensions  []string
	DisabledExtensions []string
	DefaultForString   bool
	Default            bool
}

// Options holds the Environment constructor arguments.
type Options struct {
	BlockStart          string
	BlockEnd            string
	VariableStart       string
	VariableEnd         string
	CommentStart        string
	CommentEnd          string
	LineStatementPrefix string
	LineCommentPrefix   string
	TrimBlocks          bool
	LstripBlocks        bool
	NewlineSequence     string
	KeepTrailingNewline bool
	Autoescape          bool
	AutoescapeSelect    *SelectAutoescape
	Undefined           UndefinedKind
	Finalize            func(Value) (Value, error)
	Unoptimized         bool
	Extensions          []string
	Loader              Loader
}

type extension struct {
	name  string
	tags  []string
	parse func(*parser) ([]node, error)
}

// Environment is the template environment.
type Environment struct {
	blockStart, blockEnd       string
	variableStart, variableEnd string
	commentStart, commentEnd   string
	lineStatementPrefix        string
	lineCommentPrefix          string
	trimBlocks                 bool
	lstripBlocks               bool
	newlineSequence            string
	keepTrailingNewline        bool
	autoescape                 bool
	autoescapeFn               func(name string, isString bool) bool
	undefinedKind              UndefinedKind
	finalize                   func(Value) (Value, error)
	loader                     Loader
	filters                    map[string]filterFunc
	tests                      map[string]filterFunc
	globals                    *Dict
	extensions                 []*extension
	sandboxed                  bool
	immutable                  bool
	native                     bool
	cache                      map[string]*Template
	policies                   map[string]Value
	i18nNewstyle               bool
	gettextFn                  Func
	ngettextFn                 Func
}

func defaultOr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func newEnvironment(opts Options) (*Environment, error) {
	e := &Environment{
		blockStart:          defaultOr(opts.BlockStart, "{%"),
		blockEnd:            defaultOr(opts.BlockEnd, "%}"),
		variableStart:       defaultOr(opts.VariableStart, "{{"),
		variableEnd:         defaultOr(opts.VariableEnd, "}}"),
		commentStart:        defaultOr(opts.CommentStart, "{#"),
		commentEnd:          defaultOr(opts.CommentEnd, "#}"),
		lineStatementPrefix: opts.LineStatementPrefix,
		lineCommentPrefix:   opts.LineCommentPrefix,
		trimBlocks:          opts.TrimBlocks,
		lstripBlocks:        opts.LstripBlocks,
		newlineSequence:     defaultOr(opts.NewlineSequence, "\n"),
		keepTrailingNewline: opts.KeepTrailingNewline,
		autoescape:          opts.Autoescape,
		undefinedKind:       opts.Undefined,
		finalize:            opts.Finalize,
		loader:              opts.Loader,
		filters:             map[string]filterFunc{},
		tests:               map[string]filterFunc{},
		globals:             NewDict(),
		cache:               map[string]*Template{},
		policies:            map[string]Value{},
	}
	if opts.AutoescapeSelect != nil {
		sel := opts.AutoescapeSelect
		enabled := sel.EnabledExtensions
		if enabled == nil {
			enabled = []string{"html", "htm", "xml"}
		}
		enabledPatterns := make([]string, 0, len(enabled))
		for _, x := range enabled {
			enabledPatterns = append(enabledPatterns, "."+strings.ToLower(strings.TrimLeft(x, ".")))
		}
		disabledPatterns := make([]string, 0, len(sel.DisabledExtensions))
		for _, x := range sel.DisabledExtensions {
			disabledPatterns = append(disabledPatterns, "."+strings.ToLower(strings.TrimLeft(x, ".")))
		}
		e.autoescapeFn = func(name string, isString bool) bool {
			if isString {
				return sel.DefaultForString
			}
			lower := strings.ToLower(name)
			for _, p := range enabledPatterns {
				if strings.HasSuffix(lower, p) {
					return true
				}
			}
			for _, p := range disabledPatterns {
				if strings.HasSuffix(lower, p) {
					return false
				}
			}
			return sel.Default
		}
	}
	if !(e.blockStart != e.variableStart && e.variableStart != e.commentStart) {
		return nil, NewError("AssertionError", "block, variable and comment start strings must be different.")
	}
	switch e.newlineSequence {
	case "\n", "\r", "\r\n":
	default:
		return nil, NewError("AssertionError", `'newline_sequence' must be one of '\n', '\r\n', or '\r'.`)
	}
	installBuiltins(e)
	for _, name := range opts.Extensions {
		if err := e.addExtension(name); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// NewEnvironment creates an environment.
func NewEnvironment(opts Options) (*Environment, error) { return newEnvironment(opts) }

// NewSandboxedEnvironment creates a SandboxedEnvironment.
func NewSandboxedEnvironment(opts Options) (*Environment, error) {
	e, err := newEnvironment(opts)
	if err != nil {
		return nil, err
	}
	e.sandboxed = true
	e.AddGlobal("range", &funcVal{name: "safe_range", fn: safeRange})
	return e, nil
}

// NewImmutableSandboxedEnvironment creates an ImmutableSandboxedEnvironment.
func NewImmutableSandboxedEnvironment(opts Options) (*Environment, error) {
	e, err := NewSandboxedEnvironment(opts)
	if err != nil {
		return nil, err
	}
	e.immutable = true
	return e, nil
}

// NewNativeEnvironment creates a NativeEnvironment.
func NewNativeEnvironment(opts Options) (*Environment, error) {
	e, err := newEnvironment(opts)
	if err != nil {
		return nil, err
	}
	e.native = true
	return e, nil
}

func (e *Environment) addExtension(name string) error {
	switch name {
	case "jinja2.ext.i18n":
		e.extensions = append(e.extensions, i18nExtension(e))
		e.installI18nDefaults()
	case "jinja2.ext.do", "jinja2.ext.ExprStmtExtension":
		e.extensions = append(e.extensions, doExtension())
	case "jinja2.ext.loopcontrols", "jinja2.ext.LoopControlExtension":
		e.extensions = append(e.extensions, loopControlExtension())
	case "jinja2.ext.debug":
		return NewError("ImportError", "cannot import name 'debug' from 'jinja2.ext'")
	default:
		return NewError("ModuleNotFoundError", "No module named "+reprStr(strings.SplitN(name, ".", 2)[0]))
	}
	return nil
}

func (e *Environment) extensionList() []*extension { return e.extensions }

func (e *Environment) hasExtension(name string) bool {
	for _, ext := range e.extensions {
		if ext.name == name {
			return true
		}
	}
	return false
}

// AddFilter registers a filter.
func (e *Environment) AddFilter(name string, fn Func) {
	e.filters[name] = wrapUserFunc(fn)
}

// AddTest registers a test.
func (e *Environment) AddTest(name string, fn Func) {
	e.tests[name] = wrapUserFunc(fn)
}

// AddGlobal registers a global.
func (e *Environment) AddGlobal(name string, v Value) {
	e.globals.setStr(name, v)
}

func wrapUserFunc(fn Func) filterFunc {
	return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		return fn(args, kwargs)
	}
}

func (e *Environment) lexer() *lexer {
	return &lexer{
		blockStart: e.blockStart, blockEnd: e.blockEnd,
		variableStart: e.variableStart, variableEnd: e.variableEnd,
		commentStart: e.commentStart, commentEnd: e.commentEnd,
		lineStatementPrefix: e.lineStatementPrefix,
		lineCommentPrefix:   e.lineCommentPrefix,
		trimBlocks:          e.trimBlocks,
		lstripBlocks:        e.lstripBlocks,
		newlineSequence:     e.newlineSequence,
		keepTrailingNewline: e.keepTrailingNewline,
	}
}

func (e *Environment) newEvalContext(name string) *evalContext {
	return &evalContext{autoescape: e.autoescapeFor(name, name == "")}
}

func (e *Environment) autoescapeFor(name string, isString bool) bool {
	if e.autoescapeFn != nil {
		return e.autoescapeFn(name, isString)
	}
	return e.autoescape
}

// undefined creates an undefined value of the environment's class.
func (e *Environment) undefined(hint string, hasHint bool, obj Value, hasObj bool, name Value, hasName bool) *undefinedVal {
	return newUndefined(e.undefinedKind, hint, hasHint, obj, hasObj, name, hasName)
}

// Parse is Environment.parse: it only runs the lexer and parser, so the checks
// the code generator performs are not applied.
func (e *Environment) Parse(source string) error {
	p, err := newParser(e, source, "")
	if err != nil {
		return err
	}
	_, err = p.parse()
	return err
}

func (e *Environment) parseTemplate(source, name string) (*nTemplate, error) {
	p, err := newParser(e, source, name)
	if err != nil {
		return nil, err
	}
	tmpl, err := p.parse()
	if err != nil {
		return nil, err
	}
	if err := validateTemplate(e, tmpl, name); err != nil {
		return nil, err
	}
	return tmpl, nil
}

// FromString compiles a template from a string.
func (e *Environment) FromString(source string, globals *Dict) (*Template, error) {
	tmpl, err := e.parseTemplate(source, "")
	if err != nil {
		return nil, err
	}
	return e.newTemplate("", tmpl, e.makeGlobals(globals)), nil
}

func (e *Environment) makeGlobals(d *Dict) *Dict {
	out := NewDict()
	for i, k := range e.globals.keys {
		_ = out.Set(k, e.globals.values[i])
	}
	if d != nil {
		for i, k := range d.keys {
			_ = out.Set(k, d.values[i])
		}
	}
	return out
}

func (e *Environment) newTemplate(name string, tmpl *nTemplate, globals *Dict) *Template {
	t := &Template{env: e, name: name, body: tmpl.body, globals: globals,
		blocks: map[string]*blockFunc{}, haveExtends: hasExtends(tmpl.body)}
	for _, b := range findBlocks(tmpl.body) {
		t.blocks[b.name] = &blockFunc{name: b.name, body: b.body, scoped: b.scoped,
			required: b.required, tmpl: t}
	}
	return t
}

// GetTemplate loads a template by name.
func (e *Environment) GetTemplate(name string, globals *Dict) (*Template, error) {
	return e.loadTemplate(name, globals)
}

func (e *Environment) loadTemplate(name string, globals *Dict) (*Template, error) {
	if e.loader == nil {
		return nil, typeErrorf("no loader for this environment specified")
	}
	if t, ok := e.cache[name]; ok {
		if globals != nil {
			for i, k := range globals.keys {
				_ = t.globals.Set(k, globals.values[i])
			}
		}
		return t, nil
	}
	source, err := e.loader.getSource(e, name)
	if err != nil {
		return nil, err
	}
	tmpl, err := e.parseTemplate(source, name)
	if err != nil {
		return nil, err
	}
	t := e.newTemplate(name, tmpl, e.makeGlobals(globals))
	e.cache[name] = t
	return t, nil
}

// SelectTemplate loads the first template that exists.
func (e *Environment) SelectTemplate(names []string, globals *Dict) (*Template, error) {
	if len(names) == 0 {
		return nil, templatesNotFound("Tried to select from an empty list of templates.")
	}
	for _, name := range names {
		t, err := e.loadTemplate(name, globals)
		if err == nil {
			return t, nil
		}
		if !isTemplateNotFound(err) && !isUndefinedError(err) {
			return nil, err
		}
	}
	return nil, templatesNotFound("none of the templates given were found: " + strings.Join(names, ", "))
}

func isUndefinedError(err error) bool {
	e, ok := err.(*Error)
	return ok && e.Class == "UndefinedError"
}

// GetOrSelectTemplate loads a template from a name or a list of names.
func (e *Environment) GetOrSelectTemplate(nameOrList Value, globals *Dict) (*Template, error) {
	return e.getOrSelectTemplateValue(nameOrList, "", globals, nil)
}

func (e *Environment) getOrSelectTemplateValue(v Value, parent string, globals *Dict, tmplNode node) (*Template, error) {
	switch t := v.(type) {
	case strVal:
		return e.getTemplateValue(v, parent, globals)
	case *undefinedVal:
		return nil, t.fail()
	}
	ok, err := Truthy(v)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, templatesNotFound("Tried to select from an empty list of templates.")
	}
	items, err := iterate(v)
	if err != nil {
		return nil, err
	}
	return e.selectTemplateValues(items, globals)
}

func (e *Environment) selectTemplateValues(items []Value, globals *Dict) (*Template, error) {
	if len(items) == 0 {
		return nil, templatesNotFound("Tried to select from an empty list of templates.")
	}
	for _, item := range items {
		t, err := e.getTemplateValue(item, "", globals)
		if err == nil {
			return t, nil
		}
		if !isTemplateNotFound(err) && !isUndefinedError(err) {
			return nil, err
		}
	}
	parts := make([]string, 0, len(items))
	for _, item := range items {
		if u, ok := item.(*undefinedVal); ok {
			parts = append(parts, u.message())
			continue
		}
		s, err := ToString(item)
		if err != nil {
			return nil, err
		}
		parts = append(parts, s)
	}
	return nil, templatesNotFound("none of the templates given were found: " + strings.Join(parts, ", "))
}

// getTemplateValue loads a template from a value that should be a name.
func (e *Environment) getTemplateValue(v Value, parent string, globals *Dict) (*Template, error) {
	if u, ok := v.(*undefinedVal); ok {
		return nil, u.fail()
	}
	name, ok := asString(v)
	if !ok {
		// The loader looks the name up in a mapping, so it must be hashable.
		if _, err := hashKey(v); err != nil {
			return nil, err
		}
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return nil, templateNotFound(s)
	}
	return e.loadTemplate(name, globals)
}

// InstallNullTranslations installs the null translations of the i18n extension.
func (e *Environment) InstallNullTranslations(newstyle bool) {
	e.i18nNewstyle = newstyle
	e.gettextFn = nil
	e.ngettextFn = nil
	e.installI18nGlobals()
}

// InstallGettextCallables installs gettext callables of the i18n extension.
func (e *Environment) InstallGettextCallables(gettext, ngettext Func, newstyle bool) {
	e.i18nNewstyle = newstyle
	e.gettextFn = gettext
	e.ngettextFn = ngettext
	e.installI18nGlobals()
}
