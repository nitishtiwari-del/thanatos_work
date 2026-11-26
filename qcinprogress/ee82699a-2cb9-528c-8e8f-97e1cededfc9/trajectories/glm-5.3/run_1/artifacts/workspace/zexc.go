// Exception classes of chameleon.exc, as the original renders their text.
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

// markerLength mirrors SOURCE_EXPRESSION_MARKER_LENGTH.
const markerLength = 7

// Chameleon exception class hierarchy. Values are the class names; the
// map gives the parent class of each.
var chamExcParents = map[string]string{
	"RenderError":      "Exception",
	"TemplateError":    "Exception",
	"ParseError":       "TemplateError",
	"CompilationError": "TemplateError",
	"TranslationError": "TemplateError",
	"LanguageError":    "CompilationError",
	"ExpressionError":  "LanguageError",
}

func init() {
	for name, parent := range chamExcParents {
		t := &pyTypeT{name: name, kind: tyChamExc, chamParent: parent}
		excClasses[name] = t
		if parent == "Exception" {
			excParents[name] = "Exception"
		} else {
			excParents[name] = parent
		}
	}
}

// newTemplateError builds a chameleon template exception with a message
// and a token, as TemplateError(msg, token) is constructed.
func newTemplateError(class, msg string, tok *Token) *pyExcT {
	if tok == nil {
		tok = newToken("", 0, "", "")
	}
	t := excClasses[class]
	if t == nil {
		t = &pyTypeT{name: class, kind: tyChamExc}
	}
	e := &pyExcT{typ: t, args: []Value{strVal(msg), tokenVal(tok)}}
	e.chamMsg = msg
	e.chamToken = tok
	e.baseStrFn = func() string { return templateErrorStr(e) }
	return e
}

func newParseError(msg string, tok *Token) *pyError {
	return raiseErr(newTemplateError("ParseError", msg, tok))
}

func newCompilationError(msg string, tok *Token) *pyError {
	return raiseErr(newTemplateError("CompilationError", msg, tok))
}

func newLanguageError(msg string, tok *Token) *pyError {
	return raiseErr(newTemplateError("LanguageError", msg, tok))
}

func newExpressionError(msg string, tok *Token) *pyError {
	return raiseErr(newTemplateError("ExpressionError", msg, tok))
}

func newTranslationError(msg string, tok *Token) *pyError {
	return raiseErr(newTemplateError("TranslationError", msg, tok))
}

func newLookupError(msg string) *pyError {
	return raiseErr(newExc("LookupError", strVal(msg)))
}

func newKeyError(msg string) *pyError {
	return raiseErr(newExc("KeyError", strVal(msg)))
}

// isChamExc reports whether e is one of the chameleon.exc classes.
func isChamExc(e *pyExcT) bool {
	if e == nil || e.typ == nil {
		return false
	}
	return e.typ.kind == tyChamExc
}

// computeSourceMarker mirrors compute_source_marker.
func computeSourceMarker(line string, column int, expression string, size int) (string, string) {
	s := strings.TrimLeft(line, " \t\v\f\r\n")
	column -= len(line) - len(s)
	s = strings.TrimRight(s, " \t\v\f\r\n")

	i := strings.Index(s[column:], expression)
	marker := "^"
	if i >= 0 {
		column += i
		marker = strings.Repeat("^", len(expression))
	}

	var offset int
	if len(expression) > size {
		offset = column
		size = len(expression)
	} else {
		window := (size - len(expression)) / 2
		maxOffset := column + window + len(expression) - len(s)
		if maxOffset > 3 {
			maxOffset = 3
		} else if maxOffset < 0 {
			maxOffset = 0
		}
		offset = column - window - maxOffset
	}

	if offset > 0 {
		s = s[offset:]
		r := strings.TrimLeft(s, " \t")
		d := len(s) - len(r)
		s = "... " + r
		column += 4 - d
		column -= offset
		size += 4
	}

	if len(s) > size {
		s = strings.TrimRight(s[:size], " \t") + " ..."
	}

	return s, strings.Repeat(" ", column) + marker
}

// iterSourceMarkerLines mirrors iter_source_marker_lines, using in-memory
// source lines.
func iterSourceMarkerLines(lines []string, expression string, line, column int) []string {
	var out []string
	for i, l := range lines {
		if i+1 != line {
			continue
		}
		s, marker := computeSourceMarker(l, column, expression, markerLength)
		out = append(out, fmt.Sprintf(" - Source:     %s", s))
		out = append(out, fmt.Sprintf("               %s", marker))
		break
	}
	return out
}

