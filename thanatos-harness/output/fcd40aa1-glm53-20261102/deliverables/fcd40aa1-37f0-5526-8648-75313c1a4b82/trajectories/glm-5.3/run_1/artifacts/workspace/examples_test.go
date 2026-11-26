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
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// Tests for the example policies, carried over from the original's examples
// module.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// TestExamplesRunOnEmptyInput: each example must run to completion, and emit
// nothing, on empty input.
func TestExamplesRunOnEmptyInput(t *testing.T) {
	var ebay strings.Builder
	if err := EbayPolicyExampleRun(strings.NewReader(""), &ebay); err != nil {
		t.Fatal(err)
	}
	if got := ebay.String(); got != "" {
		t.Errorf("ebay run on empty input = %q, want empty", got)
	}

	var slashdot strings.Builder
	if err := SlashdotPolicyExampleRun(strings.NewReader(""), &slashdot); err != nil {
		t.Fatal(err)
	}
	if got := slashdot.String(); got != "" {
		t.Errorf("slashdot run on empty input = %q, want empty", got)
	}

	var urlText strings.Builder
	if err := UrlTextExampleRun(&urlText); err != nil {
		t.Fatal(err)
	}
	if got := urlText.String(); got != "" {
		t.Errorf("urlText run on empty input = %q, want empty", got)
	}
}

// TestExamplesSlashdotRun exercises the Slashdot policy: allowed elements (p, b,
// tt, blockquote, a, and the custom quote and ecode) survive; align is kept but
// lower-cased; href is kept and gains rel="nofollow"; style, onclick, script
// (with its body) and a javascript: link are dropped, the latter leaving only
// its text.
func TestExamplesSlashdotRun(t *testing.T) {
	input :=
		"<p align=\"Right\" style=\"color:red\">Hello <b>bold</b>" +
			" <tt>mono</tt> <script>alert(1)</script></p>\n" +
			"<blockquote>quoted <a href=\"http://example.com/\"" +
			" onclick=\"evil()\">link</a>" +
			" <a href=\"javascript:alert(1)\">bad</a></blockquote>\n" +
			"<quote>custom</quote><ecode>x &lt; y</ecode>"
	var out strings.Builder
	if err := SlashdotPolicyExampleRun(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	want :=
		"<p align=\"right\">Hello <b>bold</b> <tt>mono</tt> </p>\n" +
			"<blockquote>quoted <a href=\"http://example.com/\"" +
			" rel=\"nofollow\">link</a> bad</blockquote>\n" +
			"<quote>custom</quote><ecode>x &lt; y</ecode>"
	if got := out.String(); got != want {
		t.Errorf("slashdot run = %q, want %q", got, want)
	}
}

// TestExamplesEbayRun exercises the eBay policy through run: ids, classes,
// styling, titles, fonts, on-site image URLs and sized images survive; event
// handlers, script and iframe are dropped; links gain rel="nofollow" and have
// = encoded in the URL.
func TestExamplesEbayRun(t *testing.T) {
	input :=
		"<div id=\"listing\" class=\"item\" style=\"color: red\">\n" +
			"<h1 title=\"Sale!\">Big <font color=\"#ff0000\" size=\"3\">Sale" +
			"</font></h1>\n" +
			"<p align=\"center\" onclick=\"alert(1)\">Buy " +
			"<a href=\"http://example.com/item?id=1\">now</a>\n" +
			"<img src=\"/images/item.png\" alt=\"Item\" width=\"100\"" +
			" onerror=\"alert(1)\"></p>" +
			"<script>alert(\"bad\")</script>" +
			"<iframe src=\"http://evil.example.com/\"></iframe>\n" +
			"</div>"
	var out strings.Builder
	if err := EbayPolicyExampleRun(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	want :=
		"<div id=\"listing\" class=\"item\" style=\"color:red\">\n" +
			"<h1 title=\"Sale!\">Big <font color=\"#ff0000\" size=\"3\">Sale" +
			"</font></h1>\n" +
			"<p align=\"center\">Buy " +
			"<a href=\"http://example.com/item?id&#61;1\" rel=\"nofollow\">" +
			"now</a>\n" +
			"<img src=\"/images/item.png\" alt=\"Item\" width=\"100\" /></p>\n" +
			"</div>"
	if got := out.String(); got != want {
		t.Errorf("ebay run = %q, want %q", got, want)
	}
}

func TestExamplesSanitizeRemovesScripts(t *testing.T) {
	input :=
		"<p>Hello World</p>" +
			"<script language=\"text/javascript\">alert(\"bad\");</script>"
	sanitized := EbayPolicyDefinition().Sanitize(input)
	if want := "<p>Hello World</p>"; sanitized != want {
		t.Errorf("sanitize = %q, want %q", sanitized, want)
	}
}

func TestExamplesSanitizeRemovesOnclick(t *testing.T) {
	input := "<p onclick=\"alert(\"bad\");\">Hello World</p>"
	sanitized := EbayPolicyDefinition().Sanitize(input)
	if want := "<p>Hello World</p>"; sanitized != want {
		t.Errorf("sanitize = %q, want %q", sanitized, want)
	}
}

func TestExamplesTextAllowedInLinks(t *testing.T) {
	input := "<a href=\"../good.html\">click here</a>"
	sanitized := EbayPolicyDefinition().Sanitize(input)
	want := "<a href=\"../good.html\" rel=\"nofollow\">click here</a>"
	if sanitized != want {
		t.Errorf("sanitize = %q, want %q", sanitized, want)
	}
}

func TestExamplesUrlText(t *testing.T) {
	var out strings.Builder
	if err := UrlTextExampleRun(&out,
		"<a href='//www.example.com/'>Examples<br> like this</a> are fun!\n",
		"<img src='https://www.example.com/example.png'> are fun!\n",
		"<a href='www.google.com'>This</a> is not a link to google!"); err != nil {
		t.Fatal(err)
	}
	want := "" +
		"<a href=\"//www.example.com/\">Examples<br /> like this</a>" +
		" - www.example.com are fun!\n" +
		"\n" +
		"<img src=\"https://www.example.com/example.png\" />" +
		" - www.example.com are fun!\n" +
		"\n" +
		"<a href=\"www.google.com\">This</a> is not a link to google!"
	if got := out.String(); got != want {
		t.Errorf("urlText run = %q, want %q", got, want)
	}
}
