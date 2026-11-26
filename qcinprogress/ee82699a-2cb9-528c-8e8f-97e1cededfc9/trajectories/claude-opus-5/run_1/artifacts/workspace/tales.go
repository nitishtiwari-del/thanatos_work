// Expression types, ported from chameleon/tales.py and the expression engine
// of chameleon/compiler.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"regexp"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// evalFn evaluates an expression at render time.
type evalFn func(rs *renderState) (py.Value, error)

// cexpr is a compiled expression.
type cexpr struct {
	eval evalFn
}

// exprOpts are the engine parameters for one expression node.
type exprOpts struct {
	charEscape   []string
	def          *Token
	hasDef       bool
	marker       py.Value
	literalFalse bool
}

var (
	reMatchPrefix   = regexp.MustCompile(`^\s*([a-z][a-z0-9\-_]*):`)
	reContinuation  = regexp.MustCompile(`(?m)\\[ \t\r\f\v]*$`)
	reExprName      = regexp.MustCompile(`^[a-zA-Z_][-a-zA-Z0-9_]*$`)
	reSplitPipeScan = regexp.MustCompile(`\|`)
	reWhitespaceSub = regexp.MustCompile(`\s+`)
)

// talesExceptions are the exceptions a "|" alternative catches.
var talesExceptions = []string{"AttributeError", "NameError", "LookupError",
	"TypeError", "ValueError"}

// existsExceptions are the exceptions the exists: expression catches.
var existsExceptions = []string{"AttributeError", "LookupError", "TypeError",
	"NameError"}

// compileExpression compiles one expression for its value, as
// ExpressionEngine.parse(...).assign_value does.
func (c *compiler) compileExpression(tok *Token, o exprOpts, handleErrors bool) (*cexpr, error) {
	fn, err := c.parseTales(tok, o, handleErrors)
	if err != nil {
		return nil, err
	}
	if handleErrors && tok != nil {
		token := tok.Strip()
		inner := fn
		fn = func(rs *renderState) (py.Value, error) {
			rs.token = token
			return inner(rs)
		}
	}
	return &cexpr{eval: fn}, nil
}

// compileTextExpression compiles an expression for text output. The engine
// options carry the escape set used by nested interpolations, while
// charEscape is the set used for the final conversion.
func (c *compiler) compileTextExpression(tok *Token, o exprOpts,
	charEscape []string, handleErrors bool) (*cexpr, error) {

	raw, err := c.parseTales(tok, o, handleErrors)
	if err != nil {
		return nil, err
	}
	conv := c.textConverter(o, charEscape)
	fn := func(rs *renderState) (py.Value, error) {
		v, err := raw(rs)
		if err != nil {
			return nil, err
		}
		return conv(rs, v)
	}
	if handleErrors && tok != nil {
		token := tok.Strip()
		inner := fn
		fn = func(rs *renderState) (py.Value, error) {
			rs.token = token
			return inner(rs)
		}
	}
	return &cexpr{eval: fn}, nil
}

// compileBoolExpression compiles an expression for a boolean attribute.
func (c *compiler) compileBoolExpression(tok *Token, o exprOpts, s string) (*cexpr, error) {
	raw, err := c.parseTales(tok, o, true)
	if err != nil {
		return nil, err
	}
	marker := o.marker
	defv := o.def
	hasDef := o.hasDef
	fn := func(rs *renderState) (py.Value, error) {
		v, err := raw(rs)
		if err != nil {
			return nil, err
		}
		if marker != nil && py.Identical(v, marker) {
			if hasDef {
				return py.NewStr(defv.text), nil
			}
			return py.None, nil
		}
		t, err := py.Truth(v)
		if err != nil {
			return nil, err
		}
		if t {
			return py.NewStr(s), nil
		}
		return py.None, nil
	}
	if tok != nil {
		token := tok.Strip()
		inner := fn
		fn = func(rs *renderState) (py.Value, error) {
			rs.token = token
			return inner(rs)
		}
	}
	return &cexpr{eval: fn}, nil
}

