// Python exception classes and their text, as CPython 3.12 produces them.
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
	"fmt"
	"strings"
)

// excClasses maps builtin exception names to their type objects.
var excClasses = map[string]*pyTypeT{}
var excRoot = &pyTypeT{name: "BaseException"}

// excHierarchy: parent -> children (order irrelevant here, used for issubclass)
var excParents = map[string]string{}

func init() {
	h := []struct{ name, parent string }{
		{"BaseException", ""},
		{"Exception", "BaseException"},
		{"ArithmeticError", "Exception"},
		{"AssertionError", "Exception"},
		{"AttributeError", "Exception"},
		{"BlockingIOError", "OSError"},
		{"BrokenPipeError", "ConnectionError"},
		{"BufferError", "Exception"},
		{"BytesWarning", "Warning"},
		{"ChildProcessError", "OSError"},
		{"ConnectionAbortedError", "ConnectionError"},
		{"ConnectionError", "OSError"},
		{"ConnectionRefusedError", "ConnectionError"},
		{"ConnectionResetError", "ConnectionError"},
		{"DeprecationWarning", "Warning"},
		{"EOFError", "Exception"},
		{"EncodingWarning", "Warning"},
		{"FileExistsError", "OSError"},
		{"FileNotFoundError", "OSError"},
		{"FloatingPointError", "ArithmeticError"},
		{"FutureWarning", "Warning"},
		{"GeneratorExit", "BaseException"},
		{"IOError", "OSError"},
		{"ImportError", "Exception"},
		{"ImportWarning", "Warning"},
		{"IndentationError", "SyntaxError"},
		{"IndexError", "LookupError"},
		{"InterruptedError", "OSError"},
		{"IsADirectoryError", "OSError"},
		{"KeyError", "LookupError"},
		{"KeyboardInterrupt", "BaseException"},
		{"LookupError", "Exception"},
		{"MemoryError", "Exception"},
		{"ModuleNotFoundError", "ImportError"},
		{"NameError", "Exception"},
		{"NotADirectoryError", "OSError"},
		{"NotImplementedError", "RuntimeError"},
		{"OSError", "Exception"},
		{"OverflowError", "ArithmeticError"},
		{"PendingDeprecationWarning", "Warning"},
		{"PermissionError", "OSError"},
		{"ProcessLookupError", "ConnectionError"},
		{"PythonFinalizationError", "BaseException"},
		{"RecursionError", "RuntimeError"},
		{"ReferenceError", "Exception"},
		{"ResourceWarning", "Warning"},
		{"RuntimeError", "Exception"},
		{"RuntimeWarning", "Warning"},
		{"StopAsyncIteration", "Exception"},
		{"StopIteration", "Exception"},
		{"SyntaxError", "Exception"},
		{"SyntaxWarning", "Warning"},
		{"SystemError", "Exception"},
		{"SystemExit", "BaseException"},
		{"TabError", "IndentationError"},
		{"TimeoutError", "OSError"},
		{"TypeError", "Exception"},
		{"UnboundLocalError", "NameError"},
		{"UnicodeDecodeError", "UnicodeError"},
		{"UnicodeEncodeError", "UnicodeError"},
		{"UnicodeError", "ValueError"},
		{"UnicodeTranslateError", "UnicodeError"},
		{"UnicodeWarning", "Warning"},
		{"UserWarning", "Warning"},
		{"ValueError", "Exception"},
		{"Warning", "Exception"},
		{"ZeroDivisionError", "ArithmeticError"},
	}
	for _, e := range h {
		t := &pyTypeT{name: e.name}
		excClasses[e.name] = t
		if e.parent != "" {
			excParents[e.name] = e.parent
		}
	}
}

// excIsSub reports whether name is a subclass of base.
func excIsSub(name, base string) bool {
	for n := name; n != ""; n = excParents[n] {
		if n == base {
			return true
		}
		if n == "BaseException" {
			return base == "BaseException"
		}
	}
	return false
}

