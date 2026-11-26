package evaluator

import (
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/ryanmab/ignored/lexer"
)

// This file defines the errors which evaluating ".gitignore" files and patterns can
// produce, with the messages of the original implementation.

// InvalidPatternError reports a pattern which was not valid syntactically.
type InvalidPatternError struct {
	// Pattern is the pattern which was invalid.
	Pattern string
	// Source is the error from the lexer, when the pattern was produced by lexing.
	Source *lexer.Error
}

// Error implements the error interface, reporting the offending pattern.
func (e *InvalidPatternError) Error() string {
	return "Invalid pattern: " + e.Pattern
}

// Unwrap returns the error from the lexer, when there is one.
func (e *InvalidPatternError) Unwrap() error {
	if e.Source == nil {
		return nil
	}
	return e.Source
}

// debug renders the error as the original implementation's debug representation.
func (e *InvalidPatternError) debug() string {
	source := "None"
	if e.Source != nil {
		source = "Some(" + debugLexerError(e.Source) + ")"
	}
	return fmt.Sprintf("InvalidPattern { pattern: %s, source: %s }", debugStr(e.Pattern), source)
}

// debugLexerError renders a lexer error as the original implementation's debug
// representation.
func debugLexerError(err *lexer.Error) string {
	return "InvalidPattern(" + debugStr(err.Pattern) + ")"
}

// InvalidRegexError reports a pattern which did not compile to a valid regular
// expression.
type InvalidRegexError struct {
	// Pattern is the pattern used to create the regular expression.
	Pattern string
	// Regex is the regular expression which was invalid.
	Regex string
	// Cause is the diagnostic of the regular expression compiler.
	Cause string
}

// Error implements the error interface, reporting the pattern and the compiler diagnostic.
func (e *InvalidRegexError) Error() string {
	return fmt.Sprintf("Pattern (%s) did not compile to a valid regular expression: %s", e.Pattern, e.Cause)
}

// debug renders the error as the original implementation's debug representation.
func (e *InvalidRegexError) debug() string {
	return fmt.Sprintf("InvalidRegex { pattern: %s, regex: %s, source: %s }",
		debugStr(e.Pattern), debugStr(e.Regex), debugRegexSyntax(e.Cause))
}

// debugRegexSyntax renders a regular expression diagnostic as the original engine's debug
// representation, framed with tildes.
func debugRegexSyntax(cause string) string {
	hr := repeatChar('~', 79)
	return "Syntax(\n" + hr + "\n" + cause + "\n" + hr + "\n)"
}

// repeatChar repeats a character, as the original engine does to frame diagnostics.
func repeatChar(char byte, count int) string {
	out := make([]byte, count)
	for i := range out {
		out[i] = char
	}
	return string(out)
}

// FileError reports a failure to read a file.
type FileError struct {
	// File is the path to the file which could not be read.
	File string
	// Err is the underlying error from the filesystem.
	Err error
}

// Error implements the error interface, reporting the file and the filesystem error.
func (e *FileError) Error() string {
	if e.Err == nil {
		return "Unable to read " + e.File + ": "
	}
	return "Unable to read " + e.File + ": " + ioErrorMessage(e.Err)
}

// Unwrap returns the error from the filesystem.
func (e *FileError) Unwrap() error {
	return e.Err
}

// debug renders the error as the original implementation's debug representation.
func (e *FileError) debug() string {
	source := "None"
	if e.Err != nil {
		source = debugIOError(e.Err)
	}
	return fmt.Sprintf("FileError { file: %s, source: %s }", debugPath(e.File), source)
}

// osError reports an error from the operating system, with the message the original
// implementation reports.
type osError struct {
	// code is the operating system error code.
	code int
	// message is the message of the operating system error.
	message string
	// kind is the name of the original implementation's error kind.
	kind string
}

// Error implements the error interface, reporting the message and code.
func (e *osError) Error() string {
	return fmt.Sprintf("%s (os error %d)", e.message, e.code)
}

// debug renders the error as the original implementation's debug representation.
func (e *osError) debug() string {
	return fmt.Sprintf("Os { code: %d, kind: %s, message: %s }", e.code, e.kind, debugStr(e.message))
}

// debugIOError renders an error as the original implementation's debug representation of
// an input/output error.
func debugIOError(err error) string {
	if err == nil {
		return "None"
	}
	if io, ok := asOsError(err); ok {
		return io.debug()
	}
	// Errors which are not from the operating system, such as invalid UTF-8, are reported
	// as the original implementation reports them.
	return fmt.Sprintf("Custom { kind: %s, error: %s }", ioErrorKind(err), debugStr(err.Error()))
}

// ioErrorKind returns the name of the original implementation's error kind for an error
// which did not come from the operating system.
func ioErrorKind(err error) string {
	if _, ok := err.(*utf8Error); ok {
		return "InvalidData"
	}
	return "Other"
}

// ioErrorMessage returns the message of a filesystem error, as the original implementation
// reports it.
func ioErrorMessage(err error) string {
	if io, ok := asOsError(err); ok {
		return io.Error()
	}
	return err.Error()
}

// asOsError converts a filesystem error into an osError with the original implementation's
// message and error kind, reporting whether the error came from the operating system.
func asOsError(err error) (*osError, bool) {
	if io, ok := err.(*osError); ok {
		return io, true
	}
	code, ok := errnoOf(err)
	if !ok {
		return nil, false
	}
	return &osError{code: code, message: osErrorMessage(code), kind: osErrorKind(code)}, true
}

// errnoOf extracts the operating system error code from a filesystem error.
func errnoOf(err error) (int, bool) {
	// The standard library reports the code as an integer type defined in the system call
	// package, which cannot be named here; the value is read reflectively instead.
	var pathError *os.PathError
	if !errors.As(err, &pathError) {
		return 0, false
	}
	value := reflect.ValueOf(pathError.Err)
	if value.Kind() != reflect.Uintptr {
		return 0, false
	}
	return int(value.Uint()), true
}

// osErrorMessage returns the message of an operating system error code.
func osErrorMessage(code int) string {
	switch code {
	case 1:
		return "Operation not permitted"
	case 2:
		return "No such file or directory"
	case 5:
		return "Input/output error"
	case 13:
		return "Permission denied"
	case 16:
		return "Device or resource busy"
	case 20:
		return "Not a directory"
	case 21:
		return "Is a directory"
	case 22:
		return "Invalid argument"
	case 24:
		return "Too many open files"
	case 28:
		return "No space left on device"
	case 30:
		return "Read-only file system"
	case 36:
		return "File name too long"
	case 40:
		return "Too many levels of symbolic links"
	default:
		return fmt.Sprintf("Unknown error %d", code)
	}
}

// osErrorKind returns the name of the original implementation's error kind for an
// operating system error code.
func osErrorKind(code int) string {
	switch code {
	case 1:
		return "PermissionDenied"
	case 2:
		return "NotFound"
	case 5:
		return "Uncategorized"
	case 13:
		return "PermissionDenied"
	case 16:
		return "ResourceBusy"
	case 20:
		return "NotADirectory"
	case 21:
		return "IsADirectory"
	case 22:
		return "InvalidInput"
	case 24:
		return "Uncategorized"
	case 28:
		return "StorageFull"
	case 30:
		return "ReadOnlyFilesystem"
	case 36:
		return "InvalidFilename"
	case 40:
		return "FilesystemLoop"
	default:
		return "Uncategorized"
	}
}
