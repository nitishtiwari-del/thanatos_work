package markdown2

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// secretSalt mirrors the per-process salt used to build hash placeholders.
var secretSalt = newSalt()

func newSalt() []byte {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("markdown2: cannot read random salt: " + err.Error())
	}
	return b
}

// hashText returns the placeholder token used to hide text from later
// processing stages. The "md5-" prefix is kept for backwards compatibility.
func hashText(s string) string {
	h := sha256.New()
	h.Write(secretSalt)
	h.Write([]byte(s))
	return "md5-" + hex.EncodeToString(h.Sum(nil))[32:]
}

// ordMap is a string map that preserves insertion order, like a Python dict.
type ordMap struct {
	keys []string
	m    map[string]string
}

type kv struct{ Key, Value string }

func newOrdMap() *ordMap {
	return &ordMap{m: map[string]string{}}
}

func (o *ordMap) Set(k, v string) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

func (o *ordMap) Get(k string) (string, bool) {
	v, ok := o.m[k]
	return v, ok
}

func (o *ordMap) GetOr(k, def string) string {
	if v, ok := o.m[k]; ok {
		return v
	}
	return def
}

func (o *ordMap) Has(k string) bool {
	_, ok := o.m[k]
	return ok
}

func (o *ordMap) Len() int { return len(o.keys) }

// Items returns the key/value pairs in insertion order.
func (o *ordMap) Items() []kv {
	out := make([]kv, 0, len(o.keys))
	for _, k := range o.keys {
		out = append(out, kv{k, o.m[k]})
	}
	return out
}

// Keys returns the keys in insertion order.
func (o *ordMap) Keys() []string {
	out := make([]string, len(o.keys))
	copy(out, o.keys)
	return out
}

// isPySpace reports whether r is whitespace for Python's str.strip and \s.
func isPySpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x1f:
		return true
	}
	if r < utf8.RuneSelf {
		return false
	}
	return unicode.IsSpace(r)
}

func pyStrip(s string) string  { return strings.TrimFunc(s, isPySpace) }
func pyLStrip(s string) string { return strings.TrimLeftFunc(s, isPySpace) }
func pyRStrip(s string) string { return strings.TrimRightFunc(s, isPySpace) }

// pySplitLines splits s on the line boundaries recognised by Python's
// str.splitlines.
func pySplitLines(s string, keepends bool) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		brk := 0
		switch r {
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			brk = w
		case '\r':
			brk = w
			if i+w < len(s) && s[i+w] == '\n' {
				brk++
			}
		}
		if brk == 0 {
			i += w
			continue
		}
		if keepends {
			out = append(out, s[start:i+brk])
		} else {
			out = append(out, s[start:i])
		}
		i += brk
		start = i
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// pyTitle mirrors str.title: upper-case the first cased character of every
// run of letters, lower-casing the rest.
func pyTitle(s string) string {
	var sb strings.Builder
	prevCased := false
	for _, r := range s {
		switch {
		case !prevCased && unicode.IsLetter(r):
			sb.WriteRune(unicode.ToUpper(r))
		case prevCased:
			sb.WriteRune(unicode.ToLower(r))
		default:
			sb.WriteRune(r)
		}
		prevCased = unicode.IsLetter(r) || unicode.IsNumber(r)
	}
	return sb.String()
}

// runeLen is Python's len() for strings.
func runeLen(s string) int { return utf8.RuneCountInString(s) }

// runeSlice returns s[i:j] in character (not byte) offsets, clamping the
// bounds the way Python's slicing does.
func runeSlice(s string, i, j int) string {
	r := []rune(s)
	if i < 0 {
		i = 0
	}
	if j > len(r) {
		j = len(r)
	}
	if j < 0 {
		j = 0
	}
	if i > j {
		return ""
	}
	return string(r[i:j])
}

var (
	slugifyStripRe     = pyre.MustCompile(`[^\w\s-]`, 0)
	slugifyHyphenateRe = pyre.MustCompile(`[-\s]+`, 0)
)

// slugify normalises a string for use as a header id.
func slugify(value string) string {
	value = normalizeNFKD(value)
	value = strings.ToLower(pyStrip(slugifyStripRe.Replace(value, "")))
	return slugifyHyphenateRe.Replace(value, "-")
}

// dedentLines removes the common leading indentation from lines in place.
func dedentLines(lines []string, tabsize int, skipFirstLine bool) {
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
				continue
			} else {
				allWS = false
				break
			}
		}
		if allWS {
			continue
		}
		if margin < 0 || indent < margin {
			margin = indent
		}
	}
	if margin <= 0 {
		return
	}
	for i, line := range lines {
		if i == 0 && skipFirstLine {
			continue
		}
		removed := 0
		done := false
		for j, ch := range line {
			if ch == ' ' {
				removed++
			} else if ch == '\t' {
				removed += tabsize - (removed % tabsize)
			} else if ch == '\r' || ch == '\n' {
				lines[i] = line[j:]
				done = true
				break
			} else {
				// Not reachable: margin is the smallest indent of any line.
				done = true
				break
			}
			if removed == margin {
				lines[i] = line[j+1:]
				done = true
				break
			} else if removed > margin {
				lines[i] = strings.Repeat(" ", removed-margin) + line[j+1:]
				done = true
				break
			}
		}
		if !done && removed > 0 {
			// Whitespace-only line: the recipe slices by the column count.
			if removed >= len(line) {
				lines[i] = ""
			} else {
				lines[i] = line[removed:]
			}
		}
	}
}

// dedent removes the common leading indentation of text without expanding tabs.
func dedent(text string, tabsize int, skipFirstLine bool) string {
	lines := pySplitLines(text, true)
	dedentLines(lines, tabsize, skipFirstLine)
	return strings.Join(lines, "")
}

// xmlEscapeAttr escapes a string for use in a tag attribute.
func xmlEscapeAttr(attr string, skipSingleQuote bool) string {
	escaped := strings.NewReplacer(
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(attr)
	if !skipSingleQuote {
		escaped = strings.ReplaceAll(escaped, "'", "&#39;")
	}
	return escaped
}

// htmlEscapeURL replaces characters that are potentially malicious in a URL.
func htmlEscapeURL(attr string, safeMode bool) string {
	escaped := strings.NewReplacer(
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(attr)
	if safeMode {
		escaped = strings.ReplaceAll(escaped, "'", "&#39;")
	}
	return escaped
}

// calculateTOCHTML renders the table of contents for the given entries.
func calculateTOCHTML(toc []tocEntry) string {
	var lines []string
	hStack := []int{0}
	indent := func() string { return strings.Repeat("  ", len(hStack)-1) }
	for _, e := range toc {
		top := hStack[len(hStack)-1]
		switch {
		case e.level > top:
			lines = append(lines, indent()+"<ul>")
			hStack = append(hStack, e.level)
		case e.level == top:
			lines[len(lines)-1] += "</li>"
		default:
			for e.level < hStack[len(hStack)-1] {
				hStack = hStack[:len(hStack)-1]
				if !strings.HasSuffix(lines[len(lines)-1], "</li>") {
					lines[len(lines)-1] += "</li>"
				}
				lines = append(lines, indent()+"</ul></li>")
			}
		}
		lines = append(lines, indent()+`<li><a href="#`+e.id+`">`+e.name+`</a>`)
	}
	for len(hStack) > 1 {
		hStack = hStack[:len(hStack)-1]
		if !strings.HasSuffix(lines[len(lines)-1], "</li>") {
			lines[len(lines)-1] += "</li>"
		}
		lines = append(lines, indent()+"</ul>")
	}
	return strings.Join(lines, "\n") + "\n"
}
