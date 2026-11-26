package evaluator

import (
	"errors"
	"strconv"
	"strings"

	"github.com/ryanmab/ignored/internal/logfmt"
	"github.com/ryanmab/ignored/lexer"
)

// InvalidPatternError reports a pattern contained inside a `.gitignore` file
// which was not valid syntactically.
type InvalidPatternError struct {
	// Pattern is the pattern that was invalid.
	Pattern string

	// Source is the underlying error from the lexer, if available.
	Source *lexer.Error
}

// Error describes the invalid pattern.
func (e *InvalidPatternError) Error() string {
	return "Invalid pattern: " + e.Pattern
}

// Unwrap returns the underlying error from the lexer, if available.
func (e *InvalidPatternError) Unwrap() error {
	if e.Source == nil {
		return nil
	}

	return e.Source
}

func (e *InvalidPatternError) debug() string {
	source := "None"
	if e.Source != nil {
		source = "Some(InvalidPattern(" + logfmt.Quote(e.Source.Pattern) + "))"
	}

	return "InvalidPattern { pattern: " + logfmt.Quote(e.Pattern) + ", source: " + source + " }"
}

// InvalidRegexError reports a pattern contained inside a `.gitignore` file
// which did not compile to a valid regular expression, and therefore could
// not be evaluated.
type InvalidRegexError struct {
	// Pattern is the pattern used to create the regular expression.
	Pattern string

	// Regex is the regular expression that was invalid.
	Regex string

	// Cause is the explanation given by the regular expression compiler.
	Cause string

	// limit is the size limit which was exceeded, or zero when the expression
	// failed to compile for another reason.
	limit int
}

// Error describes the pattern and why it did not compile.
func (e *InvalidRegexError) Error() string {
	return "Pattern (" + e.Pattern + ") did not compile to a valid regular expression: " + e.Cause
}

func (e *InvalidRegexError) debug() string {
	source := "Syntax(\n" + divider + "\n" + e.Cause + "\n" + divider + "\n)"
	if e.limit > 0 {
		source = "CompiledTooBig(" + strconv.Itoa(e.limit) + ")"
	}

	return "InvalidRegex { pattern: " + logfmt.Quote(e.Pattern) +
		", regex: " + logfmt.Quote(e.Regex) +
		", source: " + source + " }"
}

// divider surrounds a compiler explanation which spans several lines.
var divider = strings.Repeat("~", 79)

// FileError reports a git config or `.gitignore` file which could not be
// read.
type FileError struct {
	// File is the path to the file that could not be read.
	File string

	// Err is the underlying error from the filesystem.
	Err error
}

// Error describes the file and why it could not be read.
func (e *FileError) Error() string {
	return "Unable to read " + logfmt.Display(e.File) + ": " + systemMessage(e.Err)
}

// Unwrap returns the underlying error from the filesystem.
func (e *FileError) Unwrap() error {
	return e.Err
}

func (e *FileError) debug() string {
	return "FileError { file: " + logfmt.QuotePath(e.File) + ", source: " + systemDebug(e.Err) + " }"
}

// debuggable is an error which knows how it is rendered in a log record.
type debuggable interface {
	debug() string
}

// errorDebug renders an error the way it appears in a log record.
func errorDebug(err error) string {
	if debuggable, ok := err.(debuggable); ok {
		return debuggable.debug()
	}

	return systemDebug(err)
}

// systemError describes a failure reported by the operating system.
type systemError struct {
	code    int
	kind    string
	message string
}

// systemMessage renders a filesystem failure as a sentence.
func systemMessage(err error) string {
	known, ok := asSystemError(err)
	if !ok {
		return err.Error()
	}

	return known.message + " (os error " + strconv.Itoa(known.code) + ")"
}

// systemDebug renders a filesystem failure as it appears in a log record.
func systemDebug(err error) string {
	known, ok := asSystemError(err)
	if !ok {
		return logfmt.Quote(err.Error())
	}

	return "Os { code: " + strconv.Itoa(known.code) +
		", kind: " + known.kind +
		", message: " + logfmt.Quote(known.message) + " }"
}

// asSystemError recognises a failure which came from the operating system.
//
// The text of such a failure is the only part of it which travels through the
// error interface, so it is what the failure is recognised by.
func asSystemError(err error) (systemError, bool) {
	for unwrapped := err; unwrapped != nil; unwrapped = errors.Unwrap(unwrapped) {
		if known, ok := systemErrors[unwrapped.Error()]; ok {
			return known, true
		}
	}

	return systemError{}, false
}

// systemErrors maps the text of the filesystem failures which can be reported
// while reading an ignore file to how the operating system describes them.
//
// The codes are the ones Linux uses.
var systemErrors = map[string]systemError{
	"operation not permitted":               {1, "PermissionDenied", "Operation not permitted"},
	"no such file or directory":             {2, "NotFound", "No such file or directory"},
	"interrupted system call":               {4, "Interrupted", "Interrupted system call"},
	"input/output error":                    {5, "Uncategorized", "Input/output error"},
	"bad file descriptor":                   {9, "Uncategorized", "Bad file descriptor"},
	"resource temporarily unavailable":      {11, "WouldBlock", "Resource temporarily unavailable"},
	"cannot allocate memory":                {12, "OutOfMemory", "Cannot allocate memory"},
	"permission denied":                     {13, "PermissionDenied", "Permission denied"},
	"device or resource busy":               {16, "ResourceBusy", "Device or resource busy"},
	"file exists":                           {17, "AlreadyExists", "File exists"},
	"invalid cross-device link":             {18, "CrossesDevices", "Invalid cross-device link"},
	"no such device":                        {19, "Uncategorized", "No such device"},
	"not a directory":                       {20, "NotADirectory", "Not a directory"},
	"is a directory":                        {21, "IsADirectory", "Is a directory"},
	"invalid argument":                      {22, "InvalidInput", "Invalid argument"},
	"too many open files in system":         {23, "Uncategorized", "Too many open files in system"},
	"too many open files":                   {24, "Uncategorized", "Too many open files"},
	"text file busy":                        {26, "ExecutableFileBusy", "Text file busy"},
	"file too large":                        {27, "FileTooLarge", "File too large"},
	"no space left on device":               {28, "StorageFull", "No space left on device"},
	"illegal seek":                          {29, "NotSeekable", "Illegal seek"},
	"read-only file system":                 {30, "ReadOnlyFilesystem", "Read-only file system"},
	"too many links":                        {31, "TooManyLinks", "Too many links"},
	"file name too long":                    {36, "InvalidFilename", "File name too long"},
	"function not implemented":              {38, "Unsupported", "Function not implemented"},
	"directory not empty":                   {39, "DirectoryNotEmpty", "Directory not empty"},
	"too many levels of symbolic links":     {40, "FilesystemLoop", "Too many levels of symbolic links"},
	"value too large for defined data type": {75, "Uncategorized", "Value too large for defined data type"},
}
