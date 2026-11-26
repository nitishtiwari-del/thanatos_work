// Package pyerr models the Python exceptions that mpmath raises.
//
// Deep inside the arbitrary-precision kernel, exceptional conditions are
// signalled the way the Python original signals them: by unwinding the stack.
// A raise panics with an *Error; the outermost layer of the public API turns
// that panic back into a returned error.
package pyerr

import "github.com/mpmath/mpmath/internal/pyfmt"

// Error carries the class name and message of a Python exception.
type Error struct {
	Class string
	Msg   string
}

func (e *Error) Error() string {
	return e.Class + ": " + e.Msg
}

// IsValueError reports whether the exception would be caught by
// "except ValueError" in Python. ComplexResult derives from ValueError.
func (e *Error) IsValueError() bool {
	return e.Class == "ValueError" || e.Class == "ComplexResult"
}

// Raise panics with the given exception class and message.
func Raise(class, msg string) {
	panic(&Error{Class: class, Msg: msg})
}

// Value raises ValueError.
func Value(msg string) { Raise("ValueError", msg) }

// Type raises TypeError.
func Type(msg string) { Raise("TypeError", msg) }

// Overflow raises OverflowError.
func Overflow(msg string) { Raise("OverflowError", msg) }

// NotImplemented raises NotImplementedError.
func NotImplemented(msg string) { Raise("NotImplementedError", msg) }

// Attribute raises AttributeError.
func Attribute(msg string) { Raise("AttributeError", msg) }

// Key raises KeyError, whose message is the repr of the missing key.
func Key(key string) { Raise("KeyError", pyfmt.ReprStr(key)) }

// ZeroDivision raises ZeroDivisionError.
func ZeroDivision(msg string) { Raise("ZeroDivisionError", msg) }

// ComplexResult raises mpmath's ComplexResult, a ValueError subclass used to
// signal that a real function has to continue in the complex plane.
func ComplexResult(msg string) { Raise("ComplexResult", msg) }

// NoConvergence raises mpmath's NoConvergence.
func NoConvergence(msg string) { Raise("NoConvergence", msg) }

// Catch runs f and returns the exception it raised, or nil. Panics that are
// not Python exceptions keep propagating.
func Catch(f func()) (err *Error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	f()
	return nil
}

// Reraise re-raises a previously caught exception.
func Reraise(e *Error) {
	panic(e)
}
