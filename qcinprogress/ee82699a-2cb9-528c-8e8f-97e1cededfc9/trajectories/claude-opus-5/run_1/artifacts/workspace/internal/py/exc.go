// Python exception objects and the messages CPython 3.12 produces.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"fmt"
	"strings"
)

// Exc is a Python exception instance. It implements Go's error interface.
type Exc struct {
	Host
	cls  *Type
	args []Value
	dict map[string]Value

	// strFunc overrides __str__ (used by the exception formatter).
	strFunc func() (string, error)
	// origStr keeps the unformatted text of a wrapped exception.
	origStr string
	// extra bases added when wrapping (chameleon.exc.RenderError).
	renderError bool

	// UnicodeDecodeError state.
	decodeObject []byte
	decodeStart  int
	decodeEnd    int
	isDecodeErr  bool

	// ownStr is the class's own __str__ implementation.
	ownStr func() string
	// isTemplateErr marks the exception classes of chameleon.exc.
	isTemplateErr bool
	// formatter is the exception formatter that computes the text.
	formatter any
}

// Class returns the exception's type.
func (e *Exc) Class() *Type { return e.cls }

// ClassName returns type(e).__name__.
func (e *Exc) ClassName() string { return e.cls.Name }

// Args returns the exception arguments.
func (e *Exc) Args() []Value { return e.args }

// IsRenderError reports whether the exception was wrapped as a RenderError.
func (e *Exc) IsRenderError() bool { return e.renderError }

// SetRenderError marks the exception as a chameleon RenderError, with the
// formatter that computes its text.
func (e *Exc) SetRenderError(formatter any, f func() (string, error)) {
	e.renderError = true
	e.origStr = e.StrText()
	e.strFunc = f
	e.formatter = formatter
}

// Formatter returns the exception formatter attached to the exception.
func (e *Exc) Formatter() any { return e.formatter }

// StrFunc returns the __str__ override, if any.
func (e *Exc) StrFunc() func() (string, error) { return e.strFunc }

// OriginalStr returns the text of the exception before formatting.
func (e *Exc) OriginalStr() string {
	if e.strFunc != nil {
		return e.origStr
	}
	return e.StrText()
}

// DecodeInfo returns the UnicodeDecodeError position information.
func (e *Exc) DecodeInfo() ([]byte, int, int, bool) {
	return e.decodeObject, e.decodeStart, e.decodeEnd, e.isDecodeErr
}

// Error implements the error interface.
func (e *Exc) Error() string {
	s := e.StrText()
	if s == "" {
		return e.cls.Name
	}
	return e.cls.Name + ": " + s
}

// StrText returns str(e).
func (e *Exc) StrText() string {
	if e.strFunc != nil {
		s, err := e.strFunc()
		if err == nil {
			return s
		}
	}
	return excStr(e)
}

func excStr(e *Exc) string {
	if e.ownStr != nil {
		return e.ownStr()
	}
	if e.isDecodeErr {
		return unicodeDecodeStr(e)
	}
	if e.cls == UnicodeEncodeType {
		return unicodeEncodeStr(e)
	}
	if e.cls.IsSubtype(OSErrorType) && e.dict != nil {
		return osErrorStr(e)
	}
	return excStrArgs(e)
}

// excStrArgs is the default BaseException.__str__.
func excStrArgs(e *Exc) string {
	if e.cls.Name == "KeyError" && len(e.args) == 1 {
		s, err := Repr(e.args[0])
		if err != nil {
			return "<unprintable KeyError object>"
		}
		return s
	}
	switch len(e.args) {
	case 0:
		return ""
	case 1:
		s, err := ToStr(e.args[0])
		if err != nil {
			return ""
		}
		return s
	default:
		s, err := Repr(NewTuple(e.args...))
		if err != nil {
			return ""
		}
		return s
	}
}

// FormatExceptionOnly mirrors traceback.format_exception_only(type(e), e).
func FormatExceptionOnly(e *Exc) string {
	s := excStrForTraceback(e)
	if s == "" {
		return e.cls.Name + "\n"
	}
	return e.cls.Name + ": " + s + "\n"
}

func excStrForTraceback(e *Exc) string {
	if e.strFunc != nil {
		return e.origStr
	}
	return excStr(e)
}

// Exception class registry.

var excTypes = map[string]*Type{}

func newExcType(name string, base *Type) *Type {
	t := &Type{Name: name, Base: base, IsExc: true}
	excTypes[name] = t
	return t
}

