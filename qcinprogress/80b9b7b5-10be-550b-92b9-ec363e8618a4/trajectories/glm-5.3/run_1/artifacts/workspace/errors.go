package yaml

import (
	"fmt"
	"strings"
)

// Mark is a position in a stream.
type Mark struct {
	Name    string
	Index   int
	Line    int
	Column  int
	Buffer  []rune
	Pointer int
}

// pyRepeat is Python's string repetition, which ignores a negative count.
func pyRepeat(s string, n int) string {
	if n < 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

// Snippet is get_snippet(indent, max_length).
func (m *Mark) Snippet(indent, maxLength int) string {
	if m.Buffer == nil {
		return ""
	}
	head := ""
	start := m.Pointer
	for start > 0 && !isBreakRune(m.Buffer[start-1]) {
		start--
		// Python divides max_length by two, which keeps the fraction.
		if float64(m.Pointer-start) > float64(maxLength)/2-1 {
			head = " ... "
			start += 5
			break
		}
	}
	tail := ""
	end := m.Pointer
	for end < len(m.Buffer) && !isBreakRune(m.Buffer[end]) {
		end++
		if float64(end-m.Pointer) > float64(maxLength)/2-1 {
			tail = " ... "
			end -= 5
			break
		}
	}
	snippet := encodePyRunes(m.Buffer[start:end])
	return pyRepeat(" ", indent) + head + snippet + tail + "\n" +
		pyRepeat(" ", indent+m.Pointer-start+len(head)) + "^"
}

// isBreakRune reports whether a code point ends a line for a snippet.
func isBreakRune(r rune) bool {
	switch r {
	case 0, '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// String is str(mark).
func (m *Mark) String() string {
	where := fmt.Sprintf("  in \"%s\", line %d, column %d", m.Name, m.Line+1, m.Column+1)
	snippet := m.Snippet(4, 75)
	if snippet != "" {
		where += ":\n" + snippet
	}
	return where
}

// MarkedError is a MarkedYAMLError.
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

// ReaderError is PyYAML's ReaderError.
type ReaderError struct {
	Name      string
	Position  int
	Character int
	Encoding  string
	Reason    string
}

// Error is str(exc).
func (e *ReaderError) Error() string {
	return fmt.Sprintf("unacceptable character #x%04x: %s\n"+
		"  in \"%s\", position %d",
		e.Character, e.Reason, e.Name, e.Position)
}

// YAMLError is a YAMLError without marks.
type YAMLError struct {
	Class string
	Msg   string
}

// Error is str(exc).
func (e *YAMLError) Error() string { return e.Msg }

// PyError is an exception Python itself raises while PyYAML runs.
type PyError struct {
	Class string
	Msg   string
}

// Error is str(exc).
func (e *PyError) Error() string { return e.Msg }

// strPtr wraps a string as the field the API gives for an optional string.
func strPtr(s string) *string { return &s }

// markedError builds a MarkedYAMLError of the given class.
func markedError(class string, context *string, contextMark *Mark, problem string, problemMark *Mark) *MarkedError {
	return &MarkedError{Class: class, Context: context, ContextMark: contextMark,
		Problem: &problem, ProblemMark: problemMark}
}
