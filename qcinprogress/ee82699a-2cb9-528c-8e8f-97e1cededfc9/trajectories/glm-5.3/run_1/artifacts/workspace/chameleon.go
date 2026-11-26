// Public Go API: templates, loaders, values and errors.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"os"
	"path/filepath"
	"strings"
)

// Var is one keyword argument of a render: a template variable.
type Var struct {
	Name  string
	Value Value
}

// Object is an instance of a Python class defined by the calling program.
type Object struct {
	Class   string
	Attrs   map[string]Value
	Str     func() (string, error)
	Repr    func() (string, error)
	Call    func(args []Value, kwargs []Keyword) (Value, error)
	GetItem func(key Value) (Value, error)
	Bool    func() (bool, error)
	Len     func() (int, error)
	Iter    func() ([]Value, error)
}

// Template is a page template.
type Template struct {
	opts            Options
	body            string
	filename        string
	mimeType        string
	contentType     string
	contentEncoding string
	mode            string
	compiled        bool
	macros          []string
	tmpl            Value
}

// Loader is chameleon.PageTemplateLoader.
type Loader struct {
	searchPath       []string
	defaultExtension string
	opts             Options
}

// Options holds the keyword arguments of the template constructors.
type Options struct {
	Filename                    string
	DefaultExpression           string
	Encoding                    string
	BooleanAttributes           []string
	ImplicitI18nTranslate       bool
	ImplicitI18nAttributes      []string
	TrimAttributeSpace          bool
	EnableDataAttributes        bool
	DisableCommentInterpolation bool
	UnrestrictedNamespace       bool
	NotStrict                   bool
	Translate                   Value
	OnErrorHandler              Value
	ValueRepr                   func(Value) (Value, error)
	ExtraBuiltins               []Var
	SearchPath                  []string
	NoRelativeSearchPath        bool
}

// ---------------------------------------------------------------- options

func resolveOptions(opts Options) Options {
	if opts.Filename == "" {
		// "<string>" is applied by the constructors of file templates.
	}
	if opts.DefaultExpression == "" {
		opts.DefaultExpression = "python"
	}
	return opts
}

// ---------------------------------------------------------------- templates

// NewPageTemplate is PageTemplate(body, **options) for a str body.
func NewPageTemplate(body string, opts Options) (*Template, error) {
	return newPageTemplate(body, opts, false)
}

// NewPageTemplateBytes is PageTemplate(body, **options) for a bytes body.
func NewPageTemplateBytes(body []byte, opts Options) (*Template, error) {
	doc, _, _, err := readBytesBody(body, "utf-8")
	if err != nil {
		return nil, wrapChameleonError(err)
	}
	return newPageTemplate(doc, opts, false)
}

// NewPageTextTemplate is PageTextTemplate(body, **options) for a str body.
func NewPageTextTemplate(body string, opts Options) (*Template, error) {
	return newPageTemplate(body, opts, true)
}

// NewPageTextTemplateBytes is PageTextTemplate(body, **options) for a bytes body.
func NewPageTextTemplateBytes(body []byte, opts Options) (*Template, error) {
	doc, _, _, err := readBytesBody(body, "utf-8")
	if err != nil {
		return nil, wrapChameleonError(err)
	}
	return newPageTemplate(doc, opts, true)
}

func newPageTemplate(body string, opts Options, text bool) (*Template, error) {
	opts = resolveOptions(opts)
	t := &Template{opts: opts, body: body, mode: "xml"}
	if text {
		t.mode = "text"
		t.mimeType = "text/plain"
	} else {
		t.mimeType = "text/html"
	}
	if opts.Filename != "" {
		t.filename = opts.Filename
	} else {
		t.filename = "<string>"
	}
	ct, enc := detectBody(body, t.mimeType)
	t.contentType = ct
	t.contentEncoding = enc
	if err := t.compile(); err != nil {
		return nil, err
	}
	return t, nil
}

// detectBody mirrors PageTemplate.write's content type detection for str
// bodies.
func detectBody(body, defaultCT string) (string, string) {
	if strings.HasPrefix(body, "<?xml") {
		if enc := readXMLEncoding([]byte(body)); enc != "" {
			return "text/xml", enc
		}
		return "text/xml", ""
	}
	ct, enc, err := detectEncoding([]byte(body), "utf-8")
	if err != nil {
		return defaultCT, ""
	}
	if ct == "" {
		ct = defaultCT
	}
	return ct, enc
}

