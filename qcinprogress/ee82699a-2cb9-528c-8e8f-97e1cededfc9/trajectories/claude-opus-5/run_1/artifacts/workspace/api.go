// The public API of the Go implementation of Chameleon.
// Written for the Go implementation: 2026-11-01.

package chameleon

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"

	"github.com/malthe/chameleon/internal/py"
)

// Value is a Python value. It is implemented only by the values this package
// creates; build them with None, Bool, Int, BigInt, Float, Complex, String,
// Bytes, List, Tuple and NewDict.
type Value = py.Value

// Keyword is one keyword argument of a call.
type Keyword = py.Keyword

// Object is an instance of a Python class defined by the calling program.
type Object = py.Object

// Var is one keyword argument of a render: a template variable.
type Var struct {
	Name  string
	Value Value
}

// None returns Python's None.
func None() Value { return py.None }

// Bool returns True or False.
func Bool(b bool) Value { return py.NewBool(b) }

// Int returns an int.
func Int(i int64) Value { return py.NewInt(i) }

// BigInt returns an int of any size. The argument is copied.
func BigInt(i *big.Int) Value { return py.NewBigInt(new(big.Int).Set(i)) }

// Float returns a float.
func Float(f float64) Value { return py.NewFloat(f) }

// Complex returns a complex number.
func Complex(re, im float64) Value { return py.NewComplex(re, im) }

// String returns a str holding s, which must be valid UTF-8.
func String(s string) Value { return py.NewStr(s) }

// Bytes returns a bytes object. The argument is copied.
func Bytes(b []byte) Value {
	out := make([]byte, len(b))
	copy(out, b)
	return py.NewBytes(out)
}

// List returns a new list holding the items.
func List(items ...Value) Value {
	out := make([]Value, len(items))
	copy(out, items)
	return py.NewList(out...)
}

// Tuple returns a tuple holding the items.
func Tuple(items ...Value) Value {
	out := make([]Value, len(items))
	copy(out, items)
	return py.NewTuple(out...)
}

// Set returns a new set holding the items, or the TypeError Python raises for
// an unhashable item.
func Set(items ...Value) (Value, error) {
	s, err := py.SetFromValues(items, false)
	if err != nil {
		return nil, wrapError(err)
	}
	return s, nil
}

// NewDict returns a dict built as dict(zip(keys, values)) is, or the TypeError
// Python raises for an unhashable key.
func NewDict(keys, values []Value) (Value, error) {
	d, err := py.NewDict(keys, values)
	if err != nil {
		return nil, wrapError(err)
	}
	return d, nil
}

// DictItems returns the keys and values of a dict or Scope in iteration order,
// and whether v is one.
func DictItems(v Value) (keys, values []Value, ok bool) {
	return py.DictItems(v)
}

// Repr returns Python's repr() of the value, or the exception repr() raises.
func Repr(v Value) (string, error) {
	s, err := py.Repr(v)
	if err != nil {
		return "", wrapError(err)
	}
	return s, nil
}

// Str returns Python's str() of the value, or the exception str() raises.
func Str(v Value) (string, error) {
	s, err := py.ToStr(v)
	if err != nil {
		return "", wrapError(err)
	}
	return s, nil
}

// TypeName returns type(v).__name__.
func TypeName(v Value) string { return py.TypeName(v) }

// Func returns a Python function named name that runs fn.
func Func(name string, fn func(args []Value, kwargs []Keyword) (Value, error)) Value {
	return py.NewFunc(name, func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
		v, err := fn(args, kwargs)
		if err != nil {
			if e, ok := err.(*Error); ok {
				return nil, e.exc
			}
			return nil, py.RuntimeErrorf("%s", err.Error())
		}
		if v == nil {
			return py.None, nil
		}
		return v, nil
	})
}

// Raise returns the exception Class(*args) for a Func or hook to return.
func Raise(class string, args ...Value) *Error {
	exc := py.Raise(class, args...)
	return newError(exc)
}

// Error is a Python exception leaving the library.
type Error struct {
	Class         string
	Message       string
	Text          string
	IsRenderError bool

	exc *py.Exc
	tpl *templateError
}

// Error returns Text.
func (e *Error) Error() string { return e.Text }

func newError(exc *py.Exc) *Error {
	message := exc.OriginalStr()
	if exc.IsTemplateError() {
		// For the engine's own exceptions the message is args[0].
		if args := exc.Args(); len(args) > 0 {
			if s, ok := py.AsStr(args[0]); ok {
				message = s
			}
		}
	}
	return &Error{
		Class:         exc.ClassName(),
		Message:       message,
		Text:          exc.StrText(),
		IsRenderError: exc.IsRenderError(),
		exc:           exc,
	}
}

