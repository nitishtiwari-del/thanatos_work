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

// Tests for the nesting limit, carried over from the original's HtmlSanitizerTest.

package htmlsanitizer

import (
	"strings"
	"testing"
	"time"
)

// nest wraps inner in depth nested div elements, as the original's nest does.
func nest(inner string, depth int) string {
	var sb strings.Builder
	for i := 0; i < depth; i++ {
		sb.WriteString("<div>")
	}
	sb.WriteString(inner)
	for i := 0; i < depth; i++ {
		sb.WriteString("</div>")
	}
	return sb.String()
}

// TestNestingTextSurvivesPastTheNestingLimit: issue #205.  The nesting limit
// bounds how deep the output nests; it is not a licence to delete content.
// Markup nested past the limit used to come out as a well-formed stack of empty
// elements with the author's text removed from the middle, silently.  It should
// flatten instead.
func TestNestingTextSurvivesPastTheNestingLimit(t *testing.T) {
	p := NewHtmlPolicyBuilder().AllowElements("div").ToFactory()
	for _, depth := range []int{100, 255, 256, 257, 300, 1000} {
		if out := p.Sanitize(nest("MARKER", depth)); !strings.Contains(out, "MARKER") {
			t.Errorf("depth %d: text should survive: %q", depth, out)
		}
	}
	// The output itself stays bounded; it is the text that is kept.
	deep := p.Sanitize(nest("MARKER", 1000))
	if got := strings.Count(deep, "<div>"); got != 256 {
		t.Errorf("open divs = %d, want 256", got)
	}
	if got := strings.Count(deep, "</div>"); got != 256 {
		t.Errorf("close divs = %d, want 256", got)
	}
}

// TestNestingElementAtDefaultNestingLimitRoundTrips: the element at the 256th
// level is emitted and must also be closed.
func TestNestingElementAtDefaultNestingLimitRoundTrips(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("div", "span", "p").
		AllowWithoutAttributes("span").
		ToFactory()
	input := nest("<span>x</span><p>y</p>", 255)
	out := p.Sanitize(input)

	if out != input {
		t.Errorf("sanitize = %q, want %q", out, input)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestNestingTextKeptPastTheNestingLimitIsEscaped: issue #205.  Text kept past
// the limit is still text: it is escaped on the way out and cannot reintroduce
// markup.
func TestNestingTextKeptPastTheNestingLimitIsEscaped(t *testing.T) {
	p := NewHtmlPolicyBuilder().AllowElements("div").ToFactory()
	out := p.Sanitize(nest("1<2 & <img src=x onerror=alert(1)>", 300))
	if !strings.Contains(out, "1&lt;2") {
		t.Errorf("the text should be escaped: %q", out)
	}
	if strings.Contains(out, "<img") {
		t.Errorf("no image tag should survive: %q", out)
	}
	if strings.Contains(out, "onerror") {
		t.Errorf("no event handler should survive: %q", out)
	}
}

// TestNestingSuppressedContentDoesNotResurfacePastTheNestingLimit: keeping text
// past the limit must not resurface content the policy would have suppressed.
// The policy decides to skip a script or style body when it sees the start tag;
// a tag the balancer drops never reaches it, so the balancer has to keep that
// content suppressed itself.
func TestNestingSuppressedContentDoesNotResurfacePastTheNestingLimit(t *testing.T) {
	p := NewHtmlPolicyBuilder().AllowElements("div").ToFactory()
	for _, elementName := range []string{
		"script", "style", "noscript", "nostyle", "noembed", "noframes",
		"iframe", "object", "title"} {
		out := p.Sanitize(nest("<"+elementName+">SECRET</"+elementName+">", 300))
		if strings.Contains(out, "SECRET") {
			t.Errorf("%s content should stay suppressed: %q", elementName, out)
		}
	}
	// Unbalanced input fails closed rather than open.
	if out := p.Sanitize(nest("<script>SECRET", 300)); strings.Contains(out, "SECRET") {
		t.Errorf("unbalanced script content should stay suppressed: %q", out)
	}
	if out := p.Sanitize(nest("<script><script>SECRET</script></script>", 300)); strings.Contains(out, "SECRET") {
		t.Errorf("nested script content should stay suppressed: %q", out)
	}
	// But ordinary text outside the suppressed element still comes through.
	if out := p.Sanitize(nest("<script>S</script>VISIBLE", 300)); !strings.Contains(out, "VISIBLE") {
		t.Errorf("text outside the suppressed element should come through: %q", out)
	}

	// The same holds for an element the policy, rather than the fixed list, says
	// to suppress text in: the balancer has to ask the policy.
	q := NewHtmlPolicyBuilder().
		AllowElements("div").
		DisallowTextIn("template").
		ToFactory()
	deep := nest("<template>SECRET</template>", 300)
	if out := q.Sanitize(deep); strings.Contains(out, "SECRET") {
		t.Errorf("template content should stay suppressed: %q", out)
	}
	// Also with an HtmlChangeReporter between the balancer and the policy.
	listener := noopChangeListener{}
	if out := q.SanitizeWithListener(deep, listener, nil); strings.Contains(out, "SECRET") {
		t.Errorf("template content should stay suppressed behind a reporter: %q", out)
	}
	// And the template's text still shows where nothing disallows it.
	if out := p.Sanitize(deep); !strings.Contains(out, "SECRET") {
		t.Errorf("template content should show where nothing disallows it: %q", out)
	}
}

// noopChangeListener ignores every notification, as the original's anonymous
// listeners do when only the output is under test.
type noopChangeListener struct{}

func (noopChangeListener) DiscardedTag(context interface{}, elementName string) {
	// Not under test.
}

func (noopChangeListener) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
	// Not under test.
}

func (noopChangeListener) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}

