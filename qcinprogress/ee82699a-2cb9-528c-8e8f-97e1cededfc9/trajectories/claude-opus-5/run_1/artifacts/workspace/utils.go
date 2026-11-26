// Utilities, ported from chameleon/utils.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

var entityRe = regexp.MustCompile(`&(#?)(x?)([\p{Nd}]{1,5}|[\p{L}\p{Nd}_]{1,8});`)

// decodeHTMLEntities implements chameleon.utils.decode_htmlentities.
func decodeHTMLEntities(s string) (string, error) {
	var outErr error
	out := replaceAllSubmatchFunc(entityRe, s, func(whole string, g []string, pre byte) string {
		ent := g[2]
		if g[0] == "#" {
			if g[1] == "" {
				n, err := parseDecimalDigits(ent)
				if err != nil {
					outErr = err
					return whole
				}
				if n < 0 || n > 0x10FFFF {
					outErr = py.ValueErrorf("chr() arg not in range(0x110000)")
					return whole
				}
				return string(rune(n))
			}
			n, err := strconv.ParseInt(ent, 16, 64)
			if err != nil {
				outErr = py.ValueErrorf("invalid literal for int() with base 16: '0x%s'", ent)
				return whole
			}
			if n < 0 || n > 0x10FFFF {
				outErr = py.ValueErrorf("chr() arg not in range(0x110000)")
				return whole
			}
			return string(rune(n))
		}
		if cp, ok := nameToCodepoint[ent]; ok && cp != 0 {
			return string(rune(cp))
		}
		return whole
	})
	if outErr != nil {
		return "", outErr
	}
	return out, nil
}

func parseDecimalDigits(s string) (int, error) {
	n := 0
	for _, r := range s {
		d := -1
		switch {
		case r >= '0' && r <= '9':
			d = int(r - '0')
		default:
			// Unicode decimal digits are accepted by int() too.
			if v := unicodeDigit(r); v >= 0 {
				d = v
			}
		}
		if d < 0 {
			return 0, py.ValueErrorf("invalid literal for int() with base 10: '%s'", s)
		}
		n = n*10 + d
	}
	return n, nil
}

func unicodeDigit(r rune) int {
	// Decimal digit blocks follow the pattern of ten consecutive code points.
	for _, start := range []rune{0x0660, 0x06F0, 0x07C0, 0x0966, 0x09E6,
		0x0A66, 0x0AE6, 0x0B66, 0x0BE6, 0x0C66, 0x0CE6, 0x0D66, 0x0DE6,
		0x0E50, 0x0ED0, 0x0F20, 0x1040, 0x1090, 0x17E0, 0x1810, 0x1946,
		0x19D0, 0x1A80, 0x1A90, 0x1B50, 0x1BB0, 0x1C40, 0x1C50, 0xA620,
		0xA8D0, 0xA900, 0xA9D0, 0xA9F0, 0xAA50, 0xABF0, 0xFF10} {
		if r >= start && r < start+10 {
			return int(r - start)
		}
	}
	return -1
}

// decodeHTMLEntitiesToken decodes entities, keeping the token position.
func decodeHTMLEntitiesToken(t *Token) *Token {
	if t == nil {
		return nil
	}
	s, err := decodeHTMLEntities(t.text)
	if err != nil {
		return t
	}
	return t.WithText(s)
}

// limitString implements chameleon.utils.limit_string.
func limitString(s string, maxLength int) string {
	rs := []rune(s)
	if len(rs) > maxLength {
		return string(rs[:maxLength-3]) + "..."
	}
	return s
}

