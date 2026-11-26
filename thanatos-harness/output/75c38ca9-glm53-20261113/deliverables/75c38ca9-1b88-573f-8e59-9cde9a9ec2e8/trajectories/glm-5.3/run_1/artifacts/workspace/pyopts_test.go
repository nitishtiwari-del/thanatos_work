package markdown2

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// This file parses the Python option dictionaries of the test corpus
// (the "*.opts" files) into markdown2.Options. The corpus files use plain
// Python literals plus `re.compile(...)` calls and one `lambda` form, so a
// small hand written parser suffices; anything else is an error rather than
// silently ignored.

// optValue is one of: nil, bool, string, int (normalized to float64),
// []optValue-as-any, map[string]any, pyCall or pyLambda.
type pyCall struct {
	name string
	args []any
}

type pyLambda struct {
	format string // e.g. "http://.../pep-%04d/"
	group  int    // the group index passed to int(...)
}

// parsePyOpts parses a Python expression, skipping '#' comments.
func parsePyOpts(src string) (any, error) {
	src = stripPyComments(src)
	p := &pyParser{src: src}
	p.skipWS()
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipWS()
	if p.pos != len(p.src) {
		return nil, fmt.Errorf("trailing input at %d: %q", p.pos, p.src[p.pos:])
	}
	return v, nil
}

func stripPyComments(src string) string {
	var b strings.Builder
	i := 0
	for i < len(src) {
		c := src[i]
		if c == '#' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		if c == '\'' || c == '"' {
			// Copy the literal through untouched so that a '#' inside a
			// string is not mistaken for a comment. The scan has to know
			// whether the prefix marked the literal raw, because in a raw
			// literal a backslash never escapes the closing quote.
			raw := false
			for j := i - 1; j >= 0 && isPyPrefixByte(src[j]); j-- {
				if src[j] == 'r' || src[j] == 'R' {
					raw = true
				}
			}
			quote := c
			i++
			b.WriteByte(quote)
			for i < len(src) {
				if !raw && src[i] == '\\' && i+1 < len(src) {
					b.WriteByte(src[i])
					b.WriteByte(src[i+1])
					i += 2
					continue
				}
				b.WriteByte(src[i])
				if src[i] == quote || src[i] == '\n' {
					i++
					break
				}
				i++
			}
			continue
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

// isPyPrefixByte reports whether b may be part of a string prefix.
func isPyPrefixByte(b byte) bool {
	switch b {
	case 'r', 'R', 'u', 'U', 'b', 'B', 'f', 'F':
		return true
	}
	return false
}

type pyParser struct {
	src string
	pos int
}

func (p *pyParser) skipWS() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *pyParser) parseValue() (any, error) {
	p.skipWS()
	if p.pos >= len(p.src) {
		return nil, fmt.Errorf("unexpected end of options")
	}
	switch ch := p.src[p.pos]; {
	case ch == '{':
		return p.parseDict()
	case ch == '[':
		return p.parseList()
	case ch == '(':
		return p.parseTuple()
	case ch == '"' || ch == '\'':
		return p.parseString()
	case ch == 'r', ch == 'R', ch == 'u', ch == 'U':
		// String literal prefixes: r"...", rb"...", u'...' and friends.
		if p.pos+1 < len(p.src) {
			if n := p.src[p.pos+1]; n == '"' || n == '\'' {
				return p.parseString()
			}
		}
		if p.pos+2 < len(p.src) {
			if n2 := p.src[p.pos+2]; n2 == '"' || n2 == '\'' {
				if b := p.src[p.pos+1]; b == 'b' || b == 'B' {
					return p.parseString()
				}
			}
		}
	case ch >= '0' && ch <= '9' || ch == '-':
		return p.parseNumber()
	}
	// keywords and calls
	word := p.peekWord()
	switch word {
	case "True":
		p.pos += len(word)
		return true, nil
	case "False":
		p.pos += len(word)
		return false, nil
	case "None":
		p.pos += len(word)
		return nil, nil
	case "re":
		return p.parseReCompile()
	case "lambda":
		return p.parseLambda()
	}
	return nil, fmt.Errorf("unsupported syntax at %d: %q", p.pos, p.src[p.pos:])
}

func (p *pyParser) peekWord() string {
	start := p.pos
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			p.pos++
			continue
		}
		break
	}
	word := p.src[start:p.pos]
	p.pos = start
	return word
}

