// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source code and binary forms, with or without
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

// utf16String builds the Go string whose UTF-16 form is the given code units,
// so a test can spell an input the way the original's does.  A paired
// surrogate becomes the code point it names; a lone one becomes its WTF-8
// encoding, which is how the sanitizer carries it.
func utf16String(units ...uint16) string {
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case 0xD800 <= u && u <= 0xDBFF && i+1 < len(units) &&
			0xDC00 <= units[i+1] && units[i+1] <= 0xDFFF:
			sb.WriteRune(rune(0x10000 + (rune(u)-0xD800)<<10 + (rune(units[i+1]) - 0xDC00)))
			i++
		case 0xD800 <= u && u <= 0xDFFF:
			sb.Write([]byte{0xED, byte(0xA0 | (u>>6)&0x1F), byte(0x80 | u&0x3F)})
		default:
			sb.WriteRune(rune(u))
		}
	}
	return sb.String()
}

// assertDecodedHtml checks what inputHtml decodes to, in and out of an
// attribute value.
func assertDecodedHtml(t *testing.T, wantText, wantAttr, inputHtml string) {
	t.Helper()
	if got := decodeHtml(inputHtml, false); got != wantText {
		t.Errorf("decodeHtml(%q, false) = %q, want %q", inputHtml, got, wantText)
	}
	if got := decodeHtml(inputHtml, true); got != wantAttr {
		t.Errorf("decodeHtml(%q, true) = %q, want %q", inputHtml, got, wantAttr)
	}
}

func assertDecodedHtmlSame(t *testing.T, want, inputHtml string) {
	t.Helper()
	assertDecodedHtml(t, want, want, inputHtml)
}

