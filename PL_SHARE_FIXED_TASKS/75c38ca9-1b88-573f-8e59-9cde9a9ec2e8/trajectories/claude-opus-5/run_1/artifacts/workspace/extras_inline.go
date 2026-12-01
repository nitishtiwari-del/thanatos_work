package markdown2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// ---- breaks

type breaks struct {
	md      *Converter
	options map[string]any
}

var breaksDef = &extraDef{
	name:  "breaks",
	after: []orderRef{atStage(stageItalicAndBold)},
	create: func(c *Converter, options any) extra {
		return &breaks{md: c, options: extraOptions(options)}
	},
}

func (e *breaks) test(string) bool { return true }

func (e *breaks) run(text string) string {
	onBackslash := optBool(e.options, "on_backslash", false)
	onNewline := optBool(e.options, "on_newline", false)

	var pattern string
	switch {
	case onBackslash && onNewline:
		pattern = ` *\\?`
	case onBackslash:
		pattern = `(?: *\\| {2,})`
	case onNewline:
		pattern = ` *`
	default:
		pattern = ` {2,}`
	}

	breakTag := "<br" + e.md.emptyElementSuffix + "\n"
	re := pyre.MustCompile(pattern+`\n(?!\<(?:\/?(ul|ol|li))\>)`, 0)
	return re.Replace(text, breakTag)
}

// ---- code-friendly

var codeFriendlyDef = &extraDef{
	name:   "code-friendly",
	before: []orderRef{atStage(stageItalicAndBold)},
	after:  []orderRef{atStage(stageItalicAndBold)},
	create: func(c *Converter, options any) extra { return newCodeFriendly(c, options) },
}

// codeFriendly disables _ and __ for em and strong.
type codeFriendly struct {
	*gfmItalicAndBoldProcessor
}

var underscoreRunRe = pyre.MustCompile(`_+`, 0)

func newCodeFriendly(c *Converter, options any) *codeFriendly {
	base := newGFMItalicAndBoldProcessor(c, options)
	e := &codeFriendly{gfmItalicAndBoldProcessor: base}
	base.processSpan = e.processSpanOverride
	return e
}

func (e *codeFriendly) run(text string) string {
	if e.md.order < float64(stageItalicAndBold) {
		return e.gfmItalicAndBoldProcessor.run(text)
	}
	orig := ""
	for orig != text {
		orig = text
		for _, item := range e.hashTable.Items() {
			text = strings.ReplaceAll(text, item.Key, item.Value)
		}
	}
	return text
}

func (e *codeFriendly) processSpanOverride(open, close, middle *pyre.Match, openSyntax, closeSyntax string) ([]string, int, bool) {
	text := open.Str[open.Start():close.End()]
	if openSyntax == "" {
		openSyntax = open.Group(1)
	}
	if closeSyntax == "" {
		closeSyntax = close.Group(1)
	}

	if strings.Contains(openSyntax, "_") {
		// Using _this_ syntax: hash it to avoid processing, but don't hash
		// the contents in case of nested syntax.
		text = underscoreRunRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
			return e.hash(m.Group(0))
		})
		return []string{text}, 0, false
	} else if strings.Contains(text, "_") {
		// Hash the '_' chars within the bold/em markers to protect them.
		inner := pySliceStr(text, len(openSyntax), len(text)-len(closeSyntax))
		inner = strings.ReplaceAll(inner, "__", e.hash("__"))
		inner = strings.ReplaceAll(inner, "_", e.hash("_"))
		return []string{openSyntax, inner, closeSyntax}, 0, false
	}

	return e.defaultProcessSpan(open, close, middle, openSyntax, closeSyntax)
}

// hash records the text in the extra's hash table so it can be restored
// after the italics and bold stage.
func (e *codeFriendly) hash(text string) string {
	for _, item := range e.hashTable.Items() {
		if item.Value == text {
			return item.Key
		}
	}
	// Add a prefix so we don't interfere with hashes from other stages.
	hashed := hashText("code-friendly" + text)
	e.hashTable.Set(hashed, text)
	return hashed
}

