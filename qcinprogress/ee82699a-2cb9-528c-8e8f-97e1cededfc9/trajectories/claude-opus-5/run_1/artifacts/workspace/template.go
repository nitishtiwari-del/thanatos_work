// The page template classes, ported from chameleon/template.py and
// chameleon/zpt/template.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// booleanHTMLAttributes is BOOLEAN_HTML_ATTRIBUTES.
var booleanHTMLAttributes = []string{
	"compact", "nowrap", "ismap", "declare", "noshade", "checked",
	"disabled", "readonly", "multiple", "selected", "noresize", "defer",
}

// outStream is the template output stream.
type outStream struct {
	parts []py.Value
}

func (o *outStream) addString(s string) {
	if s == "" {
		return
	}
	o.parts = append(o.parts, py.NewStr(s))
}

func (o *outStream) addValue(v py.Value) {
	o.parts = append(o.parts, v)
}

// join concatenates the stream, as chameleon.utils.join does.
func (o *outStream) join() (string, error) {
	var b strings.Builder
	for i, p := range o.parts {
		s, ok := py.AsStr(p)
		if !ok {
			return "", py.TypeErrorf(
				"sequence item %d: expected str instance, %s found",
				i, py.TypeName(p))
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// Template is a page template.
type Template struct {
	py.Host

	filename string
	body     string
	hasBody  bool
	mode     string
	isFile   bool
	textFile bool

	defaultExpression          string
	encoding                   string
	hasEncoding                bool
	booleanAttributes          map[string]bool
	hasBooleanAttributes       bool
	implicitI18NTranslate      bool
	implicitI18NAttributes     map[string]bool
	trimAttributeSpace         bool
	enableDataAttributes       bool
	enableCommentInterpolation bool
	restrictedNamespace        bool
	strict                     bool
	translate                  py.Value
	onErrorHandler             py.Value
	valueRepr                  func(py.Value) (py.Value, error)
	extraBuiltins              []Var

	searchPath      []string
	prependRelative bool

	contentType     string
	contentEncoding string

	cooked          bool
	cookErr         error
	compiledProgram *compiled
	loaderValue     py.Value
	macrosValue     py.Value
}

const defaultContentType = "text/html"

func newTemplate(opts Options, mode string, isFile bool) *Template {
	t := &Template{
		mode:                       mode,
		isFile:                     isFile,
		defaultExpression:          "python",
		enableCommentInterpolation: true,
		restrictedNamespace:        true,
		strict:                     true,
		prependRelative:            true,
	}
	t.applyOptions(opts)
	return t
}

func (t *Template) applyOptions(opts Options) {
	if opts.Filename != "" {
		t.filename = opts.Filename
	}
	if opts.DefaultExpression != "" {
		t.defaultExpression = opts.DefaultExpression
	}
	if opts.Encoding != "" {
		t.encoding = opts.Encoding
		t.hasEncoding = true
	}
	if opts.BooleanAttributes != nil {
		t.booleanAttributes = map[string]bool{}
		for _, n := range opts.BooleanAttributes {
			t.booleanAttributes[n] = true
		}
		t.hasBooleanAttributes = true
	}
	t.implicitI18NTranslate = opts.ImplicitI18nTranslate
	t.implicitI18NAttributes = map[string]bool{}
	for _, n := range opts.ImplicitI18nAttributes {
		t.implicitI18NAttributes[n] = true
	}
	t.trimAttributeSpace = opts.TrimAttributeSpace
	t.enableDataAttributes = opts.EnableDataAttributes
	t.enableCommentInterpolation = !opts.DisableCommentInterpolation
	t.restrictedNamespace = !opts.UnrestrictedNamespace
	t.strict = !opts.NotStrict
	if opts.Translate != nil {
		t.translate = opts.Translate
	}
	if opts.OnErrorHandler != nil {
		t.onErrorHandler = opts.OnErrorHandler
	}
	if opts.ValueRepr != nil {
		t.valueRepr = opts.ValueRepr
	} else {
		t.valueRepr = defaultValueRepr
	}
	t.extraBuiltins = opts.ExtraBuiltins
	t.searchPath = append([]string{}, opts.SearchPath...)
	t.prependRelative = !opts.NoRelativeSearchPath
}

// builtins returns the template builtin namespace.
func (t *Template) builtins() map[string]py.Value {
	d := map[string]py.Value{
		"template": t,
		"macros":   t.macros(),
		"nothing":  py.None,
	}
	if t.isFile {
		d["__loader"] = t.loader()
	}
	for _, v := range t.extraBuiltins {
		d[v.Name] = v.Value
	}
	return d
}

func (t *Template) macros() py.Value {
	if t.macrosValue == nil {
		t.macrosValue = &macrosValue{tpl: t}
	}
	return t.macrosValue
}

func (t *Template) loader() py.Value {
	if t.loaderValue == nil {
		search := append([]string{}, t.searchPath...)
		if t.prependRelative {
			search = append([]string{filepath.Dir(t.filename)}, search...)
		}
		l := &Loader{searchPath: search, registry: map[string]*Template{}}
		l.opts = t.options()
		l.textFile = t.textFile
		l.mode = t.mode
		t.loaderValue = py.NewFunc("load", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			if len(args) != 1 {
				return nil, py.TypeErrorf("load() takes exactly one argument (%d given)",
					len(args))
			}
			spec, ok := py.AsStr(args[0])
			if !ok {
				return nil, py.TypeErrorf("expected str, not %s", py.TypeName(args[0]))
			}
			sub, err := l.loadTemplate(spec)
			if err != nil {
				return nil, err
			}
			return sub, nil
		})
	}
	return t.loaderValue
}

// options reconstructs the keyword arguments passed on to loaded templates.
func (t *Template) options() Options {
	o := Options{
		DefaultExpression:           t.defaultExpression,
		Encoding:                    t.encoding,
		ImplicitI18nTranslate:       t.implicitI18NTranslate,
		TrimAttributeSpace:          t.trimAttributeSpace,
		EnableDataAttributes:        t.enableDataAttributes,
		DisableCommentInterpolation: !t.enableCommentInterpolation,
		UnrestrictedNamespace:       !t.restrictedNamespace,
		NotStrict:                   !t.strict,
		Translate:                   t.translate,
		OnErrorHandler:              t.onErrorHandler,
		ValueRepr:                   t.valueRepr,
		ExtraBuiltins:               t.extraBuiltins,
		SearchPath:                  t.searchPath,
		NoRelativeSearchPath:        !t.prependRelative,
	}
	if t.hasBooleanAttributes {
		for n := range t.booleanAttributes {
			o.BooleanAttributes = append(o.BooleanAttributes, n)
		}
	}
	for n := range t.implicitI18NAttributes {
		o.ImplicitI18nAttributes = append(o.ImplicitI18nAttributes, n)
	}
	return o
}

// write sets the content type and encoding and compiles the body.
func (t *Template) write(body string, isBytes bool, raw []byte) error {
	var contentType, encoding string
	if isBytes {
		doc, enc, ct, err := readBytes(raw, "utf-8")
		if err != nil {
			return err
		}
		body, encoding, contentType = doc, enc, ct
	} else if strings.HasPrefix(body, "<?xml") {
		contentType = "text/xml"
		encoding = readXMLEncoding([]byte(body))
	} else {
		contentType, encoding = detectEncoding(body, "utf-8")
	}
	if contentType == "" {
		contentType = defaultContentType
	}
	t.contentType = contentType
	t.contentEncoding = encoding
	return t.cook(body)
}

// cook parses and compiles the template body.
func (t *Template) cook(body string) error {
	t.body = body
	t.hasBody = true
	boolean := t.booleanAttributes
	if t.contentType != "text/xml" {
		if !t.hasBooleanAttributes {
			boolean = map[string]bool{}
			for _, n := range booleanHTMLAttributes {
				boolean[n] = true
			}
		}
		body = strings.ReplaceAll(body, "\r\n", "\n")
		body = strings.ReplaceAll(body, "\r", "\n")
	}
	if boolean == nil {
		boolean = map[string]bool{}
	}
	opts := &programOptions{
		escape:                     t.mode == "xml",
		booleanAttributes:          boolean,
		implicitI18NTranslate:      t.implicitI18NTranslate,
		implicitI18NAttributes:     t.implicitI18NAttributes,
		trimAttributeSpace:         t.trimAttributeSpace,
		enableDataAttributes:       t.enableDataAttributes,
		enableCommentInterpolation: t.enableCommentInterpolation,
		restrictedNamespace:        t.restrictedNamespace,
	}
	filename := t.filename
	if filename == "" {
		filename = "<string>"
	}
	program, err := newMacroProgram(body, t.mode, filename, opts)
	if err != nil {
		return t.normalizeError(err)
	}
	c := newCompiler(t)
	prog, err := c.compileProgram(program)
	if err != nil {
		return t.normalizeError(err)
	}
	t.compiledProgram = prog
	t.cooked = true
	return nil
}

// normalizeError sets the template file name on template errors.
func (t *Template) normalizeError(err error) error {
	if te, ok := err.(*templateError); ok {
		filename := t.filename
		if filename == "" {
			filename = "<string>"
		}
		te.token.SetFilename(filename)
	}
	if e, ok := err.(*undefinedPrefixError); ok {
		return py.Raise("KeyError", py.NewStr(e.Error()))
	}
	if e, ok := err.(*lookupError); ok {
		return py.Raise("LookupError", py.NewStr(e.msg))
	}
	return err
}

// cookCheck compiles a file template on first use.
func (t *Template) cookCheck() error {
	if t.cooked {
		return nil
	}
	if t.cookErr != nil {
		return t.cookErr
	}
	if !t.isFile {
		return nil
	}
	data, err := os.ReadFile(t.filename)
	if err != nil {
		exc := py.NewOSError(py.FileNotFoundType, 2,
			"No such file or directory", t.filename)
		if !os.IsNotExist(err) {
			exc = py.NewOSError(py.OSErrorType, 5, "Input/output error", t.filename)
		}
		t.cookErr = exc
		return exc
	}
	doc, encoding, contentType, err := readBytes(data, "utf-8")
	if err != nil {
		t.cookErr = err
		return err
	}
	if contentType == "" {
		contentType = defaultContentType
	}
	t.contentType = contentType
	t.contentEncoding = encoding
	if err := t.cook(doc); err != nil {
		t.cookErr = err
		return err
	}
	return nil
}

// Filename is template.filename.
func (t *Template) Filename() string {
	if t.filename == "" {
		return "<string>"
	}
	return t.filename
}

// ContentType is template.content_type.
func (t *Template) ContentType() (ct string, err error) {
	defer guard(&err)
	if err := t.cookCheck(); err != nil {
		return "", wrapError(err)
	}
	return t.contentType, nil
}

// ContentEncoding is template.content_encoding.
func (t *Template) ContentEncoding() (enc string, err error) {
	defer guard(&err)
	if err := t.cookCheck(); err != nil {
		return "", wrapError(err)
	}
	return t.contentEncoding, nil
}

// MacroNames is template.macros.names.
func (t *Template) MacroNames() (names []string, err error) {
	defer guard(&err)
	if err := t.cookCheck(); err != nil {
		return nil, wrapError(err)
	}
	out := append([]string{}, t.compiledProgram.names...)
	return out, nil
}

// Render renders the template.
func (t *Template) Render(vars ...Var) (out string, err error) {
	defer guard(&err)
	s, err := t.render(vars)
	if err != nil {
		return "", err
	}
	return s, nil
}

// RenderBytes renders the template and encodes the result.
func (t *Template) RenderBytes(vars ...Var) (out []byte, err error) {
	defer guard(&err)
	s, err := t.render(vars)
	if err != nil {
		return nil, err
	}
	enc := t.encoding
	if enc == "" {
		enc = "utf-8"
	}
	b, encErr := py.Encode(s, enc, "strict")
	if encErr != nil {
		return nil, wrapError(encErr)
	}
	return b, nil
}

func (t *Template) render(vars []Var) (string, error) {
	if err := t.cookCheck(); err != nil {
		return "", wrapError(err)
	}
	scope := py.NewScope()
	var encodingVar string
	hasEncodingVar := false
	var translateVar py.Value
	for _, v := range vars {
		if v.Name == "encoding" {
			if s, ok := py.AsStr(v.Value); ok {
				encodingVar = s
				hasEncodingVar = true
			}
			continue
		}
		if v.Name == "translate" {
			translateVar = v.Value
		}
		scope.ScopeSetLocal(v.Name, v.Value)
	}
	translate := translateVar
	if translate == nil || py.IsNone(translate) {
		translate = t.translate
	}
	if translate == nil {
		translate = newSimpleTranslate()
	}
	encoding := t.encoding
	if hasEncodingVar {
		encoding = encodingVar
	}
	var decode py.Value
	if encoding != "" {
		inner := translate
		enc := encoding
		translate = py.NewFunc("translate", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			if len(args) > 0 {
				if b, ok := py.AsBytes(args[0]); ok {
					s, err := py.Decode(b, enc, "strict")
					if err != nil {
						return nil, err
					}
					args = append([]py.Value{py.NewStr(s)}, args[1:]...)
				}
			}
			return py.Call(inner, args, kwargs)
		})
		decode = py.NewFunc("decode", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			if len(args) != 1 {
				return nil, py.TypeErrorf("decode() takes exactly one argument (%d given)",
					len(args))
			}
			b, ok := py.AsBytes(args[0])
			if !ok {
				return nil, py.TypeErrorf("decode() argument must be bytes, not %s",
					py.TypeName(args[0]))
			}
			s, err := py.Decode(b, enc, "ignore")
			if err != nil {
				return nil, err
			}
			return py.NewStr(s), nil
		})
	} else {
		decode = py.NewFunc("decode", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			if len(args) < 1 {
				return nil, py.TypeErrorf("decode() takes at least one argument")
			}
			b, ok := py.AsBytes(args[0])
			if !ok {
				return nil, py.TypeErrorf(
					"descriptor 'decode' for 'bytes' objects doesn't apply to a '%s' object",
					py.TypeName(args[0]))
			}
			enc := "utf-8"
			errs := "strict"
			if len(args) > 1 {
				if s, ok := py.AsStr(args[1]); ok {
					enc = s
				}
			}
			if len(args) > 2 {
				if s, ok := py.AsStr(args[2]); ok {
					errs = s
				}
			}
			s, err := py.Decode(b, enc, errs)
			if err != nil {
				return nil, err
			}
			return py.NewStr(s), nil
		})
	}
	setdefault := func(name string, v py.Value) {
		if _, ok := scope.ScopeGet(name); !ok {
			scope.ScopeSetLocal(name, v)
		}
	}
	setdefault("__translate", translate)
	setdefault("__decode", decode)
	onError := t.onErrorHandler
	if onError == nil {
		onError = py.None
	}
	setdefault("__on_error_handler", onError)
	setdefault("target_language", py.None)
	if _, ok := scope.ScopeGet("repeat"); !ok {
		scope.ScopeSetLocal("repeat", newRepeatDict())
	}
	lang, _ := scope.ScopeGet("target_language")
	if lang == nil {
		lang = py.None
	}

	rc := &renderContext{vars: py.NewEmptyDict()}
	out := &outStream{}
	rs := &renderState{
		tpl:    t,
		out:    out,
		scope:  scope,
		rc:     rc,
		domain: py.None,
		ctx:    py.None,
		lang:   lang,
	}
	err := runMacro(t.compiledProgram.main, rs)
	if err != nil {
		return "", t.formatError(err, scope, rc)
	}
	s, jerr := out.join()
	if jerr != nil {
		return "", t.formatError(jerr, scope, rc)
	}
	return s, nil
}