func TestDecodeHtml(t *testing.T) {
	html := "The quick&nbsp;brown fox&#xa;jumps over&#xd;&#10;the lazy dog&#x000a;"
	golden := "The quick\u00a0brown fox\njumps over\r\nthe lazy dog\n"
	assertDecodedHtmlSame(t, golden, html)

	// Test interrupted escapes and escapes at end of file handled gracefully.
	assertDecodedHtmlSame(t, `\\u000a`, `\\u000a`)
	assertDecodedHtmlSame(t, "\n", "&#x000a;")
	assertDecodedHtmlSame(t, "\n", "&#x00a;")
	assertDecodedHtmlSame(t, "\n", "&#x0a;")
	assertDecodedHtmlSame(t, "\n", "&#xa;")
	assertDecodedHtmlSame(t, "\U00010000", "&#x10000;")
	assertDecodedHtmlSame(t, "\n", "&#xa")
	assertDecodedHtmlSame(t, "&#x00ziggy", "&#x00ziggy")
	assertDecodedHtmlSame(t, "&#xa00z;", "&#xa00z;")
	assertDecodedHtmlSame(t, "&#\n", "&#&#x000a;")
	assertDecodedHtmlSame(t, "&#x\n", "&#x&#x000a;")
	assertDecodedHtmlSame(t, "\n\n", "&#xa&#x000a;")
	assertDecodedHtmlSame(t, "&#\n", "&#&#xa;")
	assertDecodedHtmlSame(t, "&#x", "&#x")
	assertDecodedHtmlSame(t, "", "&#x0") // NUL elided.
	assertDecodedHtmlSame(t, "&#", "&#")

	assertDecodedHtmlSame(t, "\\", "\\")
	assertDecodedHtmlSame(t, "&", "&")

	assertDecodedHtmlSame(t, "&#000a;", "&#000a;")
	assertDecodedHtmlSame(t, "\n", "&#10;")
	assertDecodedHtmlSame(t, "\n", "&#010;")
	assertDecodedHtmlSame(t, "\n", "&#0010;")
	assertDecodedHtmlSame(t, "\t", "&#9;")
	assertDecodedHtmlSame(t, "\n", "&#10")
	assertDecodedHtmlSame(t, "&#00ziggy", "&#00ziggy")
	assertDecodedHtmlSame(t, "&#\n", "&#&#010;")
	assertDecodedHtmlSame(t, "\n", "&#0&#010;")
	assertDecodedHtmlSame(t, "\n", "&#01&#10;")
	assertDecodedHtmlSame(t, "&#\n", "&#&#10;")
	assertDecodedHtmlSame(t, "", "&#1") // Invalid XML char elided.
	assertDecodedHtmlSame(t, "\t", "&#9")
	assertDecodedHtmlSame(t, "\n", "&#10")

	// Test the named escapes.
	assertDecodedHtmlSame(t, "<", "&lt;")
	assertDecodedHtmlSame(t, ">", "&gt;")
	assertDecodedHtmlSame(t, "\"", "&quot;")
	assertDecodedHtmlSame(t, "'", "&apos;")
	assertDecodedHtmlSame(t, "'", "&#39;")
	assertDecodedHtmlSame(t, "'", "&#x27;")
	assertDecodedHtmlSame(t, "&", "&amp;")
	assertDecodedHtmlSame(t, "&lt;", "&amp;lt;")
	assertDecodedHtmlSame(t, "&", "&AMP;")
	assertDecodedHtmlSame(t, "&", "&AMP")
	assertDecodedHtmlSame(t, "&", "&AmP;")
	assertDecodedHtmlSame(t, "\u0391", "&Alpha;")
	assertDecodedHtmlSame(t, "\u03b1", "&alpha;")
	// U+1D49C requires a surrogate pair in UTF-16.
	assertDecodedHtmlSame(t, "\U0001D49C", "&Ascr;")
	// &fjlig; refers to 2 characters.
	assertDecodedHtmlSame(t, "fj", "&fjlig;")
	// HTML entity with the longest name.
	assertDecodedHtmlSame(t, "\u2233", "&CounterClockwiseContourIntegral;")
	// Missing the semicolon.
	assertDecodedHtmlSame(t, "&CounterClockwiseContourIntegral", "&CounterClockwiseContourIntegral")

	assertDecodedHtmlSame(t, "&;", "&;")
	assertDecodedHtmlSame(t, "&bogus;", "&bogus;")

	// Some strings decode differently depending on whether or not they are in
	// an HTML attribute.
	assertDecodedHtml(t, "?foo\u00B6m=bar", "?foo&param=bar", "?foo&param=bar")
	assertDecodedHtml(t, "?foo\u00B6=bar", "?foo&para=bar", "?foo&para=bar")

	// Banned code units are stripped after character references are decoded, so
	// a banned code unit cannot split text that would otherwise be a character
	// reference into one.
	assertDecodedHtmlSame(t, "lt<", "lt&lt;")
	assertDecodedHtmlSame(t, "ltlt;", "ltlt;")
	assertDecodedHtmlSame(t, "lt&lt;", "lt&&#108;t;")
	assertDecodedHtmlSame(t, "lt&<", "lt&&lt;")

	// The inputs below hold lone surrogates, which a Go string cannot spell with
	// an escape; utf16String writes them the way the sanitizer carries them.
	assertDecodedHtmlSame(t, "lt&&lt;gt",
		utf16String('l', 't', '&', '&', 'l', 0xFFFE, 't', ';', 0xDC9C, 0xD835, 'g', 't'))
	assertDecodedHtmlSame(t, "lt&<",
		utf16String('l', 't', '&', '&', 'l', 't', ';', 0xDC9C))
	assertDecodedHtmlSame(t, "lt&<",
		utf16String('l', 't', '&', '&', 'l', 't', ';', 0xD835))

	// DEL and the C1 controls are stripped, raw or as references, like the C0
	// controls; encodeHtmlOnto elides them, and policies must see the same text
	// that will be emitted.
	assertDecodedHtmlSame(t, "ab", "a\u007fb")
	assertDecodedHtmlSame(t, "ab", "a&#x7f;b")
	assertDecodedHtmlSame(t, "ab", "a\u0085b")
	assertDecodedHtmlSame(t, "ab", "a\u009fb")
	assertDecodedHtmlSame(t, "a&lt;b", "a\u0085&l\u0085t;b")

	// A numeric reference in the C1 range is read as a Windows-1252 byte, as
	// browsers do, so it is a printable character rather than a control.
	assertDecodedHtmlSame(t, "a\u2026b", "a&#x85;b")
	assertDecodedHtmlSame(t, "a\u2026b", "a&#133;b")
	assertDecodedHtmlSame(t, "a\u2026b", "a&#x0085;b")
	assertDecodedHtmlSame(t, "a\u20acb", "a&#x80;b")
	assertDecodedHtmlSame(t, "a\u0178b", "a&#x9f;b")
	assertDecodedHtmlSame(t, "a\u2122b", "a&#153;b")
	// The bytes that Windows-1252 leaves undefined stay C1 controls, which are
	// stripped.
	assertDecodedHtmlSame(t, "ab", "a&#x81;b")
	assertDecodedHtmlSame(t, "ab", "a&#x8d;b")
	assertDecodedHtmlSame(t, "ab", "a&#x8f;b")
	assertDecodedHtmlSame(t, "ab", "a&#x90;b")
	assertDecodedHtmlSame(t, "ab", "a&#x9d;b")
	// The mapping applies only to references, not to raw characters, and not to
	// the neighbouring ranges.
	assertDecodedHtmlSame(t, "ab", "a\u0080b")
	assertDecodedHtmlSame(t, "a\u00a0b", "a&#xa0;b")
	assertDecodedHtmlSame(t, "ab", "a&#x7f;b")
	assertDecodedHtmlSame(t, "a\u00a0b", "a\u00a0b")

	// Noncharacters, in the BMP and in the supplementary planes.
	assertDecodedHtmlSame(t, "ab", "a\ufdd0b")
	assertDecodedHtmlSame(t, "ab", "a&#xfdd0;b")
	assertDecodedHtmlSame(t, "a\ufdcf\ufdf0b", "a\ufdcf\ufdf0b")
	assertDecodedHtmlSame(t, "ab", "a\U0003FFFEb")
	assertDecodedHtmlSame(t, "ab", "a&#x1fffe;b")
	assertDecodedHtmlSame(t, "ab", "a&#x10ffff;b")
	assertDecodedHtmlSame(t, "a\U0003FFFD"+"b", "a\U0003FFFD"+"b")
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
	mapped := [0x20]bool{}
	for _, row := range table {
		want := string(rune(row[1]))
		assertDecodedHtmlSame(t, want, fmt.Sprintf("&#x%x;", row[0]))
		assertDecodedHtmlSame(t, want, fmt.Sprintf("&#%d;", row[0]))
		mapped[row[0]-0x80] = true
	}
	for b := 0x80; b <= 0x9f; b++ {
		if !mapped[b-0x80] {
			assertDecodedHtmlSame(t, "", fmt.Sprintf("&#x%x;", b))
		}
	}
}

