package markdown2

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

var (
	wsOnlyLineRe         = pyre.MustCompile(`^[ \t]+$`, pyre.MultiLine)
	emacsOnelinerVarsPat = pyre.MustCompile(
		`((?:<!--)?\s*-\*-)\s*(?:(\S[^\r\n]*?)([\r\n]\s*)?)?(-\*-\s*(?:-->)?)`, 0)
)

// Convert mirrors Markdown.convert.
func (c *Converter) Convert(text string) (*Result, error) {
	if err := c.reset(); err != nil {
		return nil, err
	}

	if c.useFileVars {
		text = emacsOnelinerVarsPat.SubFunc(text, c.emacsVarsOnelinerSub)
		emacsVars := c.getEmacsVars(text)
		if md, ok := emacsVars["markdown-extras"]; ok {
			for _, e := range splitExtrasArg(md) {
				if i := strings.Index(e, "="); i >= 0 {
					ename, earg := e[:i], e[i+1:]
					if n, ok := pyInt(earg); ok {
						c.extras.Set(ename, n)
					} else {
						c.extras.Set(ename, earg)
					}
				} else {
					c.extras.Set(e, nil)
				}
			}
		}
		if err := c.setupExtras(); err != nil {
			return nil, err
		}
	}

	// Standardize line endings.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text += "\n\n"
	text = c.detab(text)
	text = pyreSubAll(wsOnlyLineRe, text, "")

	if c.extras.Has("metadata") {
		var err error
		text, err = c.extractMetadata(text)
		if err != nil {
			return nil, err
		}
	}

	text, err := c.runAroundStage(StagePreprocess, text, func(string) (string, error) {
		return text, nil
	})
	if err != nil {
		return nil, err
	}

	if c.safeMode != "" {
		text, err = c.hashHTMLSpans(text)
		if err != nil {
			return nil, err
		}
		if c.pendingErr != nil {
			return nil, c.pendingErr
		}
	}

	text, err = c.hashHTMLBlocks(text, true)
	if err != nil {
		return nil, err
	}
	if c.pendingErr != nil {
		return nil, c.pendingErr
	}

	if c.extras.Has("footnotes") {
		text, err = c.stripFootnoteDefinitions(text)
		if err != nil {
			return nil, err
		}
	}
	text, err = c.stripLinkDefinitions(text)
	if err != nil {
		return nil, err
	}

	text, err = c.runBlockGamut(text)
	if err != nil {
		return nil, err
	}

	if c.extras.Has("footnotes") {
		text, err = c.doFootnoteMarker(text)
		if err != nil {
			return nil, err
		}
		text, err = c.addFootnotes(text)
		if err != nil {
			return nil, err
		}
	}

	text, err = c.runAroundStage(StagePostprocess, text, func(s string) (string, error) {
		return s, nil
	})
	if err != nil {
		return nil, err
	}

	text = c.unescapeSpecialChars(text)

	text = c.unhashHTMLSpans(text)
	if c.safeMode != "" {
		text = strings.ReplaceAll(text, htmlRemovedText, htmlRemovedTextCompat)
	}

	text = c.applyNoFollowBlankLinks(text)

	if c.extras.Has("toc") && len(c.toc) > 0 {
		if c.extras.Get("header-ids") != nil {
			if opts, ok := c.extras.Get("header-ids").(map[string]any); ok && argToBool(opts["mixed"]) {
				c.sortTOCByText(text)
			}
		}
		s := calculateTOCHTML(c.toc)
		c.tocHTML = &s
		if c.cli || dictBool(c.extras.Get("toc"), "prepend") {
			text = s + "\n" + text
		}
	}

	text += "\n"

	if c.pendingErr != nil {
		return nil, c.pendingErr
	}

	rv := &Result{HTML: text}
	if c.extras.Has("toc") && len(c.toc) > 0 {
		toc := c.tocHTML
		rv.TOCHTML = toc
	}
	if c.extras.Has("metadata") {
		rv.Metadata = c.metadataMap()
	}
	return rv, nil
}

func dictBool(v any, key string) bool {
	if m, ok := v.(map[string]any); ok {
		b, _ := m[key]
		return argToBool(b)
	}
	return false
}

// dictBoolDefault looks up key in the dict, defaulting to true like the
// original's options.get(key, True).
func dictBoolDefault(v any, key string) bool {
	if m, ok := v.(map[string]any); ok {
		if b, ok := m[key]; ok {
			return argToBool(b)
		}
	}
	return true
}

// applyNoFollowBlankLinks applies the target-blank-links and nofollow extras
// to the final output.
func (c *Converter) applyNoFollowBlankLinks(text string) string {
	doTarget := c.extras.Has("target-blank-links")
	doNofollow := c.extras.Has("nofollow")
	switch {
	case doTarget && doNofollow:
		return c.aNofollowOrBlankLinksSub(text, `<\1 rel="nofollow noopener" target="_blank"\2`)
	case doTarget:
		return c.aNofollowOrBlankLinksSub(text, `<\1 rel="noopener" target="_blank"\2`)
	case doNofollow:
		return c.aNofollowOrBlankLinksSub(text, `<\1 rel="nofollow"\2`)
	}
	return text
}

func (c *Converter) aNofollowOrBlankLinksSub(text, repl string) string {
	out, err := aNofollowOrBlankLinksRe.Sub(text, repl)
	if err != nil {
		return text
	}
	return out
}

