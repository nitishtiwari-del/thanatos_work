package jinja

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// urlQuote is jinja2.utils.url_quote.
func urlQuote(s string, forQS bool) string {
	safe := "/"
	if forQS {
		safe = ""
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '_' || c == '.' || c == '-' || c == '~' || strings.IndexByte(safe, c) >= 0:
			b.WriteByte(c)
		case forQS && c == ' ':
			b.WriteByte('+')
		default:
			const hex = "0123456789ABCDEF"
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
		}
	}
	return b.String()
}

// stripTags is markupsafe.Markup.striptags.
func stripTags(value string) string {
	for {
		start := strings.Index(value, "<!--")
		if start < 0 {
			break
		}
		end := strings.Index(value[start:], "-->")
		if end < 0 {
			break
		}
		value = value[:start] + value[start+end+3:]
	}
	for {
		start := strings.IndexByte(value, '<')
		if start < 0 {
			break
		}
		end := strings.IndexByte(value[start:], '>')
		if end < 0 {
			break
		}
		value = value[:start] + value[start+end+1:]
	}
	value = strings.Join(pySplitWhitespace(value, -1), " ")
	return htmlUnescape(value)
}

var namedEntities = map[string]string{
	"amp": "&", "lt": "<", "gt": ">", "quot": "\"", "apos": "'", "nbsp": "\u00a0",
	"copy": "\u00a9", "reg": "\u00ae", "trade": "\u2122", "hellip": "\u2026",
	"mdash": "\u2014", "ndash": "\u2013", "lsquo": "\u2018", "rsquo": "\u2019",
	"ldquo": "\u201c", "rdquo": "\u201d", "bull": "\u2022", "dagger": "\u2020",
	"euro": "\u20ac", "pound": "\u00a3", "yen": "\u00a5", "cent": "\u00a2",
	"sect": "\u00a7", "para": "\u00b6", "middot": "\u00b7", "laquo": "\u00ab",
	"raquo": "\u00bb", "times": "\u00d7", "divide": "\u00f7", "deg": "\u00b0",
	"plusmn": "\u00b1", "frac12": "\u00bd", "frac14": "\u00bc", "frac34": "\u00be",
	"sup2": "\u00b2", "sup3": "\u00b3", "micro": "\u00b5", "alpha": "\u03b1",
	"beta": "\u03b2", "gamma": "\u03b3", "pi": "\u03c0", "sigma": "\u03c3",
	"omega": "\u03c9", "infin": "\u221e", "ne": "\u2260", "le": "\u2264",
	"ge": "\u2265", "larr": "\u2190", "rarr": "\u2192", "uarr": "\u2191",
	"darr": "\u2193", "harr": "\u2194", "spades": "\u2660", "clubs": "\u2663",
	"hearts": "\u2665", "diams": "\u2666", "sbquo": "\u201a", "bdquo": "\u201e",
	"dollar": "$", "lbrace": "{", "rbrace": "}", "excl": "!", "num": "#",
	"percnt": "%", "lpar": "(", "rpar": ")", "ast": "*", "plus": "+", "comma": ",",
	"period": ".", "sol": "/", "colon": ":", "semi": ";", "equals": "=", "quest": "?",
	"commat": "@", "lsqb": "[", "bsol": "\\", "rsqb": "]", "Hat": "^", "lowbar": "_",
	"grave": "`", "verbar": "|", "tilde": "~",
}

