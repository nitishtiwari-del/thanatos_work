package markdown2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// ---- admonitions ----

var admonitionsRe = pyre.MustCompile(`
        ^(\ *)\.\.\ (admonition|attention|caution|danger|error|hint|important|note|tip|warning)::\ *
        (.*)?
        ((?:\s*\n\1\ {3,}.*)+?)
        (?=\s*(?:\Z|\n{4,}|\n\1?\ {0,2}\S))
        `, pyre.IgnoreCase|pyre.MultiLine|pyre.Verbose)

type admonitionsExtra struct{ extrasCommon }

func (e *admonitionsExtra) test(text string) bool {
	return admonitionsRe.Search(text, 0, -1) != nil
}

func (e *admonitionsExtra) run(text string) (string, error) {
	return admonitionsRe.SubFunc(text, e.sub), nil
}

func (e *admonitionsExtra) sub(m *pyre.Match) string {
	c := e.md
	leadIndent, admonitionName, title, body := m.Group(1), m.Group(2), m.Group(3), m.Group(4)
	admonitionType := "<strong>" + admonitionName + "</strong>"
	var admonitionClass string
	if pyLower(admonitionName) == "admonition" {
		admonitionClass = "admonition"
	} else {
		admonitionClass = "admonition " + pyLower(admonitionName)
	}
	if title != "" {
		title = "<em>" + title + "</em>"
	}
	_, outdented := uniformOutdent(body, nil, nil)
	processed, err := c.runBlockGamut("\n" + outdented + "\n")
	if err != nil {
		return m.Text()
	}
	body = processed
	inner := c.uniformIndent(admonitionType+"\n"+title+"\n\n"+body+"\n", c.tab, false)
	admonition := "<aside class=\"" + admonitionClass + "\">\n" + inner + "</aside>"
	return c.uniformIndent(admonition, leadIndent, false)
}

// ---- alerts ----

var alertRe = pyre.MustCompile(`
        <blockquote>\s*
        <p>
        \[!(?P<type>NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]
        (?P<closing_tag></p>[ \t]*\n?)?
        (?P<contents>[\s\S]+?)
        </blockquote>
    `, pyre.Verbose)

type alertsExtra struct{ extrasCommon }

func (e *alertsExtra) test(text string) bool {
	return strings.Contains(text, "<blockquote>")
}

func (e *alertsExtra) run(text string) (string, error) {
	return alertRe.SubFunc(text, e.sub), nil
}

func (e *alertsExtra) sub(m *pyre.Match) string {
	typ, _ := m.NamedGroup("type")
	class := strings.ToLower(typ)
	heading := "<em>" + titleCase(typ) + "</em>"
	contents, _ := m.NamedGroup("contents")
	contents = pyStrip(contents)
	closingTag, _ := m.NamedGroup("closing_tag")
	if closingTag != "" {
		return fmt.Sprintf(`<div class="alert %s">`+"\n%s\n%s\n</div>", class, heading, contents)
	}
	return fmt.Sprintf(`<div class="alert %s">`+"\n%s\n<p>%s\n</div>", class, heading, contents)
}

// titleCase mirrors str.title for the ASCII words used in alert types.
func titleCase(s string) string {
	var b strings.Builder
	prevLetter := false
	for _, r := range s {
		if isWordRune(r) {
			if !prevLetter {
				b.WriteString(strings.ToUpper(string(r)))
			} else {
				b.WriteString(strings.ToLower(string(r)))
			}
			prevLetter = true
		} else {
			b.WriteRune(r)
			prevLetter = false
		}
	}
	return b.String()
}

func isWordRune(r rune) bool {
	return r == '_' || isPyAlnum(r)
}

// ---- breaks ----

type breaksExtra struct{ extrasCommon }

func (e *breaksExtra) run(text string) (string, error) {
	if _, err := e.dictOptions(); err != nil {
		return "", err
	}
	onBackslash := e.optBool("on_backslash", false)
	onNewline := e.optBool("on_newline", false)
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
	pat, err := pyre.Compile(pattern+`\n(?!\<(?:\/?(ul|ol|li))\>)`, 0)
	if err != nil {
		return "", err
	}
	return pat.Sub(text, breakTag)
}