// formatError wraps a rendering error as the original's RenderError.
func (t *Template) formatError(err error, scope *py.Dict, rc *renderContext) error {
	exc, ok := err.(*py.Exc)
	if !ok {
		return wrapError(err)
	}
	if exc.IsInstanceOf("RecursionError") {
		// A recursion error is never wrapped.
		return wrapError(exc)
	}
	if len(rc.errors) == 0 {
		return wrapError(exc)
	}
	if f, ok := exc.Formatter().(*exceptionFormatter); ok {
		// A nested render already wrapped the exception; add this render's
		// errors to the existing formatter.
		if f.rc != rc {
			f.errors = append(f.errors, rc.errors...)
		}
		return wrapError(exc)
	}
	if exc.StrFunc() != nil {
		return wrapError(exc)
	}
	formatter := newExceptionFormatter(rc.errors, scope, rc.vars, t.valueRepr)
	formatter.rc = rc
	exc.SetRenderError(formatter, func() (string, error) {
		return formatter.Format(), nil
	})
	return wrapError(exc)
}

// maxMacroDepth bounds macro recursion, as CPython's recursion limit does.
const maxMacroDepth = 200

// runMacro runs one compiled macro, as a generated render function does.
func runMacro(cm *compiledMacro, rs *renderState) error {
	if rs.rc.depth >= maxMacroDepth {
		return py.NewExc(py.RecursionErrorType,
			py.NewStr("maximum recursion depth exceeded"))
	}
	rs.rc.depth++
	defer func() { rs.rc.depth-- }()
	tr, ok := rs.scope.ScopeGet("__translate")
	if !ok {
		return wrapRenderError(rs, py.KeyErrorV(py.NewStr("__translate")))
	}
	rs.translate = tr
	dec, ok := rs.scope.ScopeGet("__decode")
	if !ok {
		return wrapRenderError(rs, py.KeyErrorV(py.NewStr("__decode")))
	}
	rs.decode = dec
	oeh, ok := rs.scope.ScopeGet("__on_error_handler")
	if !ok {
		return wrapRenderError(rs, py.KeyErrorV(py.NewStr("__on_error_handler")))
	}
	rs.onError = oeh
	if rs.frame == nil {
		rs.frame = py.NewFrame(rs.scope)
	}
	rs.frame.SetBuiltins(rs.tpl.builtins())
	// The resolved defaults are locals of the render function, which is what
	// an expression naming one of them sees.
	rs.frame.SetLocal("translate", tr)
	rs.frame.SetLocal("decode", dec)
	rs.frame.SetLocal("on_error_handler", oeh)
	for _, name := range cm.slots {
		var v py.Value = py.None
		if slot, ok := rs.scope.ScopeGet(name); ok {
			if l, isList := slot.(*py.List); isList && len(l.Items()) > 0 {
				items := l.Items()
				v = items[len(items)-1]
				*l = *py.NewList(items[:len(items)-1]...)
			}
		}
		rs.frame.SetLocal(name, v)
	}
	if err := execInstrs(cm.body, rs); err != nil {
		return wrapRenderError(rs, err)
	}
	return nil
}

