package jinja

import (
	"regexp"
	"sort"
	"strings"
)

// pySpaceClass is the \s class of Python's re for str patterns: ASCII
// whitespace plus the Unicode whitespace CPython matches.
const pySpaceClass = `\s\x{000b}\x{0085}\x{00a0}\x{001c}-\x{001f}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`

var urlizeHTTPRe = regexp.MustCompile(`(?i)^(` +
	`(https?://|www\.)(([\p{L}\p{N}_%-]+\.)+)?([a-z]{2,63}|xn--[\p{L}\p{N}_%-]{2,59})` +
	`|([\p{L}\p{N}_%-]{2,63}\.)+(com|net|int|edu|gov|org|info|mil)` +
	`|(https?://)((\d{1,3})(\.\d{1,3}){3}|(\[([0-9a-f]{0,4}:){2}([0-9a-f]{0,4}:?){1,6}\]))` +
	`)(:\d{1,5})?([/?#][^` + pySpaceClass + `]*)?$`)

var urlizeEmailRe = regexp.MustCompile(`^[^` + pySpaceClass + `]+@[\p{L}\p{N}_][\p{L}\p{N}_.-]*\.[\p{L}\p{N}_]+$`)

// pySRe is the \s class of Python's re for str.
var pyWhitespaceRe = regexp.MustCompile(`[` + pySpaceClass + `]+`)

var urlizeLeadRe = regexp.MustCompile(`^([(<]|&lt;)+`)
var urlizeTailRe = regexp.MustCompile(`([)>.,\n]|&gt;)+$`)

// filterUrlize implements do_urlize.
func filterUrlize(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	sv, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	trimURLLimit := -1
	if v, ok := kw.Get(mkStr("trim_url_limit")); ok && v != nil && !isNone(v) {
		if n, err2 := indexValue(v); err2 == nil {
			trimURLLimit = int(n)
		}
	}
	nofollow := kwBool(kw, "nofollow")
	targetV, _ := kw.Get(mkStr("target"))
	relV, _ := kw.Get(mkStr("rel"))
	extraV, hasExtra := kw.Get(mkStr("extra_schemes"))

	relParts := map[string]bool{}
	if relV != nil && !isNone(relV) {
		for _, part := range strings.Fields(strOf(relV)) {
			relParts[part] = true
		}
	}
	if nofollow {
		relParts["nofollow"] = true
	}
	// the policy urlize.rel defaults to "noopener"
	relParts["noopener"] = true
	rel := joinSortedSet(relParts)

	target := ""
	if targetV != nil && !isNone(targetV) {
		target = strOf(targetV)
	}

	var extraSchemes []string
	if hasExtra && extraV != nil && !isNone(extraV) {
		items, err := iterableOf(c, extraV)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			extraSchemes = append(extraSchemes, strOf(item))
		}
	}
	for _, scheme := range extraSchemes {
		if !uriSchemeRe.MatchString(scheme) {
			return nil, filterArgError("%s is not a valid URI scheme prefix.", quoteStr(scheme))
		}
	}
	rv := urlize(sv.(strT).s, trimURLLimit, rel, target, extraSchemes)
	if c.evalCtx.autoescape() {
		return mkMk(rv), nil
	}
	return mkStr(rv), nil
}

func joinSortedSet(set map[string]bool) string {
	var parts []string
	for k := range set {
		parts = append(parts, k)
	}
	sort.Strings(parts)
	return strings.Join(parts, " ")
}

var uriSchemeRe = regexp.MustCompile(`^([\p{L}\p{N}_.+-]{2,}:(/){0,2})$`)

