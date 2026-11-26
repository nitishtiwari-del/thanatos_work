// Exceptions and their formatting, ported from chameleon/exc.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"fmt"
	"os"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// sourceExpressionMarkerLength is SOURCE_EXPRESSION_MARKER_LENGTH.
const sourceExpressionMarkerLength = 60

// templateError is chameleon.exc.TemplateError and its subclasses.
type templateError struct {
	class string
	msg   string
	token *Token
}

func newTemplateError(class, msg string, token *Token) *templateError {
	if token == nil {
		token = NewToken("")
	}
	return &templateError{class: class, msg: msg, token: token}
}

func newParseError(msg string, token *Token) *templateError {
	return newTemplateError("ParseError", msg, token)
}

func newCompilationError(msg string, token *Token) *templateError {
	return newTemplateError("CompilationError", msg, token)
}

func newLanguageError(msg string, token *Token) *templateError {
	return newTemplateError("LanguageError", msg, token)
}

func newExpressionError(msg string, token *Token) *templateError {
	return newTemplateError("ExpressionError", msg, token)
}

func newTranslationError(msg string, token *Token) *templateError {
	return newTemplateError("TranslationError", msg, token)
}

// Error implements the error interface with the exception text.
func (e *templateError) Error() string { return e.Text() }

// toExc converts the error into a Python exception instance.
func (e *templateError) toExc() *py.Exc {
	return py.NewChameleonExc(e.class, e.msg, e.token.text, e.Text)
}

// Text returns str(e).
func (e *templateError) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", e.msg)
	b.WriteString(" - String:     \"" + e.token.text + "\"")
	filename := e.token.filename
	if filename != "" {
		b.WriteString("\n")
		fmt.Fprintf(&b, " - Filename:   %s", filename)
	}
	lineno, column := e.token.Location()
	b.WriteString("\n")
	fmt.Fprintf(&b, " - Location:   (line %d: col %d)", lineno, column)
	if lineno != 0 && column != 0 {
		var lines []string
		if source, ok := e.token.Source(); ok {
			lines = iterSourceMarkerLines(splitLinesPy(source), e.token.text,
				lineno, column)
		} else if filename != "" && !strings.HasPrefix(filename, "<") {
			if data, err := readSourceFile(filename); err == nil {
				lines = iterSourceMarkerLines(fileLines(data),
					e.token.text, lineno, column)
			}
		}
		for _, l := range lines {
			b.WriteString("\n" + l)
		}
	}
	return b.String()
}

// splitLinesPy splits text as str.splitlines does.
func splitLinesPy(s string) []string {
	var out []string
	start := 0
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c != '\n' && c != '\r' {
			continue
		}
		out = append(out, string(rs[start:i]))
		if c == '\r' && i+1 < len(rs) && rs[i+1] == '\n' {
			i++
		}
		start = i + 1
	}
	if start < len(rs) {
		out = append(out, string(rs[start:]))
	}
	return out
}

// fileLines splits text the way iterating a text file does, keeping the
// line endings.
func fileLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// computeSourceMarker implements compute_source_marker.
func computeSourceMarker(line string, column int, expression string, size int) (string, string) {
	lrs := []rune(line)
	s := strings.TrimLeft(line, " \t\n\r\x0b\x0c")
	column -= len(lrs) - len([]rune(s))
	s = strings.TrimRight(s, " \t\n\r\x0b\x0c")
	srs := []rune(s)
	marker := "^"
	if column >= 0 && column <= len(srs) {
		rest := string(srs[column:])
		if i := strings.Index(rest, expression); i >= 0 {
			column += len([]rune(rest[:i]))
			marker = strings.Repeat("^", len([]rune(expression)))
		}
	}
	exprLen := len([]rune(expression))
	var offset int
	if exprLen > size {
		offset = column
		size = exprLen
	} else {
		window := float64(size-exprLen) / 2.0
		fOffset := float64(column) - window
		extra := float64(column) + window + float64(exprLen) - float64(len(srs))
		if extra < 0 {
			extra = 0
		}
		if extra > 3 {
			extra = 3
		}
		fOffset -= extra
		offset = int(fOffset)
		if fOffset < 0 && float64(offset) != fOffset {
			// Python's int() truncates towards zero.
			offset = int(fOffset)
		}
	}
	if offset > 0 {
		srs = srs[offset:]
		trimmed := strings.TrimLeft(string(srs), " \t\n\r\x0b\x0c")
		d := len(srs) - len([]rune(trimmed))
		s = "... " + trimmed
		srs = []rune(s)
		column += 4 - d
		column -= offset
		size += 4
	} else {
		s = string(srs)
	}
	if len(srs) > size {
		s = strings.TrimRight(string(srs[:size]), " \t\n\r\x0b\x0c") + " ..."
	}
	if column < 0 {
		column = 0
	}
	return s, strings.Repeat(" ", column) + marker
}

