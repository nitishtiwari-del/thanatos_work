// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"fmt"
	"strings"
	"testing"
)

// elidedDiscouraged holds every code point that must not appear in sanitized
// output, as the original's DISCOURAGED list does.
//
// Some characters must not appear in HTML documents: the standard treats them
// as parse errors in the input stream and forbids character references to them.
// Others, such as a raw U+000D, are a log injection risk.  These tests check
// that the sanitizer does not emit such characters, and that dropping one never
// joins the text around it into a tag, attribute or URL protocol that a policy
// would have rejected had it seen the joined form.
func elidedDiscouraged() []string {
	var list []string

	// C0 controls, except the whitespace characters that XML allows.
	// U+000C FORM FEED is elided from text too, but it is ASCII whitespace
	// inside a tag, so it separates tag tokens like a space does; see
	// TestElidedFormFeedIsTagWhitespaceButElidedFromText.
	for i := rune(0); i <= 0x1f; i++ {
		if i != '\t' && i != '\n' && i != '\r' && i != '\f' {
			list = append(list, string(i))
		}
	}

	// DEL and the C1 controls, which HTML forbids as character references
	// and XML discourages.  U+0085 NEL is among them: some systems read it
	// as a line break and others as an ellipsis, so it has no safe meaning.
	for i := rune(0x7f); i <= 0x9f; i++ {
		list = append(list, string(i))
	}

	// Isolated surrogates, which a Go string carries as WTF-8 rather than as the
	// replacement character that string(rune) would produce.
	// TestElidedSurrogatePairsAreKept checks that a valid pair survives.
	for i := rune(0xd800); i <= 0xdfff; i++ {
		list = append(list, utf16String(uint16(i)))
	}

	// The noncharacters in Arabic Presentation Forms-A.
	for i := rune(0xfdd0); i <= 0xfdef; i++ {
		list = append(list, string(i))
	}

	// The last two code points of the BMP and of every supplementary plane.
	list = append(list, "\ufffe", "\uffff")
	for plane := 1; plane <= 16; plane++ {
		list = append(list, string(rune(0x10000*plane+0xfffe)))
		list = append(list, string(rune(0x10000*plane+0xffff)))
	}
	return list
}

// elidedLinksWithTitles lets through the attributes that the token merging
// cases aim at.
var elidedLinksWithTitles = NewHtmlPolicyBuilder().
	AllowElements("a", "b").
	AllowAttributes("href", "title").OnElements("a").
	AllowStandardUrlProtocols().
	ToFactory()

// describeCodepoint names a code point for a failure message.
func describeCodepoint(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return "empty"
	}
	return fmt.Sprintf("U+%04X", r[0])
}

func TestElidedRemoveDiscouragedCharacterFromTagStart(t *testing.T) {
	// "<?h1>" is text, since '<' is not followed by a letter.
	for _, d := range elidedDiscouraged() {
		if got, want := Sanitizers.BLOCKS.Sanitize("<"+d+"h1></h1>"),
			"&lt;h1&gt;"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", describeCodepoint(d), got, want)
		}
	}
	if got, want := Sanitizers.BLOCKS.Sanitize("<h1></h1>"), "<h1></h1>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestElidedRemoveDiscouragedCharacterFromInsideTag(t *testing.T) {
	// "<h?1>" is an unrecognised element and "</h1>" an unmatched end tag.
	for _, d := range elidedDiscouraged() {
		if got := Sanitizers.BLOCKS.Sanitize("<h" + d + "1></h1>"); got != "" {
			t.Errorf("%s: sanitize = %q, want empty", describeCodepoint(d), got)
		}
	}
	if got, want := Sanitizers.BLOCKS.Sanitize("<h1></h1>"), "<h1></h1>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestElidedRemoveDiscouragedCharacterFromTagEnd(t *testing.T) {
	// "<h1?>" is an unrecognised element: the character is not whitespace,
	// so it does not end the tag name.
	for _, d := range elidedDiscouraged() {
		if got := Sanitizers.BLOCKS.Sanitize("<h1" + d + "></h1>"); got != "" {
			t.Errorf("%s: sanitize = %q, want empty", describeCodepoint(d), got)
		}
	}
	if got, want := Sanitizers.BLOCKS.Sanitize("<h1></h1>"), "<h1></h1>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestElidedRemoveDiscouragedCharacterFromEndWhenEncoding(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		var builder strings.Builder
		encodePcdataOnto("Hello"+d, &builder)
		if got, want := builder.String(), "Hello"; got != want {
			t.Errorf("%s: encoded = %q, want %q", describeCodepoint(d), got, want)
		}
	}
}

func TestElidedRemoveDiscouragedCharacterFromMiddleWhenEncoding(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		var builder strings.Builder
		encodePcdataOnto("Hel"+d+"lo", &builder)
		if got, want := builder.String(), "Hello"; got != want {
			t.Errorf("%s: encoded = %q, want %q", describeCodepoint(d), got, want)
		}
	}
}

func TestElidedRemoveDiscouragedCharacterFromStartWhenEncoding(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		var builder strings.Builder
		encodePcdataOnto(d+"Hello", &builder)
		if got, want := builder.String(), "Hello"; got != want {
			t.Errorf("%s: encoded = %q, want %q", describeCodepoint(d), got, want)
		}
	}
}

