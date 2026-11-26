// Package jserr implements the error values that nunjucks raises and the way
// their messages grow as they travel out of nested templates.
package jserr

import (
	"fmt"
	"strconv"
)

// TemplateErrorName is the name every template error carries.
const TemplateErrorName = "Template render error"

// Err is a JavaScript error value. Errors are raised as panics carrying an
// *Err and recovered where the original wraps its generated code in a
// try/catch block.
type Err struct {
	// Name is the error name, such as "Error", "TypeError" or
	// "Template render error".
	Name string
	// Message is the error message.
	Message string
	// Lineno and Colno locate the error; zero means unknown, exactly like the
	// falsy line and column numbers of the original.
	Lineno int
	Colno  int
	// IsTemplate marks the errors that know how to rewrite their own message
	// when they pass out of a template, the ones with an Update method.
	IsTemplate bool
	// firstUpdate records whether the error has already been updated once;
	// only the first update mentions a line and a column.
	firstUpdate bool
}

// Error returns the text String(error) produces in JavaScript.
func (e *Err) Error() string {
	if e.Message == "" {
		return e.Name
	}
	return e.Name + ": " + e.Message
}

// New returns a plain Error, as "new Error(message)" does.
func New(format string, args ...any) *Err {
	return &Err{Name: "Error", Message: fmt.Sprintf(format, args...)}
}

// TypeError returns a TypeError.
func TypeError(format string, args ...any) *Err {
	return &Err{Name: "TypeError", Message: fmt.Sprintf(format, args...)}
}

// Template returns a template error for the given position. A zero line or
// column means the position is unknown.
func Template(message string, lineno, colno int) *Err {
	return &Err{
		Name:        TemplateErrorName,
		Message:     message,
		Lineno:      lineno,
		Colno:       colno,
		IsTemplate:  true,
		firstUpdate: true,
	}
}

// Templatef is Template with a formatted message and no position.
func Templatef(format string, args ...any) *Err {
	return Template(fmt.Sprintf(format, args...), 0, 0)
}

// Wrap casts an error that is not a template error into one, keeping its text
// as the message, like the TemplateError constructor does with a cause.
func Wrap(cause *Err, lineno, colno int) *Err {
	return Template(cause.Error(), lineno, colno)
}

// Update prepends the template path, and on the first update the position, to
// the message of the error, as errors travel out of a template.
func (e *Err) Update(path string) *Err {
	if path == "" {
		path = "unknown path"
	}
	msg := "(" + path + ")"
	if e.firstUpdate {
		if e.Lineno != 0 && e.Colno != 0 {
			msg += " [Line " + strconv.Itoa(e.Lineno) + ", Column " + strconv.Itoa(e.Colno) + "]"
		} else if e.Lineno != 0 {
			msg += " [Line " + strconv.Itoa(e.Lineno) + "]"
		}
	}
	msg += "\n "
	if e.firstUpdate {
		msg += " "
	}
	e.Message = msg + e.Message
	e.firstUpdate = false
	return e
}

// Prettify prepares an error for the user of a template: errors that are not
// template errors are cast to one, the path is added to the message and,
// unless the dev option asked for the internal trace, the result is a plain
// error that cannot be updated again.
func Prettify(path string, withInternals bool, err *Err) *Err {
	if !err.IsTemplate {
		err = Wrap(err, 0, 0)
	}
	err.Update(path)
	if !withInternals {
		return &Err{Name: err.Name, Message: err.Message}
	}
	return err
}

// Handle is the runtime handleError of the original: an error that already
// knows its line keeps it, any other error becomes a template error at the
// given position.
func Handle(err *Err, lineno, colno int) *Err {
	if err.Lineno != 0 {
		return err
	}
	return Wrap(err, lineno, colno)
}

// Throw raises err as a panic.
func Throw(err *Err) {
	panic(err)
}

// Throwf raises a plain Error as a panic.
func Throwf(format string, args ...any) {
	panic(New(format, args...))
}

// ThrowType raises a TypeError as a panic.
func ThrowType(format string, args ...any) {
	panic(TypeError(format, args...))
}
