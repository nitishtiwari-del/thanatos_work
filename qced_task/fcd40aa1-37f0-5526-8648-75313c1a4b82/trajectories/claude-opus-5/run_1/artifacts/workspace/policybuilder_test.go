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
	"regexp"
	"strings"
	"testing"
)

func TestPolicyBuilderRejectsRelValuesWithSpaces(t *testing.T) {
	_, err := NewPolicyBuilder().RequireRelsOnLinks("no follow").ToFactory()
	want := `spaces in input.  use f("foo", "bar") not f("foo bar")`
	if err == nil || err.Error() != want {
		t.Errorf("RequireRelsOnLinks with a space gave the error %v, want %q", err, want)
	}
	if _, err := NewPolicyBuilder().SkipRelsOnLinks("no follow").ToFactory(); err == nil {
		t.Error("SkipRelsOnLinks with a space was accepted")
	}
}

func TestPolicyBuilderRelsOnLinks(t *testing.T) {
	linkPolicy := func(build func(*PolicyBuilder) *PolicyBuilder) *PolicyFactory {
		t.Helper()
		b := NewPolicyBuilder().
			AllowElements("a").
			AllowAttributes("href", "target", "rel").OnElements("a").
			AllowStandardURLProtocols()
		factory, err := build(b).ToFactory()
		if err != nil {
			t.Fatal(err)
		}
		return factory
	}
	tests := []struct {
		name  string
		build func(*PolicyBuilder) *PolicyBuilder
		input string
		want  string
	}{
		{
			"nofollow is added",
			func(b *PolicyBuilder) *PolicyBuilder { return b.RequireRelNofollowOnLinks() },
			`<a href="http://e.com/">x</a>`,
			`<a href="http://e.com/" rel="nofollow">x</a>`,
		},
		{
			"a target gets the default rel values",
			func(b *PolicyBuilder) *PolicyBuilder { return b },
			`<a href="http://e.com/" target="_blank">x</a>`,
			`<a href="http://e.com/" target="_blank" rel="noopener noreferrer">x</a>`,
		},
		{
			"required values join the ones already there",
			func(b *PolicyBuilder) *PolicyBuilder { return b.RequireRelsOnLinks("nofollow") },
			`<a href="http://e.com/" rel="Author">x</a>`,
			`<a href="http://e.com/" rel="author nofollow">x</a>`,
		},
		{
			"skipped values are left off",
			func(b *PolicyBuilder) *PolicyBuilder { return b.SkipRelsOnLinks("noreferrer") },
			`<a href="http://e.com/" target="_blank">x</a>`,
			`<a href="http://e.com/" target="_blank" rel="noopener">x</a>`,
		},
		{
			"a rel value is left alone where the policy adds none",
			func(b *PolicyBuilder) *PolicyBuilder { return b.SkipRelsOnLinks("nofollow") },
			`<a href="http://e.com/" rel="nofollow">x</a>`,
			`<a href="http://e.com/" rel="nofollow">x</a>`,
		},
		{
			"a skipped value is dropped from the rel of a targetted link",
			func(b *PolicyBuilder) *PolicyBuilder { return b.SkipRelsOnLinks("nofollow") },
			`<a href="http://e.com/" target="_blank" rel="nofollow">x</a>`,
			`<a href="http://e.com/" target="_blank" rel="noopener noreferrer">x</a>`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := linkPolicy(test.build).Sanitize(test.input); got != test.want {
				t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestPolicyBuilderAttributeMatchers(t *testing.T) {
	factory, err := NewPolicyBuilder().
		AllowElements("span", "div").
		AllowAttributes("class").MatchingPattern(regexp.MustCompile(`[a-z]+`)).
		OnElements("span").
		AllowAttributes("dir").MatchingValues(true, "ltr", "rtl").Globally().
		AllowAttributes("id").MatchingFilter(func(value string) bool {
		return !strings.ContainsAny(value, " \t")
	}).OnElements("div").
		ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ input, want string }{
		{`<span class="good">x</span>`, `<span class="good">x</span>`},
		{`<span class="B4D">x</span>`, `x`},
		{`<span dir="RTL">x</span>`, `<span dir="rtl">x</span>`},
		{`<div dir="sideways">x</div>`, `<div>x</div>`},
		{`<div id="a b">x</div>`, `<div>x</div>`},
		{`<div id="ab">x</div>`, `<div id="ab">x</div>`},
	}
	for _, test := range tests {
		if got := factory.Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestPolicyBuilderElementPolicyRenames(t *testing.T) {
	factory, err := NewPolicyBuilder().
		AllowElements("p").
		AllowElementsWithPolicy(NewElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return "div", append(attrs, "class", "header-"+elementName), true
			}), "h1", "h2").
		AllowAttributes("class").OnElements("div").
		ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	got := factory.Sanitize("<h1>a</h1><h2>b</h2><p>c</p>")
	want := `<div class="header-h1">a</div><div class="header-h2">b</div><p>c</p>`
	if got != want {
		t.Errorf("Sanitize = %q, want %q", got, want)
	}
}

func TestPolicyBuilderTextContainers(t *testing.T) {
	factory, err := NewPolicyBuilder().
		AllowElements("p", "b").DisallowTextIn("b").ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	if got := factory.Sanitize("<p>kept<b>dropped</b></p>"); got != "<p>kept<b></b></p>" {
		t.Errorf("Sanitize = %q", got)
	}
}

func TestPolicyBuilderWithoutAttributes(t *testing.T) {
	// A span with no attributes is dropped by default.
	factory, err := NewPolicyBuilder().AllowElements("span", "p").ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	if got := factory.Sanitize("<p><span>x</span></p>"); got != "<p>x</p>" {
		t.Errorf("Sanitize = %q, want %q", got, "<p>x</p>")
	}
	kept, err := NewPolicyBuilder().AllowElements("span", "p").
		AllowWithoutAttributes("span").ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	if got := kept.Sanitize("<p><span>x</span></p>"); got != "<p><span>x</span></p>" {
		t.Errorf("Sanitize = %q", got)
	}
}

func TestPolicyBuilderURLProtocols(t *testing.T) {
	factory, err := NewPolicyBuilder().
		AllowElements("a").AllowAttributes("href").OnElements("a").
		AllowURLProtocols("https").ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ input, want string }{
		{`<a href="https://e.com/">x</a>`, `<a href="https://e.com/">x</a>`},
		{`<a href="http://e.com/">x</a>`, `x`},
		{`<a href="/relative">x</a>`, `<a href="/relative">x</a>`},
		{`<a href="//e.com/">x</a>`, `x`},
		{`<a href="javascript:alert(1)">x</a>`, `x`},
	}
	for _, test := range tests {
		if got := factory.Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