var (
	BaseExceptionType     = newExcType("BaseException", ObjectType)
	ExceptionType         = newExcType("Exception", BaseExceptionType)
	ArithmeticErrorType   = newExcType("ArithmeticError", ExceptionType)
	ZeroDivisionErrorType = newExcType("ZeroDivisionError", ArithmeticErrorType)
	OverflowErrorType     = newExcType("OverflowError", ArithmeticErrorType)
	FloatingPointType     = newExcType("FloatingPointError", ArithmeticErrorType)
	AssertionErrorType    = newExcType("AssertionError", ExceptionType)
	AttributeErrorType    = newExcType("AttributeError", ExceptionType)
	BufferErrorType       = newExcType("BufferError", ExceptionType)
	EOFErrorType          = newExcType("EOFError", ExceptionType)
	ImportErrorType       = newExcType("ImportError", ExceptionType)
	ModuleNotFoundType    = newExcType("ModuleNotFoundError", ImportErrorType)
	LookupErrorType       = newExcType("LookupError", ExceptionType)
	IndexErrorType        = newExcType("IndexError", LookupErrorType)
	KeyErrorType          = newExcType("KeyError", LookupErrorType)
	MemoryErrorType       = newExcType("MemoryError", ExceptionType)
	NameErrorType         = newExcType("NameError", ExceptionType)
	UnboundLocalType      = newExcType("UnboundLocalError", NameErrorType)
	OSErrorType           = newExcType("OSError", ExceptionType)
	FileNotFoundType      = newExcType("FileNotFoundError", OSErrorType)
	FileExistsType        = newExcType("FileExistsError", OSErrorType)
	IsADirectoryType      = newExcType("IsADirectoryError", OSErrorType)
	NotADirectoryType     = newExcType("NotADirectoryError", OSErrorType)
	PermissionErrorType   = newExcType("PermissionError", OSErrorType)
	BlockingIOType        = newExcType("BlockingIOError", OSErrorType)
	ChildProcessType      = newExcType("ChildProcessError", OSErrorType)
	ConnectionErrorType   = newExcType("ConnectionError", OSErrorType)
	BrokenPipeType        = newExcType("BrokenPipeError", ConnectionErrorType)
	InterruptedType       = newExcType("InterruptedError", OSErrorType)
	ProcessLookupType     = newExcType("ProcessLookupError", OSErrorType)
	TimeoutErrorType      = newExcType("TimeoutError", OSErrorType)
	ReferenceErrorType    = newExcType("ReferenceError", ExceptionType)
	RuntimeErrorType      = newExcType("RuntimeError", ExceptionType)
	NotImplementedType_   = newExcType("NotImplementedError", RuntimeErrorType)
	RecursionErrorType    = newExcType("RecursionError", RuntimeErrorType)
	StopIterationType     = newExcType("StopIteration", ExceptionType)
	StopAsyncIterType     = newExcType("StopAsyncIteration", ExceptionType)
	SyntaxErrorType       = newExcType("SyntaxError", ExceptionType)
	IndentationErrorType  = newExcType("IndentationError", SyntaxErrorType)
	TabErrorType          = newExcType("TabError", IndentationErrorType)
	SystemErrorType       = newExcType("SystemError", ExceptionType)
	SystemExitType        = newExcType("SystemExit", BaseExceptionType)
	KeyboardInterruptType = newExcType("KeyboardInterrupt", BaseExceptionType)
	GeneratorExitType     = newExcType("GeneratorExit", BaseExceptionType)
	TypeErrorType         = newExcType("TypeError", ExceptionType)
	ValueErrorType        = newExcType("ValueError", ExceptionType)
	UnicodeErrorType      = newExcType("UnicodeError", ValueErrorType)
	UnicodeDecodeType     = newExcType("UnicodeDecodeError", UnicodeErrorType)
	UnicodeEncodeType     = newExcType("UnicodeEncodeError", UnicodeErrorType)
	UnicodeTranslateType  = newExcType("UnicodeTranslateError", UnicodeErrorType)
	WarningType           = newExcType("Warning", ExceptionType)
	UserWarningType       = newExcType("UserWarning", WarningType)
	DeprecationWarnType   = newExcType("DeprecationWarning", WarningType)
	PendingDeprType       = newExcType("PendingDeprecationWarning", WarningType)
	SyntaxWarningType     = newExcType("SyntaxWarning", WarningType)
	RuntimeWarningType    = newExcType("RuntimeWarning", WarningType)
	FutureWarningType     = newExcType("FutureWarning", WarningType)
	ImportWarningType     = newExcType("ImportWarning", WarningType)
	UnicodeWarningType    = newExcType("UnicodeWarning", WarningType)
	BytesWarningType      = newExcType("BytesWarning", WarningType)
	ResourceWarningType   = newExcType("ResourceWarning", WarningType)
	EncodingWarningType   = newExcType("EncodingWarning", WarningType)
	EnvironmentErrorType  = OSErrorType
)

