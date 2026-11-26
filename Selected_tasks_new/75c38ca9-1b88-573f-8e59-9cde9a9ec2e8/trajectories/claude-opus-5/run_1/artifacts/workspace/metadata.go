package markdown2

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// Metadata is an optional '---'-fenced block of "key: value" pairs at the
// head of a document, e.g.
//
//	---
//	foo: bar
//	another-var: blah blah
//	---
//	# header
const (
	metaDataFence = `(?:---[\ \t]*\n)?`
	metaDataKey   = `[ \t]*[^\s:\r\n][^:\r\n]*`
)

var (
	metaDataPattern = pyre.MustCompile(fmt.Sprintf(`
        ^%s(  # optional opening fence
            (?:
                %s:(?:\n+[ \t]+.*)+  # indented lists
            )|(?:
                %s:\s+>(?:\n+[ \t]+.*)+  # multiline long descriptions
            )|(?:
                %s:[^\n]*\n?  # simple key:value pair, leading spaces allowed
            )
        )%s  # optional closing fence
        `, metaDataFence, metaDataKey, metaDataKey, metaDataKey, metaDataFence),
		pyre.Multiline|pyre.Verbose)

	keyValListPat = pyre.MustCompile(`^-[ \t]*([^\n]*)(?:\n((?:[ \t]+[^\n]+\n?)+))?`, pyre.Multiline)
	keyValDictPat = pyre.MustCompile(`^([^:\n]+)[ \t]*:[ \t]*([^\n]*)(?:((?:\n[ \t]+[^\n]+)+))?`, pyre.Multiline)

	metaDataFencePattern = pyre.MustCompile(`^---[\ \t]*\n`, pyre.Multiline)
	metaDataNewline      = pyre.MustCompile(`^\n`, pyre.Multiline)
)

// extractMetadata strips a leading metadata block and stores its content.
func (c *Converter) extractMetadata(text string) string {
	var metadataContent, tail string
	if strings.HasPrefix(text, "---") {
		fenceSplits := metaDataFencePattern.Split(text, 2)
		if len(fenceSplits) < 3 {
			// A leading '---' with no closing fence is a horizontal rule, not
			// metadata.
			return text
		}
		metadataContent = fenceSplits[1]
		tail = fenceSplits[2]
	} else {
		metadataSplit := metaDataNewline.Split(text, 1)
		metadataContent = metadataSplit[0]
		// There is no blank line to split on when the whole document is a
		// single block, in which case there is no document body.
		if len(metadataSplit) > 1 {
			tail = metadataSplit[1]
		}
	}

	matches := metaDataPattern.FindAllStrings(metadataContent)
	if len(matches) == 0 {
		return text
	}

	for _, item := range matches {
		k, v, _ := strings.Cut(item, ":")
		key := pyStrip(k)
		switch {
		case strings.HasPrefix(v, " >\n"):
			c.metadata[key] = pyStrip(dedent(v[3:], 8, false))
		case v == "\n":
			c.metadata[key] = ""
		case v == "":
			fail(fmt.Errorf("markdown2: empty metadata value for %q", key))
		case v[0] == '\n':
			c.metadata[key] = parseStructuredValue(v, v)
		default:
			c.metadata[key] = pyStrip(v)
		}
	}

	return tail
}

// parseStructuredValue parses an indented metadata value into a list or a
// dict. outer is the value of the metadata entry being parsed, which the
// original uses to work out the indentation to strip.
func parseStructuredValue(value, outer string) any {
	vs := pyLStrip(value)
	indent := runeSlice(outer, 0, runeLen(value)-runeLen(vs))
	vs = dropFirstRune(strings.ReplaceAll(value, indent, "\n"))

	if strings.HasPrefix(vs, "-") {
		var r []any
		for _, m := range keyValListPat.FindAll(vs) {
			val, block := m.Group(1), m.Group(2)
			switch {
			case val != "" && block == "":
				r = append(r, pyStrip(val))
			case val == ">" && block != "":
				r = append(r, pyStrip(block))
			case val == "" && block != "":
				r = append(r, parseStructuredValue(block, outer))
			}
		}
		if r == nil {
			return []any{}
		}
		return r
	}

	out := map[string]any{}
	for _, m := range keyValDictPat.FindAll(vs) {
		key := pyStrip(m.Group(1))
		if m.Group(2) != "" {
			out[key] = pyStrip(m.Group(2))
		} else {
			out[key] = parseStructuredValue(m.Group(3), outer)
		}
	}
	return out
}

// dropFirstRune removes the first character of s, like Python's s[1:].
func dropFirstRune(s string) string {
	if s == "" {
		return s
	}
	_, size := utf8.DecodeRuneInString(s)
	return s[size:]
}

