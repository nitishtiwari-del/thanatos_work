// Copyright (c) 2012, Mike Samuel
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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"strings"
	"testing"
)

// wtf8 returns the three-byte form of a code unit, which lets a test hand a
// lone surrogate to code that reads the form appendCodePoint writes.
func wtf8(unit rune) string {
	return string([]byte{
		byte(0xe0 | unit>>12),
		byte(0x80 | (unit>>6)&0x3f),
		byte(0x80 | unit&0x3f),
	})
}

func TestDecodeHTML(t *testing.T) {
	tests := []struct {
		inputHTML, wantText, wantAttr string
	}{
		{
			"The quick&nbsp;brown fox&#xa;jumps over&#xd;&#10;the lazy dog&#x000a;",
			"The quick\u00a0brown fox\njumps over\r\nthe lazy dog\n", "",
		},
		{`\\u000a`, `\\u000a`, ""},
		{"&#x000a;", "\n", ""},
		{"&#x00a;", "\n", ""},
		{"&#x0a;", "\n", ""},
		{"&#xa;", "\n", ""},
		{"&#x10000;", "\U00010000", ""},
		{"&#xa", "\n", ""},
		{"&#x00ziggy", "&#x00ziggy", ""},
		{"&#xa00z;", "&#xa00z;", ""},
		{"&#&#x000a;", "&#\n", ""},
		{"&#x&#x000a;", "&#x\n", ""},
		{"&#xa&#x000a;", "\n\n", ""},
		{"&#&#xa;", "&#\n", ""},
		{"&#x", "&#x", ""},
		{"&#x0", "", ""}, // NUL elided.
		{"&#", "&#", ""},
		{`\`, `\`, ""},
		{"&", "&", ""},
		{"&#000a;", "&#000a;", ""},
		{"&#10;", "\n", ""},
		{"&#010;", "\n", ""},
		{"&#0010;", "\n", ""},
		{"&#9;", "\t", ""},
		{"&#00ziggy", "&#00ziggy", ""},
		{"&#&#010;", "&#\n", ""},
		{"&#0&#010;", "\n", ""},
		{"&#01&#10;", "\n", ""},
		{"&#1", "", ""}, // Invalid XML char elided.
		{"&lt;", "<", ""},
		{"&gt;", ">", ""},
		{"&quot;", `"`, ""},
		{"&apos;", "'", ""},
		{"&#39;", "'", ""},
		{"&#x27;", "'", ""},
		{"&amp;", "&", ""},
		{"&amp;lt;", "&lt;", ""},
		{"&AMP;", "&", ""},
		{"&AMP", "&", ""},
		{"&AmP;", "&", ""},
		{"&Alpha;", "\u0391", ""},
		{"&alpha;", "\u03b1", ""},
		{"&Ascr;", "\U0001d49c", ""},
		{"&fjlig;", "fj", ""},
		{"&CounterClockwiseContourIntegral;", "\u2233", ""},
		{"&CounterClockwiseContourIntegral", "&CounterClockwiseContourIntegral", ""},
		{"&;", "&;", ""},
		{"&bogus;", "&bogus;", ""},
		{"?foo&param=bar", "?foo\u00b6m=bar", "?foo&param=bar"},
		{"?foo&para=bar", "?foo\u00b6=bar", "?foo&para=bar"},
		{"lt&lt;", "lt<", ""},
		{"ltlt;", "ltlt;", ""},
		{"lt&&#108;t;", "lt&lt;", ""},
		{"lt&&lt;", "lt&<", ""},
		{"\ufdddlt&&l\ufffet;" + wtf8(0xdc9c) + wtf8(0xd835) + "gt", "lt&&lt;gt", ""},
		{"lt&&lt;" + wtf8(0xdc9c), "lt&<", ""},
		{"lt&&lt;" + wtf8(0xd835), "lt&<", ""},
		{"a\u007fb", "ab", ""},
		{"a&#x7f;b", "ab", ""},
		{"a\u0085b", "ab", ""},
		{"a\u009fb", "ab", ""},
		{"a\u0085&l\u0085t;b", "a&lt;b", ""},
		{"a&#x85;b", "a\u2026b", ""},
		{"a&#133;b", "a\u2026b", ""},
		{"a&#x0085;b", "a\u2026b", ""},
		{"a&#x80;b", "a\u20acb", ""},
		{"a&#x9f;b", "a\u0178b", ""},
		{"a&#153;b", "a\u2122b", ""},
		{"a&#x81;b", "ab", ""},
		{"a&#x8d;b", "ab", ""},
		{"a&#x8f;b", "ab", ""},
		{"a&#x90;b", "ab", ""},
		{"a&#x9d;b", "ab", ""},
		{"a\u0080b", "ab", ""},
		{"a&#xa0;b", "a\u00a0b", ""},
		{"a\u00a0b", "a\u00a0b", ""},
		{"a\ufdd0b", "ab", ""},
		{"a&#xfdd0;b", "ab", ""},
		{"a\ufdcf\ufdf0b", "a\ufdcf\ufdf0b", ""},
		{"a\U0001fffeb", "ab", ""},
		{"a&#x1fffe;b", "ab", ""},
		{"a&#x10ffff;b", "ab", ""},
		{"a\U0001fffdb", "a\U0001fffdb", ""},
	}
	for _, test := range tests {
		wantAttr := test.wantAttr
		if wantAttr == "" {
			wantAttr = test.wantText
		}
		if got := DecodeHTML(test.inputHTML, false); got != test.wantText {
			t.Errorf("DecodeHTML(%q, false) = %q, want %q", test.inputHTML, got, test.wantText)
		}
		if got := DecodeHTML(test.inputHTML, true); got != wantAttr {
			t.Errorf("DecodeHTML(%q, true) = %q, want %q", test.inputHTML, got, wantAttr)
		}
	}
}

func TestC1NumericReferencesDecodeAsWindows1252(t *testing.T) {
	table := map[int]rune{
		0x80: 0x20ac, 0x82: 0x201a, 0x83: 0x0192, 0x84: 0x201e,
		0x85: 0x2026, 0x86: 0x2020, 0x87: 0x2021, 0x88: 0x02c6,
		0x89: 0x2030, 0x8a: 0x0160, 0x8b: 0x2039, 0x8c: 0x0152,
		0x8e: 0x017d, 0x91: 0x2018, 0x92: 0x2019, 0x93: 0x201c,
		0x94: 0x201d, 0x95: 0x2022, 0x96: 0x2013, 0x97: 0x2014,
		0x98: 0x02dc, 0x99: 0x2122, 0x9a: 0x0161, 0x9b: 0x203a,
		0x9c: 0x0153, 0x9e: 0x017e, 0x9f: 0x0178,
	}
	for b := 0x80; b <= 0x9f; b++ {
		want := ""
		if mapped, ok := table[b]; ok {
			want = string(mapped)
		}
		for _, input := range []string{
			"&#x" + strings.ToLower(itoaHex(b)) + ";",
			"&#" + itoa(b) + ";",
		} {
			if got := DecodeHTML(input, false); got != want {
				t.Errorf("DecodeHTML(%q) = %q, want %q", input, got, want)
			}
		}
	}
}

func TestAppendNumericEntityAndEncodeOnto(t *testing.T) {
	var sb strings.Builder
	var cps strings.Builder
	for _, codepoint := range []rune{
		9, '\n', '@', 0xa0, 0xff, 0x100, 0xfff, 0x1000, 0x123a, 0xfffd,
		0x10000, maxCodePoint - 2,
	} {
		if err := appendNumericEntity(&sb, codepoint); err != nil {
			t.Fatalf("appendNumericEntity(%x): %v", codepoint, err)
		}
		sb.WriteByte(' ')
		cps.WriteRune(codepoint)
		cps.WriteByte(' ')
	}
	want := "&#9; &#10; &#64; &#xa0; &#xff; &#x100; &#xfff; &#x1000; " +
		"&#x123a; &#xfffd; &#x10000; &#x10fffd; "
	if got := sb.String(); got != want {
		t.Errorf("entities = %q, want %q", got, want)
	}
	var out strings.Builder
	encodeHTMLAttribOnto(cps.String(), &out)
	wantOut := "\t \n &#64; \u00a0 \u00ff \u0100 \u0fff \u1000 " +
		"\u123a &#xfffd; &#x10000; &#x10fffd; "
	if got := out.String(); got != wantOut {
		t.Errorf("encodeHTMLAttribOnto = %q, want %q", got, wantOut)
	}
}

func TestAppendIllegalNumericEntity(t *testing.T) {
	for _, codepoint := range []rune{
		0, 8, '\r', 0x1f, 0x7f, 0x80, 0x85, 0x9f, 0xd800, 0xdfff,
		0xfdd0, 0xfdef, 0xfffe, 0xffff, 0x1fffe, 0x3ffff, 0x10ffff,
		maxCodePoint + 1, -1,
	} {
		var sb strings.Builder
		if err := appendNumericEntity(&sb, codepoint); err == nil {
			t.Errorf("appendNumericEntity(%x) accepted an illegal code point", codepoint)
		}
	}
}

func TestEncodePcdataOntoSplitsBraces(t *testing.T) {
	tests := []struct{ in, want string }{
		{"{{angular}}", "{<!-- -->{angular}}"},
		{"{", "{<!-- -->"},
		{"a{b", "a{b"},
		{"1 < 2 && 3 > 2", "1 &lt; 2 &amp;&amp; 3 &gt; 2"},
		{"a\r\nb\rc", "a\nb\nc"},
		{"\u0000\u0008", ""},
		{"\ufe64", "&#xfe64;"},
		{"\u1fef", "&#x1fef;"},
	}
	for _, test := range tests {
		var out strings.Builder
		encodePcdataOnto(test.in, &out)
		if got := out.String(); got != test.want {
			t.Errorf("encodePcdataOnto(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestStripBannedCodeunits(t *testing.T) {
	tests := []struct{ in, want string }{
		{"abc", "abc"},
		{"a\u0000b", "ab"},
		{"a\u0085b", "ab"},
		{"a\ufffeb", "ab"},
		{"a\U0001f600b", "a\U0001f600b"},
		{"a" + wtf8(0xd800) + "b", "ab"},
		{"a" + wtf8(0xd835) + wtf8(0xdd04) + "b", "a\U0001d504b"},
	}
	for _, test := range tests {
		if got := stripBannedCodeunits(test.in); got != test.want {
			t.Errorf("stripBannedCodeunits(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

// itoa formats a non-negative number in decimal.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// itoaHex formats a non-negative number in hexadecimal.
func itoaHex(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{"0123456789abcdef"[n%16]}, digits...)
		n /= 16
	}
	return string(digits)
}
