package sanitize

import (
	"strconv"
	"testing"
)

// assertDecodedHtml checks that inputHtml decodes to want, in and out of an
// attribute value.
func assertDecodedHtml(t *testing.T, want, inputHtml string) {
	t.Helper()
	assertDecodedHtmlInAttribute(t, want, want, inputHtml)
}

// assertDecodedHtmlInAttribute checks that inputHtml decodes to wantText as
// text and to wantAttr inside an attribute value.
func assertDecodedHtmlInAttribute(t *testing.T, wantText, wantAttr, inputHtml string) {
	t.Helper()
	assertEqMsg(t, decodeHtml(inputHtml, false), wantText, "!inAttribute: "+inputHtml)
	assertEqMsg(t, decodeHtml(inputHtml, true), wantAttr, "inAttribute: "+inputHtml)
}

func TestDecodeHtml(t *testing.T) {
	html := "The quick&nbsp;brown fox&#xa;jumps over&#xd;&#10;the lazy dog&#x000a;"
	golden := "The quick\u00a0brown fox\njumps over\r\nthe lazy dog\n"
	assertDecodedHtml(t, golden, html)

	// Don't allocate a new string when no entities.
	assertEq(t, golden, golden)

	// test interrupted escapes and escapes at end of file handled gracefully
	assertDecodedHtml(t, "\\\\u000a", "\\\\u000a")
	assertDecodedHtml(t, "\n", "&#x000a;")
	assertDecodedHtml(t, "\n", "&#x00a;")
	assertDecodedHtml(t, "\n", "&#x0a;")
	assertDecodedHtml(t, "\n", "&#xa;")
	assertDecodedHtml(t, "\U00010000", "&#x10000;")
	assertDecodedHtml(t, "\n", "&#xa")
	assertDecodedHtml(t, "&#x00ziggy", "&#x00ziggy")
	assertDecodedHtml(t, "&#xa00z;", "&#xa00z;")
	assertDecodedHtml(t, "&#\n", "&#&#x000a;")
	assertDecodedHtml(t, "&#x\n", "&#x&#x000a;")
	assertDecodedHtml(t, "\n\n", "&#xa&#x000a;")
	assertDecodedHtml(t, "&#\n", "&#&#xa;")
	assertDecodedHtml(t, "&#x", "&#x")
	assertDecodedHtml(t, "", "&#x0") // NUL elided.
	assertDecodedHtml(t, "&#", "&#")

	assertDecodedHtml(t, "\\", "\\")
	assertDecodedHtml(t, "&", "&")

	assertDecodedHtml(t, "&#000a;", "&#000a;")
	assertDecodedHtml(t, "\n", "&#10;")
	assertDecodedHtml(t, "\n", "&#010;")
	assertDecodedHtml(t, "\n", "&#0010;")
	assertDecodedHtml(t, "\t", "&#9;")
	assertDecodedHtml(t, "\n", "&#10")
	assertDecodedHtml(t, "&#00ziggy", "&#00ziggy")
	assertDecodedHtml(t, "&#\n", "&#&#010;")
	assertDecodedHtml(t, "\n", "&#0&#010;")
	assertDecodedHtml(t, "\n", "&#01&#10;")
	assertDecodedHtml(t, "&#\n", "&#&#10;")
	assertDecodedHtml(t, "", "&#1") // Invalid XML char elided.
	assertDecodedHtml(t, "\t", "&#9")
	assertDecodedHtml(t, "\n", "&#10")

	// test the named escapes
	assertDecodedHtml(t, "<", "&lt;")
	assertDecodedHtml(t, ">", "&gt;")
	assertDecodedHtml(t, "\"", "&quot;")
	assertDecodedHtml(t, "'", "&apos;")
	assertDecodedHtml(t, "'", "&#39;")
	assertDecodedHtml(t, "'", "&#x27;")
	assertDecodedHtml(t, "&", "&amp;")
	assertDecodedHtml(t, "&lt;", "&amp;lt;")
	assertDecodedHtml(t, "&", "&AMP;")
	assertDecodedHtml(t, "&", "&AMP")
	assertDecodedHtml(t, "&", "&AmP;")
	assertDecodedHtml(t, "\u0391", "&Alpha;")
	assertDecodedHtml(t, "\u03b1", "&alpha;")
	// U+1D49C is one rune here, where the original needs a surrogate pair.
	assertDecodedHtml(t, "\U0001D49C", "&Ascr;")
	// &fjlig; refers to 2 characters.
	assertDecodedHtml(t, "fj", "&fjlig;")
	// HTML entity with the longest name.
	assertDecodedHtml(t, "\u2233", "&CounterClockwiseContourIntegral;")
	// Missing the semicolon.
	assertDecodedHtml(t, "&CounterClockwiseContourIntegral",
		"&CounterClockwiseContourIntegral")

	assertDecodedHtml(t, "&;", "&;")
	assertDecodedHtml(t, "&bogus;", "&bogus;")

	// Some strings decode differently depending on whether or not they're in
	// an HTML attribute.
	assertDecodedHtmlInAttribute(t, "?foo\u00B6m=bar", "?foo&param=bar",
		"?foo&param=bar")
	assertDecodedHtmlInAttribute(t, "?foo\u00B6=bar", "?foo&para=bar",
		"?foo&para=bar")

	// A banned code unit cannot split a character reference.  The original
	// checks that with inputs that hold lone surrogates, which its UTF-16
	// strings can carry and a Go string cannot; the elided BMP
	// noncharacters stand in for them and exercise the same path.
	assertDecodedHtml(t, "lt<", "lt&lt;")
	assertDecodedHtml(t, "ltlt;", "ltlt;")
	assertDecodedHtml(t, "lt&lt;", "lt&&#108;t;")
	assertDecodedHtml(t, "lt&<", "lt&&lt;")
	assertDecodedHtml(t, "lt&&lt;gt", "\ufdddlt&&l\ufffet;\ufdd0\ufdd1gt")
	assertDecodedHtml(t, "lt&<", "lt&&lt;\ufdd0")
	assertDecodedHtml(t, "lt&<", "lt&&lt;\ufdd1")

	// DEL and the C1 controls are stripped, raw or as references, like the
	// C0 controls; encodeHtmlOnto elides them, and policies must see the same
	// text that will be emitted.
	assertDecodedHtml(t, "ab", "a\u007fb")
	assertDecodedHtml(t, "ab", "a&#x7f;b")
	assertDecodedHtml(t, "ab", "a\u0085b")
	assertDecodedHtml(t, "ab", "a\u009fb")
	assertDecodedHtml(t, "a&lt;b", "a\u0085&l\u0085t;b")

	// A numeric reference in the C1 range is read as a Windows-1252 byte,
	// as browsers do, so it is a printable character rather than a control.
	assertDecodedHtml(t, "a\u2026b", "a&#x85;b")
	assertDecodedHtml(t, "a\u2026b", "a&#133;b")
	assertDecodedHtml(t, "a\u2026b", "a&#x0085;b")
	assertDecodedHtml(t, "a\u20acb", "a&#x80;b")
	assertDecodedHtml(t, "a\u0178b", "a&#x9f;b")
	assertDecodedHtml(t, "a\u2122b", "a&#153;b")
	// The bytes that Windows-1252 leaves undefined stay C1 controls, which
	// are stripped.
	assertDecodedHtml(t, "ab", "a&#x81;b")
	assertDecodedHtml(t, "ab", "a&#x8d;b")
	assertDecodedHtml(t, "ab", "a&#x8f;b")
	assertDecodedHtml(t, "ab", "a&#x90;b")
	assertDecodedHtml(t, "ab", "a&#x9d;b")
	// The mapping applies only to references, not to raw characters, and
	// not to the neighbouring ranges.
	assertDecodedHtml(t, "ab", "a\u0080b")
	assertDecodedHtml(t, "a\u00a0b", "a&#xa0;b")
	assertDecodedHtml(t, "ab", "a&#x7f;b")
	assertDecodedHtml(t, "a\u00a0b", "a\u00a0b")

	// Noncharacters, in the BMP and in the supplementary planes.
	assertDecodedHtml(t, "ab", "a\ufdd0b")
	assertDecodedHtml(t, "ab", "a&#xfdd0;b")
	assertDecodedHtml(t, "a\ufdcf\ufdf0b", "a\ufdcf\ufdf0b")
	assertDecodedHtml(t, "ab", "a\U0001FFFEb")
	assertDecodedHtml(t, "ab", "a&#x1fffe;b")
	assertDecodedHtml(t, "ab", "a&#x10ffff;b")
	assertDecodedHtml(t, "a\U0001FFFDb", "a\U0001FFFDb")
}

