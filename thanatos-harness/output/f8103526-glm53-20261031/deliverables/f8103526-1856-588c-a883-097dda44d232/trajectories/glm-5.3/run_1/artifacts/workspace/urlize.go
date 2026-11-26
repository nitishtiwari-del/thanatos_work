package nunjucks

import (
	"math"
	"strings"
)

// filterUrlize implements the urlize filter, which turns URLs, email
// addresses and bare domains into links.
func filterUrlize(ctx *Context, args []Value) (Value, *jsError) {
	var v Value = Str("")
	if len(args) > 0 {
		v = args[0]
	}
	s := toString(normalize(v, Str("")))
	length := math.Inf(1)
	if len(args) > 1 && !isUndefined(args[1]) {
		n := toNumeric(args[1])
		if n == n && !math.IsInf(n, 0) {
			length = math.Floor(n)
		}
	}
	nofollow := len(args) > 2 && isBool(args[2]) && bool(args[2].(Bool))
	noFollowAttr := ""
	if nofollow {
		noFollowAttr = " rel=\"nofollow\""
	}

	var b strings.Builder
	for _, word := range splitOnWhitespace(s) {
		if word == "" {
			continue
		}
		possibleUrl := trimPunctuation(word)
		shortURL := possibleUrl
		if math.IsInf(length, 1) {
			shortURL = possibleUrl
		} else {
			shortURL = sliceByUnits(possibleUrl, 0, int(length))
		}
		switch {
		case hasPrefixFold(possibleUrl, "http://") || hasPrefixFold(possibleUrl, "https://"):
			b.WriteString("<a href=\"" + possibleUrl + "\"" + noFollowAttr + ">" + shortURL + "</a>")
		case strings.HasPrefix(possibleUrl, "www."):
			b.WriteString("<a href=\"http://" + possibleUrl + "\"" + noFollowAttr + ">" + shortURL + "</a>")
		case isEmailURL(possibleUrl):
			b.WriteString("<a href=\"mailto:" + possibleUrl + "\">" + possibleUrl + "</a>")
		case hasTLDURL(possibleUrl):
			b.WriteString("<a href=\"http://" + possibleUrl + "\"" + noFollowAttr + ">" + shortURL + "</a>")
		default:
			b.WriteString(word)
		}
	}
	return Str(b.String()), nil
}

// splitOnWhitespace splits a string keeping the whitespace runs, the way the
// split regular expression of the original does.
func splitOnWhitespace(s string) []string {
	var out []string
	var b strings.Builder
	inSpace := false
	start := 0
	_ = start
	for i := 0; i < len(s); i++ {
		c := s[i]
		space := c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
		if i == 0 {
			inSpace = space
			b.WriteByte(c)
			continue
		}
		if space != inSpace {
			out = append(out, b.String())
			b.Reset()
			inSpace = space
		}
		b.WriteByte(c)
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// trimPunctuation strips the leading and trailing punctuation the urlize
// regular expression allows around a URL.
func trimPunctuation(word string) string {
	s := word
	for {
		trimmed := false
		switch {
		case strings.HasPrefix(s, "("):
			s = s[1:]
			trimmed = true
		case strings.HasPrefix(s, "<"):
			s = s[1:]
			trimmed = true
		case strings.HasPrefix(s, "&lt;"):
			s = s[4:]
			trimmed = true
		}
		if !trimmed {
			break
		}
	}
	for {
		trimmed := false
		switch {
		case strings.HasSuffix(s, "&gt;"):
			// The regular expression of the original strips the whole entity.
			s = s[:len(s)-4]
			trimmed = true
		case strings.HasSuffix(s, "."), strings.HasSuffix(s, ","),
			strings.HasSuffix(s, ")"), strings.HasSuffix(s, "\n"):
			s = s[:len(s)-1]
			trimmed = true
		}
		if !trimmed {
			break
		}
	}
	return s
}

// hasPrefixFold reports whether s starts with prefix, ignoring case.
func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return strings.EqualFold(s[:len(prefix)], prefix)
}

// isEmailURL reports whether the string looks like an email address, using the
// same pattern as the original.
func isEmailURL(s string) bool {
	at := strings.IndexByte(s, '@')
	if at <= 0 || at != strings.LastIndexByte(s, '@') {
		return false
	}
	local := s[:at]
	if local == "" {
		return false
	}
	for _, r := range local {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune(".!#$%&'*+-/=?^`{|}~_", r):
		default:
			return false
		}
	}
	return hasEmailDomain(s[at+1:])
}

// hasEmailDomain reports whether the domain part of an email address matches
// the pattern of the original.
func hasEmailDomain(domain string) bool {
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for i, label := range labels {
		if label == "" {
			return false
		}
		for j, r := range label {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
				if i == len(labels)-1 && j == 0 && r >= '0' && r <= '9' {
					return false
				}
			case r == '-':
				if j == 0 || j == len(label)-1 {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

// hasTLDURL reports whether the string ends with one of the public suffixes
// the original recognises, followed by a separator.
func hasTLDURL(s string) bool {
	for _, tld := range []string{".org", ".net", ".com"} {
		idx := 0
		for {
			found := strings.Index(s[idx:], tld)
			if found == -1 {
				break
			}
			pos := idx + found + len(tld)
			if pos == len(s) || s[pos] == ':' || s[pos] == '/' {
				return true
			}
			idx = pos
		}
	}
	return false
}
