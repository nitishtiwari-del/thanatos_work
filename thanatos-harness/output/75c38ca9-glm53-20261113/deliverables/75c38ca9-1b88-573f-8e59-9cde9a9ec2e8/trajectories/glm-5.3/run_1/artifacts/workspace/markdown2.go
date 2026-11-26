// Package markdown2 is a Go port of python-markdown2: a fast and complete
// implementation of Markdown, including the same set of extras and the same
// behaviour as the original Python library.
package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// Options mirrors the keyword arguments of the original Markdown class.
type Options struct {
	HTML4Tags            bool
	TabWidth             int    // 0 means the default, 4
	SafeMode             string // "" for none, else "replace" or "escape"
	Extras               map[string]any
	LinkPatterns         []LinkPattern
	FootnoteTitle        string
	FootnoteReturnSymbol string
	UseFileVars          bool
	CLI                  bool
}

// LinkPattern is one entry of a link-patterns file: a "/regex/flags" encoded
// pattern (or a literal) together with its href template.
type LinkPattern struct {
	Pattern string
	Href    string

	// expand optionally computes the href from the match instead of
	// expanding Href; the Python library also accepts callables here.
	expand func(*pyre.Match) string
}

// Result is the return value of a conversion, mirroring the str subclass the
// original attaches toc_html and metadata to.
type Result struct {
	HTML     string
	TOCHTML  *string        // toc_html; nil where Python's is None
	Metadata map[string]any // metadata; nil where Python has none
}

// MarkdownError mirrors the original exception of the same name. Error()
// returns the exception's message.
type MarkdownError struct {
	Msg string
}

func (e *MarkdownError) Error() string { return e.Msg }

func newMarkdownError(format string, args ...any) *MarkdownError {
	return &MarkdownError{Msg: fmt.Sprintf(format, args...)}
}

// Version mirrors the original's __version__.
const Version = "2.5.6"

// VersionInfo mirrors the original's __version_info__.
var VersionInfo = []int{2, 5, 6}

const defaultTabWidth = 4

// Stage mirrors the conversion stages of the original; extras hook into them.
type Stage int

const (
	StagePreprocess Stage = iota + 1
	StageHashHTML
	StageLinkDefs
	StageBlockGamut
	StageHeaders
	StageLists
	StageCodeBlocks
	StageBlockQuotes
	StageParagraphs
	StageSpanGamut
	StageCodeSpans
	StageEscapeSpecial
	StageLinks
	StageItalicAndBold
	StagePostprocess
	StageUnhashHTML
)

// orderRef is either a stage or another extra's name in an extra's order.
type orderRef struct {
	stage    Stage
	extraRef string
	isStage  bool
}

func stageRef(s Stage) orderRef { return orderRef{stage: s, isStage: true} }

func extraRef(name string) orderRef { return orderRef{extraRef: name} }

var extraRegistry = &registry{
	execOrder: make(map[Stage]*[2][]string),
}

// registry mirrors the original's Extra._registry and Extra._exec_order.
type registry struct {
	execOrder map[Stage]*[2][]string
}

func insertAt(s []string, i int, v string) []string {
	s = append(s, "")
	copy(s[i+1:], s[i:])
	s[i] = v
	return s
}

// runAroundStage applies the extras hooked around a stage.
func (c *Converter) runAroundStage(stage Stage, text string, stageFn func(string) (string, error)) (string, error) {
	c.stage = stage
	c.order = float64(stage) - 0.5
	pair := extraRegistry.execOrder[stage]
	if pair != nil {
		for _, name := range pair[0] {
			if !c.extras.Has(name) {
				continue
			}
			e := c.extraClasses[name]
			if e.test(text) {
				var err error
				text, err = e.run(text)
				if err != nil {
					return "", err
				}
			}
		}
	}
	c.order = float64(stage)
	var err error
	text, err = stageFn(text)
	if err != nil {
		return "", err
	}
	c.order = float64(stage) + 0.5
	if pair != nil {
		for _, name := range pair[1] {
			if !c.extras.Has(name) {
				continue
			}
			e := c.extraClasses[name]
			if e.test(text) {
				var err error
				text, err = e.run(text)
				if err != nil {
					return "", err
				}
			}
		}
	}
	return text, nil
}

// extrasSet is an insertion-ordered mapping of extra name to its argument.
type extrasSet struct {
	keys []string
	vals map[string]any
}

func newExtrasSet() *extrasSet {
	return &extrasSet{vals: make(map[string]any)}
}

func (e *extrasSet) Has(k string) bool {
	_, ok := e.vals[k]
	return ok
}

func (e *extrasSet) Get(k string) any { return e.vals[k] }

func (e *extrasSet) Set(k string, v any) {
	if _, ok := e.vals[k]; !ok {
		e.keys = append(e.keys, k)
	}
	e.vals[k] = v
}

func (e *extrasSet) Keys() []string { return e.keys }

func (e *extrasSet) Copy() *extrasSet {
	out := newExtrasSet()
	for _, k := range e.keys {
		out.Set(k, e.vals[k])
	}
	return out
}

// dictArg returns the value for a key inside an extra's dict argument, when
// the argument is a map (Python dict).
func dictArg(arg any, key string) (any, bool) {
	if m, ok := arg.(map[string]any); ok {
		v, ok2 := m[key]
		return v, ok2
	}
	return nil, false
}

func argToBool(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	}
	return true
}

