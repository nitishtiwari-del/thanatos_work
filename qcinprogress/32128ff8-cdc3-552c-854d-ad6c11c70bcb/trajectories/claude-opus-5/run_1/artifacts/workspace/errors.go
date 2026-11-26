package jinja

import "fmt"

// Error is an exception raised by the template engine. Class is the name of the
// Python exception class, Message its str(). Lineno and Name are only set for
// TemplateSyntaxError and TemplateAssertionError.
type Error struct {
	Class   string
	Message string
	Lineno  int
	Name    string
}

func (e *Error) Error() string { return e.Class + ": " + e.Message }

// NewError builds an error for the given exception class and message.
func NewError(class, message string) *Error {
	return &Error{Class: class, Message: message}
}

func errf(class, format string, args ...any) *Error {
	return &Error{Class: class, Message: fmt.Sprintf(format, args...)}
}

func typeErrorf(format string, args ...any) *Error  { return errf("TypeError", format, args...) }
func valueErrorf(format string, args ...any) *Error { return errf("ValueError", format, args...) }
func keyErrorf(format string, args ...any) *Error   { return errf("KeyError", format, args...) }
func indexErrorf(format string, args ...any) *Error { return errf("IndexError", format, args...) }
func attrErrorf(format string, args ...any) *Error  { return errf("AttributeError", format, args...) }
func zeroDivErrorf(format string, args ...any) *Error {
	return errf("ZeroDivisionError", format, args...)
}
func overflowErrorf(format string, args ...any) *Error {
	return errf("OverflowError", format, args...)
}
func runtimeErrorf(format string, args ...any) *Error {
	return errf("TemplateRuntimeError", format, args...)
}
func filterArgErrorf(format string, args ...any) *Error {
	return errf("FilterArgumentError", format, args...)
}

// syntaxError builds a TemplateSyntaxError-like error with location data.
func syntaxError(class, message string, lineno int, name string) *Error {
	return &Error{Class: class, Message: message, Lineno: lineno, Name: name}
}

// templateNotFound mirrors jinja2.TemplateNotFound.
func templateNotFound(name string) *Error {
	return &Error{Class: "TemplateNotFound", Message: name}
}

func templatesNotFound(message string) *Error {
	return &Error{Class: "TemplatesNotFound", Message: message}
}

// syntaxErrorText renders the str() of a TemplateSyntaxError, which includes the
// location on following lines.
func syntaxErrorText(message string, lineno int, name string) string {
	location := fmt.Sprintf("line %d", lineno)
	if name != "" {
		location = fmt.Sprintf("File %q, %s", name, location)
	}
	return message + "\n  " + location
}
