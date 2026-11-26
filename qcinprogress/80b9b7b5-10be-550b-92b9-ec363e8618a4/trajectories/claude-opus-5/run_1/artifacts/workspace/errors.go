package yaml

import (
	"fmt"
	"strings"
)

// Mark is a position in a stream. Name is the stream's name; Index, Line and Column count code points
// from 0; Buffer is the decoded stream with its trailing NUL and Pointer the position in it.
type Mark struct {
	Name    string
	Index   int
	Line    int
	Column  int
	Buffer  []rune
	Pointer int
}

const markBreaks = "\x00\r\n\x85\u2028\u2029"

// Snippet is get_snippet(indent, max_length).
func (m *Mark) Snippet(indent, maxLength int) string {
	if m.Buffer == nil {
		return ""
	}
	half := float64(maxLength)/2 - 1
	head := ""
	start := m.Pointer
	for start > 0 && !strings.ContainsRune(markBreaks, m.Buffer[start-1]) {
		start--
		if float64(m.Pointer-start) > half {
			head = " ... "
			start += 5
			break
		}
	}
	tail := ""
	end := m.Pointer
	for end < len(m.Buffer) && !strings.ContainsRune(markBreaks, m.Buffer[end]) {
		end++
		if float64(end-m.Pointer) > half {
			tail = " ... "
			end -= 5
			break
		}
	}
	snippet := pyString(pySlice(m.Buffer, start, end))
	return spaces(indent) + head + snippet + tail + "\n" +
		spaces(indent+m.Pointer-start+pyLen(head)) + "^"
}

// spaces is ' '*count, which in Python is empty for a count below zero.
func spaces(count int) string {
	if count <= 0 {
		return ""
	}
	return strings.Repeat(" ", count)
}

// String is str(mark).
func (m *Mark) String() string {
	where := fmt.Sprintf("  in \"%s\", line %d, column %d", m.Name, m.Line+1, m.Column+1)
	if m.Buffer != nil {
		where += ":\n" + m.Snippet(4, 75)
	}
	return where
}

// The classes of a MarkedYAMLError.
const (
	classScannerError     = "ScannerError"
	classParserError      = "ParserError"
	classComposerError    = "ComposerError"
	classConstructorError = "ConstructorError"
)

// MarkedError is a MarkedYAMLError. Class is ScannerError, ParserError, ComposerError or
// ConstructorError; the other fields are its attributes, nil where Python has None.
type MarkedError struct {
	Class       string
	Context     *string
	ContextMark *Mark
	Problem     *string
	ProblemMark *Mark
	Note        *string
}

// Error is str(exc).
func (e *MarkedError) Error() string {
	var lines []string
	if e.Context != nil {
		lines = append(lines, *e.Context)
	}
	if e.ContextMark != nil &&
		(e.Problem == nil || e.ProblemMark == nil ||
			e.ContextMark.Name != e.ProblemMark.Name ||
			e.ContextMark.Line != e.ProblemMark.Line ||
			e.ContextMark.Column != e.ProblemMark.Column) {
		lines = append(lines, e.ContextMark.String())
	}
	if e.Problem != nil {
		lines = append(lines, *e.Problem)
	}
	if e.ProblemMark != nil {
		lines = append(lines, e.ProblemMark.String())
	}
	if e.Note != nil {
		lines = append(lines, *e.Note)
	}
	return strings.Join(lines, "\n")
}

// ReaderError is PyYAML's ReaderError. Character is the code point or the undecodable byte.
type ReaderError struct {
	Name      string
	Position  int
	Character int
	Encoding  string
	Reason    string
}

// Error is str(exc). Python indexes a bytes object for an undecodable byte, which gives an int, so
// both kinds of error print the same way.
func (e *ReaderError) Error() string {
	return fmt.Sprintf("unacceptable character #x%04x: %s\n  in \"%s\", position %d",
		e.Character, e.Reason, e.Name, e.Position)
}

// The classes of a YAMLError without marks.
const (
	classEmitterError     = "EmitterError"
	classSerializerError  = "SerializerError"
	classRepresenterError = "RepresenterError"
)

// YAMLError is a YAMLError without marks. Class is EmitterError, SerializerError or RepresenterError
// and Msg is str(exc).
type YAMLError struct {
	Class string
	Msg   string
}

// Error is str(exc).
func (e *YAMLError) Error() string { return e.Msg }

// PyError is an exception Python itself raises while PyYAML runs. Class is the name of its class and
// Msg is str(exc).
type PyError struct {
	Class string
	Msg   string
}

// Error is str(exc).
func (e *PyError) Error() string { return e.Msg }

// The library follows the original's control flow, which raises exceptions from
// deep inside the scanner, the parser and the emitter. An exception travels as
// a panic carrying pyPanic and is turned back into an error at the API's edge.
type pyPanic struct{ err error }

func raise(err error) { panic(pyPanic{err}) }

// catch recovers an exception raised by raise and stores it in errp. Any other
// panic is a bug in the port and keeps travelling.
func catch(errp *error) {
	if r := recover(); r != nil {
		p, ok := r.(pyPanic)
		if !ok {
			panic(r)
		}
		*errp = p.err
	}
}

func markedError(class string, context *string, contextMark *Mark, problem *string, problemMark *Mark, note *string) *MarkedError {
	return &MarkedError{
		Class: class, Context: context, ContextMark: contextMark,
		Problem: problem, ProblemMark: problemMark, Note: note,
	}
}

// str returns a pointer to s, for the error attributes Python leaves as None.
func str(s string) *string { return &s }

func typeError(format string, args ...any) *PyError {
	return &PyError{Class: "TypeError", Msg: fmt.Sprintf(format, args...)}
}

func valueError(format string, args ...any) *PyError {
	return &PyError{Class: "ValueError", Msg: fmt.Sprintf(format, args...)}
}

// keyError is a KeyError, whose str() is the repr() of the missing key.
func keyError(key any) *PyError {
	text, err := Repr(key)
	if err != nil {
		raise(err)
	}
	return &PyError{Class: "KeyError", Msg: text}
}