// ---- code-friendly ----

type codeFriendlyExtra struct {
	extrasCommon
	hashTable *orderedMap
	proc      *gfmItalicAndBoldProcessor
}

func (e *codeFriendlyExtra) run(text string) (string, error) {
	if e.md.order < float64(StageItalicAndBold) {
		e.proc.hashTable = e.hashTable
		return e.proc.run(text)
	}
	origText := ""
	for origText != text {
		origText = text
		for _, item := range e.hashTable.Items() {
			text = strings.ReplaceAll(text, item.Key, item.Val)
		}
	}
	return text, nil
}

func (e *codeFriendlyExtra) test(text string) bool {
	if e.md.order < float64(StageItalicAndBold) {
		return strings.Contains(text, "*") || strings.Contains(text, "_")
	}
	return e.hashTable.Len() > 0 && md5LowerRe.Search(text, 0, -1) != nil
}

var md5LowerRe = pyre.MustCompile(`md5-[0-9a-z]{32}`, 0)

// hashTextCF mirrors CodeFriendly._hash_text.
func (e *codeFriendlyExtra) hashTextCF(text string) string {
	// perf: avoid calling _hash_text if we can
	for _, item := range e.hashTable.Items() {
		if item.Val == text {
			return item.Key
		}
	}
	hashed := hashText(e.name() + text)
	e.hashTable.Set(hashed, text)
	return hashed
}

// processSpan mirrors CodeFriendly.process_span.
func (e *codeFriendlyExtra) processSpan(open, close, middle *pyre.Match,
	openSyntax, closeSyntax string) ([]string, int) {
	text := pySubstr(open.String(), open.Start(), close.End())
	if openSyntax == "" {
		openSyntax = open.Group(1)
	}
	if closeSyntax == "" {
		closeSyntax = close.Group(1)
	}

	if strings.Contains(openSyntax, "_") {
		// if using _this_ syntax, hash it to avoid processing
		hashed := underscoreRunRe.SubFunc(text, func(m *pyre.Match) string {
			return e.hashTextCF(m.Group(0))
		})
		return []string{hashed}, -1
	} else if strings.Contains(text, "_") {
		// if the text within the bold/em markers contains '_' then hash those
		// chars to protect them from em_re
		body := pySubstr(text, len(openSyntax), len(text)-len(closeSyntax))
		body = strings.ReplaceAll(body, "__", e.hashTextCF("__"))
		body = strings.ReplaceAll(body, "_", e.hashTextCF("_"))
		return []string{openSyntax, body, closeSyntax}, -1
	}
	return e.proc.processSpan(open, close, middle, openSyntax, closeSyntax)
}

var underscoreRunRe = pyre.MustCompile(`_+`, 0)

// ---- emojis ----

type emojisExtra struct{ extrasCommon }

func (e *emojisExtra) run(text string) (string, error) {
	return "", errors.New(`the "emoji" extra requires the "emoji" package to be installed`)
}

func (e *emojisExtra) test(text string) bool {
	return emojiSearchRe.Search(text, 0, -1) != nil
}

var emojiSearchRe = pyre.MustCompile(`:[\S]+:`, 0)

// ---- fenced-code-blocks ----

var fencedCodeBlockRe = pyre.MustCompile(`
        (?:\n+|\A\n?|(?<=\n))
        (^[ \t]*`+"`"+`{3,})\s{0,99}?([\w+-]+)?\s{0,99}?\n  # $1 = opening fence (captured for back-referencing), $2 = optional lang
        (.*?)                             # $3 = code block content
        \1[ \t]*\n                      # closing fence
        `, pyre.MultiLine|pyre.Verbose|pyre.DotAll)

type fencedCodeBlocksExtra struct {
	extrasCommon
	// tagsHook lets a subclass replace tags, as the original's Mermaid does.
	tagsHook func(lexerName string) (string, string)
}