// wrapRenderError records the error position, as the generated exception
// handler does.
func wrapRenderError(rs *renderState, err error) error {
	exc, ok := err.(*py.Exc)
	if !ok {
		return err
	}
	if rs.token == nil {
		return err
	}
	line, col := rs.token.Location()
	filename := rs.tpl.filename
	if filename == "" {
		filename = "<string>"
	}
	rs.rc.errors = append(rs.rc.errors, renderErrorInfo{
		expression: rs.token.text,
		line:       line,
		column:     col,
		filename:   rs.tpl.filename,
		exc:        exc,
	})
	return err
}

// ---------------------------------------------------------------------------
// the template as a Python value

func (t *Template) PyTypeName() string {
	if t.isFile {
		if t.textFile {
			return "PageTextTemplateFile"
		}
		return "PageTemplateFile"
	}
	if t.mode == "text" {
		return "PageTextTemplate"
	}
	return "PageTemplate"
}

func (t *Template) PyRepr() string {
	return "<" + t.PyTypeName() + " " + t.Filename() + ">"
}

func (t *Template) PyGetAttr(name string) (py.Value, bool, error) {
	switch name {
	case "macros":
		if err := t.cookCheck(); err != nil {
			return nil, false, err
		}
		return t.macros(), true, nil
	case "filename":
		return py.NewStr(t.Filename()), true, nil
	case "content_type":
		if err := t.cookCheck(); err != nil {
			return nil, false, err
		}
		return py.NewStr(t.contentType), true, nil
	case "content_encoding":
		if err := t.cookCheck(); err != nil {
			return nil, false, err
		}
		if t.contentEncoding == "" {
			return py.None, true, nil
		}
		return py.NewStr(t.contentEncoding), true, nil
	case "default_marker":
		return defaultMarker, true, nil
	case "render":
		return py.NewFunc("render", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			return t.pyRender(args, kwargs)
		}), true, nil
	case "include":
		return py.NewFunc("include", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			if err := t.cookCheck(); err != nil {
				return nil, err
			}
			return t.includeMain(args, kwargs)
		}), true, nil
	case "body":
		if t.hasBody {
			return py.NewStr(t.body), true, nil
		}
	}
	return nil, false, nil
}