// defaultValueRepr implements chameleon.utils.value_repr.
func defaultValueRepr(v py.Value) (py.Value, error) {
	if s, ok := py.AsStr(v); ok {
		short := limitString(s, 53)
		return py.NewStr(strings.ReplaceAll(short, "\n", "\\n")), nil
	}
	if py.IsNumberLike(v) {
		return v, nil
	}
	if keys, _, ok := py.DictItems(v); ok {
		return py.NewStr("{...} (" + itoa(len(keys)) + ")"), nil
	}
	name := "None"
	if attr, err := py.GetAttr(v, "__name__"); err == nil {
		s, err := py.ToStr(attr)
		if err == nil {
			name = s
		}
	}
	// The original builds a one-element tuple here.
	return py.NewStr("<" + py.TypeName(v) + " ('" + name + "',) at 0x" +
		strconv.FormatUint(uint64(py.ID(v)), 16) + ">"), nil
}

// ---------------------------------------------------------------------------
// encoding detection

var reMeta = regexp.MustCompile(`(?i)<meta\s+http-equiv=["']?Content-Type["']?\s+` +
	`content=["']?([^;]+);\s*charset=([^"'\s]+)\s*(?:["']\s*)?(?:/\s*)?>`)

var reXMLEncoding = regexp.MustCompile(`(?i)encoding\s*=\s*(?:"|')([\w\-]+)(?:"|')`)

type bomEntry struct {
	bom      string
	prefix   string
	encoding string
}

// xmlPrefixes is the precomputed prefix table of chameleon.utils, in the
// order the original iterates it on a little-endian platform.
var xmlPrefixes = []bomEntry{
	{"\xff\xfe\x00\x00", "", "utf-32"},
	{"\xff\xfe\x00\x00", "", "utf-32-le"},
	{"\x00\x00\xfe\xff", "", "utf-32-be"},
	{"\xff\xfe", "", "utf-16"},
	{"\xff\xfe", "", "utf-16-le"},
	{"\xfe\xff", "", "utf-16-be"},
	{"\xef\xbb\xbf", "", "utf-8-sig"},
}

func init() {
	for i := range xmlPrefixes {
		b, err := py.Encode("<?xml", xmlPrefixes[i].encoding, "strict")
		if err == nil {
			xmlPrefixes[i].prefix = string(b)
		}
	}
}

// readBytes implements chameleon.utils.read_bytes.
func readBytes(body []byte, defaultEncoding string) (string, string, string, error) {
	s := string(body)
	for _, e := range xmlPrefixes {
		if strings.HasPrefix(s, e.bom) {
			doc, err := py.Decode(body, e.encoding, "strict")
			if err != nil {
				return "", "", "", err
			}
			ct := ""
			if strings.HasPrefix(doc, "<?xml") {
				ct = "text/xml"
			}
			return doc, e.encoding, ct, nil
		}
		if e.prefix != "<?xml" && e.prefix != "" && strings.HasPrefix(s, e.prefix) {
			doc, err := py.Decode(body, e.encoding, "strict")
			if err != nil {
				return "", "", "", err
			}
			return doc, e.encoding, "text/xml", nil
		}
	}
	contentType := ""
	encoding := defaultEncoding
	if strings.HasPrefix(s, "<?xml") {
		contentType = "text/xml"
		if enc := readXMLEncoding(body); enc != "" {
			encoding = enc
		}
	} else {
		contentType, encoding = detectEncoding(s, defaultEncoding)
	}
	doc, err := py.Decode(body, encoding, "strict")
	if err != nil {
		return "", "", "", err
	}
	return doc, encoding, contentType, nil
}

// detectEncoding implements chameleon.utils.detect_encoding.
func detectEncoding(body string, defaultEncoding string) (string, string) {
	// The original decodes with the ascii codec, ignoring errors.
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] < 0x80 {
			b.WriteByte(body[i])
		}
	}
	m := reMeta.FindStringSubmatch(b.String())
	if m != nil {
		return m[1], m[2]
	}
	return "", defaultEncoding
}

// readXMLEncoding implements chameleon.utils.read_xml_encoding.
func readXMLEncoding(body []byte) string {
	if !strings.HasPrefix(string(body), "<?xml") {
		return ""
	}
	m := reXMLEncoding.FindStringSubmatch(string(body))
	if m == nil {
		return ""
	}
	return m[1]
}
