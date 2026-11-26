package glom

import (
	"fmt"
	"strings"
)

// Builtin exception types.
var (
	clsBaseException = newType("BaseException", "builtins", clsObject)
	clsException     = newType("Exception", "builtins", clsBaseException)
	clsArithmetic    = newType("ArithmeticError", "builtins", clsException)
	clsZeroDiv       = newType("ZeroDivisionError", "builtins", clsArithmetic)
	clsLookup        = newType("LookupError", "builtins", clsException)
	clsKeyError      = newType("KeyError", "builtins", clsLookup)
	clsIndexError    = newType("IndexError", "builtins", clsLookup)
	clsAttrError     = newType("AttributeError", "builtins", clsException)
	clsTypeError     = newType("TypeError", "builtins", clsException)
	clsValueError    = newType("ValueError", "builtins", clsException)
	clsStopIteration = newType("StopIteration", "builtins", clsException)
	clsRuntimeError  = newType("RuntimeError", "builtins", clsException)
	clsOverflowError = newType("OverflowError", "builtins", clsArithmetic)
	clsReError       = newType("error", "re", clsException)
)

// glom's exception types.
var (
	clsGlomError          = newType("GlomError", "glom.core", clsException)
	clsPathAccessError    = newType("PathAccessError", "glom.core", clsGlomError, clsAttrError, clsKeyError, clsIndexError)
	clsPathAssignError    = newType("PathAssignError", "glom.core", clsGlomError)
	clsCoalesceError      = newType("CoalesceError", "glom.core", clsGlomError)
	clsBadSpec            = newType("BadSpec", "glom.core", clsGlomError, clsTypeError)
	clsUnregisteredTarget = newType("UnregisteredTarget", "glom.core", clsGlomError)
	clsPathDeleteError    = newType("PathDeleteError", "glom.mutation", clsPathAssignError)
	clsMatchError         = newType("MatchError", "glom.matching", clsGlomError)
	clsTypeMatchError     = newType("TypeMatchError", "glom.matching", clsMatchError, clsTypeError)
	clsCheckError         = newType("CheckError", "glom.matching", clsGlomError)
	clsFoldError          = newType("FoldError", "glom.reduction", clsGlomError)
)

// pyExc is an exception instance.
type pyExc struct {
	cls  *pyType
	args []Value

	// getMessage implements glom's get_message() hook.
	getMessage func() string
	// reprFn implements a custom __repr__.
	reprFn func() string

	// fields used by glom's error-handling code
	path     Value
	partIdx  int
	inner    Value
	gkind    string
	checkMsg []Value

	// state added by GlomError._finalize
	wrapped       Value
	tbLines       []string
	scope         *pyScope
	finalized     string
	hasFinalized  bool
	targetSpecStr string
}

func (e *pyExc) typ() *pyType { return e.cls }

func newExcArgs(cls *pyType, args ...Value) *pyExc {
	return &pyExc{cls: cls, args: args}
}

func newExc(cls *pyType, msg string) *pyExc {
	return &pyExc{cls: cls, args: []Value{str(msg)}}
}

// excCopy is copy.copy() of an exception instance.
func excCopy(e *pyExc) *pyExc {
	c := *e
	c.args = append([]Value(nil), e.args...)
	return &c
}

// pyPanic carries a Python exception up the Go stack.
type pyPanic struct{ exc Value }

func raiseExc(e Value) {
	panic(pyPanic{e})
}

func raiseType(cls *pyType, format string, a ...any) {
	raiseExc(newExc(cls, fmt.Sprintf(format, a...)))
}

func typeErr(format string, a ...any) *pyExc {
	return newExc(clsTypeError, fmt.Sprintf(format, a...))
}

func valueErr(format string, a ...any) *pyExc {
	return newExc(clsValueError, fmt.Sprintf(format, a...))
}

// catchPy runs fn, returning the Python exception it raised, if any.
func catchPy(fn func()) (exc Value) {
	defer func() {
		if r := recover(); r != nil {
			if p, ok := r.(pyPanic); ok {
				exc = p.exc
				return
			}
			panic(r)
		}
	}()
	fn()
	return nil
}

func isExcInstance(v Value, cls *pyType) bool {
	e, ok := v.(*pyExc)
	if !ok {
		return false
	}
	return e.cls.isSubclassOf(cls)
}

// excStr is str(exc).
func excStr(v Value) string {
	e, ok := v.(*pyExc)
	if !ok {
		return pyStrOf(v)
	}
	if e.hasFinalized {
		return e.finalized
	}
	if e.scope != nil {
		e.targetSpecStr = formatTargetSpecTrace(e.scope, e.wrapped, traceWidth, 0, sMISSING, true)
		parts := []string{
			"error raised while processing, details below.",
			" Target-spec trace (most recent last):",
			e.targetSpecStr,
		}
		parts = append(parts, e.tbLines...)
		e.finalized = strings.Join(parts, "\n")
		e.hasFinalized = true
		return e.finalized
	}
	return excMessage(e)
}

// excMessage is the exception's message before any trace is added.
func excMessage(e *pyExc) string {
	if e.getMessage != nil {
		return e.getMessage()
	}
	switch len(e.args) {
	case 0:
		return ""
	case 1:
		return pyStrOf(e.args[0])
	default:
		return pyRepr(newTuple(e.args))
	}
}

// formatExcOnly is "".join(traceback.format_exception_only(type(e), e)).
func formatExcOnly(v Value) string {
	e, ok := v.(*pyExc)
	if !ok {
		return pyStrOf(v)
	}
	name := e.cls.qualName()
	msg := excStr(e)
	if msg == "" {
		return name + "\n"
	}
	return name + ": " + msg + "\n"
}

// ---------------------------------------------------------------- builders

func excRepr(e *pyExc) string {
	if e.reprFn != nil {
		return e.reprFn()
	}
	parts := make([]string, len(e.args))
	for i, a := range e.args {
		parts[i] = pyRepr(a)
	}
	return e.cls.Name + "(" + strings.Join(parts, ", ") + ")"
}

func newKeyError(key Value) *pyExc {
	return newExcArgs(clsKeyError, key)
}

// wrapGlomError implements GlomError.wrap(exc).
func wrapGlomError(v Value) Value {
	e, ok := v.(*pyExc)
	if !ok {
		return v
	}
	if e.cls.isSubclassOf(clsGlomError) {
		return e
	}
	name := "GlomError.wrap(" + e.cls.Name + ")"
	wrapperCls, found := wrapClasses[e.cls]
	if !found {
		wrapperCls = newType(name, "glom.core", e.cls, clsGlomError)
		wrapClasses[e.cls] = wrapperCls
	}
	w := excCopy(e)
	w.cls = wrapperCls
	w.getMessage = nil
	if e.getMessage != nil {
		msg := excMessage(e)
		w.getMessage = func() string { return msg }
	}
	w.wrapped = e
	return w
}

var wrapClasses = map[*pyType]*pyType{}
