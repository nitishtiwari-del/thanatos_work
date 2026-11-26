package jinja

import (
	"fmt"
	"strings"
)

// Error is an exception raised by the original implementation.
type Error struct {
	Class   string
	Message string
	Lineno  int
	Name    string
}

func (e *Error) Error() string { return e.Class + ": " + e.Message }

// NewError creates an exception with the given class and message.
func NewError(class, message string) *Error { return &Error{Class: class, Message: message} }

// exc creates an exception with no position information.
func exc(class, format string, a ...any) *Error {
	return &Error{Class: class, Message: fmt.Sprintf(format, a...)}
}

// syntaxError builds a TemplateSyntaxError.  Every error the original
// raises through its public API is translated, so str() is the plain
// message and the position is carried in the separate fields.
func syntaxError(msg string, lineno int, name string, source string) *Error {
	_ = source
	return &Error{Class: "TemplateSyntaxError", Message: msg, Lineno: lineno, Name: name}
}

// assertionError builds a TemplateAssertionError.
func assertionError(msg string, lineno int, name string, source string) *Error {
	_ = source
	return &Error{Class: "TemplateAssertionError", Message: msg, Lineno: lineno, Name: name}
}

// Common exception messages.
func typeError(format string, a ...any) *Error       { return exc("TypeError", format, a...) }
func valueError(format string, a ...any) *Error      { return exc("ValueError", format, a...) }
func zeroDiv(msg string) *Error                      { return exc("ZeroDivisionError", "%s", msg) }
func keyError(k Value) *Error                        { return exc("KeyError", "%s", reprOf(k)) }
func indexError(format string, a ...any) *Error      { return exc("IndexError", format, a...) }
func stopIteration() *Error                          { return exc("StopIteration", "") }
func overflowError(format string, a ...any) *Error   { return exc("OverflowError", format, a...) }
func lookupError(format string, a ...any) *Error     { return exc("LookupError", format, a...) }
func undefinedError(msg string) *Error               { return exc("UndefinedError", "%s", msg) }
func runtimeError(format string, a ...any) *Error    { return exc("RuntimeError", format, a...) }
func filterArgError(format string, a ...any) *Error  { return exc("FilterArgumentError", format, a...) }
func securityError(format string, a ...any) *Error   { return exc("SecurityError", format, a...) }
func assertionError2(format string, a ...any) *Error { return exc("AssertionError", format, a...) }
func notFoundError(name string) *Error {
	return exc("TemplateNotFound", "%s", name)
}
func memoryError() *Error { return exc("MemoryError", "") }

// templatesNotFound builds the select_template failure.
func templatesNotFound(message string, names []Value) *Error {
	if message == "" {
		parts := make([]string, 0, len(names))
		for _, n := range names {
			if u, ok := n.(*undefinedT); ok {
				parts = append(parts, u.failMessage())
				continue
			}
			parts = append(parts, strOf(n))
		}
		message = "none of the templates given were found: " + strings.Join(parts, ", ")
	}
	return exc("TemplatesNotFound", "%s", message)
}

// templateNotFound builds the TemplateNotFound exception.
func templateNotFound(name string) *Error {
	return exc("TemplateNotFound", "%s", name)
}

// attrErr builds an AttributeError like getattr on a builtin.
func attrErr(v Value, name string) *Error {
	return exc("AttributeError", "'%s' object has no attribute '%s'", TypeName(v), name)
}

// mustAtoi parses a decimal string without checking.
func mustAtoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// keyErr is the KeyError helper used by subscript and formatting code.
func keyErr(k Value) *Error { return keyError(k) }