func (noopChangeListener) DiscardedText(context interface{}, elementName, text string) {
}

// TestNestingLongRunOfUnknownTagsIsLinear: the balancer forwards tags it does
// not recognize without counting them toward the nesting limit, so a run of
// them is the one way to grow the policy's open-element stack without bound.
// Nothing on the per-tag or per-text path may walk that stack, or a few hundred
// kilobytes of unknown tags cost seconds of CPU.  Quadratic behaviour takes
// minutes here; linear takes a fraction of a second.
func TestNestingLongRunOfUnknownTagsIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().AllowElements("div").ToFactory()
	const n = 200_000
	var html, expected strings.Builder
	html.WriteString("<div>")
	expected.WriteString("<div>")
	for i := 0; i < n; i++ {
		html.WriteString("<zz>a")
		expected.WriteByte('a')
	}
	for i := 0; i < n; i++ {
		html.WriteString("</zz>")
	}
	html.WriteString("</div>")
	expected.WriteString("</div>")

	started := time.Now()
	out := p.Sanitize(html.String())
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	if out != expected.String() {
		t.Errorf("sanitize = %q, want %q", out[:200], expected.String()[:200])
	}
}

// TestNestingLimitReportsDiscardedTags: issue #205.  A tag dropped for
// exceeding the nesting limit is discarded from the input, so a listener should
// hear about it.  The tag balancer runs upstream of the policy, and so upstream
// of HtmlChangeReporter, so this previously went unreported and the loss was
// undetectable.
func TestNestingLimitReportsDiscardedTags(t *testing.T) {
	var discarded []string
	listener := tagCollector{tags: &discarded}
	p := NewHtmlPolicyBuilder().AllowElements("div").ToFactory()

	out := p.SanitizeWithListener(nest("MARKER", 300), listener, nil)
	if !strings.Contains(out, "MARKER") {
		t.Errorf("the text should survive: %q", out)
	}
	// 300 requested, 256 emitted, so 44 were dropped by the limit.
	if len(discarded) != 44 {
		t.Errorf("discarded tags = %v, want 44", discarded)
	}
	for _, name := range discarded {
		if name != "div" {
			t.Errorf("discarded tag = %q, want div", name)
		}
	}

	// Nothing to report when the input stays within the limit.
	discarded = nil
	p.SanitizeWithListener(nest("MARKER", 10), listener, nil)
	if len(discarded) != 0 {
		t.Errorf("discarded tags = %v, want none", discarded)
	}
}

// tagCollector records each discarded tag.
type tagCollector struct{ tags *[]string }

func (c tagCollector) DiscardedTag(context interface{}, elementName string) {
	*c.tags = append(*c.tags, elementName)
}

func (c tagCollector) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
}

func (c tagCollector) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}

func (c tagCollector) DiscardedText(context interface{}, elementName, text string) {
}