func (p *pyParser) parseDict() (any, error) {
	p.pos++ // '{'
	out := map[string]any{}
	for {
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == '}' {
			p.pos++
			return out, nil
		}
		keyV, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		key, ok := keyV.(string)
		if !ok {
			return nil, fmt.Errorf("non-string key at %d", p.pos)
		}
		p.skipWS()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, fmt.Errorf("expected ':' at %d", p.pos)
		}
		p.pos++
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out[key] = val
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
			continue
		}
	}
}

func (p *pyParser) parseList() (any, error) {
	p.pos++ // '['
	var out []any
	for {
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ']' {
			p.pos++
			return out, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *pyParser) parseTuple() (any, error) {
	p.pos++ // '('
	var out []any
	for {
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ')' {
			p.pos++
			return out, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *pyParser) parseString() (any, error) {
	// Optional literal prefixes (r, u, b and combinations); only the raw
	// flag changes how escapes are interpreted.
	raw := false
	for p.pos < len(p.src) {
		switch c := p.src[p.pos]; {
		case c == 'r' || c == 'R':
			raw = true
			p.pos++
			continue
		case c == 'u' || c == 'U' || c == 'b' || c == 'B':
			p.pos++
			continue
		}
		break
	}
	if p.pos >= len(p.src) {
		return nil, fmt.Errorf("unterminated string")
	}
	quote := p.src[p.pos]
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '\\' {
			p.pos++
			if p.pos >= len(p.src) {
				return nil, fmt.Errorf("bad escape")
			}
			e := p.src[p.pos]
			if raw {
				// A raw literal keeps escape sequences as written, except
				// that backslash-quote still protects the quote itself.
				b.WriteByte(0x5C) // the backslash
				b.WriteByte(e)
				p.pos++
				continue
			}
			switch e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '\\', '\'', '"':
				b.WriteByte(e)
			case '0':
				b.WriteByte(0)
			default:
				b.WriteByte('\\')
				b.WriteByte(e)
			}
			p.pos++
			continue
		}
		if c == quote {
			p.pos++
			return b.String(), nil
		}
		b.WriteByte(c)
		p.pos++
	}
	return nil, fmt.Errorf("unterminated string")
}

func (p *pyParser) parseNumber() (any, error) {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
	}
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c >= '0' && c <= '9' || c == '.' {
			p.pos++
			continue
		}
		break
	}
	text := p.src[start:p.pos]
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, fmt.Errorf("bad number %q", text)
	}
	return f, nil
}

// parseReCompile parses `re.compile(pattern)` or `re.compile(pattern, flags)`
// where flags are `re.I`, `re.M`, `re.S`, `re.X` or combinations with `|`.
func (p *pyParser) parseReCompile() (any, error) {
	if !strings.HasPrefix(p.src[p.pos:], "re.compile(") {
		return nil, fmt.Errorf("unsupported re syntax at %d: %q", p.pos, p.src[p.pos:])
	}
	p.pos += len("re.compile(")
	patV, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	pat, ok := patV.(string)
	if !ok {
		return nil, fmt.Errorf("re.compile pattern must be a string literal")
	}
	var flags pyre.Flags
	p.skipWS()
	if p.pos < len(p.src) && p.src[p.pos] == ',' {
		p.pos++
		p.skipWS()
		flags, err = p.parseReFlags()
		if err != nil {
			return nil, err
		}
	}
	p.skipWS()
	if p.pos >= len(p.src) || p.src[p.pos] != ')' {
		return nil, fmt.Errorf("expected ')' after re.compile at %d", p.pos)
	}
	p.pos++
	return pyCall{name: "re.compile", args: []any{patternAndFlags{pattern: pat, flags: flags}}}, nil
}