// textConverter returns the conversion applied by _convert_text.
func (c *compiler) textConverter(o exprOpts, charEscape []string) func(*renderState, py.Value) (py.Value, error) {
	var conv func(*renderState, py.Value) (py.Value, error)
	if len(charEscape) == 0 {
		marker := o.marker
		defv := o.def
		hasDef := o.hasDef
		conv = func(rs *renderState, v py.Value) (py.Value, error) {
			if py.IsNone(v) {
				return v, nil
			}
			if marker != nil && py.Identical(v, marker) {
				if hasDef {
					return py.NewStr(defv.text), nil
				}
				return py.None, nil
			}
			return rs.convert(v)
		}
	} else {
		quote, hasQuote := quoteChar(charEscape)
		entity := char2entity(quoteRune(quote))
		marker := o.marker
		defv := o.def
		hasDef := o.hasDef
		conv = func(rs *renderState, v py.Value) (py.Value, error) {
			var def py.Value
			if hasDef {
				def = py.NewStr(defv.text)
			}
			return rs.quote(v, quote, hasQuote, entity, def, marker)
		}
	}
	if !o.literalFalse {
		inner := conv
		conv = func(rs *renderState, v py.Value) (py.Value, error) {
			t, err := py.Truth(v)
			if err != nil {
				return nil, err
			}
			if !t {
				return py.None, nil
			}
			return inner(rs, v)
		}
	}
	return conv
}

// quoteChar picks the quote character of a character escape set, as
// _convert_text does.
func quoteChar(charEscape []string) (string, bool) {
	other := false
	for _, c := range charEscape {
		if c != "&" && c != "<" && c != ">" {
			other = true
		}
	}
	if !other {
		return "\x00", true
	}
	for _, supported := range []string{"\"", "'", ""} {
		for _, c := range charEscape {
			if c == supported {
				return supported, true
			}
		}
	}
	return "\x00", true
}

func quoteRune(q string) rune {
	if q == "" {
		return 0
	}
	return []rune(q)[0]
}

// parseTales dispatches on the expression type prefix.
func (c *compiler) parseTales(tok *Token, o exprOpts, handleErrors bool) (evalFn, error) {
	if tok == nil {
		tok = NewToken("")
	}
	prefix := c.tpl.defaultExpression
	expr := tok
	if m := reMatchPrefix.FindStringSubmatchIndex(tok.text); m != nil {
		prefix = tok.text[m[2]:m[3]]
		expr = tok.SliceBytes(m[1], len(tok.text))
	}
	switch prefix {
	case "python":
		return c.talesChain(expr, o, true, func(t *Token) (evalFn, error) {
			return c.pythonExpr(t)
		})
	case "string":
		return c.stringExpr(expr, o, false)
	case "not":
		sub, err := c.parseTalesNested(expr, o, handleErrors)
		if err != nil {
			return nil, err
		}
		return func(rs *renderState) (py.Value, error) {
			v, err := sub(rs)
			if err != nil {
				return nil, err
			}
			t, err := py.Truth(v)
			if err != nil {
				return nil, err
			}
			return py.NewBool(!t), nil
		}, nil
	case "exists":
		sub, err := c.parseTalesNested(expr, o, false)
		if err != nil {
			return nil, err
		}
		return func(rs *renderState) (py.Value, error) {
			_, err := sub(rs)
			if err != nil {
				if e, ok := err.(*py.Exc); ok && e.Matches(existsExceptions...) {
					return py.NewInt(0), nil
				}
				return nil, err
			}
			return py.NewInt(1), nil
		}, nil
	case "structure":
		sub, err := c.parseTalesNested(expr, o, handleErrors)
		if err != nil {
			return nil, err
		}
		return func(rs *renderState) (py.Value, error) {
			v, err := sub(rs)
			if err != nil {
				return nil, err
			}
			s, err := py.ToStr(v)
			if err != nil {
				return nil, err
			}
			return py.NewMarkup(s), nil
		}, nil
	case "import":
		return nil, py.RuntimeErrorf("the import: expression type is not supported")
	case "load":
		if !c.tpl.isFile {
			return nil, &lookupError{msg: "Unknown expression type: 'load'."}
		}
		return c.talesChain(expr, o, false, func(t *Token) (evalFn, error) {
			return c.loadExpr(t, o)
		})
	}
	return nil, &lookupError{msg: "Unknown expression type: '" + prefix + "'."}
}

type lookupError struct{ msg string }

func (e *lookupError) Error() string { return e.msg }

// parseTalesNested is engine.parse(expression) used by the wrapping
// expression types, which inserts its own token reference.
func (c *compiler) parseTalesNested(tok *Token, o exprOpts, handleErrors bool) (evalFn, error) {
	fn, err := c.parseTales(tok, o, handleErrors)
	if err != nil {
		return nil, err
	}
	if handleErrors && tok != nil {
		token := tok.Strip()
		inner := fn
		return func(rs *renderState) (py.Value, error) {
			rs.token = token
			return inner(rs)
		}, nil
	}
	return fn, nil
}