// guard turns a panic into an error. A defect in the engine must not take
// down the calling program, which may be rendering other templates.
func guard(err *error) {
	if r := recover(); r != nil {
		text := fmt.Sprint(r)
		*err = &Error{Class: "RuntimeError", Message: text, Text: text}
	}
}

// wrapError converts an internal error into the public error type.
func wrapError(err error) error {
	if err == nil {
		return nil
	}
	switch e := err.(type) {
	case *Error:
		return e
	case *py.Exc:
		return newError(e)
	case *templateError:
		return &Error{
			Class:   e.class,
			Message: e.msg,
			Text:    e.Text(),
			tpl:     e,
		}
	case *lookupError:
		return &Error{Class: "LookupError", Message: e.msg, Text: e.msg}
	case *undefinedPrefixError:
		return &Error{Class: "KeyError", Message: e.Error(),
			Text: py.StrRepr(e.Error())}
	}
	return &Error{Class: "RuntimeError", Message: err.Error(), Text: err.Error()}
}

// Options holds the keyword arguments of the template constructors.
type Options struct {
	// Filename is filename, the name used in errors; empty is "<string>".
	Filename string
	// DefaultExpression is default_expression; empty is "python".
	DefaultExpression string
	// Encoding is encoding; empty is None.
	Encoding string
	// BooleanAttributes is boolean_attributes; nil is None.
	BooleanAttributes []string
	// ImplicitI18nTranslate is implicit_i18n_translate.
	ImplicitI18nTranslate bool
	// ImplicitI18nAttributes is implicit_i18n_attributes.
	ImplicitI18nAttributes []string
	// TrimAttributeSpace is trim_attribute_space.
	TrimAttributeSpace bool
	// EnableDataAttributes is enable_data_attributes.
	EnableDataAttributes bool
	// DisableCommentInterpolation is enable_comment_interpolation=False.
	DisableCommentInterpolation bool
	// UnrestrictedNamespace is restricted_namespace=False.
	UnrestrictedNamespace bool
	// NotStrict is strict=False.
	NotStrict bool
	// Translate is translate, a callable; nil is the default.
	Translate Value
	// OnErrorHandler is on_error_handler, a callable; nil is None.
	OnErrorHandler Value
	// ValueRepr is value_repr; nil is the default.
	ValueRepr func(Value) (Value, error)
	// ExtraBuiltins is extra_builtins.
	ExtraBuiltins []Var
	// SearchPath is search_path, for file templates.
	SearchPath []string
	// NoRelativeSearchPath is prepend_relative_search_path=False.
	NoRelativeSearchPath bool
}

// NewPageTemplate is PageTemplate(body, **options) for a str body.
func NewPageTemplate(body string, opts Options) (tpl *Template, err error) {
	defer guard(&err)
	t := newTemplate(opts, "xml", false)
	if err := t.write(body, false, nil); err != nil {
		return nil, wrapError(err)
	}
	return t, nil
}

// NewPageTemplateBytes is PageTemplate(body, **options) for a bytes body.
func NewPageTemplateBytes(body []byte, opts Options) (tpl *Template, err error) {
	defer guard(&err)
	t := newTemplate(opts, "xml", false)
	if err := t.write("", true, body); err != nil {
		return nil, wrapError(err)
	}
	return t, nil
}

// NewPageTextTemplate is PageTextTemplate(body, **options) for a str body.
func NewPageTextTemplate(body string, opts Options) (tpl *Template, err error) {
	defer guard(&err)
	t := newTemplate(opts, "text", false)
	if err := t.write(body, false, nil); err != nil {
		return nil, wrapError(err)
	}
	return t, nil
}

// NewPageTextTemplateBytes is PageTextTemplate(body, **options) for a bytes
// body.
func NewPageTextTemplateBytes(body []byte, opts Options) (tpl *Template, err error) {
	defer guard(&err)
	t := newTemplate(opts, "text", false)
	if err := t.write("", true, body); err != nil {
		return nil, wrapError(err)
	}
	return t, nil
}

// NewPageTemplateFile is PageTemplateFile(filename, **options).
func NewPageTemplateFile(filename string, opts Options) *Template {
	t := newTemplate(opts, "xml", true)
	t.filename = absPath(filename)
	return t
}

// NewPageTextTemplateFile is PageTextTemplateFile(filename, **options).
func NewPageTextTemplateFile(filename string, opts Options) *Template {
	t := newTemplate(opts, "text", true)
	t.filename = absPath(filename)
	t.textFile = true
	return t
}

func absPath(filename string) string {
	if filename == "" {
		return filename
	}
	expanded := filename
	if len(expanded) > 1 && expanded[0] == '~' && (expanded[1] == '/' || expanded[1] == os.PathSeparator) {
		if home, err := os.UserHomeDir(); err == nil {
			expanded = filepath.Join(home, expanded[2:])
		}
	}
	abs, err := filepath.Abs(filepath.Clean(expanded))
	if err != nil {
		return expanded
	}
	return abs
}
