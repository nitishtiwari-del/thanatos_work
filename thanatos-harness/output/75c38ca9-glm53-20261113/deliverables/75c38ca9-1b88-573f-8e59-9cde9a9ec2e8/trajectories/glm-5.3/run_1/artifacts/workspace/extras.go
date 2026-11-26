package markdown2

import "fmt"

// The extras registry mirrors the original's Extra class registry: each extra
// declares the stages (or other extras) it runs around, and the registry
// computes the execution order for every stage, in the same way and the same
// order as the .register() calls at the bottom of the original module.

type extraDesc struct {
	name   string
	before []orderRef
	after  []orderRef
	// boolOpts marks extras whose Python constructor turns a plain bool
	// argument into an options dict (e.g. MiddleWordEm's `allowed`).
	boolOpts string
	// scalarOptsReject marks extras whose Python constructor unpacks the
	// option argument as a dict and raises TypeError for anything else.
	scalarOptsReject bool
	newFn            func(c *Converter, options map[string]any) extra
}

type extra interface {
	name() string
	run(text string) (string, error)
	test(text string) bool
}

// extrasCommon is embedded in every extra implementation.
type extrasCommon struct {
	md      *Converter
	options map[string]any
	// rawOptions is the extra argument as it was given. The original
	// dereferences it as a dict and raises for anything else but None or,
	// for a few extras, a bool.
	rawOptions any
	nm         string
}

// dictOptions mirrors the original dereferencing the extra argument as a
// dict: it reports the options table, or an error for a scalar argument,
// which the original raises AttributeError for.
func (e *extrasCommon) dictOptions() (map[string]any, error) {
	if e.rawOptions != nil {
		if m, ok := e.rawOptions.(map[string]any); ok {
			return m, nil
		}
		return nil, fmt.Errorf("%s extra: invalid options %#v (must be a dict)", e.nm, e.rawOptions)
	}
	if e.options == nil {
		return map[string]any{}, nil
	}
	return e.options, nil
}

func (e *extrasCommon) setRawOptions(v any) { e.rawOptions = v }

func (e *extrasCommon) name() string { return e.nm }

func (e *extrasCommon) optBool(key string, def bool) bool {
	if v, ok := e.options[key]; ok {
		return argToBool(v)
	}
	return def
}

func (e *extrasCommon) optString(key, def string) string {
	if v, ok := e.options[key]; ok {
		return argToString(v)
	}
	return def
}

// registryOrder is the order in which the original registers its extras.
var registryOrder = []string{
	"admonitions", "alerts", "breaks", "code-friendly", "emojis",
	"fenced-code-blocks", "latex", "link-patterns", "markdown-in-html",
	"markdown-file-links", "middle-word-em", "mermaid", "numbering", "pyshell",
	"smarty-pants", "strike", "tables", "tg-spoiler", "underline", "wavedrom",
	"wiki-links", "wiki-tables",
}

var extraDescs = map[string]extraDesc{}