// NewPageTemplateFile is PageTemplateFile(filename, **options).
func NewPageTemplateFile(filename string, opts Options) *Template {
	t := &Template{opts: resolveOptions(opts), filename: filename, mode: "xml", mimeType: "text/html"}
	t.opts.Filename = filename
	return t
}

// NewPageTextTemplateFile is PageTextTemplateFile(filename, **options).
func NewPageTextTemplateFile(filename string, opts Options) *Template {
	t := &Template{opts: resolveOptions(opts), filename: filename, mode: "text", mimeType: "text/plain"}
	t.opts.Filename = filename
	return t
}

// NewPageTemplateLoader is PageTemplateLoader(search_path, default_extension,
// **options).
func NewPageTemplateLoader(searchPath []string, defaultExtension string, opts Options) *Loader {
	l := &Loader{searchPath: searchPath, opts: resolveOptions(opts)}
	if defaultExtension != "" {
		l.defaultExtension = "." + strings.TrimPrefix(defaultExtension, ".")
	}
	return l
}

// Load is loader.load(filename, format).
func (l *Loader) Load(filename, format string) (*Template, error) {
	spec := strings.TrimSpace(filename)
	if l.defaultExtension != "" && !strings.Contains(spec, ".") {
		spec += l.defaultExtension
	}
	if !filepath.IsAbs(spec) {
		found := ""
		for _, path := range l.searchPath {
			p := filepath.Join(path, spec)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				found = p
				break
			}
		}
		if found == "" {
			return nil, wrapChameleonError(raiseErr(newExc("ValueError", strVal("Template not found: "+spec+"."))))
		}
		spec = found
	}
	mode := "xml"
	if format == "text" {
		mode = "text"
	}
	if format == "" {
		if strings.HasSuffix(strings.ToLower(spec), ".txt") {
			mode = "text"
		}
	}
	opts := l.opts
	opts.Filename = spec
	t := &Template{opts: opts, filename: spec, mode: mode, mimeType: "text/html"}
	if mode == "text" {
		t.mimeType = "text/plain"
	}
	return t, t.compile()
}

// Filename is template.filename.
func (t *Template) Filename() string { return t.filename }

// ContentType is template.content_type, compiling a file template first.
func (t *Template) ContentType() (string, error) {
	if err := t.compile(); err != nil {
		return "", err
	}
	return t.contentType, nil
}

// ContentEncoding is template.content_encoding, compiling a file template
// first.
func (t *Template) ContentEncoding() (string, error) {
	if err := t.compile(); err != nil {
		return "", err
	}
	return t.contentEncoding, nil
}

// MacroNames is template.macros.names.
func (t *Template) MacroNames() ([]string, error) {
	if err := t.compile(); err != nil {
		return nil, err
	}
	return t.macros, nil
}

// Render is template.render(**vars) with the variables in order.
func (t *Template) Render(vars ...Var) (string, error) {
	if err := t.compile(); err != nil {
		return "", err
	}
	s, err := t.renderToStream(vars)
	if err != nil {
		return "", err
	}
	return s, nil
}

// RenderBytes is template.render(**vars) encoded as PageTextTemplateFile.render
// does.
func (t *Template) RenderBytes(vars ...Var) ([]byte, error) {
	s, err := t.Render(vars...)
	if err != nil {
		return nil, err
	}
	enc := "utf-8"
	if t.opts.Encoding != "" {
		enc = t.opts.Encoding
	}
	b, err := encodeString(s, enc, "strict")
	if err != nil {
		return nil, wrapChameleonError(err)
	}
	return b, nil
}

// wrapChameleonError converts an internal error into the public *Error.
func wrapChameleonError(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	if exc := pyExcFrom(err); exc != nil {
		return newPublicError(exc, "", false)
	}
	return err
}

func newPublicError(exc *pyExcT, formatted string, isRender bool) *Error {
	e := &Error{Class: exc.typ.name, Text: formatted, IsRenderError: isRender, exc: exc}
	if exc.chamMsg != "" {
		e.Message = exc.chamMsg
	} else {
		s, err := strOf(exc)
		if err == nil {
			e.Message = s
		}
	}
	if formatted == "" {
		s, err := strOf(exc)
		if err == nil {
			e.Text = s
		}
	}
	return e
}