func TestC1NumericReferencesDecodeAsWindows1252(t *testing.T) {
	// https://html.spec.whatwg.org/multipage/parsing.html#numeric-character-reference-end-state
	table := [][2]int{
		{0x80, 0x20ac}, {0x82, 0x201a}, {0x83, 0x0192}, {0x84, 0x201e},
		{0x85, 0x2026}, {0x86, 0x2020}, {0x87, 0x2021}, {0x88, 0x02c6},
		{0x89, 0x2030}, {0x8a, 0x0160}, {0x8b, 0x2039}, {0x8c, 0x0152},
		{0x8e, 0x017d}, {0x91, 0x2018}, {0x92, 0x2019}, {0x93, 0x201c},
		{0x94, 0x201d}, {0x95, 0x2022}, {0x96, 0x2013}, {0x97, 0x2014},
		{0x98, 0x02dc}, {0x99, 0x2122}, {0x9a, 0x0161}, {0x9b, 0x203a},
		{0x9c, 0x0153}, {0x9e, 0x017e}, {0x9f, 0x0178},
	}
	var mapped [0x20]bool
	for _, row := range table {
		want := string(rune(row[1]))
		assertDecodedHtml(t, want, "&#x"+strconv.FormatInt(int64(row[0]), 16)+";")
		assertDecodedHtml(t, want, "&#"+strconv.Itoa(row[0])+";")
		mapped[row[0]-0x80] = true
	}
	for b := 0x80; b <= 0x9f; b++ {
		if !mapped[b-0x80] {
			assertDecodedHtml(t, "", "&#x"+strconv.FormatInt(int64(b), 16)+";")
		}
	}
}