func TestAppendNumericEntityAndEncodeOnto(t *testing.T) {
	var sb strings.Builder
	var cps strings.Builder
	// Test with a set of legal code points.
	for _, codepoint := range []int{
		9, '\n', '@', 0xa0, 0xff, 0x100, 0xfff, 0x1000, 0x123a, 0xfffd,
		0x10000, 0x10FFFF - 2,
	} {
		appendNumericEntity(codepoint, &sb)
		sb.WriteByte(' ')
		cps.WriteRune(rune(codepoint))
		cps.WriteByte(' ')
	}

	if got, want := sb.String(),
		"&#9; &#10; &#64; &#xa0; &#xff; &#x100; &#xfff; &#x1000; "+
			"&#x123a; &#xfffd; &#x10000; &#x10fffd; "; got != want {
		t.Errorf("numeric entities = %q, want %q", got, want)
	}

	var out strings.Builder
	encodeHtmlAttribOnto(cps.String(), &out)
	if got, want := out.String(),
		"\t \n &#64; \u00a0 \u00ff \u0100 \u0fff \u1000 "+
			"\u123a &#xfffd; &#x10000; &#x10fffd; "; got != want {
		t.Errorf("encoded attributes = %q, want %q", got, want)
	}
}

func TestAppendIllegalNumericEntityAndEncodeOnto(t *testing.T) {
	var sb strings.Builder
	var cps strings.Builder
	// Code points to which HTML forbids a numeric character reference.
	for _, codepoint := range []int{
		0, 8, '\r', 0x1f, 0x7f, 0x80, 0x85, 0x9f, 0xd800, 0xdfff,
		0xfdd0, 0xfdef, 0xfffe, 0xffff, 0x1fffe, 0x3ffff, 0x10ffff,
		0x10FFFF + 1, -1,
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("illegal code point %d was accepted", codepoint)
				}
			}()
			appendNumericEntity(codepoint, &sb)
		}()
		if 0 <= codepoint && codepoint <= 0x10FFFF {
			// A surrogate is written in WTF-8, as the sanitizer carries it, so
			// that the encoder sees the code unit the original's does.
			cps.Write(appendRuneWtf8(nil, rune(codepoint)))
			cps.WriteByte(',')
		}
	}
	if got := sb.String(); got != "" {
		t.Errorf("numeric entities = %q, want empty", got)
	}

	// The encoder elides all of them, except that CR becomes LF.
	var out strings.Builder
	encodeHtmlAttribOnto(cps.String(), &out)
	if got, want := out.String(), ",,\n,,,,,,,,,,,,,,,"; got != want {
		t.Errorf("encoded attributes = %q, want %q", got, want)
	}
}