func init() {
	extraDescs = map[string]extraDesc{
		"admonitions": {
			name:   "admonitions",
			before: []orderRef{stageRef(StageBlockGamut), stageRef(StageLinkDefs)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &admonitionsExtra{extrasCommon{md: c, options: o, nm: "admonitions"}}
			},
		},
		"alerts": {
			name:  "alerts",
			after: []orderRef{stageRef(StageBlockQuotes)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &alertsExtra{extrasCommon{md: c, options: o, nm: "alerts"}}
			},
		},
		"breaks": {
			name:  "breaks",
			after: []orderRef{stageRef(StageItalicAndBold)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &breaksExtra{extrasCommon{md: c, options: o, nm: "breaks"}}
			},
		},
		"code-friendly": {
			name:   "code-friendly",
			before: []orderRef{stageRef(StageItalicAndBold)},
			after:  []orderRef{stageRef(StageItalicAndBold)},
			newFn: func(c *Converter, o map[string]any) extra {
				e := &codeFriendlyExtra{extrasCommon{md: c, options: o, nm: "code-friendly"},
					newOrderedMap(), &gfmItalicAndBoldProcessor{md: c}}
				e.proc.spanHook = e.processSpan
				return e
			},
		},
		"emojis": {
			name:  "emojis",
			after: []orderRef{stageRef(StageParagraphs)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &emojisExtra{extrasCommon{md: c, options: o, nm: "emojis"}}
			},
		},
		"fenced-code-blocks": {
			name:   "fenced-code-blocks",
			before: []orderRef{stageRef(StageLinkDefs), stageRef(StageBlockGamut)},
			after:  []orderRef{stageRef(StagePreprocess)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &fencedCodeBlocksExtra{extrasCommon: extrasCommon{md: c, options: o, nm: "fenced-code-blocks"}}
			},
		},
		"latex": {
			name:   "latex",
			before: []orderRef{stageRef(StageCodeBlocks), extraRef("fenced-code-blocks")},
			newFn: func(c *Converter, o map[string]any) extra {
				return &latexExtra{extrasCommon{md: c, options: o, nm: "latex"}}
			},
		},
		"link-patterns": {
			name:   "link-patterns",
			before: []orderRef{stageRef(StageLinks)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &linkPatternsExtra{extrasCommon{md: c, options: o, nm: "link-patterns"}}
			},
		},
		"markdown-in-html": {
			name:  "markdown-in-html",
			after: []orderRef{stageRef(StageHashHTML)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &markdownInHTMLExtra{extrasCommon{md: c, options: o, nm: "markdown-in-html"}}
			},
		},
		"markdown-file-links": {
			name:             "markdown-file-links",
			scalarOptsReject: true,
			before:           []orderRef{stageRef(StageLinks)},
			after:            []orderRef{stageRef(StageLinkDefs)},
			newFn: func(c *Converter, o map[string]any) extra {
				merged := map[string]any{"tags": []any{"a"}, "ref": false}
				for k, v := range o {
					merged[k] = v
				}
				lp := newLinkProcessor(c, merged)
				lp.nm = "markdown-file-links"
				mfl := &markdownFileLinksExtra{linkProcessor: *lp}
				lp.inlineHook = mfl.parseInlineAnchorOrImageHook
				mfl.linkProcessor = *lp
				return mfl
			},
		},
		"middle-word-em": {
			name:     "middle-word-em",
			before:   []orderRef{extraRef("code-friendly")},
			after:    []orderRef{stageRef(StageItalicAndBold)},
			boolOpts: "allowed",
			newFn: func(c *Converter, o map[string]any) extra {
				options := map[string]any{}
				if _, ok := o["allowed"]; !ok {
					options["allowed"] = true
				}
				for k, v := range o {
					options[k] = v
				}
				e := &middleWordEmExtra{extrasCommon: extrasCommon{md: c, options: options, nm: "middle-word-em"}}
				e.init()
				return e
			},
		},
		"mermaid": {
			name:   "mermaid",
			before: []orderRef{extraRef("fenced-code-blocks")},
			newFn: func(c *Converter, o map[string]any) extra {
				e := &mermaidExtra{fencedCodeBlocksExtra: fencedCodeBlocksExtra{extrasCommon: extrasCommon{md: c, options: o, nm: "mermaid"}}}
				e.fencedCodeBlocksExtra.tagsHook = e.tags
				return e
			},
		},
		"numbering": {
			name:   "numbering",
			before: []orderRef{stageRef(StageLinkDefs)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &numberingExtra{extrasCommon{md: c, options: o, nm: "numbering"}}
			},
		},
		"pyshell": {
			name:  "pyshell",
			after: []orderRef{stageRef(StageLists)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &pyshellExtra{extrasCommon{md: c, options: o, nm: "pyshell"}}
			},
		},
		"smarty-pants": {
			name:  "smarty-pants",
			after: []orderRef{stageRef(StageSpanGamut)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &smartyPantsExtra{extrasCommon{md: c, options: o, nm: "smarty-pants"}}
			},
		},
		"strike": {
			name:   "strike",
			before: []orderRef{stageRef(StageItalicAndBold)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &strikeExtra{extrasCommon{md: c, options: o, nm: "strike"}}
			},
		},
		"tables": {
			name:  "tables",
			after: []orderRef{stageRef(StageLists)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &tablesExtra{extrasCommon{md: c, options: o, nm: "tables"}}
			},
		},
		"tg-spoiler": {
			name:  "tg-spoiler",
			after: []orderRef{stageRef(StageItalicAndBold)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &tgSpoilerExtra{extrasCommon{md: c, options: o, nm: "tg-spoiler"}}
			},
		},
		"underline": {
			name:   "underline",
			before: []orderRef{stageRef(StageItalicAndBold)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &underlineExtra{extrasCommon{md: c, options: o, nm: "underline"}}
			},
		},
		"wavedrom": {
			name:   "wavedrom",
			before: []orderRef{stageRef(StageCodeBlocks), extraRef("fenced-code-blocks")},
			newFn: func(c *Converter, o map[string]any) extra {
				return &wavedromExtra{extrasCommon{md: c, options: o, nm: "wavedrom"}}
			},
		},
		"wiki-links": {
			name:   "wiki-links",
			before: []orderRef{stageRef(StageLinks)},
			newFn: func(c *Converter, o map[string]any) extra {
				return &wikiLinksExtra{extrasCommon{md: c, options: o, nm: "wiki-links"}}
			},
		},
		"wiki-tables": {
			name:   "wiki-tables",
			before: []orderRef{extraRef("tables")},
			newFn: func(c *Converter, o map[string]any) extra {
				return &wikiTablesExtra{extrasCommon{md: c, options: o, nm: "wiki-tables"}}
			},
		},
	}

	for _, name := range registryOrder {
		registerExtra(extraDescs[name])
	}
}

