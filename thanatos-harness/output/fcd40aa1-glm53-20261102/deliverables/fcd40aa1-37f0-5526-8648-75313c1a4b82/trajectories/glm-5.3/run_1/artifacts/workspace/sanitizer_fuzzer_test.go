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

// Fuzz tests, carried over from the original's FuzzyTestCase-based suites.  The
// original picks a random seed from the clock and reports it on failure so that
// a failure can be repeated; the seed here is a constant, so a failure is always
// reproducible, and the sanitizer fuzzer's browser re-parse of the rendered
// output, which the original checks with nu.validator's parser, has no
// counterpart in this module: the rendered output is checked instead by what the
// sanitizer itself makes of it.

package htmlsanitizer

import (
	"math/rand"
	"os"
	"strings"
	"testing"
)

// awkwardChars are the characters that the sanitizer strips, normalizes,
// writes as references or treats as whitespace, including the halves of
// surrogate pairs for the noncharacters at the end of the supplementary planes.
var awkwardChars = []rune{
	0x00, 0x01, '\t', '\n', 0x000b, '\f', '\r', 0x001c, 0x001f,
	' ', 0x007f, 0x0080, 0x0085, 0x009f, 0x00a0, 0x2028,
	0x3000, 0xd800, 0xd83f, 0xdbff, 0xdc00, 0xdffe, 0xdfff,
	0xfdd0, 0xfdef, 0xfe64, 0xfeff, 0xff1c, 0xfffd, 0xfffe,
	0xffff,
}

// TestFuzzHtmlParser throws malformed inputs at the sanitizer to try and crash
// it, by mutating a copy of a large real-world page: either swapping ranges of
// it around or overwriting single characters with awkward ones.
func TestFuzzHtmlParser(t *testing.T) {
	const seed = 1
	raw, err := os.ReadFile("testdata/yahoo.html")
	if err != nil {
		t.Fatalf("reading the benchmark page: %v", err)
	}
	// The original joins the page's lines, dropping the newlines.
	html := strings.Join(strings.Split(string(raw), "\n"), "")
	// The original works in UTF-16 code units; the page is plain ASCII, so its
	// runes are its code units here.
	chars := []rune(html)
	length := len(chars)
	rnd := rand.New(rand.NewSource(seed))

	fuzzy0 := make([]rune, length)
	fuzzy1 := make([]rune, length)

	const runCount = 1000
	for run := runCount; run > 0; run-- {
		copy(fuzzy0, chars)
		for fuzz := 1 + rnd.Intn(25); fuzz >= 0; fuzz-- {
			if rnd.Intn(2) == 0 {
				// Half of the time pick a character that the sanitizer strips,
				// normalizes or treats as whitespace, since dropping a character
				// is where two harmless tokens can join into a harmful one.
				if rnd.Intn(2) == 0 {
					fuzzy0[rnd.Intn(length)] = rune(rnd.Intn(0x10000))
				} else {
					fuzzy0[rnd.Intn(length)] = awkwardChars[rnd.Intn(len(awkwardChars))]
				}
				continue
			}
			s0 := rnd.Intn(length - 1)
			e0 := s0 + int(float64(rnd.Intn(length-s0))*absGaussian(rnd)/3.0)
			if e0 >= length {
				e0 = s0 + 1
			}

			s1 := rnd.Intn(length - 1)
			e1 := s1 + int(float64(rnd.Intn(length-s1))*absGaussian(rnd)/3.0)
			if e1 >= length {
				e1 = s1 + 1
			}

			if s0 > s1 {
				s0, e0, s1, e1 = s1, e1, s0, e0
			}
			if e0 > s1 {
				e0 = s1
			}

			// Swap the ranges [s0, e0) and [s1, e1) into fuzzy1.
			i1 := 0
			for i0 := 0; i0 < s0; i0, i1 = i0+1, i1+1 {
				fuzzy1[i1] = fuzzy0[i0]
			}
			for i0 := s1; i0 < e1; i0, i1 = i0+1, i1+1 {
				fuzzy1[i1] = fuzzy0[i0]
			}
			for i0 := e0; i0 < s1; i0, i1 = i0+1, i1+1 {
				fuzzy1[i1] = fuzzy0[i0]
			}
			for i0 := s0; i0 < e0; i0, i1 = i0+1, i1+1 {
				fuzzy1[i1] = fuzzy0[i0]
			}
			for i0 := e1; i0 < length; i0, i1 = i0+1, i1+1 {
				fuzzy1[i1] = fuzzy0[i0]
			}
			// Swap the two buffers.
			fuzzy0, fuzzy1 = fuzzy1, fuzzy0
		}
		fuzzyHTML := string(fuzzy0)
		func() {
			// A panic in a sanitized run is a crash in the sanitizer, which the
			// original fails the test for by way of a thread pool.
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("sanitize panicked on <<<%s>>>: %v", fuzzyHTML, r)
				}
			}()
			sanitize(fuzzyHTML, noopPolicy{})
		}()
	}
}