// talesChain implements TalesExpr.__call__: alternatives separated by "|".
func (c *compiler) talesChain(tok *Token, o exprOpts, ignorePrefix bool,
	translate func(*Token) (evalFn, error)) (evalFn, error) {

	remaining := tok
	var alts []evalFn
	for !remaining.Empty() {
		if ignorePrefix && reMatchPrefix.MatchString(remaining.text) {
			fn, err := c.parseTalesNested(remaining, o, true)
			if err != nil {
				return nil, err
			}
			alts = append(alts, fn)
			remaining = remaining.WithText("")
		} else {
			expr, rest := splitFirstPipe(remaining)
			fn, err := translate(expr.Replace("\\|", "|"))
			if err != nil {
				return nil, err
			}
			alts = append(alts, fn)
			remaining = rest
		}
	}
	if len(alts) == 0 {
		return nil, newExpressionError("No input:", remaining)
	}
	return func(rs *renderState) (py.Value, error) {
		var err error
		var v py.Value
		for i, alt := range alts {
			v, err = alt(rs)
			if err == nil {
				return v, nil
			}
			if i == len(alts)-1 {
				return nil, err
			}
			e, ok := err.(*py.Exc)
			if !ok || !e.Matches(talesExceptions...) {
				return nil, err
			}
		}
		return v, err
	}, nil
}

// splitFirstPipe splits at the first pipe not preceded by a backslash.
func splitFirstPipe(tok *Token) (*Token, *Token) {
	s := tok.text
	for _, m := range reSplitPipeScan.FindAllStringIndex(s, -1) {
		if m[0] > 0 && s[m[0]-1] == '\\' {
			continue
		}
		return tok.SliceBytes(0, m[0]), tok.SliceBytes(m[1], len(s))
	}
	return tok, tok.WithText("")
}

// pythonExpr compiles a Python expression, as PythonExpr.translate does.
func (c *compiler) pythonExpr(tok *Token) (evalFn, error) {
	stripped := tok.Strip()
	s := reContinuation.ReplaceAllString(stripped.text, "\n")
	s = strings.ReplaceAll(s, "\n", " ")
	src := stripped.WithText(s)
	expr, err := py.ParseExpr(s)
	if err != nil {
		if e, ok := err.(*py.Exc); ok && e.Matches("SyntaxError") {
			return nil, newExpressionError(e.StrText(), src)
		}
		return nil, err
	}
	py.Walk(expr, func(n py.Expr) {
		if a, ok := n.(*py.Attribute); ok {
			a.ItemFallback = true
		}
	})
	if err := c.resolver.ResolveExpr(expr); err != nil {
		return nil, err
	}
	return func(rs *renderState) (py.Value, error) {
		return rs.frame.Eval(expr)
	}, nil
}

// stringExpr compiles a string: expression.
func (c *compiler) stringExpr(tok *Token, o exprOpts, bracesRequired bool) (evalFn, error) {
	return c.interpolator(tok, o, bracesRequired, false, false)
}

// loadExpr compiles a load: expression.
func (c *compiler) loadExpr(tok *Token, o exprOpts) (evalFn, error) {
	inner, err := c.interpolator(tok, o, false, false, false)
	if err != nil {
		return nil, err
	}
	return func(rs *renderState) (py.Value, error) {
		v, err := inner(rs)
		if err != nil {
			return nil, err
		}
		// The loader is a template builtin, bound as a function argument of
		// the generated module.
		loader := rs.tpl.loader()
		return py.Call(loader, []py.Value{v}, nil)
	}, nil
}

// ---------------------------------------------------------------------------
// interpolation

var (
	reBracesRequired = regexp.MustCompile(`(?s)\$(\{(.*)\})`)
	reBracesOptional = regexp.MustCompile(`(?s)\$(\{(.*)\}|([A-Za-z][A-Za-z0-9_]*))`)
)

// interpPart is one piece of an interpolated string.
type interpPart struct {
	lit    string
	isLit  bool
	expr   evalFn
	name   string
	isName bool
}