func init() {
	excTypes["EnvironmentError"] = OSErrorType
	excTypes["IOError"] = OSErrorType
	excTypes["WindowsError"] = OSErrorType
}

// ExcTypeByName returns the exception type with the given name.
func ExcTypeByName(name string) (*Type, bool) {
	t, ok := excTypes[name]
	return t, ok
}

// ExcTypes returns the registered exception types.
func ExcTypes() map[string]*Type { return excTypes }

func newExcInstance(t *Type, args []Value, kwargs []Keyword) (Value, error) {
	if len(kwargs) > 0 {
		return nil, TypeErrorf("%s() takes no keyword arguments", t.Name)
	}
	return NewExc(t, args...), nil
}

// NewExc returns an exception instance.
func NewExc(cls *Type, args ...Value) *Exc {
	return &Exc{cls: cls, args: args}
}

// chameleonExcTypes holds the exception classes of chameleon.exc.
var chameleonExcTypes = map[string]*Type{}

// NewChameleonExc returns an instance of one of the template engine's own
// exception classes, whose str() is computed by the caller.
func NewChameleonExc(class, msg, token string, text func() string) *Exc {
	t, ok := chameleonExcTypes[class]
	if !ok {
		base := ExceptionType
		switch class {
		case "LanguageError", "TranslationError", "ParseError":
			base = chameleonBase()
		case "CompilationError":
			base = chameleonBase()
		case "ExpressionError":
			if lt, ok := chameleonExcTypes["LanguageError"]; ok {
				base = lt
			} else {
				base = chameleonBase()
			}
		}
		t = &Type{Name: class, Base: base, IsExc: true}
		chameleonExcTypes[class] = t
	}
	e := NewExc(t, NewStr(msg), NewStr(token))
	e.ownStr = text
	e.isTemplateErr = true
	return e
}

func chameleonBase() *Type {
	t, ok := chameleonExcTypes["TemplateError"]
	if !ok {
		t = &Type{Name: "TemplateError", Base: ExceptionType, IsExc: true}
		chameleonExcTypes["TemplateError"] = t
	}
	return t
}

// IsTemplateError reports whether the exception comes from chameleon.exc.
func (e *Exc) IsTemplateError() bool { return e.isTemplateErr }

// Raise builds an exception of the named class.
func Raise(name string, args ...Value) *Exc {
	t, ok := excTypes[name]
	if !ok {
		t = newExcType(name, ExceptionType)
	}
	return NewExc(t, args...)
}

func errf(t *Type, format string, a ...any) *Exc {
	return NewExc(t, NewStr(fmt.Sprintf(format, a...)))
}

// TypeErrorf returns a TypeError.
func TypeErrorf(format string, a ...any) *Exc { return errf(TypeErrorType, format, a...) }

// ValueErrorf returns a ValueError.
func ValueErrorf(format string, a ...any) *Exc { return errf(ValueErrorType, format, a...) }

// NameErrorf returns a NameError.
func NameErrorf(format string, a ...any) *Exc { return errf(NameErrorType, format, a...) }

// AttributeErrorf returns an AttributeError.
func AttributeErrorf(format string, a ...any) *Exc { return errf(AttributeErrorType, format, a...) }

// IndexErrorf returns an IndexError.
func IndexErrorf(format string, a ...any) *Exc { return errf(IndexErrorType, format, a...) }

// RuntimeErrorf returns a RuntimeError.
func RuntimeErrorf(format string, a ...any) *Exc { return errf(RuntimeErrorType, format, a...) }

// OverflowErrorf returns an OverflowError.
func OverflowErrorf(format string, a ...any) *Exc { return errf(OverflowErrorType, format, a...) }

// ZeroDivisionErrorf returns a ZeroDivisionError.
func ZeroDivisionErrorf(format string, a ...any) *Exc {
	return errf(ZeroDivisionErrorType, format, a...)
}

// StopIterationErr returns a StopIteration instance.
func StopIterationErr() *Exc { return NewExc(StopIterationType) }

// KeyErrorV returns a KeyError for a key value.
func KeyErrorV(key Value) *Exc { return NewExc(KeyErrorType, key) }

// NewUnicodeDecodeError builds a UnicodeDecodeError.
func NewUnicodeDecodeError(encoding string, object []byte, start, end int, reason string) *Exc {
	e := NewExc(UnicodeDecodeType,
		NewStr(encoding), NewBytes(object), NewInt(int64(start)),
		NewInt(int64(end)), NewStr(reason))
	e.decodeObject = object
	e.decodeStart = start
	e.decodeEnd = end
	e.isDecodeErr = true
	return e
}