func (t *Template) PyGetItem(key py.Value) (py.Value, error) {
	name, ok := py.AsStr(key)
	if !ok {
		return nil, py.TypeErrorf("macro name must be str, not %s", py.TypeName(key))
	}
	return t.macroByName(name)
}

func (t *Template) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	if len(args) > 0 {
		return nil, py.TypeErrorf("__call__() takes 1 positional argument but %d were given",
			len(args)+1)
	}
	return t.pyRender(nil, kwargs)
}

func (t *Template) pyRender(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	vars := make([]Var, 0, len(kwargs))
	for _, kw := range kwargs {
		vars = append(vars, Var{Name: kw.Name, Value: kw.Value})
	}
	s, err := t.render(vars)
	if err != nil {
		if e, ok := err.(*Error); ok {
			return nil, e.exc
		}
		return nil, err
	}
	if t.textFile {
		enc := t.encoding
		if enc == "" {
			enc = "utf-8"
		}
		b, err := py.Encode(s, enc, "strict")
		if err != nil {
			return nil, err
		}
		return py.NewBytes(b), nil
	}
	return py.NewStr(s), nil
}

// includeMain runs the main macro with the given stream and context.
func (t *Template) includeMain(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return t.runExternal(t.compiledProgram.main, args)
}

func (t *Template) macroByName(name string) (py.Value, error) {
	if err := t.cookCheck(); err != nil {
		return nil, err
	}
	key := strings.ReplaceAll(name, "-", "_")
	cm, ok := t.compiledProgram.macros[key]
	if !ok {
		return nil, py.KeyErrorV(py.NewStr("Macro does not exist: '" + name + "'."))
	}
	return &macroValue{tpl: t, macro: cm}, nil
}