func TestAngularJsBracesInTextNode(t *testing.T) {
	var sb strings.Builder

	encodePcdataOnto("{{angularVariable}}", &sb)
	if got, want := sb.String(), "{<!-- -->{angularVariable}}"; got != want {
		t.Errorf("pcdata = %q, want %q", got, want)
	}

	sb.Reset()

	encodePcdataOnto("{", &sb)
	encodePcdataOnto("{angularVariable}}", &sb)
	if got, want := sb.String(), "{<!-- -->{angularVariable}}"; got != want {
		t.Errorf("pcdata = %q, want %q", got, want)
	}
}

func assertStripped(t *testing.T, stripped, orig string) {
	t.Helper()
	if got := stripBannedCodeunits(orig); got != stripped {
		t.Errorf("stripBannedCodeunits(%q) = %q, want %q", orig, got, stripped)
	}
}

func TestStripBannedCodeunits(t *testing.T) {
	assertStripped(t, "", "")
	assertStripped(t, "foo", "foo")
	assertStripped(t, "foobar", "foo\u0000bar")
	assertStripped(t, "foobar", "foo\u0000bar\u0000")
	assertStripped(t, "foobar", "foo\ufffebar\u0008")
	assertStripped(t, "foobar", utf16String('f', 'o', 'o', 0xD800, 'b', 'a', 'r', 0xDC00))
	assertStripped(t, "foo\U00010000bar",
		utf16String('f', 'o', 'o', 0xD800, 0xD800, 0xDC00, 'b', 'a', 'r'))
	assertStripped(t, "foo\U00010000bar",
		utf16String('f', 'o', 'o', 0xD800, 0xDC00, 0xD800, 'b', 'a', 'r'))
	assertStripped(t, "foo\U00010000bar",
		utf16String('f', 'o', 'o', 0xD800, 0xDC00, 0xDC00, 'b', 'a', 'r'))
	assertStripped(t, "foo\U00010000bar",
		utf16String('f', 'o', 'o', 0xDC00, 0xD800, 0xDC00, 'b', 'a', 'r'))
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
		// The original takes a prefix counted in UTF-16 code units, which is
		// two code points after the plane's number.
		prefix := fmt.Sprintf("%02x", plane) +
			string(rune(o+0xffef)) + string(rune(o+0xfffd))
		s := prefix + string(rune(o+0xfffe)) + string(rune(o+0xffff))
		assertStripped(t, prefix, s)

		s = "foo" + string(rune(o+0xfffe)) + string(rune(o+0xffff)) + "bar"
		assertStripped(t, "foobar", s)
	}
}