// htmlUnescape is html.unescape for the entities templates commonly use.
func htmlUnescape(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		rest := s[i+1:]
		if strings.HasPrefix(rest, "#") {
			j := 1
			hex := false
			if j < len(rest) && (rest[j] == 'x' || rest[j] == 'X') {
				hex = true
				j++
			}
			start := j
			for j < len(rest) && isEntityDigit(rest[j], hex) {
				j++
			}
			if j > start {
				val := 0
				for _, c := range rest[start:j] {
					if hex {
						val = val*16 + hexVal(c)
					} else {
						val = val*10 + int(c-'0')
					}
				}
				if val == 0 || val > 0x10FFFF {
					val = 0xFFFD
				}
				b.WriteRune(rune(val))
				i += 1 + j
				if i < len(s) && s[i] == ';' {
					i++
				}
				continue
			}
			b.WriteByte('&')
			i++
			continue
		}
		j := 0
		for j < len(rest) && (isASCIILetter(rest[j]) || isDigitByte(rest[j])) {
			j++
		}
		matched := ""
		matchLen := 0
		for k := j; k > 0; k-- {
			name := rest[:k]
			if repl, ok := namedEntities[name]; ok {
				matched = repl
				matchLen = k
				break
			}
		}
		if matched != "" {
			b.WriteString(matched)
			i += 1 + matchLen
			if i < len(s) && s[i] == ';' {
				i++
			}
			continue
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

func isEntityDigit(c byte, hex bool) bool {
	if hex {
		return isHexByte(c)
	}
	return isDigitByte(c)
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// wordCount counts runs of word characters, as the \w+ regex does.
func wordCount(s string) int {
	count := 0
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

var httpRe = regexp.MustCompile(`(?i)^((https?://|www\.)(([0-9A-Za-z_%-]+\.)+)?([a-z]{2,63}|xn--[0-9A-Za-z_%]{2,59})|([0-9A-Za-z_%-]{2,63}\.)+(com|net|int|edu|gov|org|info|mil)|(https?://)((([0-9]{1,3})(\.[0-9]{1,3}){3})|(\[([0-9a-f]{0,4}:){2}([0-9a-f]{0,4}:?){1,6}\])))(:[0-9]{1,5})?([/?#]\S*)?$`)

var emailRe = regexp.MustCompile(`^\S+@[0-9A-Za-z_][0-9A-Za-z_.-]*\.[0-9A-Za-z_]+$`)

var uriSchemeRe = regexp.MustCompile(`^[0-9A-Za-z_.+-]{2,}:(/){0,2}$`)

func validURIScheme(s string) bool { return uriSchemeRe.MatchString(s) }

var leadRe = regexp.MustCompile(`^([(<]|&lt;)+`)
var trailRe = regexp.MustCompile(`([)>.,\n]|&gt;)+$`)

// urlizeText is jinja2.utils.urlize.
func urlizeText(original Value, text string, trimLimit int, rel, target string, extraSchemes []string) string {
	escaped, err := escapeValue(original)
	if err != nil {
		return text
	}
	src, _ := asString(escaped)
	words := splitKeepWhitespace(src)
	relAttr := ""
	if rel != "" {
		relAttr = ` rel="` + escapeString(rel) + `"`
	}
	targetAttr := ""
	if target != "" {
		targetAttr = ` target="` + escapeString(target) + `"`
	}
	trimURL := func(x string) string {
		if trimLimit >= 0 && len([]rune(x)) > trimLimit {
			return string([]rune(x)[:trimLimit]) + "..."
		}
		return x
	}
	for i, word := range words {
		head, middle, tail := "", word, ""
		if m := leadRe.FindString(middle); m != "" {
			head = m
			middle = middle[len(m):]
		}
		if strings.HasSuffix(middle, ")") || strings.HasSuffix(middle, ">") ||
			strings.HasSuffix(middle, ".") || strings.HasSuffix(middle, ",") ||
			strings.HasSuffix(middle, "\n") || strings.HasSuffix(middle, "&gt;") {
			if m := trailRe.FindString(middle); m != "" {
				tail = m
				middle = middle[:len(middle)-len(m)]
			}
		}
		for _, pair := range [][2]string{{"(", ")"}, {"<", ">"}, {"&lt;", "&gt;"}} {
			startCount := strings.Count(middle, pair[0])
			if startCount <= strings.Count(middle, pair[1]) {
				continue
			}
			n := startCount
			if c := strings.Count(tail, pair[1]); c < n {
				n = c
			}
			for k := 0; k < n; k++ {
				endIndex := strings.Index(tail, pair[1]) + len(pair[1])
				middle += tail[:endIndex]
				tail = tail[endIndex:]
			}
		}
		switch {
		case httpRe.MatchString(middle):
			if strings.HasPrefix(middle, "https://") || strings.HasPrefix(middle, "http://") {
				middle = `<a href="` + middle + `"` + relAttr + targetAttr + `>` + trimURL(middle) + `</a>`
			} else {
				middle = `<a href="https://` + middle + `"` + relAttr + targetAttr + `>` + trimURL(middle) + `</a>`
			}
		case strings.HasPrefix(middle, "mailto:") && emailRe.MatchString(middle[7:]):
			middle = `<a href="` + middle + `">` + middle[7:] + `</a>`
		case strings.Contains(middle, "@") && !strings.HasPrefix(middle, "www.") &&
			!strings.HasPrefix(middle, "@") && !strings.Contains(middle, ":") &&
			emailRe.MatchString(middle):
			middle = `<a href="mailto:` + middle + `">` + middle + `</a>`
		default:
			for _, scheme := range extraSchemes {
				if middle != scheme && strings.HasPrefix(middle, scheme) {
					middle = `<a href="` + middle + `"` + relAttr + targetAttr + `>` + middle + `</a>`
					break
				}
			}
		}
		words[i] = head + middle + tail
	}
	return strings.Join(words, "")
}

// splitKeepWhitespace splits on whitespace runs, keeping the separators, as
// “re.split(r"(\s+)", text)“ does.
func splitKeepWhitespace(s string) []string {
	var out []string
	runes := []rune(s)
	i := 0
	start := 0
	for i < len(runes) {
		if isPySpaceRune(runes[i]) {
			out = append(out, string(runes[start:i]))
			j := i
			for j < len(runes) && isPySpaceRune(runes[j]) {
				j++
			}
			out = append(out, string(runes[i:j]))
			i = j
			start = i
			continue
		}
		i++
	}
	out = append(out, string(runes[start:]))
	return out
}

// textWrap is textwrap.wrap with expand_tabs and replace_whitespace disabled.
func textWrap(text string, width int, breakLongWords, breakOnHyphens bool) ([]string, error) {
	if width <= 0 {
		return nil, valueErrorf("invalid width %d (must be > 0)", width)
	}
	chunks := wrapChunks(text, breakOnHyphens)
	// reversed stack
	var stack []string
	for i := len(chunks) - 1; i >= 0; i-- {
		stack = append(stack, chunks[i])
	}
	var lines []string
	for len(stack) > 0 {
		var curLine []string
		curLen := 0
		if strings.TrimFunc(stack[len(stack)-1], isPySpaceRune) == "" && len(lines) > 0 {
			stack = stack[:len(stack)-1]
		}
		for len(stack) > 0 {
			l := len([]rune(stack[len(stack)-1]))
			if curLen+l <= width {
				curLine = append(curLine, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
				curLen += l
			} else {
				break
			}
		}
		if len(stack) > 0 && len([]rune(stack[len(stack)-1])) > width {
			spaceLeft := width - curLen
			if width < 1 {
				spaceLeft = 1
			}
			if breakLongWords {
				chunk := stack[len(stack)-1]
				runes := []rune(chunk)
				end := spaceLeft
				if breakOnHyphens && len(runes) > spaceLeft {
					hyphen := lastIndexRune(runes[:spaceLeft], '-')
					if hyphen > 0 && anyNotHyphen(runes[:hyphen]) {
						end = hyphen + 1
					}
				}
				if end > len(runes) {
					end = len(runes)
				}
				curLine = append(curLine, string(runes[:end]))
				stack[len(stack)-1] = string(runes[end:])
			} else if len(curLine) == 0 {
				curLine = append(curLine, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			curLen = 0
			for _, c := range curLine {
				curLen += len([]rune(c))
			}
		}
		if len(curLine) > 0 && strings.TrimFunc(curLine[len(curLine)-1], isPySpaceRune) == "" {
			curLen -= len([]rune(curLine[len(curLine)-1]))
			curLine = curLine[:len(curLine)-1]
		}
		if len(curLine) > 0 {
			lines = append(lines, strings.Join(curLine, ""))
		}
	}
	return lines, nil
}

func lastIndexRune(runes []rune, r rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] == r {
			return i
		}
	}
	return -1
}

func anyNotHyphen(runes []rune) bool {
	for _, r := range runes {
		if r != '-' {
			return true
		}
	}
	return false
}

func isWrapLetter(r rune) bool {
	return (unicode.IsLetter(r) || r == '_') || unicode.IsMark(r)
}

// wrapChunks splits text into the chunks textwrap's wordsep regexes produce.
func wrapChunks(text string, breakOnHyphens bool) []string {
	runes := []rune(text)
	var chunks []string
	i := 0
	for i < len(runes) {
		if isPySpaceRune(runes[i]) {
			j := i
			for j < len(runes) && isPySpaceRune(runes[j]) {
				j++
			}
			chunks = append(chunks, string(runes[i:j]))
			i = j
			continue
		}
		j := i
		for j < len(runes) && !isPySpaceRune(runes[j]) {
			j++
		}
		word := runes[i:j]
		if breakOnHyphens {
			chunks = append(chunks, splitHyphenated(word)...)
		} else {
			chunks = append(chunks, string(word))
		}
		i = j
	}
	return chunks
}

// splitHyphenated splits a word after hyphens where textwrap would.
func splitHyphenated(word []rune) []string {
	var out []string
	start := 0
	// em-dashes separate words
	for i := 0; i < len(word); i++ {
		if word[i] != '-' {
			continue
		}
		// count the hyphen run
		j := i
		for j < len(word) && word[j] == '-' {
			j++
		}
		runLen := j - i
		if runLen >= 2 {
			if i > start {
				out = append(out, string(word[start:i]))
			}
			out = append(out, string(word[i:j]))
			start = j
			i = j - 1
			continue
		}
		// single hyphen: break after it when surrounded by letters
		if i-start >= 2 && isWrapLetter(word[i-1]) && isWrapLetter(word[i-2]) &&
			i+2 < len(word)+1 && hyphenLookahead(word[i+1:]) {
			out = append(out, string(word[start:i+1]))
			start = i + 1
		}
	}
	if start < len(word) {
		out = append(out, string(word[start:]))
	}
	return out
}

func hyphenLookahead(rest []rune) bool {
	if len(rest) < 2 {
		return false
	}
	if !isWrapLetter(rest[0]) {
		return false
	}
	if isWrapLetter(rest[1]) {
		return true
	}
	return rest[1] == '-' && len(rest) > 2 && isWrapLetter(rest[2])
}

// jsonDumps is json.dumps with ensure_ascii, optional indent and sort_keys.
func jsonDumps(v Value, indent int, sortKeys bool) (string, error) {
	var b strings.Builder
	if err := jsonWrite(&b, v, indent, sortKeys, 0); err != nil {
		return "", err
	}
	return b.String(), nil
}

func jsonWrite(b *strings.Builder, v Value, indent int, sortKeys bool, level int) error {
	newline := func(l int) {
		if indent >= 0 {
			b.WriteString("\n")
			b.WriteString(strings.Repeat(" ", indent*l))
		}
	}
	itemSep := ", "
	if indent >= 0 {
		itemSep = ","
	}
	switch t := v.(type) {
	case noneVal:
		b.WriteString("null")
	case boolVal:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case intVal:
		if err := intDigitCheck(t.i); err != nil {
			return err
		}
		b.WriteString(t.i.String())
	case floatVal:
		f := float64(t)
		switch {
		case math.IsNaN(f):
			b.WriteString("NaN")
		case math.IsInf(f, 1):
			b.WriteString("Infinity")
		case math.IsInf(f, -1):
			b.WriteString("-Infinity")
		default:
			b.WriteString(formatFloatRepr(f))
		}
	case strVal:
		b.WriteString(jsonQuote(t.s))
	case *listVal:
		return jsonWriteSeq(b, t.items, indent, sortKeys, level, itemSep, newline)
	case *tupleVal:
		return jsonWriteSeq(b, t.items, indent, sortKeys, level, itemSep, newline)
	case *Dict:
		if t.Len() == 0 {
			b.WriteString("{}")
			return nil
		}
		b.WriteString("{")
		keys := make([]int, 0, t.Len())
		for i := range t.keys {
			keys = append(keys, i)
		}
		if sortKeys {
			var sortErr error
			sort.SliceStable(keys, func(x, y int) bool {
				if sortErr != nil {
					return false
				}
				c, err := pyOrder(t.keys[keys[x]], t.keys[keys[y]], "lt")
				if err != nil {
					sortErr = err
					return false
				}
				return c < 0
			})
			if sortErr != nil {
				return sortErr
			}
		}
		for n, idx := range keys {
			if n > 0 {
				b.WriteString(itemSep)
			}
			newline(level + 1)
			key, err := jsonKey(t.keys[idx])
			if err != nil {
				return err
			}
			b.WriteString(key)
			b.WriteString(": ")
			if err := jsonWrite(b, t.values[idx], indent, sortKeys, level+1); err != nil {
				return err
			}
		}
		newline(level)
		b.WriteString("}")
	case *undefinedVal:
		return typeErrorf("Object of type %s is not JSON serializable", t.className())
	default:
		return typeErrorf("Object of type %s is not JSON serializable", TypeName(v))
	}
	return nil
}

func jsonWriteSeq(b *strings.Builder, items []Value, indent int, sortKeys bool, level int, itemSep string, newline func(int)) error {
	if len(items) == 0 {
		b.WriteString("[]")
		return nil
	}
	b.WriteString("[")
	for i, item := range items {
		if i > 0 {
			b.WriteString(itemSep)
		}
		newline(level + 1)
		if err := jsonWrite(b, item, indent, sortKeys, level+1); err != nil {
			return err
		}
	}
	newline(level)
	b.WriteString("]")
	return nil
}

func jsonKey(v Value) (string, error) {
	switch t := v.(type) {
	case strVal:
		return jsonQuote(t.s), nil
	case intVal:
		return jsonQuote(t.i.String()), nil
	case boolVal:
		if t {
			return jsonQuote("true"), nil
		}
		return jsonQuote("false"), nil
	case noneVal:
		return jsonQuote("null"), nil
	case floatVal:
		return jsonQuote(formatFloatRepr(float64(t))), nil
	}
	return "", typeErrorf("keys must be str, int, float, bool or None, not %s", TypeName(v))
}

func jsonQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case '\b':
			b.WriteString("\\b")
		case '\f':
			b.WriteString("\\f")
		default:
			switch {
			case r < 0x20:
				b.WriteString("\\u" + leftPad(strings.ToLower(itoaHex(int(r))), 4))
			case r < 0x7f:
				b.WriteRune(r)
			case r <= 0xFFFF:
				b.WriteString("\\u" + leftPad(strings.ToLower(itoaHex(int(r))), 4))
			default:
				v := int(r) - 0x10000
				hi := 0xD800 + (v >> 10)
				lo := 0xDC00 + (v & 0x3FF)
				b.WriteString("\\u" + leftPad(strings.ToLower(itoaHex(hi)), 4))
				b.WriteString("\\u" + leftPad(strings.ToLower(itoaHex(lo)), 4))
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func itoaHex(i int) string {
	const digits = "0123456789abcdef"
	if i == 0 {
		return "0"
	}
	var buf []byte
	for i > 0 {
		buf = append([]byte{digits[i%16]}, buf...)
		i /= 16
	}
	return string(buf)
}

// pformat is pprint.pformat with the default width of 80 and sorted dicts.
func pformat(v Value) string {
	return pformatIndent(v, 0)
}

func pformatIndent(v Value, indent int) string {
	flat := reprSorted(v)
	if len(flat)+indent <= 80 || !isPFormatContainer(v) {
		return flat
	}
	switch t := v.(type) {
	case *listVal:
		return pformatSeq(t.items, indent, "[", "]")
	case *tupleVal:
		if len(t.items) == 1 {
			return "(" + pformatIndent(t.items[0], indent+1) + ",)"
		}
		return pformatSeq(t.items, indent, "(", ")")
	case *Dict:
		keys := sortedDictIndices(t)
		var parts []string
		for _, i := range keys {
			key := reprSorted(t.keys[i])
			parts = append(parts, key+": "+pformatIndent(t.values[i], indent+len(key)+2+1))
		}
		return "{" + strings.Join(parts, ",\n"+strings.Repeat(" ", indent+1)) + "}"
	}
	return flat
}

func pformatSeq(items []Value, indent int, open, close string) string {
	var parts []string
	for _, item := range items {
		parts = append(parts, pformatIndent(item, indent+1))
	}
	return open + strings.Join(parts, ",\n"+strings.Repeat(" ", indent+1)) + close
}

func isPFormatContainer(v Value) bool {
	switch t := v.(type) {
	case *listVal:
		return len(t.items) > 0
	case *tupleVal:
		return len(t.items) > 0
	case *Dict:
		return t.Len() > 0
	}
	return false
}

func sortedDictIndices(d *Dict) []int {
	idx := make([]int, 0, d.Len())
	for i := range d.keys {
		idx = append(idx, i)
	}
	sort.SliceStable(idx, func(x, y int) bool {
		c, err := pyOrder(d.keys[idx[x]], d.keys[idx[y]], "lt")
		if err != nil {
			return false
		}
		return c < 0
	})
	return idx
}

// reprSorted is repr() with dict keys sorted, as pprint formats them.
func reprSorted(v Value) string {
	switch t := v.(type) {
	case *Dict:
		idx := sortedDictIndices(t)
		parts := make([]string, 0, len(idx))
		for _, i := range idx {
			parts = append(parts, reprSorted(t.keys[i])+": "+reprSorted(t.values[i]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *listVal:
		parts := make([]string, 0, len(t.items))
		for _, item := range t.items {
			parts = append(parts, reprSorted(item))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *tupleVal:
		parts := make([]string, 0, len(t.items))
		for _, item := range t.items {
			parts = append(parts, reprSorted(item))
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	return Repr(v)
}