func TestElidedDiscouragedCharacterIsStrippedWhenDecoding(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		m := describeCodepoint(d)
		if got, want := decodeHtml("Hel"+d+"lo", false), "Hello"; got != want {
			t.Errorf("%s: decodeHtml = %q, want %q", m, got, want)
		}
		if got, want := decodeHtml("Hel"+d+"lo", true), "Hello"; got != want {
			t.Errorf("%s: decodeHtml in attributes = %q, want %q", m, got, want)
		}
		// Stripping happens after references are decoded, so a stripped
		// character cannot turn the text around it into a reference.
		if got, want := decodeHtml("&l"+d+"t;", false), "&lt;"; got != want {
			t.Errorf("%s: decodeHtml = %q, want %q", m, got, want)
		}
	}
}

func TestElidedDiscouragedCharacterDoesNotHideAScriptTag(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		m := describeCodepoint(d)
		// '<' followed by a non-letter is text.
		if got, want := elidedLinksWithTitles.Sanitize(
			"<"+d+"script>alert(1)</script>"),
			"&lt;script&gt;alert(1)"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
		// "<s?cript>" is an unknown element, so its content is ordinary text
		// and the end tag matches nothing.  It must not become <script>.
		if got, want := elidedLinksWithTitles.Sanitize(
			"<s"+d+"cript>alert(1)</script>"),
			"alert(1)"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
		if got, want := elidedLinksWithTitles.Sanitize("<b"+d+">x</b>"), "x"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
	}
}

func TestElidedDiscouragedCharacterDoesNotSplitAnAttribute(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		m := describeCodepoint(d)
		// Inside a tag the character is not whitespace, so "a?href=..." is one
		// unknown element name rather than an <a> with an href.
		if got, want := elidedLinksWithTitles.Sanitize(
			"<a"+d+"href=\"javascript:alert(1)\">x</a>"), "x"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
		// An unquoted value runs on past the character, so "onclick=alert(1)"
		// stays inside the title value and never becomes an attribute.
		want := "<a href=\"/\" title=\"onclick&#61;alert(1)\">x</a>"
		if got := elidedLinksWithTitles.Sanitize(
			"<a href=\"/\" title=" + d + "onclick=alert(1)>x</a>"); got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
		if got := elidedLinksWithTitles.Sanitize(
			"<a href=\"/\" title=\"" + d + "onclick=alert(1)\">x</a>"); got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
	}
}

func TestElidedDiscouragedCharacterDoesNotHideAUrlProtocol(t *testing.T) {
	for _, d := range elidedDiscouraged() {
		m := describeCodepoint(d)
		// The character is stripped before the URL policy runs, so the policy
		// sees "javascript:" and rejects it.  Stripping it only on output
		// would let "java?script:" through as an unknown protocol and then
		// emit "javascript:".
		if got, want := elidedLinksWithTitles.Sanitize(
			"<a href=\"java"+d+"script:alert(1)\">x</a>"), "x"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
		// Nor can it hide a character reference from the decoder: "&?#58;"
		// stays a literal ampersand, which the encoder escapes.
		if got, want := elidedLinksWithTitles.Sanitize(
			"<a href=\"javascript&"+d+"#58;alert(1)\">x</a>"),
			"<a href=\"javascript&amp;#58;alert%281%29\">x</a>"; got != want {
			t.Errorf("%s: sanitize = %q, want %q", m, got, want)
		}
	}
}

func TestElidedSurrogatePairsAreKept(t *testing.T) {
	var sb strings.Builder
	encodePcdataOnto("a\U0001f600b", &sb) // U+1F600
	if got, want := sb.String(), "a&#x1f600;b"; got != want {
		t.Errorf("encoded = %q, want %q", got, want)
	}
	if got, want := elidedLinksWithTitles.Sanitize("<b>a\U0001f600b</b>"),
		"<b>a&#x1f600;b</b>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// The last assigned code point of a plane is kept; the two
	// noncharacters after it are not.
	sb.Reset()
	encodePcdataOnto("a\U0001fffd"+"b\U0001fffe\U0001ffff", &sb)
	if got, want := sb.String(), "a&#x1fffd;b"; got != want {
		t.Errorf("encoded = %q, want %q", got, want)
	}
}

func TestElidedFormFeedIsTagWhitespaceButElidedFromText(t *testing.T) {
	// U+000C is one of the five ASCII whitespace characters, so inside a tag
	// it separates tokens like a space; it is not an XML character, so it
	// is dropped from text.
	if got, want := elidedLinksWithTitles.Sanitize("<b\f>x</b>"), "<b>x</b>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	var sb strings.Builder
	encodePcdataOnto("a\fb", &sb)
	if got, want := sb.String(), "ab"; got != want {
		t.Errorf("encoded = %q, want %q", got, want)
	}
}

func TestElidedCarriageReturnsAreNormalizedToLineFeeds(t *testing.T) {
	// As the HTML input stream preprocessor does, so rendering is unchanged
	// and the output never contains a raw U+000D.
	// CRLF and a lone CR each become LF; LF CR is two line breaks.
	if got, want := elidedLinksWithTitles.Sanitize("a\r\nb\rc\n\r"), "a\nb\nc\n\n"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := elidedLinksWithTitles.Sanitize("a&#13;b"), "a\nb"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := elidedLinksWithTitles.Sanitize(
		"<a href=\"/\" title=\"a\r\nb\">x</a>"),
		"<a href=\"/\" title=\"a\nb\">x</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}