// iterSourceMarkerLines implements iter_source_marker_lines.
func iterSourceMarkerLines(source []string, expression string, line, column int) []string {
	for i, l := range source {
		if i+1 != line {
			continue
		}
		s, marker := computeSourceMarker(l, column, expression,
			sourceExpressionMarkerLength)
		return []string{
			" - Source:     " + s,
			"               " + marker,
		}
	}
	return nil
}

func ellipsify(s string, limit int) string {
	rs := []rune(s)
	if len(rs) > limit {
		return "... " + string(rs[len(rs)-(limit-4):])
	}
	return s
}

// renderErrorInfo is one entry of rcontext['__error__'].
type renderErrorInfo struct {
	expression string
	line       int
	column     int
	filename   string
	exc        *py.Exc
}

// exceptionFormatter implements chameleon.exc.ExceptionFormatter.
type exceptionFormatter struct {
	errors    []renderErrorInfo
	argNames  []string
	argValues []py.Value
	valueRepr func(py.Value) (py.Value, error)
	// rc identifies the render whose errors the formatter holds.
	rc *renderContext
}

func newExceptionFormatter(errors []renderErrorInfo, econtext, rcontext *py.Dict,
	valueRepr func(py.Value) (py.Value, error)) *exceptionFormatter {

	f := &exceptionFormatter{errors: errors, valueRepr: valueRepr}
	// kwargs = rcontext.copy(); kwargs.update(econtext)
	seen := map[string]int{}
	add := func(name string, v py.Value) {
		if strings.HasPrefix(name, "__") {
			return
		}
		if i, ok := seen[name]; ok {
			f.argValues[i] = v
			return
		}
		seen[name] = len(f.argNames)
		f.argNames = append(f.argNames, name)
		f.argValues = append(f.argValues, v)
	}
	if rcontext != nil {
		keys, vals, _ := py.DictItems(rcontext)
		for i, k := range keys {
			if s, ok := k.(*py.Str); ok {
				add(s.S(), vals[i])
			}
		}
	}
	if econtext != nil {
		keys, vals, _ := py.DictItems(econtext)
		for i, k := range keys {
			if s, ok := k.(*py.Str); ok {
				add(s.S(), vals[i])
			}
		}
	}
	return f
}

// Format produces the formatted exception text.
func (f *exceptionFormatter) Format() string {
	formattedArgs := make([]string, 0, len(f.argNames))
	for i, name := range f.argNames {
		r := "-"
		if f.valueRepr != nil {
			v, err := f.valueRepr(f.argValues[i])
			if err == nil {
				if s, ok := v.(*py.Str); ok {
					r = s.S()
				} else {
					s2, err := py.ToStr(v)
					if err == nil {
						r = s2
					}
				}
			}
		}
		formattedArgs = append(formattedArgs, name+": "+r)
	}
	for i := 1; i < len(formattedArgs); i++ {
		formattedArgs[i] = strings.Repeat(" ", 15) + formattedArgs[i]
	}
	var out []string
	var last *py.Exc
	for _, e := range f.errors {
		if e.exc != nil {
			if obj, start, end, ok := e.exc.DecodeInfo(); ok {
				str := safeNative(obj)
				rs := []rune(str)
				lo, hi := start, end
				if lo > len(rs) {
					lo = len(rs)
				}
				if hi > len(rs) {
					hi = len(rs)
				}
				s, marker := computeSourceMarker(str, lo, string(rs[lo:hi]),
					sourceExpressionMarkerLength)
				out = append(out, " - Stream:     "+s)
				out = append(out, "               "+marker)
			}
			last = e.exc
		}
		filename := e.filename
		if filename == "" {
			filename = "<string>"
		} else {
			filename = ellipsify(filename, 60)
		}
		out = append(out, " - Expression: \""+e.expression+"\"")
		out = append(out, " - Filename:   "+filename)
		out = append(out, fmt.Sprintf(" - Location:   (line %d: col %d)", e.line, e.column))
		if e.filename != "" && !strings.HasPrefix(e.filename, "<") &&
			e.line != 0 && e.column != 0 {
			if data, err := readSourceFile(e.filename); err == nil {
				out = append(out, iterSourceMarkerLines(fileLines(data),
					e.expression, e.line, e.column)...)
			}
		}
	}
	out = append(out, " - Arguments:  "+strings.Join(formattedArgs, "\n"))
	formatted := ""
	if last != nil {
		formatted = py.FormatExceptionOnly(last)
		prefix := last.ClassName() + ":"
		if strings.HasPrefix(formatted, prefix) {
			formatted = strings.TrimLeft(formatted[len(prefix):], " \t\n\r")
		}
	}
	return strings.Join(append([]string{formatted}, out...), "\n")
}

// readSourceFile reads a template file as UTF-8, replacing undecodable
// bytes, as the original does when it reads source lines back.
func readSourceFile(name string) (string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return py.Decode(data, "utf-8", "replace")
}

func safeNative(b []byte) string {
	s, err := py.Decode(b, "utf-8", "replace")
	if err != nil {
		return string(b)
	}
	return s
}
