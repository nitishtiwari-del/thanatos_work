package openapilint

import (
	"strconv"
	"strings"
)

// scanYamlErrors reproduces the npm yaml package's wording for the malformed
// documents a linter meets: a flow collection that never closes inside a
// block collection, an unclosed quote, and an alias whose anchor was never
// set. The scan only runs when the real parser also rejects the text, so a
// scanner report on valid YAML is ignored.
func scanYamlErrors(text string) error {
	s := &yamlScanner{lines: splitYamlLines(text), source: text}
	return s.run()
}

// splitYamlLines splits on line breaks, keeping the empty line a trailing
// break leaves behind, as the original's line numbering does.
func splitYamlLines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

// flowFrame is one collection bracket that has not closed yet.
type flowFrame struct {
	kind        byte
	blockIndent int
	root        bool
}

type yamlScanner struct {
	source  string
	lines   []string
	flow    []flowFrame
	quote   byte
	anchors map[string]bool
	err     error
}

func (s *yamlScanner) fail(reason string, line, col int) {
	s.err = &yamlError{message: npmErrorText(reason, s.lines, line, col)}
}

func (s *yamlScanner) run() error {
	rootSeen := false
	for i, line := range s.lines {
		if s.err != nil {
			break
		}
		if s.quote != 0 {
			// A quoted scalar may span lines; when it closes, the rest
			// of that line still holds content worth scanning.
			if end := skipQuoted(line, s.quote); end < len(line) {
				rest := line[end:]
				s.scanFlow(rest, leadingYamlSpaces(rest), &rootSeen, false)
			}
			continue
		}
		indent := leadingYamlSpaces(line)
		if indent == len(line) || strings.HasPrefix(line[indent:], "#") {
			continue
		}
		if len(s.flow) > 0 && indent <= s.flow[len(s.flow)-1].blockIndent {
			kind := s.flow[len(s.flow)-1].kind
			if kind == '[' {
				s.fail("Flow sequence in block collection must be sufficiently indented and end with a ]", i+1, indent+1)
			} else {
				s.fail("Flow map in block collection must be sufficiently indented and end with a }", i+1, indent+1)
			}
			break
		}
		isFirstContent := !rootSeen
		s.scanFlow(line[indent:], indent, &rootSeen, isFirstContent)
	}
	if s.err != nil {
		return s.err
	}
	if s.quote != 0 {
		line, col := endPosition(s.source, s.lines)
		if s.quote == '"' {
			s.fail("Missing closing \"quote", line, col)
		} else {
			s.fail("Missing closing 'quote", line, col)
		}
		return s.err
	}
	if len(s.flow) > 0 {
		line, col := endPosition(s.source, s.lines)
		inner := s.flow[len(s.flow)-1]
		if inner.root {
			if inner.kind == '[' {
				s.fail("Flow sequence must end with a ]", line, col)
			} else {
				s.fail("Flow map must end with a }", line, col)
			}
			return s.err
		}
		if inner.kind == '[' {
			s.fail("Flow sequence in block collection must be sufficiently indented and end with a ]", line, col)
		} else {
			s.fail("Flow map in block collection must be sufficiently indented and end with a }", line, col)
		}
		return s.err
	}
	return nil
}

// scanFlow walks one line of content, tracking brackets, quotes and anchors.
func (s *yamlScanner) scanFlow(body string, indent int, rootSeen *bool, firstContent bool) {
	for j := 0; j < len(body); j++ {
		c := body[j]
		switch {
		case c == '#' && (j == 0 || body[j-1] == ' ' || body[j-1] == '\t'):
			return
		case c == '\'' || c == '"':
			if end := skipQuoted(body[j+1:], c); j+1+end < len(body) {
				j += end
				continue
			}
			s.quote = c
			return
		case c == '&':
			s.noteAnchor(scanYamlName(body[j+1:]))
		case c == '*':
			name := scanYamlName(body[j+1:])
			if !s.anchors[name] {
				s.err = &yamlError{message: "Unresolved alias (the anchor must be set before the alias): " + name}
				return
			}
		case c == '[' || c == '{':
			// Only a bracket that opens the document itself is a root
			// flow; the npm package words those failures differently.
			root := !*rootSeen && firstContent && j == 0
			*rootSeen = true
			s.flow = append(s.flow, flowFrame{kind: c, blockIndent: indent, root: root})
		case c == ']' || c == '}':
			if len(s.flow) > 0 {
				s.flow = s.flow[:len(s.flow)-1]
			}
		}
	}
}

// leadingYamlSpaces counts the leading spaces and tabs of a line.
func leadingYamlSpaces(line string) int {
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' && line[i] != '\t' {
			return i
		}
	}
	return len(line)
}

// endPosition gives the line and column just past the text's end.
func endPosition(text string, lines []string) (int, int) {
	if strings.HasSuffix(text, "\n") {
		return len(lines), 1
	}
	if len(lines) == 0 {
		return 1, 1
	}
	return len(lines), len(lines[len(lines)-1]) + 1
}

// skipQuoted returns how much of text the quoted scalar consumes, without
// the opening quote; a doubled single quote escapes itself. The result is
// one past the text when the quote never closes.
func skipQuoted(text string, quote byte) int {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if quote == '\'' {
			if c == '\'' {
				if i+1 < len(text) && text[i+1] == '\'' {
					i++
					continue
				}
				return i + 1
			}
			continue
		}
		if c == '\\' && i+1 < len(text) {
			i++
			continue
		}
		if c == '"' {
			return i + 1
		}
	}
	return len(text) + 1
}

// scanYamlName reads an anchor or alias name.
func scanYamlName(text string) string {
	end := strings.IndexAny(text, " \t,]}:")
	if end < 0 {
		return text
	}
	return text[:end]
}

func (s *yamlScanner) noteAnchor(name string) {
	if s.anchors == nil {
		s.anchors = map[string]bool{}
	}
	s.anchors[name] = true
}

// npmErrorText lays out the npm yaml package's error: the reason, the line
// and column, then a two line code frame with a caret.
func npmErrorText(reason string, lines []string, line, col int) string {
	var out strings.Builder
	out.WriteString(reason)
	out.WriteString(" at line ")
	out.WriteString(strconv.Itoa(line))
	out.WriteString(", column ")
	out.WriteString(strconv.Itoa(col))
	out.WriteString(":\n\n")
	first := line - 1
	if first < 1 {
		first = 1
	}
	for i := first; i <= line && i <= len(lines); i++ {
		out.WriteString(lines[i-1])
		out.WriteString("\n")
	}
	out.WriteString(strings.Repeat(" ", col-1))
	out.WriteString("^\n")
	return out.String()
}