// newExc builds an exception instance of the given class name.
func newExc(name string, args ...Value) *pyExcT {
	t := excClasses[name]
	if t == nil {
		t = &pyTypeT{name: name}
	}
	return &pyExcT{typ: t, args: args}
}

// pyError is the Go error wrapping a raised Python exception.
type pyError struct {
	e  *pyExcT
	tb []string
	// handlers reports whether an except handler is currently evaluating.
	inHandler int
}

func (p *pyError) Error() string { return excStr(p.e) }

func (p *pyError) Unwrap() error { return p }

// raiseErr returns a pyError for the given exception instance.
func raiseErr(e *pyExcT) *pyError {
	return &pyError{e: e}
}

// raiseTypeErr is a convenience for raising TypeError(msg).
func raiseTypeErr(format string, args ...interface{}) *pyError {
	return raiseErr(newExc("TypeError", strVal(fmt.Sprintf(format, args...))))
}

func raiseValueErr(format string, args ...interface{}) *pyError {
	return raiseErr(newExc("ValueError", strVal(fmt.Sprintf(format, args...))))
}

func raiseNameErr(name string) *pyError {
	return raiseErr(newExc("NameError", strVal("name '"+name+"' is not defined")))
}

func raiseAttrErr(v Value, attr string) *pyError {
	return raiseErr(newExc("AttributeError", strVal(
		"'"+typeName(v)+"' object has no attribute '"+attr+"'")))
}

func raiseIndexErr(typ string) *pyError {
	return raiseErr(newExc("IndexError", strVal(typ+" index out of range")))
}

func raiseKeyErr(key Value) *pyError {
	return raiseErr(newExc("KeyError", key))
}

func raiseZeroDiv(msg string) *pyError {
	return raiseErr(newExc("ZeroDivisionError", strVal(msg)))
}

func raiseOverflow(msg string) *pyError {
	return raiseErr(newExc("OverflowError", strVal(msg)))
}

func raiseNotImplementedType(op string, a, b Value) *pyError {
	return raiseTypeErr("unsupported operand type(s) for %s: '%s' and '%s'",
		op, typeName(a), typeName(b))
}

func raiseUnaryTypeErr(op string, a Value) *pyError {
	return raiseTypeErr("bad operand type for unary %s: '%s'", op, typeName(a))
}

// pyExcFromValue returns the exception value inside a Go error, or nil.
func pyExcFrom(err error) *pyExcT {
	if err == nil {
		return nil
	}
	if p, ok := err.(*pyError); ok {
		return p.e
	}
	if e, ok := err.(*Error); ok {
		return e.exc
	}
	return nil
}

// excStr implements str(e) for an exception.
func excStr(e *pyExcT) string {
	if e.baseStrFn != nil {
		return e.baseStrFn()
	}
	return baseExcStr(e)
}

