package jsval

import (
	"regexp"
	"strings"

	"github.com/mozilla/nunjucks/internal/jserr"
)

// jsSpaceClass is the body of a character class holding the characters that
// JavaScript's \s matches.
const jsSpaceClass = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// RegExp is a regular expression value, written r/body/flags in a template.
type RegExp struct {
	// Source is the body of the expression.
	Source string
	// Flags holds the g, i, m and y flags.
	Flags string
	// LastIndex is the search position used by the sticky and global forms.
	LastIndex int

	re      *regexp.Regexp
	compErr error
}

// NewRegExp translates a JavaScript regular expression to one the standard
// library can run. A body the standard library cannot express is reported when
// the expression is first used.
func NewRegExp(source, flags string) *RegExp {
	r := &RegExp{Source: source, Flags: flags}
	pattern, err := translateRegExp(source)
	if err == nil {
		var prefix string
		if strings.ContainsRune(flags, 'i') {
			prefix += "i"
		}
		if strings.ContainsRune(flags, 'm') {
			prefix += "m"
		}
		if prefix != "" {
			pattern = "(?" + prefix + ")" + pattern
		}
		r.re, err = regexp.Compile(pattern)
	}
	r.compErr = err
	return r
}

// String returns the literal form of the expression.
func (r *RegExp) String() string { return "/" + r.Source + "/" + r.Flags }

// Global reports whether the g flag is set.
func (r *RegExp) Global() bool { return strings.ContainsRune(r.Flags, 'g') }

// Sticky reports whether the y flag is set.
func (r *RegExp) Sticky() bool { return strings.ContainsRune(r.Flags, 'y') }

// Regexp returns the compiled expression, raising an error when the body could
// not be translated.
func (r *RegExp) Regexp() *regexp.Regexp {
	if r.compErr != nil {
		jserr.Throw(&jserr.Err{
			Name:    "SyntaxError",
			Message: "Invalid regular expression: " + r.String() + ": " + r.compErr.Error(),
		})
	}
	return r.re
}