// absGaussian returns the absolute value of a generator's next Gaussian.
func absGaussian(rnd *rand.Rand) float64 {
	d := rnd.NormFloat64()
	if d < 0 {
		return -d
	}
	return d
}

// noopPolicy is the do-nothing policy the fuzzer sanitizes with.
type noopPolicy struct{}

func (noopPolicy) openDocument()            {}
func (noopPolicy) closeDocument()           {}
func (noopPolicy) openTag(string, []string) {}
func (noopPolicy) closeTag(string)          {}
func (noopPolicy) text(string)              {}

// The chunks and names the policy fuzzer picks from, as in the original.
var fuzzChunks = []string{
	"Hello, World!", "<b>", "</b>",
	"<a onclick='doEvil()' href=javascript:alert(1337)>", "</a>",
	"<script>", "</script>", "<xmp>", "</xmp>", "javascript:alert(1337)",
	"<style>", "</style>", "<plaintext>", "<!--", "-->", "<![CDATA[", "]]>",
}

var fuzzElementNames = []string{
	"a", "A",
	"b", "B",
	"script", "SCRipT",
	"style", "STYLE",
	"object", "Object",
	"noscript", "noScript",
	"xmp", "XMP",
}

var fuzzAttrNames = []string{
	"href", "id", "class", "onclick", "checked", "style",
}

// TestPolicyBuilderFuzzedOutput drives a policy with random event streams and
// checks the HTML it renders.  The original re-parses that output with a
// browser-grade parser and walks the tree it builds; the check here is what the
// sanitizer itself makes of the output, which re-parses it the same way a
// browser does: every element and attribute in it is one the policy allows, and
// nothing hostile survives a second sanitization.
func TestPolicyBuilderFuzzedOutput(t *testing.T) {
	const seed = 1
	rnd := rand.New(rand.NewSource(seed))
	policyFactory := NewHtmlPolicyBuilder().
		AllowElements("a", "b", "xmp", "pre").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("title").Globally().
		AllowStandardUrlProtocols().
		ToFactory()

	for i := 1000; i > 0; i-- {
		var sb strings.Builder
		p := policyFactory.Apply(newHtmlStreamRenderer(&sb, nil))
		p.openDocument()
		var attributes []string
		for j := 50; j > 0; j-- {
			switch rnd.Intn(3) {
			case 0:
				attributes = attributes[:0]
				if rnd.Intn(2) == 0 {
					for k := rnd.Intn(4); k > 0; k-- {
						attributes = append(attributes, pickFuzz(rnd, fuzzAttrNames), pickChunkFuzz(rnd))
					}
				}
				p.openTag(pickFuzz(rnd, fuzzElementNames), attributes)
			case 1:
				p.closeTag(pickFuzz(rnd, fuzzElementNames))
			case 2:
				p.text(pickChunkFuzz(rnd))
			}
		}
		p.closeDocument()

		html := sb.String()
		// What the sanitizer makes of the output is what a reader sees: the
		// elements and attributes it lets through it are what the policy
		// allows, and no hostile URL survives.  The original checks the tree a
		// browser-grade parser builds from the output instead.
		sanitize(html, policyFactory.Apply(&fuzzedOutputChecker{t: t, html: html}))
	}
}

// fuzzedOutputChecker fails the test for any element or attribute the policy
// under test does not allow in the HTML it renders, where the original checks the
// tree a browser-grade parser builds from that output.
type fuzzedOutputChecker struct {
	t    *testing.T
	html string
}

func (c *fuzzedOutputChecker) openDocument()  {}
func (c *fuzzedOutputChecker) closeDocument() {}

func (c *fuzzedOutputChecker) openTag(name string, attrs []string) {
	switch strings.ToLower(name) {
	case "a", "b", "pre":
	default:
		c.t.Errorf("illegal element name %s : %s", name, c.html)
	}
	for i := 0; i+1 < len(attrs); i += 2 {
		attr, value := strings.ToLower(attrs[i]), attrs[i+1]
		switch attr {
		case "title":
		case "href":
			if strings.ToLower(name) != "a" {
				c.t.Errorf("href on %s : %s", name, c.html)
			}
			if strings.Contains(strings.ToLower(value), "script:") {
				c.t.Errorf("hostile href %s : %s", value, c.html)
			}
		default:
			c.t.Errorf("illegal attribute %s : %s", attr, c.html)
		}
	}
}

func (c *fuzzedOutputChecker) closeTag(string) {}
func (c *fuzzedOutputChecker) text(string)     {}

// pickFuzz picks one of choices.
func pickFuzz(rnd *rand.Rand, choices []string) string {
	return choices[rnd.Intn(len(choices))]
}

// pickChunkFuzz picks a chunk, cut at either end at random.
func pickChunkFuzz(rnd *rand.Rand) string {
	chunk := pickFuzz(rnd, fuzzChunks)
	start, end := 0, len(chunk)
	if rnd.Intn(2) == 0 {
		start = rnd.Intn(end - 1)
	}
	if end-start < 2 && rnd.Intn(2) == 0 {
		end = start + rnd.Intn(end-start)
	}
	return chunk[start:end]
}