var (
	emacsOnelinerVarsPat = pyre.MustCompile(`((?:<!--)?\s*-\*-)\s*(?:(\S[^\r\n]*?)([\r\n]\s*)?)?(-\*-\s*(?:-->)?)`, pyre.Unicode)

	// emacsLocalVarsPat matches a block of "PREFIX Local Variables: SUFFIX"
	// lines.
	emacsLocalVarsPat = pyre.MustCompile(`^
        (?P<prefix>(?:[^\r\n|\n|\r])*?)
        [\ \t]*Local\ Variables:[\ \t]*
        (?P<suffix>.*?)(?:\r\n|\n|\r)
        (?P<content>.*?\1End:)
        `, pyre.IgnoreCase|pyre.Multiline|pyre.DotAll|pyre.Verbose)

	leadingWSRe  = pyre.MustCompile(`^\s*`, 0)
	trailingWSRe = pyre.MustCompile(`\s*$`, 0)
)

func (c *Converter) emacsVarsOnelinerSub(m *pyre.Match) string {
	if pyStrip(m.Group(1)) == "-*-" && pyStrip(m.Group(4)) == "-*-" {
		if !m.Has(2) {
			fail(fmt.Errorf("markdown2: malformed -*- line: %q", m.Group(0)))
		}
		leadWS := leadingWSRe.Find(m.Group(1), 0).Group(0)
		tailWS := trailingWSRe.Find(m.Group(4), 0).Group(0)
		return fmt.Sprintf("%s<!-- %s %s %s -->%s", leadWS, "-*-", pyStrip(m.Group(2)), "-*-", tailWS)
	}
	return m.Group(0)
}

// getEmacsVars returns the emacs-style local variables of the text.
func (c *Converter) getEmacsVars(text string) map[string]string {
	emacsVars := map[string]string{}
	const size = 1 << 13 // 8kB

	// Search near the start for a '-*-'-style one-liner of variables.
	head := runeSlice(text, 0, size)
	if strings.Contains(head, "-*-") {
		if m := emacsOnelinerVarsPat.Find(head, 0); m != nil {
			varsStr, ok := m.GroupOK(2)
			if !ok {
				fail(fmt.Errorf("markdown2: malformed -*- line: %q", m.Group(0)))
			}
			var varStrs []string
			for _, s := range strings.Split(varsStr, ";") {
				if pyStrip(s) != "" {
					varStrs = append(varStrs, pyStrip(s))
				}
			}
			if len(varStrs) == 1 && !strings.Contains(varStrs[0], ":") {
				// While not in the spec, emacs allows "-*- Tcl -*-" where
				// the implied variable is "mode".
				emacsVars["mode"] = pyStrip(varStrs[0])
			} else {
				for _, varStr := range varStrs {
					variable, value, found := strings.Cut(pyStrip(varStr), ":")
					if !found {
						continue
					}
					// Lowercase the variable name because Emacs allows
					// "Mode" or "mode" or "MoDe", etc.
					emacsVars[strings.ToLower(variable)] = pyStrip(value)
				}
			}
		}
	}

	n := runeLen(text)
	tail := runeSlice(text, max(0, n-size), n)
	if strings.Contains(tail, "Local Variables") {
		if m := emacsLocalVarsPat.Find(tail, 0); m != nil {
			prefix := m.Named("prefix")
			suffix := m.Named("suffix")
			lines := pySplitLines(m.Named("content"), false)

			// Validate the Local Variables block: proper prefix and suffix.
			for i, line := range lines {
				if !strings.HasPrefix(line, prefix) {
					return map[string]string{}
				}
				// Don't validate the suffix on the last line.
				if i != len(lines)-1 && !strings.HasSuffix(line, suffix) {
					return map[string]string{}
				}
			}

			// Parse out one emacs var per line.
			continuedFor := ""
			for _, line := range lines[:max(0, len(lines)-1)] {
				if prefix != "" {
					line = line[len(prefix):]
				}
				if suffix != "" {
					line = line[:len(line)-len(suffix)]
				}
				line = pyStrip(line)
				if continuedFor != "" {
					variable := continuedFor
					if strings.HasSuffix(line, `\`) {
						line = pyRStrip(line[:len(line)-1])
					} else {
						continuedFor = ""
					}
					emacsVars[variable] += " " + line
					continue
				}
				variable, value, found := strings.Cut(line, ":")
				if !found {
					continue
				}
				// Do NOT lowercase the variable name: Emacs only allows
				// "mode" in this block.
				value = pyStrip(value)
				if strings.HasSuffix(value, `\`) {
					value = pyRStrip(value[:len(value)-1])
					continuedFor = variable
				} else {
					continuedFor = ""
				}
				emacsVars[variable] = value
			}
		}
	}

	// Unquote values.
	for k, v := range emacsVars {
		if len(v) > 1 && strings.HasPrefix(v, `"`) && strings.HasSuffix(v, `"`) {
			emacsVars[k] = v[1 : len(v)-1]
		}
	}

	return emacsVars
}