// translateRegExp rewrites a JavaScript expression body into the syntax of the
// regexp package.
func translateRegExp(src string) (string, error) {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch c {
		case '\\':
			if i+1 >= len(src) {
				b.WriteString(`\\`)
				continue
			}
			i++
			switch e := src[i]; e {
			case 's':
				if inClass {
					b.WriteString(jsSpaceClass)
				} else {
					b.WriteString("[" + jsSpaceClass + "]")
				}
			case 'S':
				if inClass {
					b.WriteString(`\S`)
				} else {
					b.WriteString("[^" + jsSpaceClass + "]")
				}
			case '/':
				b.WriteByte('/')
			case 'u':
				if i+1 < len(src) && src[i+1] == '{' {
					end := strings.IndexByte(src[i:], '}')
					if end < 0 {
						return "", errRegExpSyntax("invalid unicode escape")
					}
					b.WriteString(`\x{` + src[i+2:i+end] + `}`)
					i += end
				} else if i+4 < len(src) {
					b.WriteString(`\x{` + src[i+1:i+5] + `}`)
					i += 4
				} else {
					return "", errRegExpSyntax("invalid unicode escape")
				}
			case 'd', 'D', 'w', 'W', 'b', 'B', 'n', 'r', 't', 'f', 'v', 'x', 'A', 'z', 'Q', 'E', 'p', 'P':
				b.WriteByte('\\')
				b.WriteByte(e)
			case '0':
				b.WriteString(`\x00`)
			default:
				if e >= '1' && e <= '9' {
					return "", errRegExpSyntax("backreferences are not supported")
				}
				b.WriteByte('\\')
				b.WriteByte(e)
			}
		case '[':
			if inClass {
				b.WriteString(`\[`)
			} else {
				inClass = true
				b.WriteByte(c)
			}
		case ']':
			inClass = false
			b.WriteByte(c)
		case '(':
			if !inClass && strings.HasPrefix(src[i:], "(?<") && !strings.HasPrefix(src[i:], "(?<=") && !strings.HasPrefix(src[i:], "(?<!") {
				b.WriteString("(?P<")
				i += 2
				continue
			}
			if !inClass && (strings.HasPrefix(src[i:], "(?=") || strings.HasPrefix(src[i:], "(?!") ||
				strings.HasPrefix(src[i:], "(?<=") || strings.HasPrefix(src[i:], "(?<!")) {
				return "", errRegExpSyntax("lookaround is not supported")
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

// errRegExpSyntax reports a body that cannot be translated.
type errRegExpSyntax string

// Error returns the reason the body was refused.
func (e errRegExpSyntax) Error() string { return string(e) }

// Test implements RegExp.prototype.test.
func (r *RegExp) Test(s string) bool {
	re := r.Regexp()
	if !r.Global() && !r.Sticky() {
		return re.MatchString(s)
	}
	start := byteOffset(s, r.LastIndex)
	if start > len(s) {
		r.LastIndex = 0
		return false
	}
	loc := re.FindStringIndex(s[start:])
	if loc == nil || (r.Sticky() && loc[0] != 0) {
		r.LastIndex = 0
		return false
	}
	r.LastIndex = U16Len(s[:start+loc[1]])
	return true
}

// Exec implements RegExp.prototype.exec, returning null or an array holding
// the match and its capture groups.
func (r *RegExp) Exec(s string) Value {
	re := r.Regexp()
	start := 0
	if r.Global() || r.Sticky() {
		start = byteOffset(s, r.LastIndex)
		if start > len(s) {
			r.LastIndex = 0
			return Null
		}
	}
	m := re.FindStringSubmatchIndex(s[start:])
	if m == nil || (r.Sticky() && m[0] != 0) {
		r.LastIndex = 0
		return Null
	}
	if r.Global() || r.Sticky() {
		r.LastIndex = U16Len(s[:start+m[1]])
	}
	res := NewArray()
	for i := 0; i*2 < len(m); i++ {
		if m[i*2] < 0 {
			res.Push(Undefined)
		} else {
			res.Push(s[start+m[i*2] : start+m[i*2+1]])
		}
	}
	return res
}

// ReplaceAllJS replaces matches of the expression in s, honouring the dollar
// patterns of JavaScript replacement strings.
func (r *RegExp) ReplaceAllJS(s, replacement string) string {
	re := r.Regexp()
	n := 1
	if r.Global() {
		n = -1
	}
	var b strings.Builder
	pos := 0
	count := 0
	for pos <= len(s) {
		if n >= 0 && count >= n {
			break
		}
		m := re.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		b.WriteString(s[pos : pos+m[0]])
		b.WriteString(expandReplacement(replacement, s, pos, m))
		count++
		if m[1] == m[0] {
			if pos+m[0] < len(s) {
				b.WriteByte(s[pos+m[0]])
			}
			pos += m[0] + 1
		} else {
			pos += m[1]
		}
	}
	if pos < len(s) {
		b.WriteString(s[pos:])
	}
	return b.String()
}

// expandReplacement substitutes $&, $`, $', $1 and $$ in a replacement string.
func expandReplacement(replacement, s string, offset int, m []int) string {
	var b strings.Builder
	for i := 0; i < len(replacement); i++ {
		if replacement[i] != '$' || i+1 >= len(replacement) {
			b.WriteByte(replacement[i])
			continue
		}
		i++
		switch c := replacement[i]; {
		case c == '$':
			b.WriteByte('$')
		case c == '&':
			b.WriteString(s[offset+m[0] : offset+m[1]])
		case c == '`':
			b.WriteString(s[:offset+m[0]])
		case c == '\'':
			b.WriteString(s[offset+m[1]:])
		case c >= '0' && c <= '9':
			num := int(c - '0')
			if i+1 < len(replacement) && replacement[i+1] >= '0' && replacement[i+1] <= '9' {
				two := num*10 + int(replacement[i+1]-'0')
				if two*2 < len(m) {
					num = two
					i++
				}
			}
			if num > 0 && num*2+1 < len(m) {
				if m[num*2] >= 0 {
					b.WriteString(s[offset+m[num*2] : offset+m[num*2+1]])
				}
			} else {
				b.WriteByte('$')
				b.WriteByte(c)
			}
		default:
			b.WriteByte('$')
			b.WriteByte(c)
		}
	}
	return b.String()
}

// SplitJS implements String.prototype.split with a regular expression
// separator.
func (r *RegExp) SplitJS(s string) []Value {
	re := r.Regexp()
	if s == "" {
		if re.MatchString("") {
			return []Value{}
		}
		return []Value{""}
	}
	var res []Value
	pos := 0
	last := 0
	for pos < len(s) {
		m := re.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		start, end := pos+m[0], pos+m[1]
		if end == last && start == end {
			pos++
			continue
		}
		if start == len(s) && start == end {
			break
		}
		res = append(res, s[last:start])
		for i := 1; i*2 < len(m); i++ {
			if m[i*2] < 0 {
				res = append(res, Undefined)
			} else {
				res = append(res, s[pos+m[i*2]:pos+m[i*2+1]])
			}
		}
		last = end
		if end == start {
			pos = end + 1
		} else {
			pos = end
		}
	}
	res = append(res, s[last:])
	return res
}
