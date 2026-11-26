package markdown2

import (
	"fmt"
	"strconv"
	"strings"
)

// The .opts files in the test suite are Python dictionary literals. This file
// parses the subset of Python literal syntax they use: dicts, lists, tuples,
// single- and double-quoted strings (with r/b prefixes), ints, floats, the
// names True/False/None, re.compile(...) patterns and the one lambda form
// "lambda m: \"...\" % int(m.group(N))".

// pyOptsParser parses a Python literal, tracking position.
type pyOptsParser struct {
	s   string
	pos int
}

// parsePyOpts parses an .opts file body into a map.
func parsePyOpts(src string) (map[string]any, error) {
	// Allow the `#` comment lines some of the files start with.
	lines := strings.Split(src, "\n")
	var kept []string
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		kept = append(kept, l)
	}
	p := &pyOptsParser{s: strings.Join(kept, "\n")}
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipWS()
	if p.pos != len(p.s) {
		return nil, fmt.Errorf("trailing input at %d: %q", p.pos, p.s[p.pos:])
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a dict, got %T", v)
	}
	return m, nil
}

func (p *pyOptsParser) skipWS() {
	for p.pos < len(p.s) {
		switch p.s[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		case '#':
			// comment to end of line
			for p.pos < len(p.s) && p.s[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *pyOptsParser) parseValue() (any, error) {
	p.skipWS()
	if p.pos >= len(p.s) {
		return nil, fmt.Errorf("unexpected end of input")
	}
	// String prefixes: r"..." and the like.
	if c := p.s[p.pos]; c == 'r' || c == 'R' || c == 'b' || c == 'B' || c == 'u' || c == 'U' || c == 'f' || c == 'F' {
		if p.pos+1 < len(p.s) && (p.s[p.pos+1] == '"' || p.s[p.pos+1] == '\'') {
			return p.parseString()
		}
	}
	// Call forms: re.compile(...) / int(...) / lambda ...
	{
		save := p.pos
		if id, ok := p.parseQualifiedIdentifier(); ok {
			if id == "lambda" {
				return p.parseLambdaBody()
			}
			if p.pos < len(p.s) && p.s[p.pos] == '(' {
				return p.parseCall(id)
			}
		}
		p.pos = save
	}
	switch c := p.s[p.pos]; {
	case c == '{':
		return p.parseDict()
	case c == '[':
		return p.parseList()
	case c == '(':
		return p.parseTuple()
	case c == '"' || c == '\'':
		return p.parseString()
	case c >= '0' && c <= '9' || c == '-' || c == '+':
		return p.parseNumber()
	default:
		return p.parseName()
	}
}

func (p *pyOptsParser) parseDict() (any, error) {
	p.pos++ // {
	out := map[string]any{}
	for {
		p.skipWS()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated dict")
		}
		if p.s[p.pos] == '}' {
			p.pos++
			return out, nil
		}
		k, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		key, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("dict key is not a string: %T", k)
		}
		p.skipWS()
		if p.pos >= len(p.s) || p.s[p.pos] != ':' {
			return nil, fmt.Errorf("expected ':' at %d", p.pos)
		}
		p.pos++
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out[key] = v
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *pyOptsParser) parseList() (any, error) {
	p.pos++ // [
	var out []any
	for {
		p.skipWS()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated list")
		}
		if p.s[p.pos] == ']' {
			p.pos++
			return out, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
}

// parseTuple parses a Python tuple, returning it as a slice; a 2-tuple of
// (pattern, repl) is turned into a linkPattern.
func (p *pyOptsParser) parseTuple() (any, error) {
	p.pos++ // (
	var items []any
	first := true
	for {
		p.skipWS()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated tuple")
		}
		if p.s[p.pos] == ')' {
			p.pos++
			break
		}
		// The head of a tuple may be a call form such as re.compile("x", re.I)
		// or a lambda; parse those as a single value and keep going.
		if first {
			first = false
			p.skipWS()
			save := p.pos
			if id, ok := p.parseQualifiedIdentifier(); ok {
				if id == "lambda" {
					v, err := p.parseLambdaBody()
					if err != nil {
						return nil, err
					}
					items = append(items, v)
					p.skipWS()
					if p.pos < len(p.s) && p.s[p.pos] == ',' {
						p.pos++
					}
					continue
				}
				if p.pos < len(p.s) && p.s[p.pos] == '(' {
					v, err := p.parseCall(id)
					if err != nil {
						return nil, err
					}
					items = append(items, v)
					p.skipWS()
					if p.pos < len(p.s) && p.s[p.pos] == ',' {
						p.pos++
					}
					continue
				}
			}
			p.pos = save
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		items = append(items, v)
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
	if len(items) == 2 {
		if lp, ok := tupleToLinkPattern(items[0], items[1]); ok {
			return lp, nil
		}
	}
	return items, nil
}

func (p *pyOptsParser) parseIdentifier() (string, bool) {
	start := p.pos
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || p.pos > start && c >= '0' && c <= '9' {
			p.pos++
		} else {
			break
		}
	}
	if p.pos == start {
		return "", false
	}
	return p.s[start:p.pos], true
}

// parseQualifiedIdentifier parses names like re.compile or m.group.
func (p *pyOptsParser) parseQualifiedIdentifier() (string, bool) {
	start := p.pos
	for {
		if _, ok := p.parseIdentifier(); !ok {
			return "", false
		}
		if p.pos+1 < len(p.s) && p.s[p.pos] == '.' &&
			(p.s[p.pos+1] == '_' || p.s[p.pos+1] >= 'a' && p.s[p.pos+1] <= 'z' ||
				p.s[p.pos+1] >= 'A' && p.s[p.pos+1] <= 'Z') {
			p.pos++ // consume '.'
			continue
		}
		return p.s[start:p.pos], true
	}
}

func (p *pyOptsParser) parseCall(name string) (any, error) {
	p.pos++ // (
	switch name {
	case "re.compile":
		// re.compile(pattern[, flags])
		args, err := p.parseCallArgs()
		if err != nil {
			return nil, err
		}
		if len(args) < 1 {
			return nil, fmt.Errorf("re.compile needs a pattern")
		}
		pat, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("re.compile pattern is not a string")
		}
		flags := ""
		if len(args) > 1 {
			if fl, ok := args[1].(string); ok {
				flags = fl
			}
		}
		return &pyOptsRe{pattern: pat, flags: flags}, nil
	case "int":
		args, err := p.parseCallArgs()
		if err != nil {
			return nil, err
		}
		if len(args) != 1 {
			return nil, fmt.Errorf("int() takes one argument")
		}
		return &pyOptsIntCall{arg: args[0]}, nil
	case "lambda":
		// lambda m: <body>
		return p.parseLambdaBody()
	}
	return nil, fmt.Errorf("unsupported call %q in opts file", name)
}

func (p *pyOptsParser) parseCallArgs() ([]any, error) {
	var args []any
	for {
		p.skipWS()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("unterminated call")
		}
		if p.s[p.pos] == ')' {
			p.pos++
			return args, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
}

// parseLambdaBody parses the body of "lambda m: ...", supporting the two forms
// used by the suite: a %-format of int(m.group(N)) and a plain string.
func (p *pyOptsParser) parseLambdaBody() (any, error) {
	// skip the parameter list and the colon
	p.skipWS()
	if p.pos >= len(p.s) || p.s[p.pos] != '(' {
		// "lambda m: body" — consume up to the colon
		for p.pos < len(p.s) && p.s[p.pos] != ':' {
			p.pos++
		}
	} else {
		depth := 0
		for p.pos < len(p.s) {
			if p.s[p.pos] == '(' {
				depth++
			} else if p.s[p.pos] == ')' {
				depth--
				if depth == 0 {
					p.pos++
					break
				}
			}
			p.pos++
		}
		p.skipWS()
	}
	if p.pos >= len(p.s) || p.s[p.pos] != ':' {
		return nil, fmt.Errorf("expected ':' after lambda params")
	}
	p.pos++
	bodyStart := p.pos
	// The body runs to the end of the lambda: up to a ',' or ')' at depth 0
	// or the end of input.
	depth := 0
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				goto done
			}
			depth--
		case ',':
			if depth == 0 {
				goto done
			}
		}
		p.pos++
	}
done:
	body := strings.TrimSpace(p.s[bodyStart:p.pos])
	return p.parseLambdaExpr(body)
}