func argToInt(v any, def int) int {
	switch x := v.(type) {
	case nil:
		return def
	case float64:
		return int(x)
	case int:
		return x
	case string:
		if n, ok := pyInt(x); ok {
			return n
		}
	}
	return def
}

func argToString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	}
	return anyToString(v)
}

// New mirrors markdown2.Markdown(...): it validates the options and returns a
// converter that keeps state (footnote numbers, header id counters, ...)
// between conversions.
func New(opts Options) (*Converter, error) {
	c := &Converter{}
	if opts.HTML4Tags {
		c.emptyElementSuffix = ">"
	} else {
		c.emptyElementSuffix = " />"
	}
	c.tabWidth = opts.TabWidth
	if c.tabWidth == 0 {
		c.tabWidth = defaultTabWidth
	}
	c.tab = strings.Repeat(" ", c.tabWidth)
	c.safeMode = opts.SafeMode
	c.footnoteTitle = opts.FootnoteTitle
	c.footnoteReturnSymbol = opts.FootnoteReturnSymbol
	c.useFileVars = opts.UseFileVars
	c.cli = opts.CLI
	c.linkPatterns = opts.LinkPatterns

	extras := newExtrasSet()
	for k, v := range opts.Extras {
		extras.Set(k, v)
	}
	c.extras = extras

	if err := c.setupTOC(); err != nil {
		return nil, err
	}
	c.normalizeHeaderIDs()

	if c.extras.Has("break-on-newline") {
		// `break-on-newline` is an alias for the breaks extra's `on_newline`
		// option.
		breaks := map[string]any{}
		if m, ok := c.extras.Get("breaks").(map[string]any); ok {
			for k, v := range m {
				breaks[k] = v
			}
		}
		breaks["on_newline"] = true
		c.extras.Set("breaks", breaks)
	}

	if c.extras.Has("link-patterns") {
		// allow link patterns via extras dict without kwarg explicitly set
		if len(c.linkPatterns) == 0 {
			if v, ok := c.extras.Get("link-patterns").([]any); ok {
				c.linkPatterns = linkPatternsFromAny(v)
			}
		}
		if len(c.linkPatterns) == 0 {
			// if you have specified that the link-patterns extra SHOULD
			// be used (via extras) but you haven't provided anything via
			// the link_patterns argument then an error is raised
			return nil, newMarkdownError(
				"If the 'link-patterns' extra is used, an argument for 'link_patterns' is required")
		}
	}

	c.instanceExtras = c.extras.Copy()
	c.outdentRe = pyre.MustCompile(fmt.Sprintf(`^(\t|[ ]{1,%d})`, c.tabWidth), pyre.MultiLine)
	c.escapeTable = gEscapeTable.Copy()
	c.codeTable = newOrderedMap()
	if c.extras.Has("smarty-pants") {
		c.escapeTable.Set(`"`, hashText(`"`))
		c.escapeTable.Set(`'`, hashText(`'`))
	}
	if err := c.setupLinkPatterns(); err != nil {
		return nil, err
	}
	return c, nil
}

// linkPatternsFromAny converts a decoded JSON list of link patterns.
func linkPatternsFromAny(v []any) []LinkPattern {
	var out []LinkPattern
	for _, item := range v {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		lp := LinkPattern{}
		if s, ok := m["pattern"].(string); ok {
			lp.Pattern = s
		}
		if s, ok := m["href"].(string); ok {
			lp.Href = s
		}
		out = append(out, lp)
	}
	return out
}

// Markdown converts text in one shot, mirroring markdown2.markdown(text, ...).
func Markdown(text string, opts Options) (*Result, error) {
	c, err := New(opts)
	if err != nil {
		return nil, err
	}
	return c.Convert(text)
}

// Converter mirrors the original Markdown class.
type Converter struct {
	emptyElementSuffix string
	tabWidth           int
	tab                string
	safeMode           string
	// pendingErr holds an error raised inside a hashing callback, which has
	// no way to propagate it; Convert reports it once the pass is done.
	pendingErr error

	extras         *extrasSet
	instanceExtras *extrasSet
	extraClasses   map[string]extra

	urls        *orderedMap
	titles      *orderedMap
	htmlBlocks  *orderedMap
	htmlSpans   *orderedMap
	codeTable   *orderedMap
	escapeTable *orderedMap

	htmlRemovedText       string
	htmlRemovedTextCompat string

	listLevel int
	// strictMarkupCache memoizes the per-line markup regexes of
	// strictTagBlockSub, which locks onto one tag at a time.
	strictMarkupCache map[string]*pyre.Regexp
	stage             Stage
	order             float64
	toc               []tocEntry
	tocDepth          int
	tocHTML           *string
	footnotes         *orderedMap
	footnoteIDs       []string
	footnoteNums      map[string]int
	footnoteMarker    string

	metadata *orderedAnyMap

	countFromHeaderID map[string]int
	headerIDsSeen     map[string]bool

	linkPatterns         []LinkPattern
	compiledPatterns     []*pyre.Regexp
	footnoteTitle        string
	footnoteReturnSymbol string
	useFileVars          bool
	cli                  bool

	outdentRe *pyre.Regexp

	iabProcessor *gfmItalicAndBoldProcessor

	hRe                     *pyre.Regexp
	hReTagFriendly          *pyre.Regexp
	aNofollowOrBlankLinksRe *pyre.Regexp
	safeHrefCached          *pyre.Regexp

	lastLiEndsWithTwoEols bool
}
