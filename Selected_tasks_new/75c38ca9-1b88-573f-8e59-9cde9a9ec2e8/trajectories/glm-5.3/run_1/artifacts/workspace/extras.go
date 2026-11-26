package markdown2

// The extras framework: registration, execution order and the extra
// interface, mirroring markdown2.Extra.

import (
	"fmt"
)

// extra is the instance of one extra for a converter.
type extra interface {
	name() string
	test(text string) bool
	run(text string) string
}

// orderItem is one entry of an extra's order tuple: a stage, or the class
// name of another extra.
type orderItem struct {
	stage   stage
	isStage bool
	class   string
}

func st(s stage) orderItem { return orderItem{stage: s, isStage: true} }

func ex(class string) orderItem { return orderItem{class: class, isStage: false} }

// extraClass is the registered description of an extra.
type extraClass struct {
	name  string
	order [2][]orderItem
	newFn func(md *converter, opts any) extra
}

var extraRegistry []*extraClass

// stageExec is the (before, after) sections for one stage.
type stageExec struct {
	before []string
	after  []string
}

// execOrder is Extra._exec_order.
var execOrder = map[stage]*stageExec{}

// register mirrors Extra.register.
func register(cls *extraClass) {
	extraRegistry = append(extraRegistry, cls)

	items := append(append([]orderItem{}, cls.order[0]...), cls.order[1]...)
	for index, item := range items {
		before := index < len(cls.order[0])
		if !item.isStage {
			// e.g. FencedCodeBlocks: insert this extra everywhere the other
			// one is mentioned.
			for _, se := range execOrder {
				for _, section := range []*[]string{&se.before, &se.after} {
					toIndex := indexOf(*section, item.class)
					if toIndex >= 0 {
						if !before {
							toIndex++
						}
						*section = insertAt(*section, toIndex, cls.name)
					}
				}
			}
		} else {
			se, ok := execOrder[item.stage]
			if !ok {
				se = &stageExec{}
				execOrder[item.stage] = se
			}
			section := &se.before
			if !before {
				section = &se.after
			}
			if indexOf(*section, cls.name) >= 0 {
				continue
			}
			if before {
				*section = insertAt(*section, 0, cls.name)
			} else {
				*section = append(*section, cls.name)
			}
		}
	}
}

func indexOf(ss []string, s string) int {
	for i, v := range ss {
		if v == s {
			return i
		}
	}
	return -1
}

func insertAt(ss []string, i int, v string) []string {
	out := make([]string, 0, len(ss)+1)
	out = append(out, ss[:i]...)
	out = append(out, v)
	out = append(out, ss[i:]...)
	return out
}

