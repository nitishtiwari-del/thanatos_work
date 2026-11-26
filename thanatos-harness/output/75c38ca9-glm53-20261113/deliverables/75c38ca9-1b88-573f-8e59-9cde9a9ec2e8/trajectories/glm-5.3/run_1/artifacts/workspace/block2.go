package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// matchAtStart returns the text matched at the beginning of s, or "".
func matchAtStart(re *pyre.Regexp, s string) string {
	if m := re.MatchString(s); m != nil {
		return m.Text()
	}
	return ""
}

// hReBase builds the header regex per the original _h_re_base.
const hReBase = `
        (^(.+)[ \t]{0,99}\n(=+|-+)[ \t]*\n+)
        |
        (^(\#{1,6})  # \1 = string of #'s
        [ \t]%s
        (.+?)       # \2 = Header text
        [ \t]{0,99}
        (?<!\\)     # ensure not an escaped trailing '#'
        \#*         # optional closing #'s (not counted)
        \n+
        )
        `

// hrRe is the horizontal rule matcher.
var hrRe = pyre.MustCompile(`^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, pyre.MultiLine)

// hRe matches setext and atx headers; hReTagFriendly is the tag-friendly
// variant (the original's class attributes _h_re / _h_re_tag_friendly).
var (
	hRe            = pyre.MustCompile(fmt.Sprintf(hReBase, "*"), pyre.Verbose|pyre.MultiLine)
	hReTagFriendly = pyre.MustCompile(fmt.Sprintf(hReBase, "+"), pyre.Verbose|pyre.MultiLine)
)

// hSub mirrors _h_sub.
func (c *Converter) hSub(m *pyre.Match) string {
	var n int
	var headerGroup string
	var headerID string
	if m.IsSet(1) {
		if m.Group(3) == "-" {
			return m.Group(1)
		}
		// Setext header
		n = map[string]int{"=": 1, "-": 2}[string([]rune(m.Group(3))[0])]
		headerGroup = m.Group(2)
	} else {
		// atx header
		n = len([]rune(m.Group(5)))
		headerGroup = m.Group(6)
	}
	if v := c.extras.Get("demote-headers"); pyTruthy(v) {
		if d, ok := anyToInt(v); ok {
			n = n + d
			if n > 6 {
				n = 6
			}
		}
	}
	headerIDAttr := ""
	if c.extras.Has("header-ids") {
		headerText := c.unhashHTMLSpans(headerGroup)
		headerID = c.headerIDFromText(c.unescapeSpecialChars(headerText),
			argToString(dictGet(c.extras.Get("header-ids"), "prefix")), n)
		if headerID != "" {
			headerIDAttr = " id=\"" + headerID + "\""
		}
	}
	html, err := c.runSpanGamut(headerGroup)
	if err != nil {
		return m.Group(1)
	}
	if c.extras.Has("toc") && headerID != "" {
		c.tocAddEntry(n, headerID, html)
	}
	return fmt.Sprintf("<h%d%s>%s</h%d>\n\n", n, headerIDAttr, html, n)
}

// headerIDFromText mirrors header_id_from_text.
func (c *Converter) headerIDFromText(text, prefix string, n int) string {
	headerID := slugify(htmlUnescape(text))
	if prefix != "" {
		headerID = prefix + "-" + headerID
	}
	baseID := headerID
	c.countFromHeaderID[baseID]++
	if len(baseID) == 0 || c.countFromHeaderID[baseID] > 1 {
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	for c.headerIDsSeen[headerID] {
		c.countFromHeaderID[baseID]++
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	c.headerIDsSeen[headerID] = true
	return headerID
}

// headerIDExists mirrors _header_id_exists.
func (c *Converter) headerIDExists(text string) bool {
	headerID := slugify(text)
	prefix := argToString(dictGet(c.extras.Get("header-ids"), "prefix"))
	if prefix != "" {
		headerID = prefix + "-" + headerID
	}
	if _, ok := c.countFromHeaderID[headerID]; ok {
		return true
	}
	for _, e := range c.toc {
		if e.id == headerID {
			return true
		}
	}
	return false
}

// tocEntry is one entry of the table of contents.
type tocEntry struct {
	level int
	id    string
	name  string
}

func (c *Converter) tocAddEntry(level int, id, name string) {
	if level > c.tocDepth {
		return
	}
	c.toc = append(c.toc, tocEntry{level: level, id: id, name: c.unescapeSpecialChars(name)})
}

// sortTOCByText sorts the TOC entries by their position in the text, as the
// original does when mixed header ids are enabled.
func (c *Converter) sortTOCByText(text string) {
	// Stable sort by the index of the header in the text.
	type key struct {
		idx int
		pos int
	}
	keys := make([]key, len(c.toc))
	for i, e := range c.toc {
		pat, err := pyre.Compile(fmt.Sprintf(`^<(h%d).*?id=(["'])%s\2.*>%s</\1>$`, e.level, e.id, pyreEscape(e.name)), pyre.MultiLine)
		if err != nil {
			keys[i] = key{idx: i, pos: 0}
			continue
		}
		m := pat.Search(text, 0, -1)
		pos := 0
		if m != nil {
			pos = m.Start()
		}
		keys[i] = key{idx: i, pos: pos}
	}
	// insertion sort keeps stability
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j].pos < keys[j-1].pos; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
			c.toc[j], c.toc[j-1] = c.toc[j-1], c.toc[j]
		}
	}
}

func pyreEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`.^$*+?()[]{}|\-`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// hTagSub mirrors _h_tag_sub.
func (c *Converter) hTagSub(m *pyre.Match, full string) string {
	text := full[m.Start():m.End()]
	hLevel, _ := pyInt(m.Group(1))
	var idAttr string
	if m.Group(2) != "" {
		if idm := idAttrRe.Search(m.Group(2), 0, -1); idm != nil {
			idAttr = idm.Group(1)
		}
	}
	idAttr = pyStripChars(idAttr, `'" `)
	hText := m.Group(3)
	if idAttr != "" && c.headerIDExists(idAttr) {
		return text
	}
	headerID := idAttr
	if headerID == "" {
		headerID = c.headerIDFromText(hText, argToString(dictGet(c.extras.Get("header-ids"), "prefix")), hLevel)
	}
	if c.extras.Has("toc") {
		c.tocAddEntry(hLevel, headerID, hText)
	}
	if headerID != "" && idAttr == "" {
		return text[:3] + fmt.Sprintf(" id=%q", headerID) + text[3:]
	}
	return text
}

var idAttrRe = pyre.MustCompile(`.*?id="(\S+)?".*`, pyre.DotAll)

// hTagRe matches existing HTML headers.
var hTagRe = pyre.MustCompile(`
        ^<h([1-6])(.*)>  # \1 tag num, \2 attrs
        (.*)  # \3 text
        </h\1>
    `, pyre.Verbose|pyre.MultiLine)