// registerExtra adds an extra to the registry and computes its execution
// order, mirroring Extra.register().
func registerExtra(d extraDesc) {
	before, after := d.before, d.after
	items := append(append([]orderRef{}, before...), after...)
	for index, item := range items {
		isBefore := index < len(before)
		if !item.isStage {
			for _, pair := range extraRegistry.execOrder {
				for section := 0; section < 2; section++ {
					for i, nm := range pair[section] {
						if nm == item.extraRef {
							toIndex := i
							if !isBefore {
								toIndex++
							}
							pair[section] = insertAt(pair[section], toIndex, d.name)
							break
						}
					}
				}
			}
			continue
		}
		pair, ok := extraRegistry.execOrder[item.stage]
		if !ok {
			pair = &[2][]string{}
			extraRegistry.execOrder[item.stage] = pair
		}
		section := 1
		if isBefore {
			section = 0
		}
		dup := false
		for _, nm := range pair[section] {
			if nm == d.name {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if isBefore {
			pair[0] = insertAt(pair[0], 0, d.name)
		} else {
			pair[1] = append(pair[1], d.name)
		}
	}
}

// Names returns the registered extra names in registration order.
func (r *registry) Names() []string { return registryOrder }

// newExtraInstance constructs the extra of the the given name for a converter.
func newExtraInstance(name string, c *Converter, arg any) (extra, error) {
	d, ok := extraDescs[name]
	if !ok {
		return nil, newMarkdownError("unknown extra: %s", name)
	}
	if d.scalarOptsReject && arg != nil {
		if _, ok := arg.(map[string]any); !ok {
			return nil, fmt.Errorf("%s extra: invalid options %#v (must be a dict)", name, arg)
		}
	}
	options := map[string]any{}
	if m, ok := arg.(map[string]any); ok {
		options = m
	} else if b, ok := arg.(bool); ok && d.boolOpts != "" {
		// Some extras accept a plain bool that stands for one option.
		options[d.boolOpts] = b
	}
	e := d.newFn(c, options)
	if ec, ok := e.(interface{ setRawOptions(any) }); ok {
		ec.setRawOptions(arg)
	}
	return e, nil
}