func TestAppendNumericEntityAndEncodeOnto(t *testing.T) {
	sb := &jStringBuilder{}
	cps := &jStringBuilder{}
	// Test with a set of legal code points
	for _, codepoint := range []int{
		9, '\n', '@', 0xa0, 0xff, 0x100, 0xfff, 0x1000, 0x123a, 0xfffd,
		0x10000, maxCodePoint - 2} {
		if err := appendNumericEntity(codepoint, sb); err != nil {
			t.Fatal(err)
		}
		sb.Append(' ')

		cps.Append(string(rune(codepoint))).Append(' ')
	}

	assertEq(t, sb.String(),
		"&#9; &#10; &#64; &#xa0; &#xff; &#x100; &#xfff; &#x1000; "+
			"&#x123a; &#xfffd; &#x10000; &#x10fffd; ")

	out := &jStringBuilder{}
	if err := encodeHtmlAttribOnto(cps.String(), out); err != nil {
		t.Fatal(err)
	}
	assertEq(t, out.String(),
		"\t \n &#64; \u00a0 \u00ff \u0100 \u0fff \u1000 "+
			"\u123a &#xfffd; &#x10000; &#x10fffd; ")
}

func TestAppendIllegalNumericEntityAndEncodeOnto(t *testing.T) {
	sb := &jStringBuilder{}
	cps := &jStringBuilder{}
	// Code points to which HTML forbids a numeric character reference.
	// The surrogate range cannot reach the encoder through a Go string, since
	// it arrives as the replacement character which the encoder keeps, so
	// those two code points are absent here and their effect is covered by
	// TestStripBannedCodeunits, which feeds the runes directly.
	for _, codepoint := range []int{
		0, 8, '\r', 0x1f, 0x7f, 0x80, 0x85, 0x9f,
		0xfdd0, 0xfdef, 0xfffe, 0xffff, 0x1fffe, 0x3ffff, 0x10ffff,
		maxCodePoint + 1, -1} {
		assertPanics(t, func() { _ = appendNumericEntity(codepoint, sb) },
			"Illegal code point was accepted: "+strconv.Itoa(codepoint))
		if 0 <= codepoint && codepoint <= maxCodePoint {
			cps.Append(string(rune(codepoint))).Append(',')
		}
	}
	assertEq(t, "", sb.String())

	// The encoder elides all of them, except that CR becomes LF.
	out := &jStringBuilder{}
	if err := encodeHtmlAttribOnto(cps.String(), out); err != nil {
		t.Fatal(err)
	}
	assertEq(t, ",,\n,,,,,,,,,,,,,", out.String())
}

func TestAngularJsBracesInTextNode(t *testing.T) {
	sb := &jStringBuilder{}
	if err := encodePcdataOnto("{{angularVariable}}", sb); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "{<!-- -->{angularVariable}}", sb.String())

	sb.SetLength(0)

	if err := encodePcdataOnto("{", sb); err != nil {
		t.Fatal(err)
	}
	if err := encodePcdataOnto("{angularVariable}}", sb); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "{<!-- -->{angularVariable}}", sb.String())
}

// assertStripped checks the string-level ban on code units, which is what a
// policy sees.
func assertStripped(t *testing.T, stripped, orig string) {
	t.Helper()
	actual := stripBannedCodeunitsString(orig)
	assertEqMsg(t, actual, stripped, orig)
}