// urlize implements utils.urlize.
func urlize(text string, trimURLLimit int, rel, target string, extraSchemes []string) string {
	trimURL := func(x string) string {
		if trimURLLimit >= 0 && len(x) > trimURLLimit {
			return x[:trimURLLimit] + "..."
		}
		return x
	}
	words := splitKeepSep(pyWhitespaceRe, escapeHTML(strOf(mkStr(text))))
	relAttr := ""
	if rel != "" {
		relAttr = ` rel="` + escapeHTML(rel) + `"`
	}
	targetAttr := ""
	if target != "" {
		targetAttr = ` target="` + escapeHTML(target) + `"`
	}
	for i, word := range words {
		head, middle, tail := "", word, ""
		if m := urlizeLeadRe.FindString(middle); m != "" {
			head = m
			middle = middle[len(m):]
		}
		if strings.HasSuffix(middle, ")") || strings.HasSuffix(middle, ">") ||
			strings.HasSuffix(middle, ".") || strings.HasSuffix(middle, ",") ||
			strings.HasSuffix(middle, "\n") || strings.HasSuffix(middle, "&gt;") {
			if m := urlizeTailRe.FindString(middle); m != "" {
				tail = m
				middle = middle[:len(middle)-len(m)]
			}
		}
		for _, pair := range [][2]string{{"(", ")"}, {"<", ">"}, {"&lt;", "&gt;"}} {
			startChar, endChar := pair[0], pair[1]
			startCount := strings.Count(middle, startChar)
			if startCount <= strings.Count(middle, endChar) {
				continue
			}
			for k := 0; k < minInt(startCount, strings.Count(tail, endChar)); k++ {
				endIndex := strings.Index(tail, endChar) + len(endChar)
				middle += tail[:endIndex]
				tail = tail[endIndex:]
			}
		}
		if urlizeHTTPRe.MatchString(middle) {
			if strings.HasPrefix(middle, "https://") || strings.HasPrefix(middle, "http://") {
				middle = `<a href="` + middle + `"` + relAttr + targetAttr + `>` +
					trimURL(middle) + `</a>`
			} else {
				middle = `<a href="https://` + middle + `"` + relAttr + targetAttr + `>` +
					trimURL(middle) + `</a>`
			}
		} else if strings.HasPrefix(middle, "mailto:") && urlizeEmailRe.MatchString(middle[7:]) {
			middle = `<a href="` + middle + `">` + middle[7:] + `</a>`
		} else if strings.Contains(middle, "@") && !strings.HasPrefix(middle, "www.") &&
			!strings.HasPrefix(middle, "@") && !strings.Contains(middle, ":") &&
			urlizeEmailRe.MatchString(middle) {
			middle = `<a href="mailto:` + middle + `">` + middle + `</a>`
		} else {
			for _, scheme := range extraSchemes {
				if middle != scheme && strings.HasPrefix(middle, scheme) {
					middle = `<a href="` + middle + `"` + relAttr + targetAttr + `>` +
						middle + `</a>`
					break
				}
			}
		}
		words[i] = head + middle + tail
	}
	return strings.Join(words, "")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// splitKeepSep splits keeping the separator matches.
func splitKeepSep(re *regexp.Regexp, s string) []string {
	var out []string
	last := 0
	for _, loc := range re.FindAllStringIndex(s, -1) {
		if loc[0] > last {
			out = append(out, s[last:loc[0]])
		}
		out = append(out, s[loc[0]:loc[1]])
		last = loc[1]
	}
	if last < len(s) {
		out = append(out, s[last:])
	}
	if len(out) == 0 && s != "" {
		out = append(out, s)
	}
	return out
}

// filterXmlattr implements do_xmlattr.
func filterXmlattr(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	autospace := true
	if v, ok := kw.Get(mkStr("autospace")); ok {
		autospace = truthyOf(v)
	}
	d, ok := pos[0].(*Dict)
	if !ok {
		if isUndefined(pos[0]) {
			return nil, pos[0].(*undefinedT).fail(nil)
		}
		return nil, attrErr(pos[0], "items")
	}
	var items []string
	for _, p := range d.pairs() {
		if isNone(p.val) || isUndefined(p.val) {
			continue
		}
		key := strOf(p.key)
		if xmlAttrKeyRe.MatchString(key) {
			return nil, valueError("Invalid character in attribute name: %s", quoteStr(key))
		}
		ev, err := escapeValue(p.val)
		if err != nil {
			return nil, err
		}
		items = append(items, escapeHTML(key)+`="`+strOf(ev)+`"`)
	}
	rv := strings.Join(items, " ")
	if autospace && rv != "" {
		rv = " " + rv
	}
	if c.evalCtx.autoescape() {
		return mkMk(rv), nil
	}
	return mkStr(rv), nil
}

var xmlAttrKeyRe = regexp.MustCompile(`[\s/>=]`)