func (e *codeFriendly) test(text string) bool {
	return e.gfmItalicAndBoldProcessor.test(text) ||
		(e.hashTable.Len() > 0 && hashAnyRe.Find(text, 0) != nil)
}

// ---- middle-word-em

var middleWordEmDef = &extraDef{
	name:   "middle-word-em",
	before: []orderRef{atExtra("code-friendly")},
	after:  []orderRef{atStage(stageItalicAndBold)},
	create: func(c *Converter, options any) extra { return newMiddleWordEm(c, options) },
}

// middleWordEm allows or disallows emphasis syntax in the middle of words.
type middleWordEm struct {
	*gfmItalicAndBoldProcessor
	allowed bool
	re      *pyre.Regexp
	hashes  map[string]string
}

func newMiddleWordEm(c *Converter, options any) *middleWordEm {
	var opts map[string]any
	switch v := options.(type) {
	case bool:
		opts = map[string]any{"allowed": v}
	case map[string]any:
		opts = v
	default:
		opts = map[string]any{}
	}
	if _, ok := opts["allowed"]; !ok {
		opts["allowed"] = true
	}

	base := newGFMItalicAndBoldProcessor(c, opts)
	escapedHashes := strings.Join(valuesOf(c.escapeTable), "|")
	e := &middleWordEm{
		gfmItalicAndBoldProcessor: base,
		allowed:                   optBool(opts, "allowed", true),
		re: pyre.MustCompile(fmt.Sprintf(`
            (?<!^)         # To be middle of a word, it cannot be at the start of the input
            (?<![*_\W])    # cannot be preceeded by em char or non word char (must be in middle of word)
            (?<!%s)        # cannot be preceeded by a hashed escape char either
            ([*_])         # em char
            (?=\S)         # must be followed by non-whitespace char
            (?!
                [*_]|$|\W  # cannot be followed by another em char, EOF or a non-word char
                |%s        # Also cannot be followed by any of the escaped non-word chars
            )
            `, escapedHashes, escapedHashes), pyre.Verbose|pyre.Multiline),
		hashes: map[string]string{
			"_": hashText("middle-word-em_"),
			"*": hashText("middle-word-em*"),
		},
	}
	return e
}

func valuesOf(m *ordMap) []string {
	out := make([]string, 0, m.Len())
	for _, item := range m.Items() {
		out = append(out, item.Value)
	}
	return out
}

func (e *middleWordEm) run(text string) string {
	if e.allowed {
		// If middle word em is allowed, do nothing: this extra's only use is
		// to prevent them.
		return text
	}

	// Hash all em chars in the middle of words to prevent them being picked
	// up by the emphasis stage.
	if e.md.order < float64(e.md.stage) {
		text = e.re.ReplaceFunc(text, -1, func(m *pyre.Match) string {
			return e.hashes[m.Group(1)]
		})
	}

	// Put all the em chars back.
	if e.md.order > float64(e.md.stage) {
		text = strings.ReplaceAll(text, e.hashes["_"], "_")
		text = strings.ReplaceAll(text, e.hashes["*"], "*")
	}

	return text
}

func (e *middleWordEm) test(text string) bool {
	return e.gfmItalicAndBoldProcessor.test(text) || hashAnyRe.Find(text, 0) != nil
}

// ---- emojis

type emojis struct{}

var emojisDef = &extraDef{
	name:   "emojis",
	after:  []orderRef{atStage(stageParagraphs)},
	create: func(*Converter, any) extra { return &emojis{} },
}

var emojiCodeRe = pyre.MustCompile(`:[\S]+:`, 0)

func (e *emojis) test(text string) bool { return emojiCodeRe.Find(text, 0) != nil }

// errEmojiPackage mirrors the ImportError the original raises when the
// optional emoji package is missing.
var errEmojiPackage = errors.New(`the "emoji" extra requires the "emoji" package to be installed`)

func (e *emojis) run(string) string {
	fail(errEmojiPackage)
	return ""
}