type patternAndFlags struct {
	pattern string
	flags   pyre.Flags
}

func (p *pyParser) parseReFlags() (pyre.Flags, error) {
	var flags pyre.Flags
	for {
		p.skipWS()
		if !strings.HasPrefix(p.src[p.pos:], "re.") {
			return 0, fmt.Errorf("unsupported regex flags at %d: %q", p.pos, p.src[p.pos:])
		}
		p.pos += 3
		w := p.peekWord()
		switch w {
		case "I", "IGNORECASE":
			flags |= pyre.IgnoreCase
		case "M", "MULTILINE":
			flags |= pyre.MultiLine
		case "S", "DOTALL":
			flags |= pyre.DotAll
		case "X", "VERBOSE":
			flags |= pyre.Verbose
		case "U", "UNICODE":
			// no-op in Python 3
		default:
			return 0, fmt.Errorf("unsupported regex flag %q", w)
		}
		p.pos += len(w)
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == '|' {
			p.pos++
			continue
		}
		return flags, nil
	}
}

// parseLambda parses the corpus' lambda form:
// lambda m: "<fmt>" % int(m.group(N))
func (p *pyParser) parseLambda() (any, error) {
	rest := p.src[p.pos:]
	if !strings.HasPrefix(rest, "lambda ") {
		return nil, fmt.Errorf("unsupported lambda at %d", p.pos)
	}
	i := strings.Index(rest, ":")
	if i < 0 {
		return nil, fmt.Errorf("unsupported lambda (no colon) at %d", p.pos)
	}
	argName := strings.TrimSpace(rest[len("lambda "):i])
	// The lambda body runs to the matching close paren of `int(`.
	bodyStart := p.pos + i + 1
	depth := 0
	bodyEnd := -1
	for j := bodyStart; j < len(p.src); j++ {
		switch p.src[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				bodyEnd = j + 1
			}
		}
		if bodyEnd >= 0 {
			break
		}
	}
	if bodyEnd < 0 {
		return nil, fmt.Errorf("unterminated lambda at %d", p.pos)
	}
	body := strings.TrimSpace(p.src[bodyStart:bodyEnd])
	q := body[0]
	if q != '"' && q != '\'' {
		return nil, fmt.Errorf("unsupported lambda body %q", body)
	}
	endQ := strings.IndexByte(body[1:], q)
	if endQ < 0 {
		return nil, fmt.Errorf("unsupported lambda body %q", body)
	}
	format := body[1 : 1+endQ]
	tail := strings.TrimSpace(body[1+endQ+1:])
	if !strings.HasPrefix(tail, "% int(") || !strings.HasSuffix(tail, ")") {
		return nil, fmt.Errorf("unsupported lambda body %q", body)
	}
	call := strings.TrimSpace(tail[len("% int(") : len(tail)-1])
	if !strings.HasPrefix(call, argName+".group(") || !strings.HasSuffix(call, ")") {
		return nil, fmt.Errorf("unsupported lambda group expression %q", call)
	}
	groupStr := strings.TrimSpace(call[len(argName+".group(") : len(call)-1])
	group, err := strconv.Atoi(groupStr)
	if err != nil {
		return nil, fmt.Errorf("unsupported lambda group index %q", groupStr)
	}
	p.pos = bodyEnd
	return pyLambda{format: format, group: group}, nil
}

