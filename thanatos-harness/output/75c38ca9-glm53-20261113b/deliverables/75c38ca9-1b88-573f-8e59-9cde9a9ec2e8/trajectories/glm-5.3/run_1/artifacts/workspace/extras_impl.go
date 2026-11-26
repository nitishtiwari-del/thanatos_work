package markdown2

// Implementations of the extras (part 1): admonitions, alerts, breaks,
// emojis, fenced code blocks, latex, link patterns, markdown-in-html,
// markdown-file-links, middle-word-em.

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------- admonitions

var admonitionsNames = `admonition|attention|caution|danger|error|hint|important|note|tip|warning`

var admonitionsRe = func() *pyRegexp {
	pat := strings.ReplaceAll(`
        ^(\ *)\.\.\ (%s)::\ *
        (.*)?
        ((?:\s*\n\1\ {3,}.*)+?)
        (?=\s*(?:\Z|\n{4,}|\n\1?\ {0,2}\S))
        `, "%s", admonitionsNames)
	return mustCompileFlags(pat, pyI|pyM|pyX)
}()

type admonitionsExtra struct{ md *converter }

func (e *admonitionsExtra) name() string { return "admonitions" }

func (e *admonitionsExtra) test(text string) bool {
	return admonitionsRe.search([]rune(text), 0) != nil
}