// ---- link-patterns

type linkPatterns struct{ md *Converter }

var linkPatternsDef = &extraDef{
	name:   "link-patterns",
	before: []orderRef{atStage(stageLinks)},
	create: func(c *Converter, _ any) extra { return &linkPatterns{md: c} },
}

var basicLinkRe = pyre.MustCompile(`!?\[.*?\]\(.*?\)`, 0)

func (e *linkPatterns) test(string) bool { return true }

func (e *linkPatterns) run(text string) string {
	linkFromHash := newOrdMap()
	for _, lp := range e.md.linkPatterns {
		type replacement struct {
			start, end int
			href       string
		}
		var replacements []replacement
		for _, m := range lp.re.FindAll(text) {
			overlaps := false
			for _, h := range linkFromHash.Keys() {
				if matchOverlapsSubstr(text, m.Start(), m.End(), h) {
					overlaps = true
					break
				}
			}
			if overlaps {
				continue
			}
			href := ""
			if lp.fn != nil {
				href = lp.fn(m)
			} else {
				href = m.Expand(lp.href)
			}
			replacements = append(replacements, replacement{m.Start(), m.End(), href})
		}
		for i := len(replacements) - 1; i >= 0; i-- {
			start, end, href := replacements[i].start, replacements[i].end, replacements[i].href

			// Do not match against links inside brackets.
			if pySliceStr(text, start-1, start) == "[" && pySliceStr(text, end, end+1) == "]" {
				continue
			}

			// Do not match against links in the standard markdown syntax.
			if pySliceStr(text, start-2, start) == "](" || pySliceStr(text, end, end+2) == `")` {
				continue
			}

			// Do not match against links which are escaped.
			if pySliceStr(text, start-3, start) == `"""` && pySliceStr(text, end, end+3) == `"""` {
				text = text[:start-3] + text[start:end] + text[end+3:]
				continue
			}

			// Search the text for anything that looks like a link.
			isInsideLink := false
			for _, linkRe := range []*pyre.Regexp{autoLinkRe, basicLinkRe} {
				for _, m := range linkRe.FindAll(text) {
					for _, r := range m.Regs() {
						if r[0] <= start && end <= r[1] {
							isInsideLink = true
							break
						}
					}
					if isInsideLink {
						break
					}
				}
				if isInsideLink {
					break
				}
			}
			if isInsideLink {
				continue
			}

			escapedHref := strings.ReplaceAll(href, `"`, "&quot;") // b/c of attr quote
			// To avoid markdown <em> and <strong>:
			escapedHref = strings.ReplaceAll(escapedHref, "*", e.md.escapeTable.GetOr("*", ""))
			escapedHref = strings.ReplaceAll(escapedHref, "_", e.md.escapeTable.GetOr("_", ""))
			link := fmt.Sprintf(`<a href="%s">%s</a>`, escapedHref, text[start:end])
			hash := e.md.hashSpan(link, linkFromHash)
			text = text[:start] + hash + text[end:]
		}
	}
	for _, item := range linkFromHash.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Value)
	}
	return text
}

// pySliceStr slices a string with Python's forgiving bounds.
func pySliceStr(s string, i, j int) string {
	if i < 0 {
		i = 0
	}
	if j > len(s) {
		j = len(s)
	}
	if i > len(s) || j < i {
		return ""
	}
	return s[i:j]
}

// ---- markdown-file-links

var markdownFileLinksDef = &extraDef{
	name:   "markdown-file-links",
	before: []orderRef{atStage(stageLinks)},
	after:  []orderRef{atStage(stageLinkDefs)},
	create: func(c *Converter, options any) extra { return newMarkdownFileLinks(c, options) },
}

// markdownFileLinks replaces links to .md files with .html links.
type markdownFileLinks struct {
	*linkProcessor
}

func newMarkdownFileLinks(c *Converter, options any) *markdownFileLinks {
	opts := map[string]any{"tags": []string{"a"}, "ref": false}
	for k, v := range extraOptions(options) {
		opts[k] = v
	}
	lp := &linkProcessor{md: c, options: opts}
	e := &markdownFileLinks{linkProcessor: lp}
	lp.parseInline = e.parseInlineOverride
	return e
}