func (e *fencedCodeBlocksExtra) test(text string) bool {
	if !strings.Contains(text, "```") {
		return false
	}
	if e.md.stage == StagePreprocess && e.md.safeMode == "" {
		return true
	}
	if e.md.stage == StageLinkDefs && e.md.safeMode != "" {
		return true
	}
	return e.md.stage == StageBlockGamut
}

func (e *fencedCodeBlocksExtra) run(text string) (string, error) {
	return fencedCodeBlockRe.SubFunc(text, e.sub), nil
}

// tags mirrors FencedCodeBlocks.tags.
func (e *fencedCodeBlocksExtra) tags(lexerName string) (string, string) {
	c := e.md
	preClass := c.htmlClassStrFromTag("pre")
	var codeClass string
	if c.extras.Has("highlightjs-lang") && lexerName != "" {
		codeClass = fmt.Sprintf(` class="%s language-%s"`, lexerName, lexerName)
	} else {
		codeClass = c.htmlClassStrFromTag("code")
	}
	return "<pre" + preClass + "><code" + codeClass + ">", "</code></pre>"
}

func (e *fencedCodeBlocksExtra) sub(m *pyre.Match) string {
	c := e.md
	lexerName := m.Group(2)
	codeblock := m.Group(3)
	if codeblock != "" {
		codeblock = codeblock[:len(codeblock)-1] // drop one trailing newline
	}

	leadingNewlines := pySubstr(m.String(), m.Start(), m.StartOf(1))
	trailingNewlines := searchText(trailingNewlinesRe, m.Text())

	leadingIndent := strings.Repeat(" ", len(m.Group(1))-len(strings.TrimLeft(m.Group(1), " \t")))
	if codeblock != "" {
		// only run the codeblock through the outdenter if not empty
		_, outdented := uniformOutdent(codeblock, nil, &leadingIndent)
		codeblock = outdented
	}
	codeblock = c.encodeCode(codeblock)

	tagsFn := e.tags
	if e.tagsHook != nil {
		tagsFn = e.tagsHook
	}
	openTag, closeTag := tagsFn(lexerName)
	return leadingNewlines + leadingIndent + openTag + codeblock +
		"\n" + leadingIndent + closeTag + trailingNewlines
}

var trailingNewlinesRe = pyre.MustCompile(`\n*$`, 0)

// ---- mermaid ----

type mermaidExtra struct{ fencedCodeBlocksExtra }

func (e *mermaidExtra) tags(lexerName string) (string, string) {
	if lexerName == "mermaid" {
		return `<pre class="mermaid-pre"><div class="mermaid">`, `</div></pre>`
	}
	return e.fencedCodeBlocksExtra.tags(lexerName)
}

// ---- latex ----

type latexExtra struct{ extrasCommon }

func (e *latexExtra) run(text string) (string, error) {
	return "", errors.New(`The "latex" extra requires the "latex2mathml" package to be installed`)
}

func (e *latexExtra) test(text string) bool { return true }

// ---- wavedrom ----

type wavedromExtra struct{ extrasCommon }

func (e *wavedromExtra) test(text string) bool {
	match := fencedCodeBlockRe.Search(text, 0, -1)
	return match == nil || match.Group(2) == "wavedrom"
}

func (e *wavedromExtra) run(text string) (string, error) {
	// The original embeds an SVG when the wavedrom package is available; it
	// is not, so the block is wrapped in a WaveDrom script tag.
	return fencedCodeBlockRe.SubFunc(text, e.sub), nil
}

func (e *wavedromExtra) sub(m *pyre.Match) string {
	c := e.md
	leadIndent, waves := uniformOutdent(m.Group(3), nil, nil)
	openTag, closeTag := "<script type=\"WaveDrom\">\n", "</script>"
	// hash SVG to prevent <> chars being messed up
	hashed := hashText(waves)
	c.escapeTable.Set(waves, hashed)
	return c.uniformIndent("\n"+openTag+hashed+closeTag+"\n", leadIndent, true)
}

func (e *breaksExtra) test(text string) bool { return true }