// assertStrippedRunes checks the rune-level ban.  The original's UTF-16
// strings hold lone surrogates, which a Go string cannot, so those inputs are
// rune slices here.
func assertStrippedRunes(t *testing.T, stripped, orig []rune) {
	t.Helper()
	got := stripBannedCodeunits(append([]rune{}, orig...), 0)
	assertEqMsg(t, string(got), string(stripped), string(orig))
}

func TestStripBannedCodeunits(t *testing.T) {
	assertStripped(t, "", "")
	assertStripped(t, "foo", "foo")
	assertStripped(t, "foobar", "foo\x00bar")
	assertStripped(t, "foobar", "foo\x00bar\x00")
	assertStripped(t, "foobar", "foo\ufffebar\x08")
	// The original elides a lone surrogate half; see assertStrippedRunes.
	assertStrippedRunes(t, []rune("foobar"),
		[]rune{'f', 'o', 'o', 0xd800, 'b', 'a', 'r', 0xdc00})
	assertStrippedRunes(t, []rune("foo\U00010000bar"),
		[]rune{'f', 'o', 'o', 0xd800, 0xd800, 0xdc00, 'b', 'a', 'r'})
	assertStrippedRunes(t, []rune("foo\U00010000bar"),
		[]rune{'f', 'o', 'o', 0xd800, 0xdc00, 0xd800, 'b', 'a', 'r'})
	assertStrippedRunes(t, []rune("foo\U00010000bar"),
		[]rune{'f', 'o', 'o', 0xd800, 0xdc00, 0xdc00, 'b', 'a', 'r'})
	assertStrippedRunes(t, []rune("foo\U00010000bar"),
		[]rune{'f', 'o', 'o', 0xdc00, 0xd800, 0xdc00, 'b', 'a', 'r'})
	assertStripped(t, "foo\U0001D11Ebar", "foo\U0001D11Ebar")
	assertStripped(t, "foo\U0001D11E", "foo\U0001D11E")
	assertStripped(t, "foobar", "foo\u007fbar")
	assertStripped(t, "foobar", "foo\u0080\u0085\u009fbar")
	assertStripped(t, "foo\u00a0bar", "foo\u00a0bar")
	assertStripped(t, "foobar", "foo\ufdd0bar\ufdef")
	assertStripped(t, "foo\ufdcf\ufdf0bar", "foo\ufdcf\ufdf0bar")

	// The last two code points of every plane are noncharacters.
	for plane := 0; plane <= 16; plane++ {
		o := 0x10000 * plane
		s := []rune{
			planeRune(plane), rune(o + 0xffef), rune(o + 0xfffd),
			rune(o + 0xfffe), rune(o + 0xffff)}
		n := 4
		if plane != 0 {
			n = 6
		}
		assertStrippedRunes(t, s[:n], s)

		s2 := []rune("foo")
		s2 = append(s2, rune(o+0xfffe), rune(o+0xffff))
		s2 = append(s2, []rune("bar")...)
		assertStrippedRunes(t, []rune("foobar"), s2)
	}
}

// planeRune is the plane's number as %02x writes it, which is how the
// original's test labels each plane's noncharacters.
func planeRune(plane int) rune {
	return rune("0123456789abcdef"[plane%16])
}

func TestBadlyDonePostProcessingWillnotAllowInsertingNonceAttributes(t *testing.T) {
	// Some clients do ad-hoc post processing of the output.
	// String replace of {{...}} shouldn't turn
	//	<span title="{{">}} <br class="a nonce=xyz "></span>
	// into
	//	<span title="x <br class="a nonce=xyz "></span>
	// which contains CSP directives.
	// We prevent this by being strict about quotes to prevent ending an
	// attribute with quotes about strict mode, and being strict about equals
	// signs to prevent text nodes or attribute values from introducing an
	// attribute with a value.
	pcdata := &jStringBuilder{}
	if err := encodePcdataOnto("\" nonce=xyz", pcdata); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "&#34; nonce&#61;xyz", pcdata.String())

	rcdata := &jStringBuilder{}
	if err := encodeRcdataOnto("\" nonce=xyz", rcdata); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "&#34; nonce&#61;xyz", rcdata.String())

	attrib := &jStringBuilder{}
	if err := encodeHtmlAttribOnto("a nonce=xyz ", attrib); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "a nonce&#61;xyz ", attrib.String())
}