func (e *markdownFileLinks) parseInlineOverride(text, linkText string, startIdx int) (string, string, string, bool, int, bool) {
	newText, url, title, hasTitle, endIdx, ok := e.parseInlineAnchorOrImage(text, linkText, startIdx)
	if !ok || url == "" || !strings.HasSuffix(url, ".md") {
		// Leave invalid markup and links that don't end with '.md' alone so
		// that other extras can process them freely.
		return "", "", "", false, 0, false
	}
	url = strings.TrimSuffix(url, ".md") + ".html"
	return newText, url, title, hasTitle, endIdx, true
}

func (e *markdownFileLinks) run(text string) string {
	if float64(stageLinks) > e.md.order && e.md.order > float64(stageLinkDefs) &&
		optBool(e.options, "link_defs", true) {
		// Running just after link defs have been stripped.
		for _, item := range e.md.urls.Items() {
			if strings.HasSuffix(item.Value, ".md") {
				e.md.urls.Set(item.Key, strings.TrimSuffix(item.Value, ".md")+".html")
			}
		}
	}
	return e.linkProcessor.run(text)
}

func (e *markdownFileLinks) test(text string) bool {
	return e.linkProcessor.test(text) && strings.Contains(text, ".md")
}

// ---- smarty-pants

var (
	openingSingleQuoteRe = pyre.MustCompile(`(?<!\S)'(?=\S)`, 0)
	openingDoubleQuoteRe = pyre.MustCompile(`(?<!\S)"(?=\S)`, 0)
	closingSingleQuoteRe = pyre.MustCompile(`(?<=\S)'`, 0)
	closingDoubleQuoteRe = pyre.MustCompile(`(?<=\S)"(?=(\s|,|;|\.|\?|!|$))`, 0)
	apostropheYearRe     = pyre.MustCompile(`'(\d\d)(?=(\s|,|;|\.|\?|!|$))`, 0)
)

var contractions = []string{"tis", "twas", "twer", "neath", "o", "n",
	"round", "bout", "twixt", "nuff", "fraid", "sup"}

type smartyPants struct{ md *Converter }

var smartyPantsDef = &extraDef{
	name:   "smarty-pants",
	after:  []orderRef{atStage(stageSpanGamut)},
	create: func(c *Converter, _ any) extra { return &smartyPants{md: c} },
}

func (e *smartyPants) test(text string) bool {
	for _, s := range []string{"'", `"`, "--", "...", ". . ."} {
		if strings.Contains(text, s) {
			return true
		}
	}
	return false
}

func (e *smartyPants) contractionsSub(text string) string {
	text = apostropheYearRe.Replace(text, `&#8217;\1`)
	for _, c := range contractions {
		text = strings.ReplaceAll(text, "'"+c, "&#8217;"+c)
		capitalized := pyCapitalize(c)
		text = strings.ReplaceAll(text, "'"+capitalized, "&#8217;"+capitalized)
	}
	return text
}

func pyCapitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + strings.ToLower(string(r[1:]))
}

func (e *smartyPants) run(text string) string {
	// Swap out inline HTML tags and comments so their attribute quotes and
	// "--" are left alone. The placeholders are non-space, so the quote
	// rules see the same context around them as before.
	tags := newOrdMap()
	text = sortaHTMLTokenizeRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		key := hashText(m.Group(0))
		tags.Set(key, m.Group(0))
		return key
	})

	if strings.Contains(text, "'") { // guard for perf
		text = e.contractionsSub(text)
		text = openingSingleQuoteRe.Replace(text, "&#8216;")
		text = closingSingleQuoteRe.Replace(text, "&#8217;")
	}

	if strings.Contains(text, `"`) { // guard for perf
		text = openingDoubleQuoteRe.Replace(text, "&#8220;")
		text = closingDoubleQuoteRe.Replace(text, "&#8221;")
	}

	text = strings.ReplaceAll(text, "---", "&#8212;")
	text = strings.ReplaceAll(text, "--", "&#8211;")
	text = strings.ReplaceAll(text, "...", "&#8230;")
	text = strings.ReplaceAll(text, " . . . ", "&#8230;")
	text = strings.ReplaceAll(text, ". . .", "&#8230;")

	for _, item := range tags.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Value)
	}

	return text
}

