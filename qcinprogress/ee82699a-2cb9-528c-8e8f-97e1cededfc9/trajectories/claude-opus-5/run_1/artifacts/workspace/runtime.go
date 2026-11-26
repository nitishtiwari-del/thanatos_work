// The render-time runtime: the helper functions the original emits into every
// compiled template (__convert, __quote, translate and the output stream).
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"regexp"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// renderContext is the rcontext dictionary together with the collected
// rendering errors.
type renderContext struct {
	vars   *py.Dict
	depth  int
	errors []renderErrorInfo
}

// renderState is the state of one macro invocation.
type renderState struct {
	tpl    *Template
	out    *outStream
	scope  *py.Dict
	rc     *renderContext
	frame  *py.Frame
	domain py.Value
	ctx    py.Value
	lang   py.Value

	translate py.Value
	decode    py.Value
	onError   py.Value

	token *Token
}

// opaque carries a Go value through the Python object protocol.
type opaque struct {
	py.Host
	name string
	v    any
}

func (o *opaque) PyTypeName() string { return o.name }
func (o *opaque) PyRepr() string     { return "<" + o.name + " object>" }
func (o *opaque) PyGetAttr(name string) (py.Value, bool, error) {
	return nil, false, nil
}
func (o *opaque) PyGetItem(key py.Value) (py.Value, error) {
	return nil, py.TypeErrorf("'%s' object is not subscriptable", o.name)
}
func (o *opaque) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return nil, py.TypeErrorf("'%s' object is not callable", o.name)
}

// ---------------------------------------------------------------------------
// conversion helpers

// callTranslate calls the translation function.
func (rs *renderState) callTranslate(msgid py.Value, mapping py.Value,
	def py.Value) (py.Value, error) {

	kwargs := []py.Keyword{}
	if def != nil {
		kwargs = append(kwargs, py.Keyword{Name: "default", Value: def})
	}
	if mapping != nil {
		kwargs = append(kwargs, py.Keyword{Name: "mapping", Value: mapping})
	}
	kwargs = append(kwargs,
		py.Keyword{Name: "domain", Value: rs.domain},
		py.Keyword{Name: "context", Value: rs.ctx},
		py.Keyword{Name: "target_language", Value: rs.lang},
	)
	return py.Call(rs.translate, []py.Value{msgid}, kwargs)
}

func (rs *renderState) callDecode(v py.Value) (py.Value, error) {
	return py.Call(rs.decode, []py.Value{v}, nil)
}

// convert implements the generated __convert function.
func (rs *renderState) convert(target py.Value) (py.Value, error) {
	if py.IsNone(target) {
		return target, nil
	}
	if py.IsExactBytes(target) {
		return rs.callDecode(target)
	}
	if !py.IsStr(target) {
		if py.IsExactInt(target) || py.IsExactFloat(target) {
			s, err := py.ToStr(target)
			if err != nil {
				return nil, err
			}
			return py.NewStr(s), nil
		}
		markup, ok := py.HasHTML(target)
		if !ok {
			converted, err := rs.callTranslate(target, nil, nil)
			if err != nil {
				return nil, err
			}
			if py.Identical(target, converted) {
				s, err := py.ToStr(target)
				if err != nil {
					return nil, err
				}
				return py.NewStr(s), nil
			}
			return converted, nil
		}
		return py.Call(markup, nil, nil)
	}
	return target, nil
}

var reNeedsEscape = regexp.MustCompile(`[&<>"']`)

// quote implements the generated __quote function.
func (rs *renderState) quote(target py.Value, quote string, hasQuote bool,
	quoteEntity string, def py.Value, marker py.Value) (py.Value, error) {

	if py.IsNone(target) {
		return target, nil
	}
	if marker != nil && py.Identical(target, marker) {
		if def == nil {
			return py.None, nil
		}
		return def, nil
	}
	if py.IsExactBytes(target) {
		v, err := rs.callDecode(target)
		if err != nil {
			return nil, err
		}
		target = v
	} else if !py.IsStr(target) {
		if py.IsExactInt(target) || py.IsExactFloat(target) {
			s, err := py.ToStr(target)
			if err != nil {
				return nil, err
			}
			return py.NewStr(s), nil
		}
		markup, ok := py.HasHTML(target)
		if !ok {
			converted, err := rs.callTranslate(target, nil, nil)
			if err != nil {
				return nil, err
			}
			if py.Identical(target, converted) {
				s, err := py.ToStr(target)
				if err != nil {
					return nil, err
				}
				target = py.NewStr(s)
			} else {
				target = converted
			}
		} else {
			return py.Call(markup, nil, nil)
		}
	}
	if py.IsNone(target) {
		return target, nil
	}
	s, ok := py.AsStr(target)
	if !ok {
		// __re_needs_escape raises TypeError for non-strings, which the
		// original swallows.
		return target, nil
	}
	if reNeedsEscape.MatchString(s) {
		if strings.Contains(s, "&") {
			s = strings.ReplaceAll(s, "&", "&amp;")
		}
		if strings.Contains(s, "<") {
			s = strings.ReplaceAll(s, "<", "&lt;")
		}
		if strings.Contains(s, ">") {
			s = strings.ReplaceAll(s, ">", "&gt;")
		}
		if hasQuote && strings.Contains(s, quote) {
			s = strings.Replace(s, quote, quoteEntity, -1)
		}
		return py.NewStr(s), nil
	}
	if hasQuote && quote == "" {
		// An empty quote string matches everywhere, as in the original.
		if strings.Contains(s, quote) {
			s = strings.Replace(s, quote, quoteEntity, -1)
			return py.NewStr(s), nil
		}
	}
	return target, nil
}

