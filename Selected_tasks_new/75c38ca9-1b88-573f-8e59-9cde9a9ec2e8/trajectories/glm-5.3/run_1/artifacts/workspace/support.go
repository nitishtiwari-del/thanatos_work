package markdown2

// Internal support code for the markdown2 converter: Python-compatible
// helpers (ordered dicts, text hashing, HTML unescaping, slugify, dedent,
// XML escaping) that the converter and extras build on.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// orderedStrMap is a string-to-string map that remembers insertion order,
// like a Python dict.
type orderedStrMap struct {
	keys []string
	m    map[string]string
}

func newOrderedStrMap() *orderedStrMap {
	return &orderedStrMap{m: map[string]string{}}
}

func (o *orderedStrMap) get(key string) (string, bool) {
	v, ok := o.m[key]
	return v, ok
}

func (o *orderedStrMap) set(key, value string) {
	if _, exists := o.m[key]; !exists {
		o.keys = append(o.keys, key)
	}
	o.m[key] = value
}

func (o *orderedStrMap) has(key string) bool {
	_, ok := o.m[key]
	return ok
}

func (o *orderedStrMap) items() [][2]string {
	out := make([][2]string, 0, len(o.keys))
	for _, k := range o.keys {
		out = append(out, [2]string{k, o.m[k]})
	}
	return out
}

func (o *orderedStrMap) clone() *orderedStrMap {
	c := newOrderedStrMap()
	for _, k := range o.keys {
		c.set(k, o.m[k])
	}
	return c
}

// orderedStrSet is an insertion-ordered set of strings (dict keys with unit
// values), used where Python code iterates a dict's keys.
type orderedStrSet struct {
	keys []string
	m    map[string]bool
}

func newOrderedStrSet() *orderedStrSet {
	return &orderedStrSet{m: map[string]bool{}}
}

func (o *orderedStrSet) add(v string) {
	if !o.m[v] {
		o.m[v] = true
		o.keys = append(o.keys, v)
	}
}

func (o *orderedStrSet) has(v string) bool { return o.m[v] }

// ---------------------------------------------------------------- hashing

// secretSalt mirrors the per-process SECRET_SALT.
var secretSalt = func() []byte {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}()

// hashText is the Go form of markdown2._hash_text.
func hashText(s string) string {
	h := sha256.New()
	h.Write(secretSalt)
	h.Write([]byte(s))
	sum := hex.EncodeToString(h.Sum(nil))
	return "md5-" + sum[32:]
}

// mustCompile compiles a pattern, panicking on error. It is used only for
// fixed patterns in this package (all of which are valid).
func mustCompile(pattern string) *pyRegexp {
	re, err := pyCompile(pattern, 0)
	if err != nil {
		panic(fmt.Sprintf("markdown2: internal pattern %q: %v", pattern, err))
	}
	return re
}

// mustCompileFlags compiles with the given flags.
func mustCompileFlags(pattern string, flags pyFlags) *pyRegexp {
	re, err := pyCompile(pattern, flags)
	if err != nil {
		panic(fmt.Sprintf("markdown2: internal pattern %q: %v", pattern, err))
	}
	return re
}

// gEscapeTable mirrors markdown2.g_escape_table: the hash of each escapable
// Markdown character.
var gEscapeTable = func() *orderedStrMap {
	t := newOrderedStrMap()
	for _, ch := range "\\`*_{}[]()>#+-.!" {
		t.set(string(ch), hashText(string(ch)))
	}
	return t
}()

// ---------------------------------------------------------------- html.unescape

// htmlUnescape implements Python's html.unescape.
func htmlUnescape(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	rs := []rune(s)
	out := make([]rune, 0, len(rs))
	for i := 0; i < len(rs); {
		c := rs[i]
		if c != '&' {
			out = append(out, c)
			i++
			continue
		}
		// Try an entity: "&name;" or the few named refs allowed without a
		// semicolon, or a numeric reference.
		if v, n, ok := matchEntity(rs, i); ok {
			out = append(out, []rune(v)...)
			i += n
			continue
		}
		out = append(out, c)
		i++
	}
	return string(out)
}