// runExternal runs a macro using the arguments of a generated call.
func (t *Template) runExternal(cm *compiledMacro, args []py.Value) (py.Value, error) {
	if err := t.cookCheck(); err != nil {
		return nil, err
	}
	if len(args) < 3 {
		return nil, py.TypeErrorf("render() missing required positional arguments")
	}
	streamOp, ok := args[0].(*opaque)
	if !ok {
		return nil, py.TypeErrorf("bad stream argument")
	}
	scope, ok := args[1].(*py.Dict)
	if !ok {
		return nil, py.TypeErrorf("bad context argument")
	}
	rcOp, ok := args[2].(*opaque)
	if !ok {
		return nil, py.TypeErrorf("bad rcontext argument")
	}
	var domain, ctx, lang py.Value = py.None, py.None, py.None
	if len(args) > 3 {
		domain = args[3]
	}
	if len(args) > 4 {
		ctx = args[4]
	}
	if len(args) > 5 {
		lang = args[5]
	}
	rs := &renderState{
		tpl:    t,
		out:    streamOp.v.(*outStream),
		scope:  scope,
		rc:     rcOp.v.(*renderContext),
		domain: domain,
		ctx:    ctx,
		lang:   lang,
	}
	if err := runMacro(cm, rs); err != nil {
		return nil, err
	}
	return py.None, nil
}