// interpolator implements chameleon.compiler.Interpolator.
func (c *compiler) interpolator(tok *Token, o exprOpts, bracesRequired bool,
	translate bool, decodeEntities bool) (evalFn, error) {

	re := reBracesOptional
	if bracesRequired {
		re = reBracesRequired
	}
	var parts []interpPart
	text := tok
	doTranslate := translate

	for !text.Empty() {
		matched := text
		m := re.FindStringSubmatchIndex(matched.text)
		if m == nil {
			parts = append(parts, interpPart{
				lit:   strings.ReplaceAll(text.text, "$$", "$"),
				isLit: true,
			})
			break
		}
		part := text.SliceBytes(0, m[0])
		text = text.SliceBytes(m[0], len(text.text))
		if !part.Empty() {
			rs := []rune(part.text)
			i := 0
			for i < len(rs) && rs[len(rs)-i-1] == '$' {
				i++
			}
			skip := i&1 == 1
			parts = append(parts, interpPart{
				lit:   strings.ReplaceAll(part.text, "$$", "$"),
				isLit: true,
			})
			if skip {
				text = text.SliceBytes(1, len(text.text))
				continue
			}
		}
		// Try the longest expression first, shortening on failure.
		var fn evalFn
		var exprText string
		for {
			var group string
			hasGroup := false
			if m[4] >= 0 {
				group = matched.text[m[4]:m[5]]
				hasGroup = true
			} else if len(m) > 6 && m[6] >= 0 {
				group = matched.text[m[6]:m[7]]
				hasGroup = true
			}
			if hasGroup && decodeEntities {
				decoded, err := decodeHTMLEntities(group)
				if err != nil {
					return nil, err
				}
				group = decoded
			}
			if group != "" {
				var start int
				if m[4] >= 0 {
					start = m[4]
				} else {
					start = m[6]
				}
				exprTok := matched.SliceBytes(start, start+len(group))
				if decodeEntities {
					exprTok = exprTok.WithText(group)
				}
				sub, err := c.compileTextExpression(exprTok, o, o.charEscape, true)
				if err != nil {
					if _, ok := err.(*templateError); ok {
						// Shorten the match and try again.
						matched = matched.SliceBytes(m[0], m[1]-1)
						m = re.FindStringSubmatchIndex(matched.text)
						if m == nil {
							return nil, err
						}
						continue
					}
					return nil, err
				}
				fn = sub.eval
				exprText = group
			} else {
				whole := matched.text[m[0]:m[1]]
				s := whole
				fn = func(rs *renderState) (py.Value, error) {
					return py.NewStr(s), nil
				}
				exprText = ""
			}
			break
		}
		if !reExprName.MatchString(exprText) {
			doTranslate = false
		}
		parts = append(parts, interpPart{expr: fn, name: exprText, isName: true})
		text = text.SliceBytes(m[1]-m[0], len(text.text))
	}

	if len(parts) == 1 {
		p := parts[0]
		if p.isLit {
			lit := p.lit
			if doTranslate {
				return func(rs *renderState) (py.Value, error) {
					return rs.callTranslate(py.NewStr(lit), nil, nil)
				}, nil
			}
			return func(rs *renderState) (py.Value, error) {
				return py.NewStr(lit), nil
			}, nil
		}
		return p.expr, nil
	}
	if doTranslate {
		var msgid strings.Builder
		var keys []string
		var fns []evalFn
		for _, p := range parts {
			if p.isLit {
				msgid.WriteString(p.lit)
				continue
			}
			msgid.WriteString("${" + p.name + "}")
			keys = append(keys, p.name)
			fns = append(fns, p.expr)
		}
		id := msgid.String()
		return func(rs *renderState) (py.Value, error) {
			mapping := py.NewEmptyDict()
			for i, fn := range fns {
				v, err := fn(rs)
				if err != nil {
					return nil, err
				}
				if err := mapping.SetItem(py.NewStr(keys[i]), v); err != nil {
					return nil, err
				}
			}
			return rs.callTranslate(py.NewStr(id), mapping, nil)
		}, nil
	}
	ps := parts
	return func(rs *renderState) (py.Value, error) {
		var b strings.Builder
		for _, p := range ps {
			if p.isLit {
				b.WriteString(p.lit)
				continue
			}
			v, err := p.expr(rs)
			if err != nil {
				return nil, err
			}
			if py.IsNone(v) {
				continue
			}
			s, err := py.ToStr(v)
			if err != nil {
				return nil, err
			}
			b.WriteString(s)
		}
		return py.NewStr(b.String()), nil
	}, nil
}