// buildRegistry registers all extras in the same order the original does at
// import time.
func buildRegistry() {
	// Admonitions: order = (Stage.BLOCK_GAMUT, Stage.LINK_DEFS), ()
	register(&extraClass{name: "admonitions",
		order: [2][]orderItem{{st(stageBlockGamut), st(stageLinkDefs)}, {}},
		newFn: func(md *converter, opts any) extra { return &admonitionsExtra{md: md} }})
	// Alerts: order = (), (Stage.BLOCK_QUOTES, )
	register(&extraClass{name: "alerts",
		order: [2][]orderItem{{}, {st(stageBlockQuotes)}},
		newFn: func(md *converter, opts any) extra { return &alertsExtra{md: md} }})
	// Breaks: order = (), (Stage.ITALIC_AND_BOLD,)
	register(&extraClass{name: "breaks",
		order: [2][]orderItem{{}, {st(stageItalicAndBold)}},
		newFn: func(md *converter, opts any) extra { return newBreaksExtra(md, opts) }})
	// CodeFriendly: order = (Stage.ITALIC_AND_BOLD,), (Stage.ITALIC_AND_BOLD,)
	register(&extraClass{name: "code-friendly",
		order: [2][]orderItem{{st(stageItalicAndBold)}, {st(stageItalicAndBold)}},
		newFn: func(md *converter, opts any) extra { return &codeFriendlyExtra{md: md} }})
	// Emojis: order = (), (Stage.PARAGRAPHS,)
	register(&extraClass{name: "emojis",
		order: [2][]orderItem{{}, {st(stageParagraphs)}},
		newFn: func(md *converter, opts any) extra { return &emojisExtra{md: md} }})
	// FencedCodeBlocks: order = (Stage.LINK_DEFS, Stage.BLOCK_GAMUT), (Stage.PREPROCESS,)
	register(&extraClass{name: "fenced-code-blocks",
		order: [2][]orderItem{{st(stageLinkDefs), st(stageBlockGamut)}, {st(stagePreprocess)}},
		newFn: func(md *converter, opts any) extra { return &fencedCodeBlocksExtra{md: md} }})
	// Latex: order = (Stage.CODE_BLOCKS, FencedCodeBlocks), ()
	register(&extraClass{name: "latex",
		order: [2][]orderItem{{st(stageCodeBlocks), ex("fenced-code-blocks")}, {}},
		newFn: func(md *converter, opts any) extra { return &latexExtra{md: md} }})
	// LinkPatterns: order = (Stage.LINKS,), ()
	register(&extraClass{name: "link-patterns",
		order: [2][]orderItem{{st(stageLinks)}, {}},
		newFn: func(md *converter, opts any) extra { return &linkPatternsExtra{md: md} }})
	// MarkdownInHTML: order = (), (Stage.HASH_HTML,)
	register(&extraClass{name: "markdown-in-html",
		order: [2][]orderItem{{}, {st(stageHashHTML)}},
		newFn: func(md *converter, opts any) extra { return &markdownInHTMLExtra{md: md} }})
	// MarkdownFileLinks: order = (Stage.LINKS,), (Stage.LINK_DEFS,)
	register(&extraClass{name: "markdown-file-links",
		order: [2][]orderItem{{st(stageLinks)}, {st(stageLinkDefs)}},
		newFn: func(md *converter, opts any) extra { return newMarkdownFileLinksExtra(md, opts) }})
	// MiddleWordEm: order = (CodeFriendly,), (Stage.ITALIC_AND_BOLD,)
	register(&extraClass{name: "middle-word-em",
		order: [2][]orderItem{{ex("code-friendly")}, {st(stageItalicAndBold)}},
		newFn: func(md *converter, opts any) extra { return newMiddleWordEmExtra(md, opts) }})
	// Mermaid: order = (FencedCodeBlocks,), ()
	register(&extraClass{name: "mermaid",
		order: [2][]orderItem{{ex("fenced-code-blocks")}, {}},
		newFn: func(md *converter, opts any) extra {
			return &fencedCodeBlocksExtra{md: md, isMermaid: true}
		}})
	// Numbering: order = (Stage.LINK_DEFS,), ()
	register(&extraClass{name: "numbering",
		order: [2][]orderItem{{st(stageLinkDefs)}, {}},
		newFn: func(md *converter, opts any) extra { return &numberingExtra{md: md} }})
	// PyShell: order = (), (Stage.LISTS,)
	register(&extraClass{name: "pyshell",
		order: [2][]orderItem{{}, {st(stageLists)}},
		newFn: func(md *converter, opts any) extra { return &pyshellExtra{md: md} }})
	// SmartyPants: order = (), (Stage.SPAN_GAMUT,)
	register(&extraClass{name: "smarty-pants",
		order: [2][]orderItem{{}, {st(stageSpanGamut)}},
		newFn: func(md *converter, opts any) extra { return newSmartyPantsExtra(md, opts) }})
	// Strike: order = (Stage.ITALIC_AND_BOLD,), ()
	register(&extraClass{name: "strike",
		order: [2][]orderItem{{st(stageItalicAndBold)}, {}},
		newFn: func(md *converter, opts any) extra { return &strikeExtra{md: md} }})
	// Tables: order = (), (Stage.LISTS,)
	register(&extraClass{name: "tables",
		order: [2][]orderItem{{}, {st(stageLists)}},
		newFn: func(md *converter, opts any) extra { return &tablesExtra{md: md} }})
	// TelegramSpoiler: order = (), (Stage.ITALIC_AND_BOLD,)
	register(&extraClass{name: "tg-spoiler",
		order: [2][]orderItem{{}, {st(stageItalicAndBold)}},
		newFn: func(md *converter, opts any) extra { return &tgSpoilerExtra{md: md} }})
	// Underline: order = (Stage.ITALIC_AND_BOLD,), ()
	register(&extraClass{name: "underline",
		order: [2][]orderItem{{st(stageItalicAndBold)}, {}},
		newFn: func(md *converter, opts any) extra { return &underlineExtra{md: md} }})
	// Wavedrom: order = (Stage.CODE_BLOCKS, FencedCodeBlocks), ()
	register(&extraClass{name: "wavedrom",
		order: [2][]orderItem{{st(stageCodeBlocks), ex("fenced-code-blocks")}, {}},
		newFn: func(md *converter, opts any) extra { return &wavedromExtra{md: md} }})
	// WikiLinks: order = (Stage.LINKS,), ()
	register(&extraClass{name: "wiki-links",
		order: [2][]orderItem{{st(stageLinks)}, {}},
		newFn: func(md *converter, opts any) extra { return &wikiLinksExtra{md: md} }})
	// WikiTables: order = (Tables,), ()
	register(&extraClass{name: "wiki-tables",
		order: [2][]orderItem{{ex("tables")}, {}},
		newFn: func(md *converter, opts any) extra { return &wikiTablesExtra{md: md} }})
}

func init() {
	buildRegistry()
}

// numFromOpts coerces an extras option value to an int where Python uses one.
func numFromOpts(opts any, key string, def int) int {
	if m, ok := opts.(map[string]any); ok {
		if v, ok := m[key]; ok {
			if n, ok := numAsInt(v); ok {
				return n
			}
		}
	}
	return def
}

func boolFromOpts(opts any, key string, def bool) bool {
	if m, ok := opts.(map[string]any); ok {
		if v, ok := m[key]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return def
}

// missingExtraError is the error raised where the original raises ImportError
// for an extra whose optional package is unavailable.
func missingExtraError(pkg, extra string) error {
	return fmt.Errorf("the %q extra requires the %q package to be installed", extra, pkg)
}
