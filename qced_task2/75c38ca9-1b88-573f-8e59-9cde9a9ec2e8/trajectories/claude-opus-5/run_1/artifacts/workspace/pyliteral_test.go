package markdown2

import (
	"fmt"
	"strconv"
	"strings"
)

// The test cases carry their options in ".opts" files holding a Python
// literal, sometimes including `re.compile(...)` patterns and lambdas for the
// link-patterns extra. The parser below understands that subset.

// regexSpec is a parsed re.compile(...) call.
type regexSpec struct {
	pattern string
	flags   string // the encoded flag letters, e.g. "i"
}

// lambdaSpec is the source of a `lambda ...` expression.
type lambdaSpec struct {
	src string
}

type pyParser struct {
	s   string
	pos int
}

// parsePyLiteral parses the Python literal in s.
func parsePyLiteral(s string) (any, error) {
	p := &pyParser{s: s}
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos != len(p.s) {
		return nil, fmt.Errorf("trailing content at offset %d: %q", p.pos, p.s[p.pos:])
	}
	return v, nil
}

func (p *pyParser) skipSpace() {
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.pos++
			continue
		}
		if c == '#' {
			for p.pos < len(p.s) && p.s[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

func (p *pyParser) value() (any, error) {
	p.skipSpace()
	if p.pos >= len(p.s) {
		return nil, fmt.Errorf("unexpected end of input")
	}
	switch c := p.s[p.pos]; {
	case c == '{':
		return p.dict()
	case c == '[':
		items, err := p.sequence('[', ']')
		return items, err
	case c == '(':
		items, err := p.sequence('(', ')')
		return items, err
	case c == '\'' || c == '"':
		return p.str()
	case c == 'r' && p.pos+1 < len(p.s) && (p.s[p.pos+1] == '"' || p.s[p.pos+1] == '\''):
		p.pos++
		return p.rawStr()
	case strings.HasPrefix(p.s[p.pos:], "True"):
		p.pos += 4
		return true, nil
	case strings.HasPrefix(p.s[p.pos:], "False"):
		p.pos += 5
		return false, nil
	case strings.HasPrefix(p.s[p.pos:], "None"):
		p.pos += 4
		return nil, nil
	case strings.HasPrefix(p.s[p.pos:], "re.compile("):
		return p.reCompile()
	case strings.HasPrefix(p.s[p.pos:], "lambda"):
		return p.lambda()
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	return nil, fmt.Errorf("unexpected character %q at offset %d", p.s[p.pos], p.pos)
}

func (p *pyParser) dict() (any, error) {
	p.pos++ // '{'
	out := map[string]any{}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated dict")
		}
		if p.s[p.pos] == '}' {
			p.pos++
			return out, nil
		}
		key, err := p.value()
		if err != nil {
			return nil, err
		}
		ks, ok := key.(string)
		if !ok {
			return nil, fmt.Errorf("non-string dict key %v", key)
		}
		p.skipSpace()
		if p.pos >= len(p.s) || p.s[p.pos] != ':' {
			return nil, fmt.Errorf("expected ':' after dict key %q", ks)
		}
		p.pos++
		val, err := p.value()
		if err != nil {
			return nil, err
		}
		out[ks] = val
		p.skipSpace()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *pyParser) sequence(open, close byte) ([]any, error) {
	p.pos++ // open
	var out []any
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated sequence")
		}
		if p.s[p.pos] == close {
			p.pos++
			return out, nil
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipSpace()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *pyParser) str() (string, error) {
	quote := p.s[p.pos]
	p.pos++
	var sb strings.Builder
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '\\' && p.pos+1 < len(p.s) {
			p.pos++
			switch p.s[p.pos] {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			default:
				sb.WriteByte(p.s[p.pos])
			}
			p.pos++
			continue
		}
		if c == quote {
			p.pos++
			return sb.String(), nil
		}
		sb.WriteByte(c)
		p.pos++
	}
	return "", fmt.Errorf("unterminated string")
}

// rawStr parses an r"..." string, keeping backslashes verbatim.
func (p *pyParser) rawStr() (string, error) {
	quote := p.s[p.pos]
	p.pos++
	start := p.pos
	for p.pos < len(p.s) {
		if p.s[p.pos] == '\\' && p.pos+1 < len(p.s) {
			p.pos += 2
			continue
		}
		if p.s[p.pos] == quote {
			out := p.s[start:p.pos]
			p.pos++
			return out, nil
		}
		p.pos++
	}
	return "", fmt.Errorf("unterminated raw string")
}

func (p *pyParser) number() (any, error) {
	start := p.pos
	if p.s[p.pos] == '-' {
		p.pos++
	}
	for p.pos < len(p.s) && (p.s[p.pos] >= '0' && p.s[p.pos] <= '9' || p.s[p.pos] == '.') {
		p.pos++
	}
	f, err := strconv.ParseFloat(p.s[start:p.pos], 64)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (p *pyParser) reCompile() (any, error) {
	p.pos += len("re.compile(")
	pattern, err := p.value()
	if err != nil {
		return nil, err
	}
	ps, ok := pattern.(string)
	if !ok {
		return nil, fmt.Errorf("re.compile() pattern is not a string")
	}
	spec := regexSpec{pattern: ps}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated re.compile()")
		}
		if p.s[p.pos] == ')' {
			p.pos++
			return spec, nil
		}
		if p.s[p.pos] == ',' {
			p.pos++
			continue
		}
		if !strings.HasPrefix(p.s[p.pos:], "re.") {
			return nil, fmt.Errorf("unsupported re.compile() argument at %q", p.s[p.pos:])
		}
		p.pos += 3
		start := p.pos
		for p.pos < len(p.s) && p.s[p.pos] >= 'A' && p.s[p.pos] <= 'Z' {
			p.pos++
		}
		switch p.s[start:p.pos] {
		case "I", "IGNORECASE":
			spec.flags += "i"
		case "M", "MULTILINE":
			spec.flags += "m"
		case "S", "DOTALL":
			spec.flags += "s"
		case "U", "UNICODE":
			spec.flags += "u"
		case "L", "LOCALE":
			spec.flags += "l"
		default:
			return nil, fmt.Errorf("unsupported re flag %q", p.s[start:p.pos])
		}
	}
}

// lambda consumes a lambda expression, keeping its source for the harness to
// map to an equivalent Go function.
func (p *pyParser) lambda() (any, error) {
	start := p.pos
	depth := 0
	for p.pos < len(p.s) {
		switch p.s[p.pos] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return lambdaSpec{src: strings.TrimSpace(p.s[start:p.pos])}, nil
			}
			depth--
		case ',':
			if depth == 0 {
				return lambdaSpec{src: strings.TrimSpace(p.s[start:p.pos])}, nil
			}
		case '"', '\'':
			if _, err := p.str(); err != nil {
				return nil, err
			}
			continue
		}
		p.pos++
	}
	return nil, fmt.Errorf("unterminated lambda")
}