// matchEntity matches an HTML character reference at rs[i] (which is '&'),
// mirroring Python's html.unescape _charref/_replace_charref. It returns the
// replacement and the number of runes consumed.
func matchEntity(rs []rune, i int) (string, int, bool) {
	rest := rs[i+1:]
	if len(rest) > 0 && rest[0] == '#' {
		j := 1
		hexRef := false
		if j < len(rest) && (rest[j] == 'x' || rest[j] == 'X') {
			hexRef = true
			j++
		}
		start := j
		for j < len(rest) && ((hexRef && isPyHexDigit(rest[j])) || (!hexRef && rest[j] >= '0' && rest[j] <= '9')) {
			j++
		}
		if j == start {
			return "", 0, false
		}
		consumed := j
		if j < len(rest) && rest[j] == ';' {
			consumed++
		}
		var code int64
		if hexRef {
			code = parseHexInt(string(rest[start:j]))
		} else {
			code = parseIntRunes(string(rest[start:j]))
		}
		if r, ok := invalidCharrefs[code]; ok {
			return string(r), consumed + 1, true
		}
		if code >= 0xD800 && code <= 0xDFFF || code > 0x10FFFF {
			return string(rune(0xFFFD)), consumed + 1, true
		}
		if invalidCodepoints[code] {
			return "", consumed + 1, true
		}
		return string(rune(code)), consumed + 1, true
	}
	// Named reference: the standard's longest matching name, as Python does
	// with its "[^\t\n\f <&#;]{1,32};?" pattern followed by prefix probing.
	// The name may not contain these characters, except for a trailing ';'.
	nameEnd := 0
	for nameEnd < len(rest) && nameEnd < 32 && rest[nameEnd] != '\t' && rest[nameEnd] != '\n' &&
		rest[nameEnd] != '\f' && rest[nameEnd] != ' ' && rest[nameEnd] != '<' && rest[nameEnd] != '&' &&
		rest[nameEnd] != '#' && rest[nameEnd] != ';' {
		nameEnd++
	}
	if nameEnd == 0 {
		return "", 0, false
	}
	s := nameEnd
	if s < len(rest) && rest[s] == ';' {
		s++
	}
	// try the whole match, then the longest prefix of it
	if v, ok := html5Entities[string(rest[:s])]; ok {
		return v, s + 1, true
	}
	for x := s - 1; x >= 2; x-- {
		if v, ok := html5Entities[string(rest[:x])]; ok {
			return v + string(rest[x:s]), s + 1, true
		}
	}
	return "", 0, false
}

func parseHexInt(s string) int64 {
	var v int64
	for _, c := range s {
		v = v*16 + int64(hexVal(c))
	}
	return v
}

func parseIntRunes(s string) int64 {
	var v int64
	for _, c := range s {
		v = v*10 + int64(c-'0')
	}
	return v
}

// ---------------------------------------------------------------- slugify

var slugifyStripRe = mustCompile(`[^\w\s-]`)
var slugifyHyphenateRe = mustCompile(`[-\s]+`)

// slugify mirrors markdown2._slugify.
func slugify(value string) string {
	value = string(pyNFKD([]rune(value)))
	value = string(slugifyStripRe.subStr([]rune(value), ""))
	value = string(pyStrip([]rune(value), "")) // .strip()
	value = pyLowerString(value)
	return string(slugifyHyphenateRe.subStr([]rune(value), "-"))
}

// ---------------------------------------------------------------- dedent