// optsFromPyValue converts a parsed Python literal into markdown2.Options,
// mirroring the way the Python test suite passes the dict as **kwargs to
// markdown2.markdown.
func optsFromPyValue(v any) (Options, error) {
	var opts Options
	dict, ok := v.(map[string]any)
	if !ok {
		return opts, fmt.Errorf("options file must contain a dict, got %T", v)
	}
	for key, val := range dict {
		switch key {
		case "extras":
			switch x := val.(type) {
			case []any:
				extras := map[string]any{}
				for _, name := range x {
					s, ok := name.(string)
					if !ok {
						return opts, fmt.Errorf("extras list must contain strings, got %T", name)
					}
					extras[s] = nil
				}
				opts.Extras = extras
			case map[string]any:
				opts.Extras = x
			default:
				return opts, fmt.Errorf("unsupported extras value %T", val)
			}
		case "safe_mode":
			switch x := val.(type) {
			case bool:
				if x {
					opts.SafeMode = "replace"
				}
			case string:
				opts.SafeMode = x
			case nil:
				opts.SafeMode = ""
			default:
				return opts, fmt.Errorf("unsupported safe_mode value %T", val)
			}
		case "use_file_vars":
			b, ok := val.(bool)
			if !ok {
				return opts, fmt.Errorf("unsupported use_file_vars value %T", val)
			}
			opts.UseFileVars = b
		case "footnote_title":
			s, ok := val.(string)
			if !ok {
				return opts, fmt.Errorf("unsupported footnote_title value %T", val)
			}
			opts.FootnoteTitle = s
		case "link_patterns":
			list, ok := val.([]any)
			if !ok {
				return opts, fmt.Errorf("unsupported link_patterns value %T", val)
			}
			for _, item := range list {
				pair, ok := item.([]any)
				if !ok || len(pair) != 2 {
					return opts, fmt.Errorf("link pattern entries must be (pattern, href) pairs, got %#v", item)
				}
				lp, err := linkPatternFromPy(pair[0], pair[1])
				if err != nil {
					return opts, err
				}
				opts.LinkPatterns = append(opts.LinkPatterns, lp)
			}
		default:
			return opts, fmt.Errorf("unsupported option %q in .opts file", key)
		}
	}
	return opts, nil
}

// linkPatternFromPy builds a LinkPattern from the corpus'
// (re.compile(...), href) form. The regex flags are encoded back into the
// "/pattern/flags" form that link patterns use.
func linkPatternFromPy(patternV, hrefV any) (LinkPattern, error) {
	call, ok := patternV.(pyCall)
	if !ok || call.name != "re.compile" || len(call.args) != 1 {
		return LinkPattern{}, fmt.Errorf("link pattern must be re.compile(...), got %#v", patternV)
	}
	pf, ok := call.args[0].(patternAndFlags)
	if !ok {
		return LinkPattern{}, fmt.Errorf("link pattern must be re.compile(...), got %#v", patternV)
	}
	lp := LinkPattern{Pattern: "/" + pf.pattern + "/" + reFlagsSuffix(pf.flags)}
	switch h := hrefV.(type) {
	case string:
		lp.Href = h
	case pyLambda:
		format := h.format
		group := h.group
		lp.expand = func(m *pyre.Match) string {
			// The corpus' lambda is `"<fmt>" % int(m.group(N))`, so the
			// group text converts to an int before formatting.
			n, err := strconv.Atoi(m.Group(group))
			if err != nil {
				return m.Group(group)
			}
			return fmt.Sprintf(format, n)
		}
	default:
		return LinkPattern{}, fmt.Errorf("unsupported link pattern href %#v", hrefV)
	}
	return lp, nil
}

// reFlagsSuffix encodes regex flags as the trailing "/flags" part of an
// encoded link pattern.
func reFlagsSuffix(flags pyre.Flags) string {
	s := ""
	if flags&pyre.IgnoreCase != 0 {
		s += "i"
	}
	if flags&pyre.MultiLine != 0 {
		s += "m"
	}
	if flags&pyre.DotAll != 0 {
		s += "s"
	}
	if flags&pyre.Verbose != 0 {
		s += "x"
	}
	if flags&pyre.ASCII != 0 {
		s += "a"
	}
	return s
}