func baseExcStr(e *pyExcT) string {
	switch e.typ.name {
	case "KeyError":
		if len(e.args) == 0 {
			return ""
		}
		return mustRepr(e.args[0])
	case "OSError", "IOError", "FileNotFoundError", "FileExistsError",
		"PermissionError", "IsADirectoryError", "NotADirectoryError",
		"InterruptedError", "TimeoutError", "ProcessLookupError",
		"BrokenPipeError", "ConnectionAbortedError",
		"ConnectionRefusedError", "ConnectionResetError",
		"BlockingIOError", "ChildProcessError":
		if len(e.args) >= 2 {
			errno, _ := e.args[0].(*pyIntT)
			strerr, _ := e.args[1].(*pyStrT)
			s := "[Errno " + intRepr(errno.v) + "] " + strerr.v
			if len(e.args) >= 3 {
				s += ": " + mustRepr(e.args[2])
			}
			return s
		}
	case "UnicodeDecodeError", "UnicodeEncodeError", "UnicodeTranslateError":
		if len(e.args) == 5 {
			enc, _ := goStr(e.args[0])
			reason, _ := goStr(e.args[4])
			s := "'" + enc + "' codec can't " + map[string]string{
				"UnicodeDecodeError":    "decode",
				"UnicodeEncodeError":    "encode",
				"UnicodeTranslateError": "translate",
			}[e.typ.name]
			if e.typ.name == "UnicodeDecodeError" {
				s += " byte " + unicodeErrDetail(e)
				s += ": " + reason
				return s
			}
			s += " character " + unicodeErrDetail(e)
			pos := "0"
			if p, ok := e.args[2].(*pyIntT); ok {
				pos = intRepr(p.v)
			}
			s += " in position " + pos + ": " + reason
			return s
		}
	case "SyntaxError", "IndentationError", "TabError":
		// str(SyntaxError) == msg (filename, line N)
		if e.msg != "" {
			fn := e.typ.name
			_ = fn
			name := "<unknown>"
			if e.filenameSet {
				name = e.filename
			}
			return fmt.Sprintf("%s (%s, line %d)", e.msg, name, e.line)
		}
	}
	switch len(e.args) {
	case 0:
		return ""
	case 1:
		s, err := strOf(e.args[0])
		if err != nil {
			return "<exception str() failed>"
		}
		return s
	default:
		return "(" + strings.Join(excArgsRepr(e.args), ", ") + ")"
	}
}

func unicodeErrDetail(e *pyExcT) string {
	// The message body is like: "byte 0xff in position 3" or
	// "bytes in position 2-3" for multi-byte failures.
	if b, ok := e.args[1].(*pyBytesT); ok {
		start, _ := e.args[2].(*pyIntT)
		end, _ := e.args[3].(*pyIntT)
		i := int(start.v.Int64())
		j := int(end.v.Int64())
		if i < 0 {
			i = 0
		}
		if j > len(b.v) {
			j = len(b.v)
		}
		if j > i {
			c := b.v[i]
			// Skip continuation bytes at the start, as CPython's
			// decoder error reporting does.
			if c&0xC0 == 0x80 {
				for i > 0 && b.v[i]&0xC0 == 0x80 {
					i--
				}
			}
			c = b.v[i]
			return goSprintf("byte 0x%02x in position %d", c, i)
		}
		return goSprintf("byte 0x%02x in position %d", b.v[i], i)
	}
	return "byte in position 0"
}

func hexByte(b byte) string {
	const hexd = "0123456789abcdef"
	return string([]byte{hexd[b>>4], hexd[b&0xf]})
}

func excArgsRepr(args []Value) []string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = mustRepr(a)
	}
	return parts
}

func excRepr(e *pyExcT) string {
	// repr(e) is type(e).__name__ + args repr
	if len(e.args) == 0 {
		return e.typ.name + "()"
	}
	return e.typ.name + "(" + strings.Join(excArgsRepr(e.args), ", ") + ")"
}

// excEq reports whether two exceptions have the same class (for except clauses).
func excMatches(e *pyExcT, cls *pyTypeT) bool {
	if cls.kind == tyExc {
		return excIsSub(e.typ.name, cls.name)
	}
	if cls.name == "BaseException" {
		return true
	}
	return excIsSub(e.typ.name, cls.name)
}

// Raise returns the exception Class(*args) for a Func or hook to return.
func Raise(class string, args ...Value) *Error {
	t := excClasses[class]
	if t == nil {
		t = &pyTypeT{name: class}
	}
	return &Error{exc: &pyExcT{typ: t, args: args}, Class: class}
}

// excInstanceOf reports whether v is an instance of class name.
func excInstanceOf(v Value, class string) bool {
	e, ok := v.(*pyExcT)
	if !ok {
		return false
	}
	return excIsSub(e.typ.name, class)
}

// ---------------------------------------------------------------- Error type

// Error is a Python exception leaving the library.
type Error struct {
	Class         string
	Message       string
	Text          string
	IsRenderError bool
	exc           *pyExcT
}

// Error returns Text.
func (e *Error) Error() string { return e.Text }