// parseLambdaExpr compiles the lambda body into a repl function. The suite
// uses "<fmt>" % int(m.group(N)) and plain string bodies.
func (p *pyOptsParser) parseLambdaExpr(body string) (any, error) {
	// Find the string literal at the start of the body, then check for a
	// %-format expression after it.
	if q := body[0]; q == '"' || q == '\'' {
		for i := 1; i < len(body); i++ {
			if body[i] == '\\' {
				i++
				continue
			}
			if body[i] == q {
				fmtStr, err := unquotePyString(body[:i+1])
				if err != nil {
					return nil, err
				}
				rest := strings.TrimSpace(body[i+1:])
				if strings.HasPrefix(rest, "%") {
					rhs := strings.TrimSpace(rest[1:])
					if strings.HasPrefix(rhs, "int(") && strings.HasSuffix(rhs, ")") {
						inner := strings.TrimSpace(rhs[len("int(") : len(rhs)-1])
						if strings.HasPrefix(inner, "m.group(") && strings.HasSuffix(inner, ")") {
							g := strings.TrimSpace(inner[len("m.group(") : len(inner)-1])
							idx, err := strconv.Atoi(g)
							if err == nil {
								return &pyOptsLambda{format: fmtStr, group: idx}, nil
							}
						}
					}
				}
				// A plain string lambda body.
				return &pyOptsLambda{literal: fmtStr}, nil
			}
		}
	}
	if s, err := unquotePyString(body); err == nil {
		return &pyOptsLambda{literal: s}, nil
	}
	return nil, fmt.Errorf("unsupported lambda body: %q", body)
}

