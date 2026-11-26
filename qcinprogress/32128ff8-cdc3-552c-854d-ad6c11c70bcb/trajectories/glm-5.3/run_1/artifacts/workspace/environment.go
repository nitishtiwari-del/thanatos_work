package jinja

import (
	"math/big"
	"sort"
	"strings"
)

// Default delimiters mirror jinja2.defaults.
const (
	defaultBlockStart    = "{%"
	defaultBlockEnd      = "%}"
	defaultVariableStart = "{{"
	defaultVariableEnd   = "}}"
	defaultCommentStart  = "{#"
	defaultCommentEnd    = "#}"
)

// SelectAutoescape configures select_autoescape.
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

// Environment mirrors jinja2.Environment.
type Environment struct {
	envType             string // "", "sandbox", "immutable-sandbox", "native"
	sandboxed           bool
	isImmutable         bool
	native              bool
	blockStart          string
	blockEnd            string
	variableStart       string
	variableEnd         string
	commentStart        string
	commentEnd          string
	lineStatementPrefix string
	lineCommentPrefix   string
	trimBlocks          bool
	lstripBlocks        bool
	newlineSequence     string
	keepTrailingNewline bool
	autoescapeCfg       autoescapeMode
	autoescapeSel       *SelectAutoescape
	undefined           UndefinedKind
	finalize            func(Value) (Value, error)
	optimized           bool
	extensions          map[string]*Extension
	extensionsList      []*Extension
	loader              Loader
	filters             map[string]callable
	tests               map[string]callable
	globals             map[string]Value
	policies            map[string]Value
	cache               map[string]*Template
	gettextCallables    gettextState
}

type autoescapeMode int

const (
	autoescapeConst autoescapeMode = iota
	autoescapeSelect
)

type gettextState struct {
	installed bool
	newstyle  bool
	gettext   Func
	ngettext  Func
	pgettext  Func
	npgettext Func
}

// Extension is one of the i18n, do or loopcontrols extensions.
type Extension struct {
	name string
	tags map[string]bool
	env  *Environment
	kind string

	// parseTag parses a statement tag the extension provides.
	parseTag func(p *parser) (Node, *Error)
}

// NewEnvironment mirrors jinja2.Environment(**options).
func NewEnvironment(opts Options) (*Environment, error) {
	return newEnvironment(opts, "")
}

// NewSandboxedEnvironment mirrors jinja2.sandbox.SandboxedEnvironment.
func NewSandboxedEnvironment(opts Options) (*Environment, error) {
	return newEnvironment(opts, "sandbox")
}

// NewImmutableSandboxedEnvironment mirrors ImmutableSandboxedEnvironment.
func NewImmutableSandboxedEnvironment(opts Options) (*Environment, error) {
	return newEnvironment(opts, "immutable-sandbox")
}

// NewNativeEnvironment mirrors jinja2.nativetypes.NativeEnvironment.
func NewNativeEnvironment(opts Options) (*Environment, error) {
	return newEnvironment(opts, "native")
}