// macrosValue is chameleon.zpt.template.Macros.
type macrosValue struct {
	py.Host
	tpl *Template
}

func (m *macrosValue) PyTypeName() string { return "Macros" }
func (m *macrosValue) PyRepr() string {
	return fmt.Sprintf("<chameleon.zpt.template.Macros object at 0x%x>", py.ID(m))
}

func (m *macrosValue) PyGetAttr(name string) (py.Value, bool, error) {
	if name == "names" {
		if err := m.tpl.cookCheck(); err != nil {
			return nil, false, err
		}
		names := make([]py.Value, 0, len(m.tpl.compiledProgram.names))
		for _, n := range m.tpl.compiledProgram.names {
			names = append(names, py.NewStr(n))
		}
		return py.NewList(names...), true, nil
	}
	return nil, false, nil
}

func (m *macrosValue) PyGetItem(key py.Value) (py.Value, error) {
	name, ok := py.AsStr(key)
	if !ok {
		return nil, py.TypeErrorf("macro name must be str, not %s", py.TypeName(key))
	}
	return m.tpl.macroByName(name)
}

func (m *macrosValue) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return nil, py.TypeErrorf("'Macros' object is not callable")
}

// macroValue is chameleon.zpt.template.Macro.
type macroValue struct {
	py.Host
	tpl   *Template
	macro *compiledMacro
}

func (m *macroValue) PyTypeName() string { return "Macro" }
func (m *macroValue) PyRepr() string {
	return fmt.Sprintf("<chameleon.zpt.template.Macro object at 0x%x>", py.ID(m))
}

func (m *macroValue) PyGetAttr(name string) (py.Value, bool, error) {
	if name == "include" {
		return py.NewFunc("include", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			return m.tpl.runExternal(m.macro, args)
		}), true, nil
	}
	return nil, false, nil
}

func (m *macroValue) PyGetItem(key py.Value) (py.Value, error) {
	return nil, py.TypeErrorf("'Macro' object is not subscriptable")
}

func (m *macroValue) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return nil, py.TypeErrorf("'Macro' object is not callable")
}