// TestBadlyDonePostProcessingWillnotAllowInsertingNonceAttributes checks that
// ad-hoc post processing of the output cannot turn text or an attribute value
// into an attribute with CSP directives.
func TestBadlyDonePostProcessingWillnotAllowInsertingNonceAttributes(t *testing.T) {
	var pcdata strings.Builder
	encodePcdataOnto("\" nonce=xyz", &pcdata)
	if got, want := pcdata.String(), "&#34; nonce&#61;xyz"; got != want {
		t.Errorf("pcdata = %q, want %q", got, want)
	}

	var rcdata strings.Builder
	EncodeRcdataOnto("\" nonce=xyz", &rcdata)
	if got, want := rcdata.String(), "&#34; nonce&#61;xyz"; got != want {
		t.Errorf("rcdata = %q, want %q", got, want)
	}

	var attrib strings.Builder
	encodeHtmlAttribOnto("a nonce=xyz ", &attrib)
	if got, want := attrib.String(), "a nonce&#61;xyz "; got != want {
		t.Errorf("attribute = %q, want %q", got, want)
	}
}

func assertRcdataEncoded(t *testing.T, want, plainText string) {
	t.Helper()
	var sb strings.Builder
	EncodeRcdataOnto(plainText, &sb)
	if got := sb.String(); got != want {
		t.Errorf("rcdata(%q) = %q, want %q", plainText, got, want)
	}
}

// TestRiskyNormalization checks the characters whose compatibility
// decomposition contains ASCII punctuation are written as references so that a
// later normalization of the output cannot produce an HTML special character.
//
// The original also checks that table against the JDK's own normalization; the
// Go standard library has no Unicode normalization, so the table is pinned by
// these cases instead.
func TestRiskyNormalization(t *testing.T) {
	assertRcdataEncoded(t, "Small Less-than Sign : &#xfe64;",
		"Small Less-than Sign : \ufe64")
	assertRcdataEncoded(t, "Fullwidth Quotation Mark : &#xff02;",
		"Fullwidth Quotation Mark : \uff02")
	assertRcdataEncoded(t, "Greek Varia : &#x1fef;", "Greek Varia : \u1fef")
	assertRcdataEncoded(t, "Greek Question Mark : &#x37e;",
		"Greek Question Mark : \u037e")
	assertRcdataEncoded(t, "One Dot Leader : &#x2024;", "One Dot Leader : \u2024")
	assertRcdataEncoded(t, "Double Exclamation Mark : &#x203c;",
		"Double Exclamation Mark : \u203c")

	// Everything from U+FE60 up is written as a reference whether or not it
	// normalizes to something risky: the byte order mark, the fullwidth letters
	// and the replacement character among them.
	assertRcdataEncoded(t, "BOM : &#xfeff;", "BOM : \ufeff")
	assertRcdataEncoded(t, "Fullwidth A : &#xff21;", "Fullwidth A : \uff21")
	assertRcdataEncoded(t, "Replacement : &#xfffd;", "Replacement : \ufffd")
	assertRcdataEncoded(t, "Arabic ligature : &#xfefb;", "Arabic ligature : \ufefb")

	// Below U+FE60, characters with a harmless or no decomposition pass.
	assertRcdataEncoded(t, "NBSP : \u00a0", "NBSP : \u00a0")
	assertRcdataEncoded(t, "Ligature : \ufb01", "Ligature : \ufb01")
	assertRcdataEncoded(t, "CJK : \u4e2d\u6587", "CJK : \u4e2d\u6587")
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

	var attrib strings.Builder
	encodeHtmlAttribOnto("a\r\nb\rc", &attrib)
	if got, want := attrib.String(), "a\nb\nc"; got != want {
		t.Errorf("attributes = %q, want %q", got, want)
	}
	var pcdata strings.Builder
	encodePcdataOnto("a\r\nb\rc", &pcdata)
	if got, want := pcdata.String(), "a\nb\nc"; got != want {
		t.Errorf("pcdata = %q, want %q", got, want)
	}
}