func (e *admonitionsExtra) run(text string) string {
	return string(admonitionsRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *admonitionsExtra) sub(m *pyMatch) string {
	leadIndent, admonitionName, title, body := m.groupStr(1), m.groupStr(2), m.groupStr(3), m.groupStr(4)

	admonitionType := fmt.Sprintf("<strong>%s</strong>", admonitionName)

	// figure out the class names to assign the block
	admonitionClass := "admonition"
	if pyLowerString(admonitionName) != "admonition" {
		admonitionClass = fmt.Sprintf("admonition %s", pyLowerString(admonitionName))
	}

	// titles are generally optional
	if title != "" {
		title = fmt.Sprintf("<em>%s</em>", title)
	}

	// process the admonition body like regular markdown
	_, bodyOutdented := e.md.uniformOutdent(body, "", "")
	body = e.md.runBlockGamut("\n" + bodyOutdented + "\n")

	// indent the body before placing inside the aside block
	admonition := e.md.uniformIndent(
		fmt.Sprintf("%s\n%s\n\n%s\n", admonitionType, title, body), e.md.tab, false, false)
	// wrap it in an aside
	admonition = fmt.Sprintf("<aside class=\"%s\">\n%s</aside>", admonitionClass, admonition)
	// now indent the whole admonition back to where it started
	return e.md.uniformIndent(admonition, leadIndent, false, false)
}

// ---------------------------------------------------------------- alerts

var alertsRe = mustCompileFlags(`
        <blockquote>\s*
        <p>
        \[!(?P<type>NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]
        (?P<closing_tag></p>[ \t]*\n?)?
        (?P<contents>[\s\S]+?)
        </blockquote>
    `, pyX)

type alertsExtra struct{ md *converter }

func (e *alertsExtra) name() string { return "alerts" }

func (e *alertsExtra) test(text string) bool { return strings.Contains(text, "<blockquote>") }

func (e *alertsExtra) run(text string) string {
	return string(alertsRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *alertsExtra) sub(m *pyMatch) string {
	typ := pyLowerString(m.groupByNameStr("type"))
	heading := fmt.Sprintf("<em>%s</em>", pyTitle(m.groupByNameStr("type")))
	contents := pyTrimSpace(m.groupByNameStr("contents"))
	if m.groupByNameStr("closing_tag") != "" {
		return fmt.Sprintf(`<div class="alert %s">`+"\n"+`%s`+"\n"+`%s`+"\n"+`</div>`, typ, heading, contents)
	}
	return fmt.Sprintf(`<div class="alert %s">`+"\n"+`%s`+"\n"+`<p>%s`+"\n"+`</div>`, typ, heading, contents)
}

// ---------------------------------------------------------------- breaks

type breaksExtra struct {
	md          *converter
	onBackslash bool
	onNewline   bool
}

func newBreaksExtra(md *converter, opts any) extra {
	e := &breaksExtra{md: md}
	m := extraOptsMap(opts)
	e.onBackslash = boolFromOpts(m, "on_backslash", false)
	e.onNewline = boolFromOpts(m, "on_newline", false)
	return e
}

func (e *breaksExtra) name() string { return "breaks" }

func (e *breaksExtra) test(text string) bool { return true }

func (e *breaksExtra) run(text string) string {
	var pattern string
	switch {
	case e.onBackslash && e.onNewline:
		pattern = ` *\\?`
	case e.onBackslash:
		pattern = `(?: *\\| {2,})`
	case e.onNewline:
		pattern = ` *`
	default:
		pattern = ` {2,}`
	}
	breakTag := fmt.Sprintf("<br%s\n", e.md.emptyElementSuffix)
	pattern += `\n(?!\<(?:\/?(ul|ol|li))\>)`
	return string(mustCompile(pattern).subStr([]rune(text), breakTag))
}

// ---------------------------------------------------------------- emojis

type emojisExtra struct{ md *converter }

func (e *emojisExtra) name() string { return "emojis" }

func (e *emojisExtra) test(text string) bool {
	return mustCompile(`:[\S]+:`).search([]rune(text), 0) != nil
}

func (e *emojisExtra) run(text string) string {
	// The original raises ImportError for the missing "emoji" package.
	raise(missingExtraError("emoji", "emojis"))
	return text
}

// ---------------------------------------------------------------- fenced code blocks

var fencedCodeBlockRe = mustCompileFlags(`
        (?:\n+|\A\n?|(?<=\n))
        (^[ \t]*`+"`"+`{3,})\s{0,99}?([\w+-]+)?\s{0,99}?\n
        (.*?)
        \1[ \t]*\n
        `, pyM|pyX|pyS)

type fencedCodeBlocksExtra struct {
	md        *converter
	isMermaid bool
}

func (e *fencedCodeBlocksExtra) name() string {
	if e.isMermaid {
		return "mermaid"
	}
	return "fenced-code-blocks"
}

func (e *fencedCodeBlocksExtra) test(text string) bool {
	if !strings.Contains(text, "```") {
		return false
	}
	if e.md.stage == stagePreprocess && e.md.safeMode == "" {
		// if safe mode is off then run before HASH_HTML and not worry about
		// the tags getting messed up
		return true
	}
	if e.md.stage == stageLinkDefs && e.md.safeMode != "" {
		// if safe mode is on then run after HASH_HTML is done
		return true
	}
	return e.md.stage == stageBlockGamut
}

func (e *fencedCodeBlocksExtra) tags(lexerName string) (string, string) {
	preClass := e.md.htmlClassStrFromTag("pre")
	if hasKey(e.md.extras, "highlightjs-lang") && lexerName != "" {
		codeClass := fmt.Sprintf(` class="%s language-%s"`, lexerName, lexerName)
		return fmt.Sprintf("<pre%s><code%s>", preClass, codeClass), "</code></pre>"
	}
	if e.isMermaid && lexerName == "mermaid" {
		return `<pre class="mermaid-pre"><div class="mermaid">`, "</div></pre>"
	}
	codeClass := e.md.htmlClassStrFromTag("code")
	return fmt.Sprintf("<pre%s><code%s>", preClass, codeClass), "</code></pre>"
}

func (e *fencedCodeBlocksExtra) run(text string) string {
	return string(fencedCodeBlockRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *fencedCodeBlocksExtra) sub(m *pyMatch) string {
	lexerName := m.groupStr(2)
	codeblock := m.groupStr(3)
	// drop one trailing newline (Python's codeblock[:-1] is a no-op for an
	// empty block)
	codeblock = pySliceEnd(codeblock, -1)

	// figure out what newlines were already surrounding the code block and
	// preserve them in the output
	leadingNewlines := string(m.text()[m.start:m.groupStart(1)])
	trailingNewlines := ""
	if tm := mustCompile(`\n*$`).match([]rune(m.subtext()), 0); tm != nil {
		trailingNewlines = tm.groupStr(0)
	}

	// A lexer means syntax highlighting, which needs the optional pygments
	// package; without it the original falls through to the plain code
	// block path (its _get_pygments_lexer returns None).

	// Fenced code blocks need to be outdented before encoding, and then reapplied
	leadingIndent := strings.Repeat(" ", len(m.groupStr(1))-len(pyLStripChars(m.groupStr(1), " \t")))
	if codeblock != "" {
		// only run the codeblock through the outdenter if not empty. Python
		// passes max_outdent=leading_indent, which is an explicit "" when the
		// fence is not indented.
		maxOutdent := leadingIndent
		if maxOutdent == "" {
			maxOutdent = outdentEmpty
		}
		_, codeblockOut := e.md.uniformOutdent(codeblock, "", maxOutdent)
		codeblock = codeblockOut
	}

	codeblock = e.md.encodeCode(codeblock)

	openTag, closeTag := e.tags(lexerName)

	return leadingNewlines + leadingIndent + openTag + codeblock +
		"\n" + leadingIndent + closeTag + trailingNewlines
}

// ---------------------------------------------------------------- latex

type latexExtra struct{ md *converter }

func (e *latexExtra) name() string { return "latex" }

func (e *latexExtra) test(text string) bool { return true }

func (e *latexExtra) run(text string) string {
	// The original raises ImportError for the missing "latex2mathml" package.
	raise(missingExtraError("latex2mathml", "latex"))
	return text
}

// ---------------------------------------------------------------- link patterns

var basicLinkRe = mustCompile(`!?\[.*?\]\(.*?\)`)

type linkPatternsExtra struct{ md *converter }

func (e *linkPatternsExtra) name() string { return "link-patterns" }

func (e *linkPatternsExtra) test(text string) bool { return true }

func (e *linkPatternsExtra) run(text string) string {
	linkFromHash := newOrderedStrMap()
	textRunes := []rune(text)
	for _, lp := range e.md.linkPatterns {
		type replacement struct {
			start, end int
			href       string
		}
		var replacements []replacement
		for _, m := range lp.re.findAll(textRunes, 0) {
			overlap := false
			for _, kv := range linkFromHash.items() {
				if matchOverlapsSubstr(textRunes, m, kv[0]) {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			href := lp.repl(m)
			replacements = append(replacements, replacement{m.start, m.end, href})
		}
		for i := len(replacements) - 1; i >= 0; i-- {
			r := replacements[i]
			start, end, href := r.start, r.end, r.href

			// Do not match against links inside brackets.
			if subRunesAt(textRunes, start-1, 1) == "[" && subRunesAt(textRunes, end, 1) == "]" {
				continue
			}

			// Do not match against links in the standard markdown syntax.
			if subRunesAt(textRunes, start-2, 2) == "](" || subRunesAt(textRunes, end, 2) == `")` {
				continue
			}

			// Do not match against links which are escaped.
			if subRunesAt(textRunes, start-3, 3) == `"""` && subRunesAt(textRunes, end, 3) == `"""` {
				newText := append([]rune(nil), textRunes[:start-3]...)
				newText = append(newText, textRunes[start:end]...)
				newText = append(newText, textRunes[end+3:]...)
				textRunes = newText
				continue
			}

			// search the text for anything that looks like a link
			isInsideLink := false
		outer:
			for _, linkRe := range []*pyRegexp{autoLinkRe, basicLinkRe} {
				for _, lm := range linkRe.findAll(textRunes, 0) {
					for _, rg := range lm.spans() {
						if rg[0] <= start && end <= rg[1] {
							// if the link pattern start and end pos is within the
							// bounds of something that looks like a link, then don't
							// process it
							isInsideLink = true
							break outer
						}
					}
				}
			}
			if isInsideLink {
				continue
			}

			escapedHref := href
			escapedHref = strings.ReplaceAll(escapedHref, `"`, "&quot;") // b/c of attr quote
			// To avoid markdown <em> and <strong>:
			escapedHref = strings.ReplaceAll(escapedHref, "*", e.md.escapeTable.getMust("*"))
			escapedHref = strings.ReplaceAll(escapedHref, "_", e.md.escapeTable.getMust("_"))
			link := fmt.Sprintf(`<a href="%s">%s</a>`, escapedHref, string(textRunes[start:end]))
			hash := e.md.hashSpan(link, linkFromHash)
			newText := append([]rune(nil), textRunes[:start]...)
			newText = append(newText, []rune(hash)...)
			newText = append(newText, textRunes[end:]...)
			textRunes = newText
		}
	}
	for _, kv := range linkFromHash.items() {
		textRunes = []rune(strings.ReplaceAll(string(textRunes), kv[0], kv[1]))
	}
	return string(textRunes)
}

// subRunesAt returns the substring of s starting at start with length n,
// handling out-of-range indices like Python slicing.
func subRunesAt(s []rune, start, n int) string {
	if start < 0 || start >= len(s) {
		return ""
	}
	end := start + n
	if end > len(s) {
		end = len(s)
	}
	return string(s[start:end])
}

// matchOverlapsSubstr mirrors Markdown._match_overlaps_substr: whether the
// match overlaps an occurrence of substr in text.
func matchOverlapsSubstr(text []rune, m *pyMatch, substr string) bool {
	sr := []rune(substr)
	for i := 0; i+len(sr) <= len(text); i++ {
		match := true
		for j, c := range sr {
			if text[i+j] != c {
				match = false
				break
			}
		}
		if match {
			if !(m.end <= i || m.start >= i+len(sr)) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------- markdown-in-html

type markdownInHTMLExtra struct{ md *converter }

func (e *markdownInHTMLExtra) name() string { return "markdown-in-html" }

func (e *markdownInHTMLExtra) test(text string) bool { return true }

func (e *markdownInHTMLExtra) run(text string) string {
	callback := func(block string) string {
		indent, blockOut := e.md.uniformOutdent(block, "", "")
		blockOut = e.md.hashHTMLBlockSubStr(blockOut, false, false)
		return e.md.uniformIndent(blockOut, indent, true, false)
	}
	return e.md.strictTagBlockSub(text, blockTagsA, callback, true)
}

// ---------------------------------------------------------------- markdown-file-links

type markdownFileLinksExtra struct {
	md       *converter
	linkDefs bool
}

func newMarkdownFileLinksExtra(md *converter, opts any) extra {
	e := &markdownFileLinksExtra{md: md, linkDefs: true}
	if m, ok := asMap(opts); ok {
		if v, ok := m["link_defs"]; ok {
			if b, ok := v.(bool); ok {
				e.linkDefs = b
			}
		}
	}
	return e
}

func (e *markdownFileLinksExtra) name() string { return "markdown-file-links" }

func (e *markdownFileLinksExtra) test(text string) bool {
	return (strings.Contains(text, "(") || strings.Contains(text, "[")) && strings.Contains(text, ".md")
}

func (e *markdownFileLinksExtra) run(text string) string {
	if float64(stageLinks) > e.md.order && e.md.order > float64(stageLinkDefs) && e.linkDefs {
		// running just after link defs have been stripped
		for _, kv := range e.md.urls.items() {
			if strings.HasSuffix(kv[1], ".md") {
				e.md.urls.set(kv[0], strings.TrimSuffix(kv[1], ".md")+".html")
			}
		}
	}
	lp := newLinkProcessor(e.md, linkOpts{tags: []string{"a"}, ref: false, inline: true})
	lp.inlineAnchorHook = func(text []rune, linkText string, startIdx int) ([]rune, string, string, bool, int, bool) {
		newText, url, title, titleSet, endIdx, ok := lp.parseInlineAnchorOrImage(text, linkText, startIdx)
		if !ok || url == "" || !strings.HasSuffix(url, ".md") {
			// return not-markup for invalid markup, or links that don't end with
			// '.md' so that we don't touch them, and other extras can process them
			// freely
			return nil, "", "", false, 0, false
		}
		return newText, strings.TrimSuffix(url, ".md") + ".html", title, titleSet, endIdx, true
	}
	return lp.run(text)
}

// ---------------------------------------------------------------- middle word em

type middleWordEmExtra struct {
	md        *converter
	allowed   bool
	re        *pyRegexp
	hashTable *orderedStrMap
}

func newMiddleWordEmExtra(md *converter, opts any) extra {
	e := &middleWordEmExtra{md: md, allowed: true}
	// Python turns a bool into {'allowed': bool}, treats falsy options as
	// an empty dict and reads 'allowed' (defaulting to true) from anything
	// else; a truthy non-dict fails that read.
	switch o := opts.(type) {
	case bool:
		e.allowed = o
	case map[string]any:
		if v, ok := o["allowed"]; ok {
			if b, ok := v.(bool); ok {
				e.allowed = b
			}
		}
	default:
		if truthy(opts) {
			raise(fmt.Errorf("'%s' object has no attribute 'setdefault'", pythonTypeName(opts)))
		}
	}

	escapedHashes := make([]string, 0, len(md.escapeTable.keys))
	for _, k := range md.escapeTable.keys {
		escapedHashes = append(escapedHashes, pyQuoteLiteral(md.escapeTable.m[k]))
	}
	pat := fmt.Sprintf(`
            (?<!^)
            (?<![*_\W])
            (?<!%s)
            ([*_])
            (?=\S)
            (?!
                [*_]|$|\W
                |%s
            )
            `, strings.Join(escapedHashes, "|"), strings.Join(escapedHashes, "|"))
	e.re = mustCompileFlags(pat, pyX|pyM)

	e.hashTable = newOrderedStrMap()
	e.hashTable.set("_", hashText("middle-word-em_"))
	e.hashTable.set("*", hashText("middle-word-em*"))
	return e
}

func (e *middleWordEmExtra) name() string { return "middle-word-em" }

func (e *middleWordEmExtra) test(text string) bool {
	return strings.Count(text, "*") > 1 || strings.Count(text, "_") > 1 ||
		(e.hashTable != nil && md5TokenLowerRe.search([]rune(text), 0) != nil)
}

func (e *middleWordEmExtra) run(text string) string {
	if e.allowed {
		// if middle word em is allowed, do nothing. This extra's only use is
		// to prevent them
		return text
	}

	// hash all em chars in the middle of words to prevent em_re from picking
	// up on them
	if e.md.order < float64(e.md.stage) {
		text = string(e.re.sub([]rune(text), func(m *pyMatch) []rune {
			return []rune(e.hashTable.getMust(m.groupStr(1)))
		}))
	}

	// put all the em chars back
	if e.md.order > float64(e.md.stage) {
		text = strings.ReplaceAll(text, e.hashTable.getMust("_"), "_")
		text = strings.ReplaceAll(text, e.hashTable.getMust("*"), "*")
	}
	return text
}