func unquotePyString(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return "", fmt.Errorf("not a string: %q", s)
	}
	raw := false
	if strings.HasPrefix(s, "r") || strings.HasPrefix(s, "R") {
		raw = true
		s = s[1:]
	}
	if len(s) < 2 {
		return "", fmt.Errorf("not a string: %q", s)
	}
	q := s[0]
	if q != '"' && q != '\'' {
		return "", fmt.Errorf("not a string: %q", s)
	}
	if s[len(s)-1] != q {
		return "", fmt.Errorf("unterminated string: %q", s)
	}
	body := s[1 : len(s)-1]
	if raw {
		return body, nil
	}
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] == '\\' && i+1 < len(body) {
			i++
			switch body[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			default:
				b.WriteByte('\\')
				b.WriteByte(body[i])
			}
		} else {
			b.WriteByte(body[i])
		}
	}
	return b.String(), nil
}

func (p *pyOptsParser) parseString() (any, error) {
	raw := false
	prefixes := 0
	for p.pos+prefixes < len(p.s) {
		switch p.s[p.pos+prefixes] {
		case 'r', 'R':
			raw = true
			prefixes++
		case 'b', 'B', 'u', 'U', 'f', 'F':
			prefixes++
		default:
			goto quoted
		}
	}
quoted:
	p.pos += prefixes
	if p.pos >= len(p.s) {
		return nil, fmt.Errorf("unterminated string")
	}
	start := p.pos
	q := p.s[p.pos]
	p.pos++
	var b strings.Builder
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '\\' && p.pos+1 < len(p.s) && !raw {
			b.WriteByte(c)
			p.pos++
			b.WriteByte(p.s[p.pos])
			p.pos++
			continue
		}
		if c == q {
			p.pos++
			s := b.String()
			if raw {
				return s, nil
			}
			return unescapePyStringBody(s)
		}
		b.WriteByte(c)
		p.pos++
	}
	return nil, fmt.Errorf("unterminated string starting at %d", start)
}
func unescapePyStringBody(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

func (p *pyOptsParser) parseNumber() (any, error) {
	start := p.pos
	if p.pos < len(p.s) && (p.s[p.pos] == '-' || p.s[p.pos] == '+') {
		p.pos++
	}
	for p.pos < len(p.s) && (p.s[p.pos] >= '0' && p.s[p.pos] <= '9' || p.s[p.pos] == '.') {
		p.pos++
	}
	return strconv.ParseFloat(p.s[start:p.pos], 64)
}

func (p *pyOptsParser) parseName() (any, error) {
	// Handles re.I, True, False, None and m.group(N) style fragments inside
	// lambda bodies (which are parsed separately).
	start := p.pos
	ident, ok := p.parseIdentifier()
	if !ok {
		return nil, fmt.Errorf("unexpected character %q at %d", p.s[p.pos], p.pos)
	}
	switch ident {
	case "True":
		return true, nil
	case "False":
		return false, nil
	case "None":
		return nil, nil
	}
	// Attribute access like re.I / re.IGNORECASE / re.M
	if p.pos < len(p.s) && p.s[p.pos] == '.' {
		p.pos++
		_, ok := p.parseIdentifier()
		if !ok {
			return nil, fmt.Errorf("expected attribute after '.' at %d", p.pos)
		}
		return pyFlagName(p.s[start:p.pos]), nil
	}
	return nil, fmt.Errorf("unsupported name %q in opts file", p.s[start:p.pos])
}

// pyFlagName converts a re-flag attribute path to its inline flag form.
func pyFlagName(path string) string {
	switch {
	case strings.HasSuffix(path, "I") || strings.HasSuffix(path, "IGNORECASE"):
		return "i"
	case strings.HasSuffix(path, "M") || strings.HasSuffix(path, "MULTILINE"):
		return "m"
	case strings.HasSuffix(path, "S") || strings.HasSuffix(path, "DOTALL"):
		return "s"
	case strings.HasSuffix(path, "X") || strings.HasSuffix(path, "VERBOSE"):
		return "x"
	case strings.HasSuffix(path, "U") || strings.HasSuffix(path, "UNICODE"):
		return "u"
	}
	return ""
}

// pyOptsRe is a parsed re.compile(...) call.
type pyOptsRe struct {
	pattern string
	flags   string
}

// pyOptsIntCall is a parsed int(...) call inside a lambda.
type pyOptsIntCall struct {
	arg any
}

// pyOptsLambda is a parsed lambda repl.
type pyOptsLambda struct {
	format  string
	group   int
	literal string
}

// tupleToLinkPattern converts a (pattern, repl) 2-tuple into a linkPattern.
func tupleToLinkPattern(a, b any) (any, bool) {
	re, ok1 := a.(*pyOptsRe)
	if !ok1 {
		return nil, false
	}
	lp := linkPattern{}
	pat := re.pattern
	if re.flags != "" {
		pat = "(?" + re.flags + ")" + pat
	}
	lp.re = mustCompile(pat)
	switch v := b.(type) {
	case string:
		t := v
		lp.repl = func(m *pyMatch) string { return string(m.expand(t)) }
		return lp, true
	case *pyOptsLambda:
		if v.literal != "" {
			lit := v.literal
			lp.repl = func(m *pyMatch) string { return lit }
			return lp, true
		}
		fmt_, grp := v.format, v.group
		lp.repl = func(m *pyMatch) string {
			n, _ := strconv.Atoi(m.groupStr(grp))
			return pyPercentFormat(fmt_, n)
		}
		return lp, true
	}
	return nil, false
}

// pyPercentFormat implements the %d/%04d/... integer formats used in the
// suite's lambda repls.
func pyPercentFormat(format string, n int) string {
	var out strings.Builder
	i := 0
	for i < len(format) {
		if format[i] == '%' && i+1 < len(format) {
			j := i + 1
			// flags
			for j < len(format) && (format[j] == '0' || format[j] == '-' || format[j] == '+' || format[j] == ' ') {
				j++
			}
			// width
			width := 0
			for j < len(format) && format[j] >= '0' && format[j] <= '9' {
				width = width*10 + int(format[j]-'0')
				j++
			}
			// precision (ignored for %d)
			if j < len(format) && format[j] == '.' {
				j++
				for j < len(format) && format[j] >= '0' && format[j] <= '9' {
					j++
				}
			}
			if j < len(format) && format[j] == 'd' {
				out.WriteString(fmt.Sprintf("%0*d", width, n))
				i = j + 1
				continue
			}
		}
		out.WriteByte(format[i])
		i++
	}
	return out.String()
}