// ---- strike

type strike struct{}

var strikeDef = &extraDef{
	name:   "strike",
	before: []orderRef{atStage(stageItalicAndBold)},
	create: func(*Converter, any) extra { return &strike{} },
}

var strikeRe = pyre.MustCompile(`~~(?=\S)(.+?)(?<=\S)~~`, pyre.DotAll)

func (e *strike) test(text string) bool { return strings.Contains(text, "~~") }

func (e *strike) run(text string) string {
	return strikeRe.Replace(text, `<s>\1</s>`)
}

// ---- tg-spoiler

type telegramSpoiler struct{}

var telegramSpoilerDef = &extraDef{
	name:   "tg-spoiler",
	after:  []orderRef{atStage(stageItalicAndBold)},
	create: func(*Converter, any) extra { return &telegramSpoiler{} },
}

var tgSpoilerRe = pyre.MustCompile(`\|\|\s?(.+?)\s?\|\|`, pyre.DotAll)

func (e *telegramSpoiler) test(text string) bool { return strings.Contains(text, "||") }

func (e *telegramSpoiler) run(text string) string {
	return tgSpoilerRe.Replace(text, `<tg-spoiler>\1</tg-spoiler>`)
}

// ---- underline

type underline struct{}

var underlineDef = &extraDef{
	name:   "underline",
	before: []orderRef{atStage(stageItalicAndBold)},
	create: func(*Converter, any) extra { return &underline{} },
}

var underlineRe = pyre.MustCompile(`(?<!<!)--(?!>)(?=\S)(.+?)(?<=\S)(?<!<!)--(?!>)`, pyre.DotAll)

func (e *underline) test(text string) bool { return strings.Contains(text, "--") }

func (e *underline) run(text string) string {
	return underlineRe.Replace(text, `<u>\1</u>`)
}

// ---- wiki-links

type wikiLinks struct {
	md      *Converter
	options map[string]any
}

var wikiLinksDef = &extraDef{
	name:   "wiki-links",
	before: []orderRef{atStage(stageLinks)},
	create: func(c *Converter, options any) extra {
		return &wikiLinks{md: c, options: extraOptions(options)}
	},
}

var wikiLinkRe = pyre.MustCompile(`\[\[([\w0-9_ -]+)\]\]`, pyre.Unicode)

func (e *wikiLinks) test(text string) bool { return strings.Contains(text, "[[") }

func (e *wikiLinks) buildURL(label string) string {
	baseURL := "/"
	if v, ok := optString(e.options, "base_url"); ok {
		baseURL = v
	}
	endURL := "/"
	if v, ok := optString(e.options, "end_url"); ok {
		endURL = v
	}
	return baseURL + strings.ReplaceAll(label, " ", "_") + endURL
}

func (e *wikiLinks) run(text string) string {
	return wikiLinkRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		label := pyStrip(m.Group(1))
		if label == "" {
			// Nothing but whitespace between the brackets; leave it alone.
			return m.Group(0)
		}
		url := strings.ReplaceAll(e.buildURL(label), `"`, "&quot;")
		htmlClass := "wikilink"
		if v, ok := e.options["html_class"]; ok {
			s, _ := v.(string)
			htmlClass = s
		}
		classStr := ""
		if htmlClass != "" {
			classStr = fmt.Sprintf(` class="%s"`, htmlClass)
		}
		link := fmt.Sprintf(`<a href="%s"%s>%s</a>`, url, classStr, label)
		// Hash the finished anchor so later stages don't mangle labels or
		// URLs that contain "_" and friends.
		return e.md.hashSpan(link, nil)
	})
}