// char2entity implements chameleon.utils.char2entity.
func char2entity(c rune) string {
	if name, ok := codepointToName[int(c)]; ok {
		return "&" + name + ";"
	}
	return "&#" + itoa(int(c)) + ";"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// simpleTranslate implements chameleon.i18n.simple_translate.
var reInterp = regexp.MustCompile(`\$(?:([a-zA-Z][-a-zA-Z0-9_]*)|\{([a-zA-Z][-a-zA-Z0-9_]*)\})`)

func newSimpleTranslate() py.Value {
	return py.NewFunc("simple_translate", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
		var msgid py.Value = py.None
		var mapping py.Value
		var def py.Value
		if len(args) > 0 {
			msgid = args[0]
		}
		names := []string{"msgid", "domain", "mapping", "context",
			"target_language", "default"}
		for i := 1; i < len(args) && i < len(names); i++ {
			switch names[i] {
			case "mapping":
				mapping = args[i]
			case "default":
				def = args[i]
			}
		}
		for _, kw := range kwargs {
			switch kw.Name {
			case "mapping":
				mapping = kw.Value
			case "default":
				def = kw.Value
			case "msgid", "domain", "context", "target_language":
			default:
				return nil, py.TypeErrorf(
					"simple_translate() got an unexpected keyword argument '%s'",
					kw.Name)
			}
		}
		if def == nil || py.IsNone(def) {
			if v, err := py.GetAttr(msgid, "default"); err == nil {
				def = v
			} else {
				def = msgid
			}
		}
		if mapping == nil || py.IsNone(mapping) {
			if v, err := py.GetAttr(msgid, "mapping"); err == nil {
				mapping = v
			} else {
				mapping = nil
			}
		}
		if mapping != nil {
			truthy, err := py.Truth(mapping)
			if err != nil {
				return nil, err
			}
			if truthy {
				text, ok := py.AsStr(def)
				if !ok {
					return nil, py.TypeErrorf(
						"expected string or bytes-like object, got '%s'",
						py.TypeName(def))
				}
				out, err := substituteInterp(text, mapping)
				if err != nil {
					return nil, err
				}
				return py.NewStr(out), nil
			}
		}
		return def, nil
	})
}

// substituteInterp applies the _interp_regex substitution of simple_translate.
func substituteInterp(text string, mapping py.Value) (string, error) {
	var outErr error
	// The original's pattern has a negative lookbehind for "$".
	out := replaceAllSubmatchFunc(reInterp, text, func(whole string, groups []string, pre byte) string {
		if pre == '$' {
			return whole
		}
		name := groups[0]
		if name == "" {
			name = groups[1]
		}
		getFn, err := py.GetAttr(mapping, "get")
		if err != nil {
			outErr = err
			return whole
		}
		v, err := py.Call(getFn, []py.Value{py.NewStr(name)}, nil)
		if err != nil {
			outErr = err
			return whole
		}
		if py.IsNone(v) {
			return whole
		}
		s, err := py.ToStr(v)
		if err != nil {
			outErr = err
			return whole
		}
		return s
	})
	return out, outErr
}

// replaceAllSubmatchFunc replaces matches, passing the preceding byte so that
// lookbehind can be emulated.
func replaceAllSubmatchFunc(re *regexp.Regexp, s string,
	fn func(whole string, groups []string, pre byte) string) string {

	var b strings.Builder
	last := 0
	for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(s[last:m[0]])
		groups := make([]string, 0, len(m)/2-1)
		for i := 1; i < len(m)/2; i++ {
			if m[2*i] < 0 {
				groups = append(groups, "")
			} else {
				groups = append(groups, s[m[2*i]:m[2*i+1]])
			}
		}
		var pre byte
		if m[0] > 0 {
			pre = s[m[0]-1]
		}
		b.WriteString(fn(s[m[0]:m[1]], groups, pre))
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}
