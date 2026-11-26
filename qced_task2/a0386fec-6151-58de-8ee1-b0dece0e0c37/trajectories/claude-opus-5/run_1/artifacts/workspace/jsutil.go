package twig

import (
	"math"
	"strings"
)

// replaceFirst implements String.prototype.replace with a string pattern,
// which only replaces the first occurrence.
func replaceFirst(s, old, new string) string {
	return strings.Replace(s, old, new, 1)
}

// replaceAllLiteral implements a global replace with a literal pattern.
func replaceAllLiteral(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}

// jsSplit implements String.prototype.split with a string separator.
func jsSplit(s, sep string) []string {
	if sep == "" {
		units := toUTF16(s)
		out := make([]string, len(units))
		for i, u := range units {
			out[i] = fromUTF16([]uint16{u})
		}
		return out
	}
	return strings.Split(s, sep)
}

// jsAdd implements the JavaScript + operator.
func jsAdd(a, b jsValue) jsValue {
	pa := toPrimitive(a, false)
	pb := toPrimitive(b, false)
	_, aIsStr := pa.(string)
	_, bIsStr := pb.(string)
	if aIsStr || bIsStr {
		return toStringValue(pa) + toStringValue(pb)
	}
	return toNumber(pa) + toNumber(pb)
}

// toIntegerOrZero implements ToIntegerOrInfinity, clamped for use as an index.
func toIntegerOrZero(v jsValue) int {
	n := toNumber(v)
	if math.IsNaN(n) {
		return 0
	}
	n = math.Trunc(n)
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	if n < math.MinInt32 {
		return math.MinInt32
	}
	return int(n)
}

// jsReplacement expands the $ patterns of a replacement string.
func jsReplacement(replacement, matched, before, after string) string {
	if !strings.Contains(replacement, "$") {
		return replacement
	}
	var b strings.Builder
	for i := 0; i < len(replacement); i++ {
		if replacement[i] != '$' || i+1 >= len(replacement) {
			b.WriteByte(replacement[i])
			continue
		}
		switch replacement[i+1] {
		case '$':
			b.WriteByte('$')
			i++
		case '&':
			b.WriteString(matched)
			i++
		case '`':
			b.WriteString(before)
			i++
		case '\'':
			b.WriteString(after)
			i++
		default:
			b.WriteByte('$')
		}
	}
	return b.String()
}

// replaceAllWithPattern implements Twig.lib.replaceAll: a global replace of a
// literal search string, honouring the $ patterns of the replacement.
func replaceAllWithPattern(s, search, replacement string) string {
	if search == "" {
		// An empty pattern matches at every position.
		units := toUTF16(s)
		var b strings.Builder
		for i := 0; i <= len(units); i++ {
			b.WriteString(jsReplacement(replacement, "", fromUTF16(units[:i]), fromUTF16(units[i:])))
			if i < len(units) {
				b.WriteString(fromUTF16(units[i : i+1]))
			}
		}
		return b.String()
	}
	var b strings.Builder
	rest := s
	consumed := 0
	for {
		idx := strings.Index(rest, search)
		if idx < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:idx])
		b.WriteString(jsReplacement(replacement, search, s[:consumed+idx], rest[idx+len(search):]))
		consumed += idx + len(search)
		rest = rest[idx+len(search):]
	}
	return b.String()
}

// encodeURIComponentJS implements encodeURIComponent.
func encodeURIComponentJS(s string) string {
	const unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x80 {
			if strings.IndexByte(unreserved, c) >= 0 {
				b.WriteByte(c)
			} else {
				b.WriteString(percentEncode(s[i : i+1]))
			}
			i++
			continue
		}
		r, size := decodeWTF8(s, i)
		if r >= 0xD800 && r <= 0xDFFF {
			panic(&thrown{name: "URIError", message: "URI malformed"})
		}
		b.WriteString(percentEncode(s[i : i+size]))
		i += size
	}
	return b.String()
}

func percentEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte('%')
		b.WriteByte(hex[s[i]>>4])
		b.WriteByte(hex[s[i]&0xF])
	}
	return b.String()
}