// ellipsify mirrors ellipsify.
func ellipsify(s string, limit int) string {
	if len(s) > limit {
		return "... " + s[len(s)-(limit-4):]
	}
	return s
}

// templateErrorStr is TemplateError.__str__.
func templateErrorStr(e *pyExcT) string {
	msg := e.chamMsg
	tok := e.chamToken
	var b strings.Builder
	b.WriteString(msg)
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf(" - String:     \"%s\"", tok.s))
	if tok.filename != "" {
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf(" - Filename:   %s", tok.filename))
	}
	lineno, column := tok.Location()
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(" - Location:   (line %d: col %d)", lineno, column))
	if lineno != 0 && column != 0 {
		var lines []string
		if tok.source != "" {
			lines = iterSourceMarkerLines(splitLines(tok.source), tok.s, lineno, column)
		} else if tok.filename != "" && !strings.HasPrefix(tok.filename, "<") {
			lines = readSourceMarkerLines(tok.filename, tok.s, lineno, column)
		}
		for _, l := range lines {
			b.WriteString("\n")
			b.WriteString(l)
		}
	}
	return b.String()
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

func readSourceMarkerLines(filename, expression string, line, column int) []string {
	data, err := readFileSource(filename)
	if err != nil {
		return nil
	}
	return iterSourceMarkerLines(splitLines(string(data)), expression, line, column)
}

// chamError describes an error record as stored in rcontext['__error__'].
type chamError struct {
	expression string
	line       int
	column     int
	filename   string
	exc        *pyExcT
}

// exceptionFormatter mirrors exc.ExceptionFormatter.
func exceptionFormatter(errors []*chamError, kwargs []kvPair, valueReprFn func(Value) (string, error), exc *pyExcT) string {
	var out []string
	formattedArgs := make([]string, 0, len(kwargs))
	for _, kv := range kwargs {
		s, err := valueReprFn(kv.value)
		if err != nil {
			s = "<unknown>"
		}
		formattedArgs = append(formattedArgs, fmt.Sprintf("%s: %s", kv.key, s))
	}
	for index := range formattedArgs {
		if index > 0 {
			formattedArgs[index] = strings.Repeat(" ", 15) + formattedArgs[index]
		}
	}

	for _, errRec := range errors {
		if errRec.exc != nil && errRec.exc.typ.name == "UnicodeDecodeError" && errRec.exc.object != nil {
			objStr := safeNative(errRec.exc.object)
			s, marker := computeSourceMarker(objStr, errRec.exc.start,
				safeNativeRange(errRec.exc.object, errRec.exc.start, errRec.exc.end), markerLength)
			out = append(out, fmt.Sprintf(" - Stream:     %s", s))
			out = append(out, fmt.Sprintf("               %s", marker))
		}
		filename := errRec.filename
		if filename == "" {
			filename = "<string>"
		} else {
			filename = ellipsify(filename, 60)
		}
		out = append(out, fmt.Sprintf(" - Expression: \"%s\"", errRec.expression))
		out = append(out, fmt.Sprintf(" - Filename:   %s", filename))
		out = append(out, fmt.Sprintf(" - Location:   (line %d: col %d)", errRec.line, errRec.column))
		if errRec.filename != "" && !strings.HasPrefix(errRec.filename, "<") &&
			errRec.line != 0 && errRec.column != 0 {
			lines := readSourceMarkerLines(errRec.filename, errRec.expression, errRec.line, errRec.column)
			out = append(out, lines...)
		}
	}
	out = append(out, fmt.Sprintf(" - Arguments:  %s", strings.Join(formattedArgs, "\n")))

	formatted := formatExceptionOnly(exc)
	return strings.Join(append([]string{formatted}, out...), "\n")
}

// formatExceptionOnly is traceback.format_exception_only(...)[-1].
func formatExceptionOnly(e *pyExcT) string {
	cls := e.typ.name
	var body string
	if e.renderFormatted != nil {
		body = e.renderFormatted()
	} else {
		body = excStr(e)
	}
	prefix := cls + ":"
	if strings.HasPrefix(body, prefix) {
		return body
	}
	return prefix + " " + body
}

func safeNative(v Value) string {
	s, _ := strOf(v)
	return s
}

func safeNativeRange(v Value, start, end int) string {
	s := safeNative(v)
	if start < 0 || start > len(s) {
		return ""
	}
	if end > len(s) {
		end = len(s)
	}
	return s[start:end]
}