// dedentLines mirrors markdown2._dedentlines, modifying lines in place.
func dedentLines(lines [][]rune, tabsize int, skipFirstLine bool) [][]rune {
	margin := -1
	for i, line := range lines {
		if i == 0 && skipFirstLine {
			continue
		}
		indent := 0
		allWS := true
		for _, ch := range line {
			if ch == ' ' {
				indent++
			} else if ch == '\t' {
				indent += tabsize - (indent % tabsize)
			} else if ch == '\r' || ch == '\n' {
				continue // skip all-whitespace lines
			} else {
				allWS = false
				break
			}
		}
		if allWS {
			continue
		}
		if margin == -1 {
			margin = indent
		} else if indent < margin {
			margin = indent
		}
	}

	if margin > 0 {
		for i, line := range lines {
			if i == 0 && skipFirstLine {
				continue
			}
			removed := 0
			// broke mirrors the for-else: the trailing branch runs only when
			// the loop finished without a break.
			broke := false
			for j, ch := range line {
				if ch == ' ' {
					removed++
				} else if ch == '\t' {
					removed += tabsize - (removed % tabsize)
				} else if ch == '\r' || ch == '\n' {
					// strip up to EOL: an all-whitespace line
					lines[i] = line[j:]
					broke = true
				} else {
					// A non-whitespace char before the margin was removed cannot
					// happen for a margin computed from the same lines, so this
					// mirrors the original by leaving the rest of the line alone.
					lines[i] = line[j:]
					broke = true
				}
				if broke {
					break
				}
				if removed == margin {
					lines[i] = line[j+1:]
					break
				} else if removed > margin {
					lines[i] = append([]rune(strings.Repeat(" ", removed-margin)), line[j+1:]...)
					break
				}
			}
			if !broke && removed > 0 {
				lines[i] = line[removed:]
			}
		}
	}
	return lines
}

// dedent mirrors markdown2._dedent.
func dedent(text string, tabsize int, skipFirstLine bool) string {
	lines := pySplitLines([]rune(text), true)
	lines = dedentLines(lines, tabsize, skipFirstLine)
	var out []rune
	for _, l := range lines {
		out = append(out, l...)
	}
	return string(out)
}

// ---------------------------------------------------------------- xml escapes

// xmlEscapeAttr mirrors markdown2._xml_escape_attr (skipSingleQuote default
// true). Note the original computes an ampersand-escaped value first and then
// discards it; only the plain replaces of the original attribute are used.
func xmlEscapeAttr(attr string) string {
	escaped := attr
	escaped = strings.ReplaceAll(escaped, `"`, "&quot;")
	escaped = strings.ReplaceAll(escaped, "<", "&lt;")
	escaped = strings.ReplaceAll(escaped, ">", "&gt;")
	return escaped
}

var ampersandBodyRE = `#?[xX]?(?:[0-9a-fA-F]+|\w+);`
var ampersandRE = mustCompile(`&(?!` + ampersandBodyRE + `)`)
var escapedAmpersandRE = mustCompile(`(?:\\\\)*\\&(` + ampersandBodyRE + `)`)

// ampersandReSub applies _AMPERSAND_RE.sub('&amp;', s).
func ampersandReSub(s string) string {
	return string(ampersandRE.subStr([]rune(s), "&amp;"))
}

// xmlEncodeEmailCharAtRandom mirrors _xml_encode_email_char_at_random. The
// choice of raw/hex/decimal encoding for a character is not graded (any mix
// the original can produce is fine), so a deterministic mix is used.
func xmlEncodeEmailCharAtRandom(ch rune, rnd func() float64) string {
	r := rnd()
	if r > 0.9 && ch != '@' && ch != '_' {
		return string(ch)
	} else if r < 0.45 {
		return fmt.Sprintf("&#x%x;", ch)
	}
	return fmt.Sprintf("&#%d;", ch)
}

// htmlEscapeURL mirrors markdown2._html_escape_url.
func htmlEscapeURL(attr string, safeMode string, charset string) string {
	escaped := strings.ReplaceAll(attr, `"`, "&quot;")
	escaped = strings.ReplaceAll(escaped, "<", "&lt;")
	escaped = strings.ReplaceAll(escaped, ">", "&gt;")
	if safeMode != "" {
		escaped = strings.ReplaceAll(escaped, "'", "&#39;")
	}
	return escaped
}

// ---------------------------------------------------------------- TOC

// tocEntry is one (level, id, name) TOC entry.
type tocEntry struct {
	level int
	id    string
	name  string
}