// unicodeEncodeStr implements UnicodeEncodeError.__str__.
func unicodeEncodeStr(e *Exc) string {
	if len(e.args) != 5 {
		return excStrArgs(e)
	}
	enc, _ := e.args[0].(*Str)
	obj, _ := e.args[1].(*Str)
	start, _ := AsInt(e.args[2])
	end, _ := AsInt(e.args[3])
	reason, _ := e.args[4].(*Str)
	if enc == nil || obj == nil || reason == nil {
		return excStrArgs(e)
	}
	rs := obj.Runes()
	if end-start == 1 && start < len(rs) {
		c := rs[start]
		var esc string
		switch {
		case c < 0x100:
			esc = fmt.Sprintf("\\x%02x", c)
		case c < 0x10000:
			esc = fmt.Sprintf("\\u%04x", c)
		default:
			esc = fmt.Sprintf("\\U%08x", c)
		}
		return fmt.Sprintf("'%s' codec can't encode character '%s' in position %d: %s",
			enc.s, esc, start, reason.s)
	}
	return fmt.Sprintf("'%s' codec can't encode characters in position %d-%d: %s",
		enc.s, start, end-1, reason.s)
}

func unicodeDecodeStr(e *Exc) string {
	if len(e.args) != 5 {
		return excStr(e)
	}
	enc, _ := e.args[0].(*Str)
	reason, _ := e.args[4].(*Str)
	if e.decodeEnd-e.decodeStart == 1 && e.decodeStart < len(e.decodeObject) {
		return fmt.Sprintf("'%s' codec can't decode byte 0x%02x in position %d: %s",
			enc.s, e.decodeObject[e.decodeStart], e.decodeStart, reason.s)
	}
	return fmt.Sprintf("'%s' codec can't decode bytes in position %d-%d: %s",
		enc.s, e.decodeStart, e.decodeEnd-1, reason.s)
}

// NewOSError builds an OSError subclass instance with errno semantics.
func NewOSError(cls *Type, errno int, strerror, filename string) *Exc {
	e := NewExc(cls, NewInt(int64(errno)), NewStr(strerror))
	e.dict = map[string]Value{
		"errno":    NewInt(int64(errno)),
		"strerror": NewStr(strerror),
		"filename": NewStr(filename),
	}
	return e
}

func osErrorStr(e *Exc) string {
	if e.dict == nil {
		return excStr(e)
	}
	errno := e.dict["errno"]
	strerror := e.dict["strerror"]
	filename := e.dict["filename"]
	if errno == nil || strerror == nil {
		return excStr(e)
	}
	se, _ := strerror.(*Str)
	ie, _ := errno.(*Int)
	out := fmt.Sprintf("[Errno %s] %s", ie.i.String(), se.s)
	if fn, ok := filename.(*Str); ok && fn.s != "" {
		r, _ := Repr(fn)
		out += ": " + r
	}
	return out
}

// SyntaxErrorf returns a SyntaxError.
func SyntaxErrorf(format string, a ...any) *Exc {
	return errf(SyntaxErrorType, format, a...)
}

// IndentationErrorf returns an IndentationError.
func IndentationErrorf(format string, a ...any) *Exc {
	return errf(IndentationErrorType, format, a...)
}

// AsExc converts a Go error into a Python exception.
func AsExc(err error) *Exc {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Exc); ok {
		return e
	}
	return RuntimeErrorf("%s", err.Error())
}

// IsInstanceOf reports whether the exception is an instance of the named class.
func (e *Exc) IsInstanceOf(name string) bool {
	t, ok := excTypes[name]
	if !ok {
		return false
	}
	return e.cls.IsSubtype(t)
}

// Matches reports whether the exception matches any of the named classes.
func (e *Exc) Matches(names ...string) bool {
	for _, n := range names {
		if e.IsInstanceOf(n) {
			return true
		}
	}
	return false
}

func (e *Exc) getAttr(name string) (Value, bool) {
	switch name {
	case "args":
		return NewTuple(e.args...), true
	case "message":
		if len(e.args) > 0 {
			return e.args[0], true
		}
	}
	if e.dict != nil {
		if v, ok := e.dict[name]; ok {
			return v, true
		}
	}
	if e.isDecodeErr {
		switch name {
		case "object":
			return NewBytes(e.decodeObject), true
		case "start":
			return NewInt(int64(e.decodeStart)), true
		case "end":
			return NewInt(int64(e.decodeEnd)), true
		case "encoding":
			if len(e.args) > 0 {
				return e.args[0], true
			}
		case "reason":
			if len(e.args) > 4 {
				return e.args[4], true
			}
		}
	}
	return nil, false
}

func excRepr(e *Exc) (string, error) {
	parts := make([]string, 0, len(e.args))
	for _, a := range e.args {
		r, err := Repr(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, r)
	}
	return e.cls.Name + "(" + strings.Join(parts, ", ") + ")", nil
}
