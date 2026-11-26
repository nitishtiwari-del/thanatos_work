package twig

import (
	"strconv"
	"strings"
)

// tokenKind enumerates the high level template token types.
type tokenKind int

const (
	tkRaw tokenKind = iota
	tkOutput
	tkLogic
	tkComment
	tkOutputWSPre
	tkOutputWSPost
	tkOutputWSBoth
	tkLogicWSPre
	tkLogicWSPost
	tkLogicWSBoth
)

func (k tokenKind) isLogicLike() bool {
	switch k {
	case tkLogic, tkLogicWSPre, tkLogicWSPost, tkLogicWSBoth:
		return true
	}
	return false
}

type tokenDef struct {
	kind  tokenKind
	open  string
	close string
}

// tokenDefinitions lists the token syntax definitions in the order the
// original declares them.
var tokenDefinitions = []tokenDef{
	{tkRaw, "{% raw %}", "{% endraw %}"},
	{tkRaw, "{% verbatim %}", "{% endverbatim %}"},
	{tkOutputWSPre, "{{-", "}}"},
	{tkOutputWSPost, "{{", "-}}"},
	{tkOutputWSBoth, "{{-", "-}}"},
	{tkLogicWSPre, "{%-", "%}"},
	{tkLogicWSPost, "{%", "-%}"},
	{tkLogicWSBoth, "{%-", "-%}"},
	{tkOutput, "{{", "}}"},
	{tkLogic, "{%", "%}"},
	{tkComment, "{#", "#}"},
}

// tokenStrings lists the characters that start strings inside a token.
var tokenStrings = []string{"\"", "'"}

// rawToken is a high level template token before compilation.
type rawToken struct {
	kind  tokenKind
	value string
}

type foundToken struct {
	position int
	found    bool
	def      tokenDef
}

// findStart finds the first token start in the template.
func findStart(template string) foundToken {
	out := foundToken{position: -1}
	closePosition := -1

	for _, def := range tokenDefinitions {
		firstKeyPosition := strings.Index(template, def.open)
		closeKeyPosition := strings.Index(template, def.close)

		if firstKeyPosition >= 0 && len(def.open) != len(def.close) && closeKeyPosition < 0 {
			// This token has mismatched tags and its closing tag is absent.
			continue
		}

		if firstKeyPosition >= 0 && (!out.found || firstKeyPosition < out.position) {
			out.position = firstKeyPosition
			out.found = true
			out.def = def
			closePosition = closeKeyPosition
		} else if firstKeyPosition >= 0 && out.found && firstKeyPosition == out.position {
			// Greedily prefer the most specific token.
			if len(def.open) > len(out.def.open) {
				out.position = firstKeyPosition
				out.def = def
				closePosition = closeKeyPosition
			} else if len(def.open) == len(out.def.open) {
				if len(def.close) > len(out.def.close) {
					if closeKeyPosition >= 0 && closeKeyPosition < closePosition {
						out.position = firstKeyPosition
						out.def = def
						closePosition = closeKeyPosition
					}
				} else if closeKeyPosition >= 0 && closeKeyPosition < closePosition {
					out.position = firstKeyPosition
					out.def = def
					closePosition = closeKeyPosition
				}
			}
		}
	}

	return out
}

// findEnd finds the end of the token that starts the template, skipping
// strings.
func findEnd(template string, def tokenDef, start int) int {
	end := -1
	found := false
	offset := 0

	for !found {
		strPos := -1
		strFound := ""
		pos := strings.Index(template[min(offset, len(template)):], def.close)
		if pos >= 0 {
			pos += min(offset, len(template))
		}

		if pos >= 0 {
			end = pos
			found = true
		} else {
			throwTwig("Unable to find closing bracket '" + def.close +
				"' opened near template position " + strconv.Itoa(start))
		}

		// Quotes are not significant inside comments or raw blocks.
		if def.kind == tkComment || def.kind == tkRaw {
			break
		}

		for _, q := range tokenStrings {
			thisStrPos := strings.Index(template[min(offset, len(template)):], q)
			if thisStrPos >= 0 {
				thisStrPos += min(offset, len(template))
			}
			if thisStrPos > 0 && thisStrPos < pos && (strPos < 0 || thisStrPos < strPos) {
				strPos = thisStrPos
				strFound = q
			}
		}

		if strPos >= 0 {
			endOffset := strPos + 1
			end = -1
			found = false
			for {
				endStrPos := -1
				if endOffset <= len(template) {
					if p := strings.Index(template[endOffset:], strFound); p >= 0 {
						endStrPos = endOffset + p
					}
				}
				if endStrPos < 0 {
					// Thrown without `new`, which makes the thrown value undefined.
					panic(twigErrorNoNew())
				}
				if template[endStrPos-1:endStrPos] == "\\" {
					endOffset = endStrPos + 1
				} else {
					offset = endStrPos + 1
					break
				}
			}
		}
	}

	return end
}

// tokenize converts a template into high level tokens.
func tokenize(template string) []rawToken {
	var tokens []rawToken
	currentPosition := 0

	for len(template) > 0 {
		found := findStart(template)

		if !found.found {
			tokens = append(tokens, rawToken{kind: tkRaw, value: template})
			template = ""
			continue
		}

		if found.position > 0 {
			tokens = append(tokens, rawToken{kind: tkRaw, value: template[:found.position]})
		}

		// Positions are counted in UTF-16 code units, as the original does.
		head := template[:found.position+len(found.def.open)]
		template = template[len(head):]
		currentPosition += utf16Len(head)

		end := findEnd(template, found.def, currentPosition)

		tokens = append(tokens, rawToken{
			kind:  found.def.kind,
			value: trimJSWhitespace(template[:end]),
		})

		if end+len(found.def.close) < len(template) &&
			template[end+len(found.def.close):end+len(found.def.close)+1] == "\n" &&
			found.def.kind.isLogicLike() {
			// Newlines directly after logic tokens are ignored.
			end++
		}

		tail := template[:end+len(found.def.close)]
		template = template[len(tail):]
		currentPosition += utf16Len(tail)
	}

	return tokens
}
