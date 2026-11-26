package markdown2

// stage identifies a step of the conversion pipeline. Extras declare the
// stages (or other extras) they run before and after.
type stage int

const (
	stagePreprocess stage = iota + 1
	stageHashHTML
	stageLinkDefs

	stageBlockGamut
	stageHeaders
	stageLists
	stageCodeBlocks
	stageBlockQuotes
	stageParagraphs

	stageSpanGamut
	stageCodeSpans
	stageEscapeSpecial
	stageLinks
	stageItalicAndBold

	stagePostprocess
	stageUnhashHTML
)

// extra is one optional syntax feature.
type extra interface {
	// test reports whether the extra should run on this text.
	test(text string) bool
	// run applies the extra to the text.
	run(text string) string
}

// orderRef is either a stage or the name of another extra.
type orderRef struct {
	stage   stage
	extra   string
	isStage bool
}

func atStage(s stage) orderRef     { return orderRef{stage: s, isStage: true} }
func atExtra(name string) orderRef { return orderRef{extra: name} }

type extraDef struct {
	name   string
	before []orderRef
	after  []orderRef
	create func(c *Converter, options any) extra
}

var (
	// extraRegistry holds the registered extras in registration order.
	extraRegistry []*extraDef
	// execOrder maps a stage to the extras running before and after it.
	execOrder = map[stage]*[2][]string{}
)

// registerExtra mirrors Extra.register: it records the extra and works out
// where in each stage's before/after list it belongs.
func registerExtra(def *extraDef) {
	extraRegistry = append(extraRegistry, def)

	items := make([]orderRef, 0, len(def.before)+len(def.after))
	items = append(items, def.before...)
	items = append(items, def.after...)
	for index, item := range items {
		before := index < len(def.before)
		if !item.isStage {
			// Insert this extra everywhere the referenced extra is mentioned.
			for _, orders := range execOrder {
				for s := range orders {
					section := orders[s]
					for i, name := range section {
						if name != item.extra {
							continue
						}
						at := i
						if !before {
							at++
						}
						section = append(section, "")
						copy(section[at+1:], section[at:])
						section[at] = def.name
						break
					}
					orders[s] = section
				}
			}
			continue
		}
		orders, ok := execOrder[item.stage]
		if !ok {
			orders = &[2][]string{}
			execOrder[item.stage] = orders
		}
		idx := 1
		if before {
			idx = 0
		}
		if contains(orders[idx], def.name) {
			continue
		}
		if before {
			orders[idx] = append([]string{def.name}, orders[idx]...)
		} else {
			orders[idx] = append(orders[idx], def.name)
		}
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// markStage runs the extras registered around a stage and the stage itself.
func (c *Converter) markStage(st stage, text string, fn func(string) string) string {
	c.stage = st
	c.order = float64(st) - 0.5
	text = c.runStageExtras(st, 0, text)
	c.order = float64(st)
	text = fn(text)
	c.order = float64(st) + 0.5
	text = c.runStageExtras(st, 1, text)
	return text
}

func (c *Converter) runStageExtras(st stage, section int, text string) string {
	orders, ok := execOrder[st]
	if !ok {
		return text
	}
	for _, name := range orders[section] {
		ex, ok := c.extraClasses[name]
		if !ok {
			continue
		}
		if ex.test(text) {
			text = ex.run(text)
		}
	}
	return text
}

// extraOptions normalises the value an extra was configured with to a dict.
func extraOptions(options any) map[string]any {
	if d, ok := options.(map[string]any); ok {
		return d
	}
	return map[string]any{}
}

func init() {
	registerExtra(admonitionsDef)
	registerExtra(alertsDef)
	registerExtra(breaksDef)
	registerExtra(codeFriendlyDef)
	registerExtra(emojisDef)
	registerExtra(fencedCodeBlocksDef)
	registerExtra(latexDef)
	registerExtra(linkPatternsDef)
	registerExtra(markdownInHTMLDef)
	registerExtra(markdownFileLinksDef)
	registerExtra(middleWordEmDef)
	registerExtra(mermaidDef)
	registerExtra(numberingDef)
	registerExtra(pyShellDef)
	registerExtra(smartyPantsDef)
	registerExtra(strikeDef)
	registerExtra(tablesDef)
	registerExtra(telegramSpoilerDef)
	registerExtra(underlineDef)
	registerExtra(wavedromDef)
	registerExtra(wikiLinksDef)
	registerExtra(wikiTablesDef)
}
