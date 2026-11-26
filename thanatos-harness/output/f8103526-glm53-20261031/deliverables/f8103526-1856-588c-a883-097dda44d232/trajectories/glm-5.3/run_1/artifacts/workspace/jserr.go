package nunjucks

import (
	"strconv"
	"strings"
)

// jsError models the JavaScript errors the template runtime raises. It keeps
// the pieces the original uses when reporting errors: the error name, the
// message, the position, and whether the error has the TemplateError Update
// method.
type jsError struct {
	name    string
	message string
	// lineno and colno hold the position for the first update of the
	// message; nil means JavaScript undefined.
	lineno Value
	colno  Value
	// hasUpdate records whether the error is a TemplateError, whose Update
	// method prefixes the template path to the message.
	hasUpdate   bool
	firstUpdate bool
}

// newJSError builds a plain error, like throwing new Error(msg).
func newJSError(name, message string) *jsError {
	return &jsError{name: name, message: message}
}

// newTypeError builds a TypeError, which filters use for bad arguments.
func newTypeError(message string) *jsError {
	return &jsError{name: "TypeError", message: message}
}

// templateError builds a TemplateError, matching lib.TemplateError: the
// message is the name and message of the cause, and the position is recorded
// for the first Update.
func templateError(cause *jsError, lineno, colno Value) *jsError {
	return &jsError{
		name:        "Template render error",
		message:     cause.name + ": " + cause.message,
		lineno:      lineno,
		colno:       colno,
		hasUpdate:   true,
		firstUpdate: true,
	}
}

// newTemplateError builds a TemplateError from a message and position, which
// is what the parser and compiler do.
func newTemplateError(message string, lineno, colno Value) *jsError {
	return &jsError{
		name:        "Template render error",
		message:     message,
		lineno:      lineno,
		colno:       colno,
		hasUpdate:   true,
		firstUpdate: true,
	}
}

// Error renders the error the way String(err) does in JavaScript.
func (e *jsError) Error() string {
	if e.name == "" {
		return e.message
	}
	return e.name + ": " + e.message
}

// update prepends the template path to the message, adding the position only
// the first time, exactly like TemplateError.prototype.Update.
func (e *jsError) update(path string) *jsError {
	var msg strings.Builder
	msg.WriteString("(")
	if path == "" {
		msg.WriteString("unknown path")
	} else {
		msg.WriteString(path)
	}
	msg.WriteString(")")
	if e.firstUpdate {
		if truthy(e.lineno) && truthy(e.colno) {
			msg.WriteString(" [Line " + numText(e.lineno) + ", Column " + numText(e.colno) + "]")
		} else if truthy(e.lineno) {
			msg.WriteString(" [Line " + numText(e.lineno) + "]")
		}
	}
	msg.WriteString("\n ")
	if e.firstUpdate {
		msg.WriteString(" ")
	}
	e.message = msg.String() + e.message
	e.firstUpdate = false
	return e
}

// numText renders a position value.
func numText(v Value) string {
	if n, ok := v.(Num); ok {
		return formatNum(float64(n))
	}
	return toString(v)
}

// handleError implements runtime.handleError: an error that already has a
// position passes through unchanged, anything else is wrapped in a
// TemplateError with the position of the enclosing compiled function.
func handleError(err *jsError, lineno, colno Value) *jsError {
	if truthy(err.lineno) {
		return err
	}
	return templateError(err, lineno, colno)
}

// prettifyError implements lib._prettifyError: wrap non template errors, add
// the path to the message, and without the dev option replace the error with
// a plain one so that nested templates keep adding prefixes.
func prettifyError(path string, dev bool, err *jsError) *jsError {
	if !err.hasUpdate {
		err = templateError(err, nil, nil)
	}
	err.update(path)
	if !dev {
		return &jsError{name: err.name, message: err.message, hasUpdate: false}
	}
	return err
}

// position builds a Value from a lexer position, which is nil for unknown
// positions.
func position(lineno, colno int) (Value, Value) {
	if lineno < 0 || colno < 0 {
		return nil, nil
	}
	return Num(float64(lineno)), Num(float64(colno))
}

// numPosition builds the values handleError receives for a compiled function.
func numPosition(lineno, colno Value) (Value, Value) { return lineno, colno }

// itoa is a small helper used by error messages.
func itoa(i int) string { return strconv.Itoa(i) }
