package markdown2

// The code-friendly extra: a GFM italic-and-bold processor that never treats
// an underscore inside a word as emphasis.

import "strings"

// codeFriendlyExtra mirrors the CodeFriendly extra.
type codeFriendlyExtra struct {
	md *converter
}

func (e *codeFriendlyExtra) name() string { return "code-friendly" }

func (e *codeFriendlyExtra) test(text string) bool {
	if e.md.order < float64(stageItalicAndBold) {
		return e.md.cfIab().test(text)
	}
	return e.md.cfIab().hashTable != nil && md5TokenLowerRe.search([]rune(text), 0) != nil
}

func (e *codeFriendlyExtra) run(text string) string {
	if e.md.order < float64(stageItalicAndBold) {
		return e.md.cfIab().run(text)
	}
	// push any hashed values back, using a while loop to deal with recursive hashes
	origText := ""
	for origText != text {
		origText = text
		if ht := e.md.cfIab().hashTable; ht != nil {
			for _, kv := range ht.items() {
				text = strings.ReplaceAll(text, kv[0], kv[1])
			}
		}
	}
	return text
}

// cfIab returns the code-friendly italic-and-bold processor for this
// converter, creating it on first use.
func (c *converter) cfIab() *gfmProcessor {
	if c.cfIabProcessor == nil {
		c.cfIabProcessor = newGFMProcessor(c)
		c.cfIabProcessor.codeFriendly = true
	}
	return c.cfIabProcessor
}