func (c *Converter) reset() error {
	c.urls = newOrderedMap()
	c.titles = newOrderedMap()
	c.htmlBlocks = newOrderedMap()
	c.strictMarkupCache = map[string]*pyre.Regexp{}
	c.htmlSpans = newOrderedMap()
	c.listLevel = 0
	c.toc = nil
	c.pendingErr = nil
	c.extras = c.instanceExtras.Copy()
	return c.setupExtras()
}

// setupExtras mirrors _setup_extras.
func (c *Converter) setupExtras() error {
	if err := c.setupTOC(); err != nil {
		return err
	}
	c.normalizeHeaderIDs()
	if c.extras.Has("footnotes") {
		c.footnotes = newOrderedMap()
		c.footnoteIDs = nil
		c.footnoteNums = make(map[string]int)
		c.footnoteMarker = hashText("<<footnote>>")
	}
	if c.extras.Has("header-ids") {
		resetCount := false
		if m, ok := c.extras.Get("header-ids").(map[string]any); ok {
			resetCount = argToBool(m["reset-count"])
		}
		if c.countFromHeaderID == nil || resetCount {
			c.countFromHeaderID = make(map[string]int)
		}
		if c.headerIDsSeen == nil || resetCount {
			c.headerIDsSeen = make(map[string]bool)
		}
	}
	if c.extras.Has("metadata") {
		c.metadata = newOrderedAnyMap()
	}
	c.extraClasses = make(map[string]extra)
	for _, name := range extraRegistry.Names() {
		if !c.extras.Has(name) {
			continue
		}
		arg := c.extras.Get(name)
		if arg == nil {
			arg = map[string]any{}
		}
		e, err := newExtraInstance(name, c, arg)
		if err != nil {
			return err
		}
		c.extraClasses[name] = e
	}
	return nil
}

func (c *Converter) setupTOC() error {
	if !c.extras.Has("toc") {
		return nil
	}
	if !c.extras.Has("header-ids") {
		c.extras.Set("header-ids", nil)
	}
	if c.extras.Get("toc") == nil {
		c.tocDepth = 6
	} else if _, ok := c.extras.Get("toc").(map[string]any); !ok {
		// The original dereferences the toc option as a dict here and
		// raises an AttributeError for anything else.
		return fmt.Errorf("toc extra: invalid options %#v (must be a dict)", c.extras.Get("toc"))
	} else {
		c.tocDepth = argToInt(dictGet(c.extras.Get("toc"), "depth"), 6)
	}
	return nil
}

func dictGet(v any, key string) any {
	if m, ok := v.(map[string]any); ok {
		return m[key]
	}
	return nil
}

func (c *Converter) normalizeHeaderIDs() {
	if !c.extras.Has("header-ids") {
		return
	}
	if _, ok := c.extras.Get("header-ids").(map[string]any); !ok {
		c.extras.Set("header-ids", map[string]any{
			"mixed":       false,
			"prefix":      c.extras.Get("header-ids"),
			"reset-count": true,
		})
	}
}

func (c *Converter) setupLinkPatterns() error {
	if len(c.linkPatterns) == 0 {
		return nil
	}
	c.compiledPatterns = nil
	for _, lp := range c.linkPatterns {
		pat, flags, err := parseLinkPattern(lp.Pattern)
		if err != nil {
			return err
		}
		re, err := pyre.Compile(pat, flags)
		if err != nil {
			return newMarkdownError("Cannot compile pattern %s: %s", lp.Pattern, err.Error())
		}
		c.compiledPatterns = append(c.compiledPatterns, re)
	}
	return nil
}

// parseLinkPattern splits a "/regex/flags" pattern into the pattern and flags.
func parseLinkPattern(p string) (string, pyre.Flags, error) {
	s := p
	if strings.HasPrefix(s, "/") {
		if len(s) < 2 {
			return "", 0, newMarkdownError("Missing end of regex pattern: %s", p)
		}
		body, rest, ok := strings.Cut(s[1:], "/")
		if !ok {
			return "", 0, newMarkdownError("Missing end of regex pattern: %s", p)
		}
		var flags pyre.Flags
		for _, ch := range rest {
			switch ch {
			case 'i':
				flags |= pyre.IgnoreCase
			case 'm':
				flags |= pyre.MultiLine
			case 's':
				flags |= pyre.DotAll
			case 'x':
				flags |= pyre.Verbose
			case 'a':
				flags |= pyre.ASCII
			default:
				return "", 0, newMarkdownError("Unknown flag: %s", string(ch))
			}
		}
		return body, flags, nil
	}
	return regexp.QuoteMeta(p), 0, nil
}

// splitExtrasArg splits a markdown-extras file variable value.
func splitExtrasArg(s string) []string {
	var out []string
	cur := strings.Builder{}
	for _, r := range s {
		if r == ' ' || r == ',' {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func pyreSubAll(re *pyre.Regexp, text, repl string) string {
	out, err := re.Sub(text, repl)
	if err != nil {
		return text
	}
	return out
}

// calculateTOCHTML mirrors markdown2.calculate_toc_html.
func calculateTOCHTML(toc []tocEntry) string {
	var lines []string
	hStack := []int{0}
	indent := func() string { return strings.Repeat("  ", len(hStack)-1) }
	for _, e := range toc {
		if e.level > hStack[len(hStack)-1] {
			lines = append(lines, indent()+"<ul>")
			hStack = append(hStack, e.level)
		} else if e.level == hStack[len(hStack)-1] {
			lines[len(lines)-1] += "</li>"
		} else {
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