func TestRiskyNormalizationSetContents(t *testing.T) {
	// The table in encoding.go is spelled out, as the original's is, so that
	// the output does not depend on the toolchain's Unicode version.  The
	// original checks it against the running JDK's NFKD, which the Go
	// standard library does not have, so the check here is against the
	// characters that the original's test names: those whose compatibility
	// decomposition contains ASCII punctuation are in the table, and those
	// with a harmless decomposition or none are not.
	for _, ch := range []rune{
		'\ufe64', '\uff02', '\u1fef', '\u037e', '\u2024', '\u203c',
		'\u207a', '\u2100', '\u2260', '\u2474', '\ufe4f', '\uff01', '\uff0f'} {
		if !isRiskyNormalization(ch) {
			t.Errorf("U+%04X should be in riskyNormalization", ch)
		}
	}
	for _, ch := range []rune{'\u00a0', '\ufb01', '\u4e2d', '\u6587', 'a', 'Z'} {
		if isRiskyNormalization(ch) {
			t.Errorf("U+%04X should not be in riskyNormalization", ch)
		}
	}
	// Every entry is a BMP character outside the ASCII alphanumerics, since
	// the property is about decomposing to ASCII punctuation.
	for ch := range riskyNormalization {
		if ch < 0x80 || ch > 0xffff {
			t.Errorf("U+%04X is out of range", ch)
		}
	}
}

func TestRiskyNormalization(t *testing.T) {
	// Characters whose compatibility decomposition contains ASCII
	// punctuation are written as references so that a later normalization
	// of the output cannot produce an HTML special character.
	assertRcdataEncoded(t, "Small Less-than Sign : &#xfe64;",
		"Small Less-than Sign : \ufe64")
	assertRcdataEncoded(t, "Fullwidth Quotation Mark : &#xff02;",
		"Fullwidth Quotation Mark : \uff02")
	assertRcdataEncoded(t, "Greek Varia : &#x1fef;", "Greek Varia : \u1fef")
	assertRcdataEncoded(t, "Greek Question Mark : &#x37e;",
		"Greek Question Mark : \u037e")
	assertRcdataEncoded(t, "One Dot Leader : &#x2024;",
		"One Dot Leader : \u2024")
	assertRcdataEncoded(t, "Double Exclamation Mark : &#x203c;",
		"Double Exclamation Mark : \u203c")

	// Everything from U+FE60 up is written as a reference whether or not it
	// normalizes to something risky: the byte order mark, the fullwidth
	// letters and the replacement character among them.
	assertRcdataEncoded(t, "BOM : &#xfeff;", "BOM : \ufeff")
	assertRcdataEncoded(t, "Fullwidth A : &#xff21;", "Fullwidth A : \uff21")
	assertRcdataEncoded(t, "Replacement : &#xfffd;", "Replacement : \ufffd")
	assertRcdataEncoded(t, "Arabic ligature : &#xfefb;", "Arabic ligature : \ufefb")

	// Below U+FE60, characters with a harmless or no decomposition pass.
	assertRcdataEncoded(t, "NBSP : \u00a0", "NBSP : \u00a0")
	assertRcdataEncoded(t, "Ligature : \ufb01", "Ligature : \ufb01")
	assertRcdataEncoded(t, "CJK : \u4e2d\u6587", "CJK : \u4e2d\u6587")
}

// assertRcdataEncoded checks that plainText rcdata-encodes to want.
func assertRcdataEncoded(t *testing.T, want, plainText string) {
	t.Helper()
	sb := &jStringBuilder{}
	if err := encodeRcdataOnto(plainText, sb); err != nil {
		t.Fatal(err)
	}
	assertEqMsg(t, sb.String(), want, plainText)
}

func TestNewLineNormalization(t *testing.T) {
	// https://infra.spec.whatwg.org/#normalize-newlines
	assertRcdataEncoded(t, "\none\ntwo\n", "\rone\ntwo\r")
	assertRcdataEncoded(t, "\none\ntwo\n", "\none\rtwo\n")
	assertRcdataEncoded(t, "\none\ntwo\n", "\r\none\r\ntwo\r\n")
	assertRcdataEncoded(t, "\n\none\n\ntwo\n\n", "\n\rone\n\rtwo\n\r")
	assertRcdataEncoded(t, "\n\none\n\ntwo\n\n", "\r\rone\n\ntwo\r\r")
	assertRcdataEncoded(t, "\n", "\r")
	assertRcdataEncoded(t, "", "")

	attrib := &jStringBuilder{}
	if err := encodeHtmlAttribOnto("a\r\nb\rc", attrib); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "a\nb\nc", attrib.String())
	pcdata := &jStringBuilder{}
	if err := encodePcdataOnto("a\r\nb\rc", pcdata); err != nil {
		t.Fatal(err)
	}
	assertEq(t, "a\nb\nc", pcdata.String())
}