func newEnvironment(opts Options, envType string) (*Environment, error) {
	e := &Environment{
		envType:             envType,
		sandboxed:           envType == "sandbox" || envType == "immutable-sandbox",
		isImmutable:         envType == "immutable-sandbox",
		native:              envType == "native",
		blockStart:          strDefault(opts.BlockStart, defaultBlockStart),
		blockEnd:            strDefault(opts.BlockEnd, defaultBlockEnd),
		variableStart:       strDefault(opts.VariableStart, defaultVariableStart),
		variableEnd:         strDefault(opts.VariableEnd, defaultVariableEnd),
		commentStart:        strDefault(opts.CommentStart, defaultCommentStart),
		commentEnd:          strDefault(opts.CommentEnd, defaultCommentEnd),
		lineStatementPrefix: opts.LineStatementPrefix,
		lineCommentPrefix:   opts.LineCommentPrefix,
		trimBlocks:          opts.TrimBlocks,
		lstripBlocks:        opts.LstripBlocks,
		newlineSequence:     strDefault(opts.NewlineSequence, "\n"),
		keepTrailingNewline: opts.KeepTrailingNewline,
		undefined:           opts.Undefined,
		finalize:            opts.Finalize,
		optimized:           !opts.Unoptimized,
		loader:              opts.Loader,
		cache:               map[string]*Template{},
	}
	if !validNewlineSequence(e.newlineSequence) {
		return nil, &Error{Class: "ValueError",
			Message: "newline_sequence must be one of '\\n', '\\r\\n', or '\\r'"}
	}
	// the original asserts block != variable != comment: a chained
	// comparison, so only the pairs (block, variable) and
	// (variable, comment) are required to differ
	if e.blockStart == e.variableStart || e.variableStart == e.commentStart {
		return nil, &Error{Class: "AssertionError",
			Message: "block, variable and comment start strings must be different."}
	}
	if opts.AutoescapeSelect != nil {
		e.autoescapeCfg = autoescapeSelect
		e.autoescapeSel = opts.AutoescapeSelect
	} else {
		e.autoescapeCfg = autoescapeConst
		if opts.Autoescape {
			e.autoescapeSel = &SelectAutoescape{Default: true}
		}
	}
	e.filters = map[string]callable{}
	e.tests = map[string]callable{}
	e.globals = map[string]Value{}
	e.policies = defaultPolicies()
	registerBuiltinFilters(e)
	registerBuiltinTests(e)
	registerDefaultGlobals(e)
	if e.sandboxed {
		applySandboxDefaults(e)
	}
	e.extensions = map[string]*Extension{}
	for _, name := range opts.Extensions {
		if err := e.addExtension(name); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func strDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func validNewlineSequence(s string) bool {
	return s == "\n" || s == "\r\n" || s == "\r"
}

func defaultPolicies() map[string]Value {
	dumpsKw := NewDict()
	dumpsKw.Set(mkStr("sort_keys"), boolT(true))
	return map[string]Value{
		"compiler.ascii_str":   boolT(true),
		"urlize.rel":           mkStr("noopener"),
		"urlize.target":        noneV,
		"urlize.extra_schemes": noneV,
		"truncate.leeway":      mkInt(big.NewInt(5)),
		"json.dumps_function":  noneV,
		"json.dumps_kwargs":    dumpsKw,
		"ext.i18n.trimmed":     boolT(false),
	}
}

// addExtension mirrors Environment.add_extension for the supported set.
func (e *Environment) addExtension(name string) error {
	if _, ok := e.extensions[name]; ok {
		return nil
	}
	var kind string
	switch name {
	case "jinja2.ext.i18n", "jinja2.ext.InternationalizationExtension":
		kind = "i18n"
	case "jinja2.ext.do", "jinja2.ext.ExprStmtExtension":
		kind = "do"
	case "jinja2.ext.loopcontrols", "jinja2.ext.LoopControlExtension":
		kind = "loopcontrols"
	default:
		return &Error{Class: "ExtensionNotFound",
			Message: "No extension named " + quoteStr(name) + "."}
	}
	ext := &Extension{name: name, env: e, kind: kind}
	switch kind {
	case "i18n":
		ext.tags = map[string]bool{"trans": true}
		ext.parseTag = parseTrans
		e.globals["_"] = &gettextAliasT{}
		e.gettextCallables = gettextState{}
	case "do":
		ext.tags = map[string]bool{"do": true}
		ext.parseTag = parseDo
	case "loopcontrols":
		ext.tags = map[string]bool{"break": true, "continue": true}
		ext.parseTag = parseLoopControl
	}
	e.extensions[name] = ext
	e.extensionsList = append(e.extensionsList, ext)
	return nil
}

// i18nTrimmed reads the ext.i18n.trimmed policy.
func (e *Environment) i18nTrimmed() bool {
	if v, ok := e.policies["ext.i18n.trimmed"].(boolT); ok {
		return bool(v)
	}
	return false
}

// AddFilter sets environment.filters[name].
func (e *Environment) AddFilter(name string, fn Func) {
	e.filters[name] = &customFunc{fn: fn}
}

// AddTest sets environment.tests[name].
func (e *Environment) AddTest(name string, fn Func) {
	e.tests[name] = &customFunc{fn: fn}
}

// AddGlobal sets environment.globals[name].
func (e *Environment) AddGlobal(name string, v Value) {
	e.globals[name] = v
}

// InstallNullTranslations mirrors install_null_translations.
// InstallNullTranslations installs gettext.NullTranslations, whose
// callables return the messages as they are, wrapped like the original
// when the new style is selected.
func (e *Environment) InstallNullTranslations(newstyle bool) {
	gt, _ := nullGettextValue.(*pyFuncT)
	ngt, _ := nullNgettextValue.(*pyFuncT)
	pgt, _ := nullPgettextValue.(*pyFuncT)
	npgt, _ := nullNpgettextValue.(*pyFuncT)
	if e.i18nExtension() == nil {
		return
	}
	e.gettextCallables = gettextState{installed: true, newstyle: newstyle,
		gettext: gt.fn, ngettext: ngt.fn, pgettext: pgt.fn, npgettext: npgt.fn}
	if newstyle {
		e.globals["gettext"] = &newstyleGettextT{fn: gt.fn}
		e.globals["ngettext"] = &newstyleNgettextT{fn: ngt.fn}
		e.globals["pgettext"] = &newstylePgettextT{fn: pgt.fn}
		e.globals["npgettext"] = &newstyleNpgettextT{fn: npgt.fn}
	} else {
		e.globals["gettext"] = nullGettextValue
		e.globals["ngettext"] = nullNgettextValue
		e.globals["pgettext"] = nullPgettextValue
		e.globals["npgettext"] = nullNpgettextValue
	}
}

// InstallGettextCallables mirrors install_gettext_callables.
func (e *Environment) InstallGettextCallables(gettext, ngettext Func, newstyle bool) {
	if e.i18nExtension() == nil {
		return
	}
	e.gettextCallables = gettextState{installed: true, newstyle: newstyle,
		gettext: gettext, ngettext: ngettext}
	if newstyle {
		e.globals["gettext"] = &newstyleGettextT{fn: gettext}
		e.globals["ngettext"] = &newstyleNgettextT{fn: ngettext}
	} else {
		e.globals["gettext"] = NewFunc("gettext", gettext)
		e.globals["ngettext"] = NewFunc("ngettext", ngettext)
	}
	// the original always updates the pair, leaving them None when
	// no such callables were given.
	e.globals["pgettext"] = noneV
	e.globals["npgettext"] = noneV
}

func (e *Environment) i18nExtension() *Extension {
	for _, ext := range e.extensionsList {
		if ext.kind == "i18n" {
			return ext
		}
	}
	return nil
}

func nullGettext(args []Value) (Value, error) {
	return args[0], nil
}

func nullNgettext(args []Value) (Value, error) {
	// NullTranslations.ngettext returns the singular form for 1.
	if eqValues(args[2], mkInt(big.NewInt(1))) {
		return args[0], nil
	}
	return args[1], nil
}

// nullPgettext mirrors NullTranslations.pgettext: the message as is.
func nullPgettext(args []Value) (Value, error) {
	return args[1], nil
}

// nullNpgettext mirrors NullTranslations.npgettext.
func nullNpgettext(args []Value) (Value, error) {
	if eqValues(args[3], mkInt(big.NewInt(1))) {
		return args[1], nil
	}
	return args[2], nil
}

// nullGettextValue and nullNgettextValue are the NullTranslations
// callables with their Python signatures, so calls with the wrong
// number of arguments fail like the original's.
var nullGettextValue = newSigFunc("gettext",
	sig("gettext", required("message")), Func(func(args []Value, kwargs *Dict) (Value, error) {
		return nullGettext(args)
	}))

var nullNgettextValue = newSigFunc("ngettext",
	sig("ngettext", required("singular"), required("plural"), required("n")),
	Func(func(args []Value, kwargs *Dict) (Value, error) {
		return nullNgettext(args)
	}))

var nullPgettextValue = newSigFunc("pgettext",
	sig("pgettext", required("context"), required("message")),
	Func(func(args []Value, kwargs *Dict) (Value, error) {
		return nullPgettext(args)
	}))

var nullNpgettextValue = newSigFunc("npgettext",
	sig("npgettext", required("context"), required("singular"),
		required("plural"), required("n")),
	Func(func(args []Value, kwargs *Dict) (Value, error) {
		return nullNpgettext(args)
	}))

// UndefinedKind selects the class an environment uses for undefined values.
type UndefinedKind int

const (
	DefaultUndefined UndefinedKind = iota
	StrictUndefined
	ChainableUndefined
	DebugUndefined
)

func (e *Environment) undefinedClassName() string {
	switch e.undefined {
	case StrictUndefined:
		return "StrictUndefined"
	case ChainableUndefined:
		return "ChainableUndefined"
	case DebugUndefined:
		return "DebugUndefined"
	}
	return "Undefined"
}

// autoescapeFor evaluates the environment's autoescape setting for a
// template name, like select_autoescape.
func (e *Environment) autoescapeFor(name string) bool {
	if e.autoescapeSel == nil {
		return false
	}
	if e.autoescapeCfg == autoescapeConst {
		return e.autoescapeSel.Default
	}
	sel := e.autoescapeSel
	if name == "" {
		return sel.DefaultForString
	}
	lname := strings.ToLower(name)
	for _, ext := range sel.EnabledExtensions {
		if strings.HasSuffix(lname, patternFor(ext)) {
			return true
		}
	}
	for _, ext := range sel.DisabledExtensions {
		if strings.HasSuffix(lname, patternFor(ext)) {
			return false
		}
	}
	return sel.Default
}

// patternFor builds the ".ext" pattern select_autoescape matches with.
func patternFor(ext string) string {
	e := strings.TrimPrefix(strings.ToLower(ext), ".")
	if e == "" {
		return "."
	}
	return "." + e
}

// Parse mirrors Environment.parse.
func (e *Environment) Parse(source string) error {
	_, err := e.parseSource(source)
	return err2Public(err)
}

// parseSource lexes and parses a template into an AST.
func (e *Environment) parseSource(source string) (*TemplateNode, *Error) {
	p, err := newParser(e, source, "", source)
	if err != nil {
		return nil, err
	}
	return p.parse()
}

// FromString mirrors Environment.from_string.
func (e *Environment) FromString(source string, globals *Dict) (*Template, error) {
	t, err := e.fromString(source, globals)
	return t, err2Public(err)
}

func (e *Environment) fromString(source string, globals *Dict) (*Template, *Error) {
	ast, perr := e.parseSource(source)
	if perr != nil {
		return nil, perr
	}
	code, cerr := compileTemplate(e, ast, "", source)
	if cerr != nil {
		return nil, cerr
	}
	t := &Template{env: e, code: code, globals: makeTemplateGlobals(e, globals)}
	return t, nil
}

// GetTemplate mirrors Environment.get_template.
func (e *Environment) GetTemplate(name string, globals *Dict) (*Template, error) {
	t, err := e.getTemplate(name, globals)
	return t, err2Public(err)
}

func (e *Environment) getTemplate(name string, globals *Dict) (*Template, *Error) {
	if name == "" {
		return nil, typeError("no template name provided")
	}
	return e.loadTemplate(name, globals)
}

// SelectTemplate mirrors Environment.select_template.
func (e *Environment) SelectTemplate(names []string, globals *Dict) (*Template, error) {
	t, err := e.selectTemplate(names, globals)
	return t, err2Public(err)
}

func (e *Environment) selectTemplate(names []string, globals *Dict) (*Template, *Error) {
	if len(names) == 0 {
		return nil, templatesNotFound("Tried to select from an empty list of templates.", nil)
	}
	var missing []Value
	for _, name := range names {
		t, err := e.loadTemplate(name, globals)
		if err != nil {
			if err.Class == "TemplateNotFound" {
				missing = append(missing, mkStr(name))
				continue
			}
			return nil, err
		}
		return t, nil
	}
	return nil, templatesNotFound("", missing)
}

// GetOrSelectTemplate mirrors Environment.get_or_select_template.
func (e *Environment) GetOrSelectTemplate(nameOrList Value, globals *Dict) (*Template, error) {
	t, err := e.getOrSelectTemplate(nameOrList, globals)
	return t, err2Public(err)
}

func (e *Environment) getOrSelectTemplate(nameOrList Value, globals *Dict) (*Template, *Error) {
	switch v := nameOrList.(type) {
	case *undefinedT:
		return nil, v.fail(nil)
	case strT:
		return e.getTemplate(v.s, globals)
	case *Template:
		return v, nil
	case *listT, tupleT:
		items, _, gerr := iterableItems(nameOrList, true)
		if gerr != nil {
			return nil, gerr
		}
		names := make([]string, 0, len(items))
		for _, item := range items {
			s, ok := item.(strT)
			if !ok {
				return nil, typeError("expected a str or a list of str, not %s", TypeName(item))
			}
			names = append(names, s.s)
		}
		return e.selectTemplate(names, globals)
	}
	return nil, typeError("expected a str or a list of str, not %s", TypeName(nameOrList))
}

// loadTemplate mirrors _load_template: loader, cache and error handling.
func (e *Environment) loadTemplate(name string, globals *Dict) (*Template, *Error) {
	if e.loader == nil {
		return nil, typeError("no loader for this environment specified")
	}
	if t, ok := e.cache[name]; ok {
		if globals != nil {
			for _, entry := range globals.entries {
				t.globals[entry.key.(strT).s] = entry.val
			}
		}
		return t, nil
	}
	source, ok := e.loader.loadSource(name)
	if !ok {
		return nil, templateNotFound(name)
	}
	ast, perr := e.parseSource(source)
	if perr != nil {
		return nil, perr
	}
	code, cerr := compileTemplate(e, ast, name, source)
	if cerr != nil {
		return nil, cerr
	}
	t := &Template{env: e, code: code, globals: makeTemplateGlobals(e, globals)}
	e.cache[name] = t
	return t, nil
}

// getTemplateValue loads a template from a value, like
// environment.get_template called from template code.
func (e *Environment) getTemplateValue(name Value, parent string) (*Template, *Error) {
	if t, ok := name.(*Template); ok {
		return t, nil
	}
	if u, ok := name.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	s, ok := name.(strT)
	if !ok {
		return nil, typeError("no template name provided")
	}
	return e.loadTemplate(s.s, nil)
}

func (e *Environment) selectTemplateValue(names Value, parent string) (*Template, *Error) {
	if u, ok := names.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	items, ok, gerr := iterableItems(names, true)
	if gerr != nil {
		return nil, gerr
	}
	if !ok {
		return nil, typeError("expected a list of str, not %s", TypeName(names))
	}
	var missing []Value
	for _, item := range items {
		if t, ok := item.(*Template); ok {
			return t, nil
		}
		s, ok := item.(strT)
		if !ok {
			return nil, typeError("expected a str or a list of str, not %s", TypeName(item))
		}
		t, err := e.loadTemplate(s.s, nil)
		if err != nil {
			if err.Class == "TemplateNotFound" {
				missing = append(missing, item)
				continue
			}
			return nil, err
		}
		return t, nil
	}
	return nil, templatesNotFound("", missing)
}

func (e *Environment) getOrSelectTemplateValue(v Value, parent string) (*Template, *Error) {
	switch x := v.(type) {
	case *undefinedT:
		return nil, x.fail(nil)
	case strT:
		return e.getTemplateValue(v, parent)
	case *Template:
		return x, nil
	}
	return e.selectTemplateValue(v, parent)
}

func makeTemplateGlobals(e *Environment, globals *Dict) map[string]Value {
	g := map[string]Value{}
	for k, v := range e.globals {
		g[k] = v
	}
	if globals != nil {
		for _, entry := range globals.entries {
			g[entry.key.(strT).s] = entry.val
		}
	}
	return g
}

// templateCode is a compiled template.
type templateCode struct {
	env      *Environment
	name     string
	root     *compiledFunc
	blocks   map[string]*compiledFunc
	template *Template
}

// Template mirrors jinja2.Template.
type Template struct {
	env     *Environment
	code    *templateCode
	globals map[string]Value
	module  *moduleT
}

// Name returns the template name ("" for none).
func (t *Template) Name() string { return t.code.name }

// Render renders the template to a string.
func (t *Template) Render(vars *Dict) (string, error) {
	s, err := t.renderInternal(vars)
	return s, err2Public(err)
}

// RenderValue renders and returns the value (native environments).
func (t *Template) RenderValue(vars *Dict) (Value, error) {
	v, err := t.renderValue(vars)
	return v, err2Public(err)
}

func (t *Template) renderInternal(vars *Dict) (string, *Error) {
	v, err := t.renderValue(vars)
	if err != nil {
		return "", err
	}
	s, err2 := strOfErr(v)
	if err2 != nil {
		return "", err2
	}
	return s, nil
}

func (t *Template) renderValue(vars *Dict) (Value, *Error) {
	ctx := t.newContext(vars, false, nil)
	items, err := t.code.root.run(ctx, nil)
	if err != nil {
		return nil, err
	}
	if t.env.native {
		return nativeResult(items), nil
	}
	return mkStr(concatItems(items)), nil
}

// newContext mirrors Template.new_context.
func (t *Template) newContext(vars *Dict, shared bool, locals map[string]Value) *Context {
	var varsMap map[string]Value
	if vars != nil {
		varsMap = map[string]Value{}
		for _, entry := range vars.entries {
			varsMap[entry.key.(strT).s] = entry.val
		}
	}
	blocks := map[string][]*compiledFunc{}
	for k, v := range t.code.blocks {
		blocks[k] = []*compiledFunc{v}
	}
	return newContext(t.env, t.code.name, blocks, varsMap, shared, t.globals, locals)
}

// MakeModule mirrors Template.make_module.
func (t *Template) MakeModule(vars *Dict) (*Module, error) {
	ctx := t.newContext(vars, false, nil)
	m, err := t.makeModuleCtx(ctx)
	return &Module{mod: m}, err2Public(err)
}

// DefaultModule mirrors Template.module.
func (t *Template) DefaultModule() (*Module, error) {
	m, err := t.defaultModuleFor(nil)
	return &Module{mod: m}, err2Public(err)
}

func (t *Template) makeModuleCtx(ctx *Context) (*moduleT, *Error) {
	items, err := t.code.root.run(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &moduleT{bodyStream: items, exported: ctx.getExported(), name: t.code.name}, nil
}

// defaultModuleFor mirrors _get_default_module.
func (t *Template) defaultModuleFor(ctx *Context) (*moduleT, *Error) {
	if ctx != nil {
		var keys []string
		for k := range ctx.globalsKeys {
			if _, ok := t.globals[k]; !ok {
				keys = append(keys, k)
			}
		}
		if len(keys) > 0 {
			sort.Strings(keys)
			vars := map[string]Value{}
			for _, k := range keys {
				vars[k] = ctx.parent[k]
			}
			c := newContext(t.env, t.code.name, map[string][]*compiledFunc{},
				vars, false, t.globals, nil)
			return t.makeModuleCtx(c)
		}
	}
	if t.module == nil {
		m, err := t.makeModuleCtx(t.newContext(nil, false, nil))
		if err != nil {
			return nil, err
		}
		t.module = m
	}
	return t.module, nil
}

// Module wraps a rendered template module.
type Module struct {
	mod *moduleT
}

func (m *Module) String() string { return strOf(m.mod) }

func (m *Module) Get(name string) (Value, bool) {
	v, ok := m.mod.exported[name]
	return v, ok
}

func (m *Module) Value() Value { return m.mod }

// Call calls a callable value as Python code calling it would.
func Call(fn Value, args []Value, kwargs *Dict) (Value, error) {
	v, err := callValue(nil, fn, args, kwargs)
	return v, err2Public(err)
}

// err2Public maps an internal error to the public API error.
func err2Public(err *Error) error {
	if err == nil {
		return nil
	}
	return err
}

// Template values flow through template code (includes, selection).
func (*Template) value() {}
