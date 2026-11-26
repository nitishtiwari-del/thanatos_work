package markdown2

import (
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

var (
	keyValListPat      = pyre.MustCompile(`^-[ \t]*([^\n]*)(?:\n((?:[ \t]+[^\n]+\n?)+))?`, pyre.MultiLine)
	keyValDictPat      = pyre.MustCompile(`^([^:\n]+)[ \t]*:[ \t]*([^\n]*)(?:((?:\n[ \t]+[^\n]+)+))?`, pyre.MultiLine)
	metaDataFencePat   = pyre.MustCompile(`^---[\ \t]*\n`, pyre.MultiLine)
	metaDataNewlinePat = pyre.MustCompile(`^\n`, pyre.MultiLine)
	metaDataPattern    = pyre.MustCompile(`
        ^(?:---[\ \t]*\n)?(  # optional opening fence
            (?:
                [ \t]*[^\s:\r\n][^:\r\n]*:(?:\n+[ \t]+.*)+  # indented lists
            )|(?:
                [ \t]*[^\s:\r\n][^:\r\n]*:\s+>(?:\n+[ \t]+.*)+  # multiline long descriptions
            )|(?:
                [ \t]*[^\s:\r\n][^:\r\n]*:[^\n]*\n?  # simple key:value pair, leading spaces allowed
            )
        )(?:---[\ \t]*\n)?  # optional closing fence
        `, pyre.MultiLine|pyre.Verbose)
)

// extractMetadata mirrors _extract_metadata.
func (c *Converter) extractMetadata(text string) (string, error) {
	c.metadata = newOrderedAnyMap()
	pat := strings.ReplaceAll(strings.ReplaceAll(metaDataPattern.Pattern(),
		"{0}", `(?:---[\ \t]*\n)?`),
		"{1}", `[ \t]*[^\s:\r\n][^:\r\n]*`)
	patRe, err := pyre.Compile(pat, pyre.MultiLine|pyre.Verbose)
	if err != nil {
		return "", err
	}
	var metadataContent, tail string
	if strings.HasPrefix(text, "---") {
		fenceSplits := metaDataFencePat.Split(text, 2)
		if len(fenceSplits) < 3 {
			return text, nil
		}
		metadataContent = fenceSplits[1]
		tail = fenceSplits[2]
	} else {
		metadataSplit := metaDataNewlinePat.Split(text, 1)
		metadataContent = metadataSplit[0]
		if len(metadataSplit) > 1 {
			tail = metadataSplit[1]
		}
	}
	var match []string
	for _, m := range patRe.FindAll(metadataContent, 0, -1) {
		match = append(match, m.Text())
	}
	if len(match) == 0 {
		return text, nil
	}
	for _, item := range match {
		parts := strings.SplitN(item, ":", 2)
		k := parts[0]
		v := ""
		if len(parts) > 1 {
			v = parts[1]
		}
		switch {
		case strings.HasPrefix(v, " >\n"):
			c.metadata.Set(pyStrip(k), pyStrip(dedent(v[3:], false)))
		case v == "\n":
			c.metadata.Set(pyStrip(k), "")
		case strings.HasPrefix(v, "\n"):
			c.metadata.Set(pyStrip(k), parseStructuredValue(v, v))
		default:
			c.metadata.Set(pyStrip(k), pyStrip(v))
		}
	}
	return tail, nil
}

// parseStructuredValue mirrors parse_structured_value.
func parseStructuredValue(value, v string) any {
	vs := pyLStrip(value)
	prefixLen := len(value) - len(vs)
	// The original references the outer loop's `v` when slicing the prefix
	// to replace, and str.replace replaces every occurrence.
	prefix := v
	if prefixLen < len(prefix) {
		prefix = prefix[:prefixLen]
	}
	vs = strings.Replace(value, prefix, "\n", -1)[1:]

	if strings.HasPrefix(vs, "-") {
		var r []any
		for _, m := range keyValListPat.FindAllSubmatch(vs, 0, -1) {
			val, block := m[0], m[1]
			if val != "" && block == "" {
				r = append(r, pyStrip(val))
			} else if val == ">" && block != "" {
				r = append(r, pyStrip(block))
			} else if val == "" && block != "" {
				r = append(r, parseStructuredValue(block, v))
			}
		}
		return r
	}
	out := make(map[string]any)
	for _, m := range keyValDictPat.FindAllSubmatch(vs, 0, -1) {
		key := pyStrip(m[0])
		if m[1] != "" {
			out[key] = pyStrip(m[1])
		} else {
			out[key] = parseStructuredValue(m[2], v)
		}
	}
	return out
}

// metadataMap converts the metadata into the Result map, mirroring the dict
// the original builds.
func (c *Converter) metadataMap() map[string]any {
	if c.metadata == nil || c.metadata.Len() == 0 {
		return nil
	}
	out := make(map[string]any, c.metadata.Len())
	for _, item := range c.metadata.Items() {
		out[item.Key] = item.Val
	}
	return out
}

// emacsVarsOnelinerSub mirrors _emacs_vars_oneliner_sub.
func (c *Converter) emacsVarsOnelinerSub(m *pyre.Match) string {
	if pyStrip(m.Group(1)) == "-*-" && pyStrip(m.Group(4)) == "-*-" {
		leadWS := matchAtStart(emacsLeadWSRe, m.Group(1))
		tailWS := searchText(trailingWSRe, m.Group(4))
		return leadWS + "<!-- -*- " + pyStrip(m.Group(2)) + " -*- -->" + tailWS
	}
	return m.Text()
}

var trailingWSRe = pyre.MustCompile(`\s*$`, 0)

// emacsLeadWSRe matches the leading whitespace of an emacs marker,
// which includes newlines, like the original's re.findall(r"\s*", ...).
var emacsLeadWSRe = pyre.MustCompile(`^\s*`, 0)

// searchText returns the first match of re in s, or "".
func searchText(re *pyre.Regexp, s string) string {
	if m := re.Search(s, 0, -1); m != nil {
		return m.Text()
	}
	return ""
}

// getEmacsVars mirrors _get_emacs_vars.
func (c *Converter) getEmacsVars(text string) map[string]string {
	emacsVars := map[string]string{}
	const size = 8192
	head := text
	if len(head) > size {
		head = head[:size]
	}
	if strings.Contains(head, "-*-") {
		if m := emacsOnelinerVarsPat.Search(head, 0, -1); m != nil {
			emacsVarsStr := m.Group(2)
			var strs []string
			for _, s := range strings.Split(emacsVarsStr, ";") {
				if pyStrip(s) != "" {
					strs = append(strs, pyStrip(s))
				}
			}
			if len(strs) == 1 && !strings.Contains(strs[0], ":") {
				emacsVars["mode"] = pyStrip(strs[0])
			} else {
				for _, ev := range strs {
					i := strings.Index(ev, ":")
					if i < 0 {
						continue
					}
					emacsVars[pyLower(ev[:i])] = pyStrip(ev[i+1:])
				}
			}
		}
	}
	tail := text
	if len(tail) > size {
		tail = tail[len(tail)-size:]
	}
	if strings.Contains(tail, "Local Variables") {
		if m := emacsLocalVarsPat.Search(tail, 0, -1); m != nil {
			prefix, _ := m.NamedGroup("prefix")
			suffix, _ := m.NamedGroup("suffix")
			content, _ := m.NamedGroup("content")
			lines := pySplitLines(content, false)
			valid := true
			for i, line := range lines {
				if !strings.HasPrefix(line, prefix) {
					valid = false
					break
				}
				if i != len(lines)-1 && !strings.HasSuffix(line, suffix) {
					valid = false
					break
				}
			}
			if !valid {
				return map[string]string{}
			}
			continuedFor := ""
			for _, line := range lines[:len(lines)-1] {
				if prefix != "" {
					line = line[len(prefix):]
				}
				if suffix != "" && strings.HasSuffix(line, suffix) {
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
				} else {
					i := strings.Index(line, ":")
					if i < 0 {
						continue
					}
					variable := line[:i]
					value := pyStrip(line[i+1:])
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
	}
	for k, val := range emacsVars {
		if len(val) > 1 && strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`) {
			emacsVars[k] = val[1 : len(val)-1]
		}
	}
	return emacsVars
}

var emacsLocalVarsPat = pyre.MustCompile(`^
        (?P<prefix>(?:[^\r\n|\n|\r])*?)
        [\ \t]*Local\ Variables:[\ \t]*
        (?P<suffix>.*?)(?:\r\n|\n|\r)
        (?P<content>.*?\1End:)
        `, pyre.IgnoreCase|pyre.MultiLine|pyre.DotAll|pyre.Verbose)