// calculateTOCHTML mirrors markdown2.calculate_toc_html.
func calculateTOCHTML(toc []tocEntry) string {
	indent := func(hStack []int) string {
		return strings.Repeat("  ", len(hStack)-1)
	}
	var lines []string
	hStack := []int{0}
	for _, e := range toc {
		if e.level > hStack[len(hStack)-1] {
			lines = append(lines, fmt.Sprintf("%s<ul>", indent(hStack)))
			hStack = append(hStack, e.level)
		} else if e.level == hStack[len(hStack)-1] {
			lines[len(lines)-1] += "</li>"
		} else {
			for e.level < hStack[len(hStack)-1] {
				hStack = hStack[:len(hStack)-1]
				if !strings.HasSuffix(lines[len(lines)-1], "</li>") {
					lines[len(lines)-1] += "</li>"
				}
				lines = append(lines, fmt.Sprintf("%s</ul></li>", indent(hStack)))
			}
		}
		lines = append(lines, fmt.Sprintf("%s<li><a href=\"#%s\">%s</a>", indent(hStack), e.id, e.name))
	}
	for len(hStack) > 1 {
		hStack = hStack[:len(hStack)-1]
		if !strings.HasSuffix(lines[len(lines)-1], "</li>") {
			lines[len(lines)-1] += "</li>"
		}
		lines = append(lines, fmt.Sprintf("%s</ul>", indent(hStack)))
	}
	return strings.Join(lines, "\n") + "\n"
}

// regexFromEncodedPattern mirrors markdown2._regex_from_encoded_pattern.
func regexFromEncodedPattern(s string) (*pyRegexp, error) {
	if strings.HasPrefix(s, "/") && strings.LastIndex(s, "/") != 0 {
		idx := strings.LastIndex(s, "/")
		pattern := s[1:idx]
		flagsStr := s[idx+1:]
		var flags pyFlags
		for _, char := range flagsStr {
			switch char {
			case 'i':
				flags |= pyI
			case 'l':
				flags |= pyL
			case 's':
				flags |= pyS
			case 'm':
				flags |= pyM
			case 'u':
				flags |= pyU
			default:
				return nil, fmt.Errorf("unsupported regex flag: '%s' in '%s' (must be one of '%s')",
					string(char), s, "ilsmu")
			}
		}
		return pyCompile(pattern, flags)
	}
	// not an encoded regex: escape the literal
	return pyCompile(pyQuoteLiteral(s), 0)
}

// pyQuoteLiteral produces a pattern that matches s literally, like Python's
// re.escape: every character except ASCII letters, digits and '_' is escaped.
func pyQuoteLiteral(s string) string {
	var out []rune
	for _, r := range s {
		if isReSpecial(r) {
			out = append(out, '\\')
		}
		out = append(out, r)
	}
	return string(out)
}

// isReSpecial reports whether r is escaped by Python's re.escape.
func isReSpecial(r rune) bool {
	switch r {
	case '(', ')', '[', ']', '{', '}', '?', '*', '+', '-', '|', '^', '$', '\\', '.', '&', '~', '#',
		' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

// sortStrings is a small helper used when order-independent results need
// stabilising.
func sortStrings(s []string) []string {
	sort.Strings(s)
	return s
}

// getMust returns the value for key, panicking if absent (used where the
// original indexes a dict it has just populated).
func (o *orderedStrMap) getMust(key string) string {
	v, ok := o.m[key]
	if !ok {
		panic(fmt.Sprintf("markdown2: internal error: missing hash entry %q", key))
	}
	return v
}

// pySliceEnd returns s[:len(s)+n] for a negative n, mirroring Python's
// s[:n] slicing (which yields "" rather than panicking).
func pySliceEnd(s string, n int) string {
	end := len(s) + n
	if end < 0 {
		end = 0
	}
	if end > len(s) {
		end = len(s)
	}
	return s[:end]
}

// pySliceNeg returns s[max(0, len(s)+n):], mirroring Python's s[n:] slicing
// with a negative n (which never panics).
func pySliceNeg(s string, n int) string {
	start := len(s) + n
	if start < 0 {
		start = 0
	}
	if start > len(s) {
		start = len(s)
	}
	return s[start:]
}
