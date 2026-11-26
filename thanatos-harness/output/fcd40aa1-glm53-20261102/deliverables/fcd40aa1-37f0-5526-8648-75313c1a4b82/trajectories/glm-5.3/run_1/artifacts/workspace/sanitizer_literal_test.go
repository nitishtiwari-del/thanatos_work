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

// Tests for the filter that keeps literal text free of tags, carried over from
// the original's HtmlSanitizerTest.  The browser-parse comparisons the original
// makes with nu.validator's parser have no counterpart here; the sanitized
// output assertions carry the behaviour.

package htmlsanitizer

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// stringRepeatedTimes returns s repeated n times, as the original's helper of
// the same name does.
func stringRepeatedTimes(s string, n int) string {
	return strings.Repeat(s, n)
}

// noscriptStyleImg allows noscript, style with its text, and img with src.
func noscriptStyleImg() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("noscript", "style", "img").
		AllowTextIn("style").
		AllowAttributes("src").OnElements("img").
		AllowUrlProtocols("https").
		ToFactory()
}

// utf16Chunks splits text into its UTF-16 code units, as the original's
// substring(i, i+1) does, so a rechunking preprocessor sees the same pieces.
func utf16Chunks(text string, size int) []string {
	units := utf16.Encode([]rune(text))
	var chunks []string
	for i := 0; i < len(units); i += size {
		end := i + size
		if end > len(units) {
			end = len(units)
		}
		chunks = append(chunks, string(utf16.Decode(units[i:end])))
	}
	return chunks
}

// TestLiteralCVE11ChunkBoundariesCannotAssembleAnEndTag: the lexer hands the
// content of a literal element over in more than one chunk when a server-side
// script tag <%...%> sits in it, so the pieces of an end tag or a start tag can
// arrive in different chunks, and each chunk has to drop its own dangling <.
func TestLiteralCVE11ChunkBoundariesCannotAssembleAnEndTag(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noscript", "style", "img").
		AllowTextIn("style").
		AllowAttributes("src").OnElements("img").
		WithPreprocessor(HtmlStreamEventProcessorFunc(func(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
			return &utf16TextSplitter{newForwardingReceiver(sink)}
		})).
		ToFactory()

	want := "<noscript><style>/noscript>img src=x onerror=alert(1)>" +
		"</style></noscript>"
	if got := policy.Sanitize(
		"<noscript><style></noscript>" +
			"<img src=x onerror=alert(1)></style></noscript>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// utf16TextSplitter forwards each UTF-16 code unit of a text event as its own
// text event, as the original's test preprocessor does.
type utf16TextSplitter struct{ forwardingReceiver }

func (r *utf16TextSplitter) text(text string) {
	for _, chunk := range utf16Chunks(text, 1) {
		r.sink.text(chunk)
	}
}

// TestLiteralCVE12EndTagBehindAStrayBracket: a < that opens no tag used to
// carry everything up to the next > through as text, and that > could belong to
// an end tag inside the span, so <</noscript> and < </noscript> kept the
// breakout that a bare </noscript> lost.  The original fix had the same hole.
// The scan now resumes right after such a <.
func TestLiteralCVE12EndTagBehindAStrayBracket(t *testing.T) {
	policy := noscriptStyleImg()
	for _, c := range []struct{ in, want string }{
		{"<noscript><style><</noscript>" +
			"<<img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style></style></noscript>"},
		{"<noscript><style>< </noscript>" +
			"<img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style>< </style></noscript>"},
		{"<noscript><style><3</noscript>" +
			"<img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style><3</style></noscript>"},
		{"<noscript><style><?</noscript>" +
			"<img src=x onerror=alert(1)>?></style></noscript>",
			"<noscript><style><??></style></noscript>"},
		{"<noscript><style><!--</noscript>" +
			"<img src=x onerror=alert(1)>--></style></noscript>",
			"<noscript><style><!----></style></noscript>"},
		// The dropped tag takes a '<' just before it along: "<" + "/noscript>"
		// would otherwise be an end tag again.
		{"<noscript><style><<b>/noscript></style></noscript>",
			"<noscript><style>/noscript></style></noscript>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralCVE13DanglingBracketBeforeTheEndTag: once a breakout has put a
// browser in a markup state, a start tag left without its > inside the literal
// text is completed by the > of the sanitizer's own end tag.  A dangling < goes
// unless HTML whitespace follows it, which starts no tag in any browser state.
func TestLiteralCVE13DanglingBracketBeforeTheEndTag(t *testing.T) {
	policy := noscriptStyleImg()
	want := "<noscript><style>< img src=y onerror=alert(1)</style></noscript>"
	if got := policy.Sanitize(
		"<noscript><style>< </noscript>" +
			"<img src=y onerror=alert(1)</style></noscript>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	want = "<style>a { } b < c</style>"
	if got := policy.Sanitize("<style>a { } b < c</style>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestLiteralCVE14ChunksSplitByServerCode: the lexer hands the content of a
// literal element over in more than one chunk when a server-side script tag
// <%...%> sits in it.
func TestLiteralCVE14ChunksSplitByServerCode(t *testing.T) {
	want := "<noscript><style>/noscript>img src=x onerror=alert(1)>" +
		"</style></noscript>"
	if got := noscriptStyleImg().Sanitize(
		"<noscript><style><<<%%>/noscript><<<%%>" +
			"img src=x onerror=alert(1)></style></noscript>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestLiteralCVE15FixedSizeRechunking: text re-chunked by a preprocessor into
// fixed-size blocks, which can split a tag anywhere, still leaves nothing in the
// literal text that a browser could read as an end tag or as a start tag.
func TestLiteralCVE15FixedSizeRechunking(t *testing.T) {
	for _, size := range []int{1, 2, 3, 5, 7, 16} {
		policy := NewHtmlPolicyBuilder().
			AllowElements("noscript", "style", "img").
			AllowTextIn("style").
			AllowAttributes("src").OnElements("img").
			WithPreprocessor(HtmlStreamEventProcessorFunc(func(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
				return &fixedSizeTextSplitter{newForwardingReceiver(sink), size}
			})).
			ToFactory()
		for _, html := range []string{
			"<noscript><style><</noscript>" +
				"<<img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style>< </noscript>" +
				"<img src=y onerror=alert(1)</style></noscript>",
		} {
			out := policy.Sanitize(html)
			styleText := out[strings.Index(out, "<style>")+7 : strings.Index(out, "</style>")]
			if strings.Contains(styleText, "</") {
				t.Errorf("size %d: %q holds an end tag", size, out)
			}
			for i := 0; i+1 < len(styleText); i++ {
				if styleText[i] == '<' && styleText[i+1] >= 'a' && styleText[i+1] <= 'z' ||
					styleText[i] == '<' && styleText[i+1] >= 'A' && styleText[i+1] <= 'Z' {
					t.Errorf("size %d: %q holds a start tag", size, out)
				}
			}
		}
	}
}

// fixedSizeTextSplitter forwards text in fixed-size UTF-16 blocks.
type fixedSizeTextSplitter struct {
	forwardingReceiver
	size int
}

func (r *fixedSizeTextSplitter) text(text string) {
	for _, chunk := range utf16Chunks(text, r.size) {
		r.sink.text(chunk)
	}
}

// TestLiteralPreprocessorMayRecaseAnUnrecognizedTag: a preprocessor can hand
// the balancer a name in a case the lexer would not, such as CusTom.  The
// policy prepares its result under the canonical name, so the start has to be
// forwarded under it too.
func TestLiteralPreprocessorMayRecaseAnUnrecognizedTag(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("custom", "p").
		WithPreprocessor(HtmlStreamEventProcessorFunc(func(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
			return &tagRecaser{newForwardingReceiver(sink)}
		})).
		ToFactory()
	out := p.Sanitize("<custom><p>x</p></custom><custom>y</custom>")
	want := "<custom><p>x</p></custom><custom>y</custom>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// tagRecaser forwards tags under the name the policy sees.
type tagRecaser struct{ forwardingReceiver }

func (r *tagRecaser) openTag(elementName string, attrs []string) {
	r.sink.openTag(recaseTagName(elementName), attrs)
}

func (r *tagRecaser) closeTag(elementName string) {
	r.sink.closeTag(recaseTagName(elementName))
}

func recaseTagName(elementName string) string {
	if elementName == "custom" {
		return "CusTom"
	}
	return elementName
}

// TestLiteralCVE16RendererRefusesContainerEndTags: the renderer itself refuses
// literal content holding the end tag of an element that a browser reads as raw
// text, so a policy that never runs the filter, such as one built by hand on
// PolicyFactory.apply, is covered too.
func TestLiteralCVE16RendererRefusesContainerEndTags(t *testing.T) {
	for _, name := range []string{"noscript", "NOSCRIPT", "noframes", "noembed"} {
		var sb strings.Builder
		r := newHtmlStreamRenderer(&sb, nil)
		r.openDocument()
		r.openTag("style", nil)
		r.text("a{} </" + name + "><img src=x onerror=alert(1)> b{}")
		r.closeTag("style")
		r.closeDocument()
		if got, want := sb.String(), "<style></style>"; got != want {
			t.Errorf("%s: renderer = %q, want %q", name, got, want)
		}
	}
	// Names that only start alike are left alone.
	var sb strings.Builder
	r := newHtmlStreamRenderer(&sb, nil)
	r.openDocument()
	r.openTag("style", nil)
	r.text("a{} </noscripts> </no b{}")
	r.closeTag("style")
	r.closeDocument()
	if got, want := sb.String(), "<style>a{} </noscripts> </no b{}</style>"; got != want {
		t.Errorf("renderer = %q, want %q", got, want)
	}
}

// TestLiteralCVE17AllowedElementInStyleTextBypassesNoPolicy: under the
// reporter's policy an allowed element's tag inside style text came through
// verbatim, so neither its attribute policy nor its URL policy ran, and a >
// inside a quoted attribute value ended the scan for the tag early.
func TestLiteralCVE17AllowedElementInStyleTextBypassesNoPolicy(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("style", "img").
		AllowAttributes("src").OnElements("img").
		AllowTextIn("style").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{"<style>x{}<img src=x onerror=alert(1)>", "<style>x{}</style>"},
		{"<style>x{}<img src=javascript:alert(1)>", "<style>x{}</style>"},
		{"<style>x{}<img src=\"x>\" onerror=alert(1)>",
			"<style>x{}\" onerror=alert(1)></style>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralCVE18AllowedElementInScriptTextIsRemoved: text kept inside a
// script element loses an allowed element's tag too.
func TestLiteralCVE18AllowedElementInScriptTextIsRemoved(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("script", "img").
		AllowAttributes("src").OnElements("img").
		AllowTextIn("script").
		ToFactory()
	want := "<script>1</script>"
	if got := policy.Sanitize(
		"<script>1<img src=x onerror=alert(1)></script>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestLiteralLongRunOfUnmatchedTagsInLiteralTextIsLinear: a chunk of literal
// text full of start tags with no end tags is the worst case for pairing tags,
// since every one is searched for a match.
func TestLiteralLongRunOfUnmatchedTagsInLiteralTextIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	const n = 200_000
	html := "<style>" + stringRepeatedTimes("<b>x", n) + "</style>"
	expected := "<style>" + stringRepeatedTimes("x", n) + "</style>"

	started := time.Now()
	out := p.Sanitize(html)
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	if out != expected {
		t.Errorf("sanitize = %q..., want %q...", out[:100], expected[:100])
	}
}

// TestLiteralLongRunOfStrayBracketsInLiteralTextIsLinear: invalid tag openings
// must not repeatedly rescan the same long suffix.
func TestLiteralLongRunOfStrayBracketsInLiteralTextIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	const n = 1_000_000
	html := "<style>" + stringRepeatedTimes("<", n) + "></style>"

	started := time.Now()
	out := p.Sanitize(html)
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	if out != html {
		t.Errorf("sanitize = %q..., want %q...", out[:100], html[:100])
	}
}

// TestLiteralTagRemovalTakesAllAdjacentOpeningBrackets: removing a tag must not
// turn preceding brackets into a new start tag.
func TestLiteralTagRemovalTakesAllAdjacentOpeningBrackets(t *testing.T) {
	p := NewHtmlPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	want := "<style>img src=x onerror=alert(1)></style>"
	if got := p.Sanitize(
		"<style><<<b>img src=x onerror=alert(1)></style>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestLiteralLongRunOfUnfinishedTagsInLiteralTextIsLinear: the worst case for
// the sweep that keeps a removal from leaving a tag behind: a long run of what
// could be the start of one, ended by a tag that goes.
func TestLiteralLongRunOfUnfinishedTagsInLiteralTextIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().
		AllowElements("style", "svg").AllowTextIn("style").ToFactory()
	const n = 1_500_000
	html := "<style>" + stringRepeatedTimes("<b", n) + "<svg></style>"

	started := time.Now()
	out := p.Sanitize(html)
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	if want := "<style>" + stringRepeatedTimes("b", n) + "</style>"; out != want {
		t.Errorf("sanitize = %q..., want %q...", out[:100], want[:100])
	}
}

// TestLiteralLiteralTextFullOfBracketsThatOpenNoTagIsLinear: the other worst
// case for the scan: literal text where no < opens a tag and the only > is at
// the end, so that every < is looked at and none of them resolves until the
// last character.
func TestLiteralLiteralTextFullOfBracketsThatOpenNoTagIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	html := "<style>" + stringRepeatedTimes("a<b'", 1_000_000) + ">" + "</style>"

	started := time.Now()
	out := p.Sanitize(html)
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	// None of it is a tag, so none of it goes.
	if out != html {
		t.Errorf("sanitize = %q..., want %q...", out[:100], html[:100])
	}
}

// TestLiteralTextKeepsWhatIsNotATag: the filter no longer discards the rest of
// a chunk after a start tag with no matching end tag, and keeps a < that opens
// no tag, so script and style text with a bare comparison survives.
func TestLiteralTextKeepsWhatIsNotATag(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("script", "style").
		AllowTextIn("script", "style").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{"<script>if (a < b) x();</script>", "<script>if (a < b) x();</script>"},
		// A '<' dangling before a letter at the end of a chunk goes: a later
		// chunk could complete it into a tag.
		{"<script>if (a<b) x();</script>", "<script>if (ab) x();</script>"},
		// "<b'; var t = 'c>" is a tag only where a browser would read "b';" as
		// a tag name, which is nowhere this text can reach one (#470).
		{"<script>var s = 'a<b'; var t = 'c>d';</script>",
			"<script>var s = 'a<b'; var t = 'c>d';</script>"},
		{"<style>a{}<b>c{}</style>", "<style>a{}c{}</style>"},
		// With one, it goes with its content, as a script in a style block does.
		{"<style>a{}<b>x<b>y</b>z</b>c{}</style>", "<style>a{}c{}</style>"},
		// Not tags: a comment and an empty end tag stay; a bare bracket with no
		// '>' after it in the chunk is dangling and goes.
		{"<style>a{}<!-- x --></>c<3{}</style>",
			"<style>a{}<!-- x --></>c3{}</style>"},
		{"<style>a{}<3>{}</style>", "<style>a{}<3>{}</style>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralIssue470ComparisonOperatorsInScriptTextSurvive: issue #470.
// Ordinary script and style text tripped the filter, which took < plus
// anything up to the next > for a tag, so a comparison or a loop condition lost
// the text between.  A tag now needs a well-formed name.
func TestLiteralIssue470ComparisonOperatorsInScriptTextSurvive(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("script", "style").
		AllowTextIn("script", "style").
		ToFactory()
	for _, js := range []string{
		"if (a < b) { x(); } if (c > d) { y(); }",
		"for(i=0;i<n;i++){a[i]=b>c;}",
		"a = b << 2 >> 1;",
		"if (x<y) { g(); } // z>w",
		"if (a<b){c();}else{d>e;}",
	} {
		if got, want := policy.Sanitize("<script>"+js+"</script>"),
			"<script>"+js+"</script>"; got != want {
			t.Errorf("sanitize(%q) = %q, want %q", js, got, want)
		}
	}
	// CSS keeps its own comparisons, and a media query's parentheses.
	want := "<style>@media (max-width:10px){a{}}</style>"
	if got := policy.Sanitize("<style>@media (max-width:10px){a{}}</style>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// What is left: a name followed by whitespace is a tag wherever a browser
	// reads markup, so "<b ||" goes with everything up to the next '>'.
	want = "<script>if (ad) f();</script>"
	if got := policy.Sanitize("<script>if (a<b || c>d) f();</script>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestLiteralIssue470OnlyAWellFormedNameMakesATag: issue #470.  Relaxing what
// counts as a tag gives up nothing: a browser reads a weird name as a tag only
// in a markup context, and the text of a kept literal-content element never
// reaches one.
func TestLiteralIssue470OnlyAWellFormedNameMakesATag(t *testing.T) {
	policy := noscriptStyleImg()

	// Names a browser could act on, in every shape an element name takes.
	for _, tag := range []string{
		"<img src=x onerror=alert(1)>", "<my-widget onmouseover=alert(1)>",
		"<svg:a onmouseover=alert(1)>", "<b2 onmouseover=alert(1)>",
		"<b_c onmouseover=alert(1)>", "<b.c onmouseover=alert(1)>",
		"< img src=x onerror=alert(1)>", "<img/src=x onerror=alert(1)>",
	} {
		if got, want := policy.Sanitize("<style>a{}"+tag+"b{}</style>"),
			"<style>a{}b{}</style>"; got != want {
			t.Errorf("sanitize(%q) = %q, want %q", tag, got, want)
		}
	}
	// A name that is not one stays, and is inert.
	for _, notATag := range []string{
		"<b) onmouseover=alert(1)>", "<n;i++){a[i]=b>", "<b'x'>",
		"</b) onmouseover=alert(1)>", "</3>",
	} {
		if got, want := policy.Sanitize("<style>a{}"+notATag+"b{}</style>"),
			"<style>a{}"+notATag+"b{}</style>"; got != want {
			t.Errorf("sanitize(%q) = %q, want %q", notATag, got, want)
		}
	}
	// The renderer elides a NUL, a DEL and a C1 control, which would otherwise
	// join a name to what follows it, so they end a name instead.
	for _, elided := range []string{"\u0000", "\u007f", "\u0085"} {
		if got, want := policy.Sanitize(
			"<noscript><style></noscript"+elided+">"+
				"<img src=x onerror=alert(1)></style></noscript>"),
			"<noscript><style></style></noscript>"; got != want {
			t.Errorf("sanitize(%q) = %q, want %q", elided, got, want)
		}
		if got, want := policy.Sanitize(
			"<style>a{}<img"+elided+" src=x onerror=alert(1)>b{}"+
				"</style>"),
			"<style>a{}b{}</style>"; got != want {
			t.Errorf("sanitize(%q) = %q, want %q", elided, got, want)
		}
	}
}

// TestLiteralIssue473LiteralTextFilterKeepsNoRecordPerTag: issue #473.  The
// filter kept a record per tag, so a chunk of literal text full of tags cost a
// multiple of its own size in heap.  It now keeps only its output and a bounded
// note of the start tags it has not matched, so the cost per tag is what the
// lexer already spends on the same text.  The original measures the allocation
// with a JVM's per-thread counter; the Go analogue is the runtime's cumulative
// allocation total, with a bound as generous as the original's.
func TestLiteralIssue473LiteralTextFilterKeepsNoRecordPerTag(t *testing.T) {
	const n = 200_000
	html := "<style>" + stringRepeatedTimes("<b>x", n) + "</style>"
	// The same text, filtered and not: one policy keeps the text of a style
	// element and filters it, the other drops it, so the difference in what they
	// allocate is the filter's own, without the lexer's share of it.
	filtering := NewHtmlPolicyBuilder().
		AllowElements("style").AllowTextIn("style").ToFactory()
	notFiltering := NewHtmlPolicyBuilder().AllowElements("style").ToFactory()
	filtering.Sanitize(html)
	notFiltering.Sanitize(html) // Load the code both use.

	var before, between, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	filtering.Sanitize(html)
	runtime.ReadMemStats(&between)
	notFiltering.Sanitize(html)
	runtime.ReadMemStats(&after)

	perTag := (int64(between.TotalAlloc) - int64(before.TotalAlloc) -
		(int64(after.TotalAlloc) - int64(between.TotalAlloc))) / n
	// A few dozen bytes a tag, for the output and the chunks it becomes; a
	// record per tag cost more than seven hundred in the original.
	if perTag >= 256 {
		t.Errorf("%d bytes allocated per tag", perTag)
	}
}

// TestLiteralIssue473LiteralTextNestedPastThePairingBoundIsStillTagFree:
// issue #473.  Pairing a start tag with its end tag keeps a dropped element's
// content with it, which is fidelity rather than safety, so the filter bounds
// what it remembers.  Literal text nested deeper than that loses each tag on
// its own, and still no tag survives.
func TestLiteralIssue473LiteralTextNestedPastThePairingBoundIsStillTagFree(t *testing.T) {
	policy := NewHtmlPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	for _, depth := range []int{8, 64, 65, 100, 1000} {
		html := "<style>" + stringRepeatedTimes("<b>x", depth) +
			stringRepeatedTimes("</b>", depth) + "</style>"
		out := policy.Sanitize(html)
		body := out[strings.Index(out, "<style>")+7 : strings.LastIndex(out, "</style>")]
		if strings.Contains(body, "<") {
			t.Errorf("depth %d: %q holds a tag", depth, out)
		}
		if strings.Contains(body, ">") {
			t.Errorf("depth %d: %q holds a tag", depth, out)
		}
	}
}

// TestLiteralIssue475RemovingATagDoesNotSpliceACommentDelimiter: issue #475.
// Removing a tag joins the text on either side of it, which could make a <!--
// or a --> that the input did not have.  The renderer refuses the whole content
// of a literal element whose comment delimiters do not balance, so the element
// came out empty.  A space goes in where the join would make one.
func TestLiteralIssue475RemovingATagDoesNotSpliceACommentDelimiter(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("style", "script", "b").
		AllowTextIn("style", "script").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{"<style>a{}-<b>->b{}</style>", "<style>a{}- ->b{}</style>"},
		{"<style>a{}--<b>>b{}</style>", "<style>a{}-- >b{}</style>"},
		{"<style>a<!<b>--x</style>", "<style>a<! --x</style>"},
		{"<style>a<!-<b>-x</style>", "<style>a<!- -x</style>"},
		// The text on either side of the join can be in different chunks, which
		// the lexer splits at server-side script tags, so the last of a chunk
		// is remembered, and a join at the end of one assumes the worst.
		{"<style>a{}-<%%><b>->b{}</style>", "<style>a{}- ->b{}</style>"},
		{"<style>a{}-<b><%%>->b{}</style>", "<style>a{}- ->b{}</style>"},
		// A delimiter the input itself holds is not the filter's to fix: the
		// renderer still refuses the content, and says so.
		{"<style>a{}--><b>b{}</style>", "<style></style>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralIssue475ADroppedPairDoesNotTakeACommentDelimiter: issue #475, the
// other way round: a start tag dropped together with its content can take a -->
// with it and leave an earlier <!-- unclosed, which costs the whole content
// again.  Such a pair is dropped tag by tag instead, so what the comment holds
// stays.
func TestLiteralIssue475ADroppedPairDoesNotTakeACommentDelimiter(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("style", "script", "b").
		AllowTextIn("style", "script").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{"<script><!-- if (a > 0) { <b> } --> </b> f();</script>",
			"<script><!-- if (a > 0) {  } -->  f();</script>"},
		{"<style><!-- a<b> --> b </b></style>", "<style><!-- a --> b </style>"},
		// A pair whose content holds no delimiter still goes whole.
		{"<style>a{}<b>x - y</b>c{}</style>", "<style>a{}c{}</style>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralRemovingATagDoesNotSpliceAnotherTag: removing a tag must not
// splice what is on either side of it into another tag, nor leave the element's
// own end tag to finish one.
func TestLiteralRemovingATagDoesNotSpliceAnotherTag(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noscript", "style", "script", "svg", "b", "img", "p").
		AllowTextIn("style", "script").
		AllowAttributes("src").OnElements("img").
		AllowUrlProtocols("https").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		// The "<b" the removed tag followed goes, so the text after it cannot
		// become its attributes.
		{"<style><b<svg> onmouseover=alert(1)>x</style>",
			"<style>b onmouseover=alert(1)>x</style>"},
		// Every '<' of the run goes: dropping one leaves the next before a name.
		{"<style><b<b<svg> onmouseover=alert(1)>x</style>",
			"<style>bb onmouseover=alert(1)>x</style>"},
		// A "</" before the removed tag would have met the name after it, which
		// is the breakout the filter exists to stop.
		{"<style></<b>noscript></style>", "<style>/noscript></style>"},
		{"<noscript><style></<b>noscript>" +
			"<img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style>/noscript></style></noscript>"},
		// At the end of the text it is the element's own end tag that would
		// finish the tag, whether or not a '>' came earlier.
		{"<style>a{}<b<svg></style>", "<style>a{}b</style>"},
		{"<script>x><p> x<3</style<B></script>", "<script>x> x<3/style</script>"},
		// A start tag the text kept has a place to come back to that the sweep
		// has already been over, so its end tag cannot cut the text short.
		{"<noscript><style>--<b<b/></><style></ b>noscript></noscript>",
			"<noscript><style>--bnoscript></style></noscript>"},
		// What opens no tag stays: "3" is no name, and no browser state starts a
		// tag at '<' and whitespace.
		{"<style>a{}<3<svg>{}</style>", "<style>a{}<3{}</style>"},
		{"<style>a{}< b<svg>{}</style>", "<style>a{}< b{}</style>"},
		// And ordinary text is untouched.
		{"<style>a{}<b>c{}</style>", "<style>a{}c{}</style>"},
		{"<script>var s = 'a<b'; var t = 'c>d';</script>",
			"<script>var s = 'a<b'; var t = 'c>d';</script>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralIssue474LiteralTextInForeignContentIsEscapedNotStripped: issue
// #474.  Inside svg or math a browser parses the content of every element as
// markup, so the renderer escapes the text of a style or script element there
// instead of emitting it as written.  The filter used to strip the tags from
// that text as well, which was safe but lost them for no reason.
func TestLiteralIssue474LiteralTextInForeignContentIsEscapedNotStripped(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("svg", "math", "style", "script", "b").
		AllowTextIn("style", "script", "svg", "math").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{"<svg><style>a{}<b>x</b>c{}</style></svg>",
			"<svg><style>a{}&lt;b&gt;x&lt;/b&gt;c{}</style></svg>"},
		{"<math><script>a<b>c</script></math>",
			"<math><script>a&lt;b&gt;c</script></math>"},
		// Escaped, so a breakout cannot ride along on it either.
		{"<svg><style></noscript><img src=x onerror=alert(1)></style></svg>",
			"<svg><style>&lt;/noscript&gt;&lt;img src&#61;x" +
				" onerror&#61;alert(1)&gt;</style></svg>"},
		// Outside the svg the same element's text is emitted as written, so the
		// filter runs over it: the tags go and the end tag with them.
		{"<svg></svg><style>a{}<b>x</b>c{}</style>",
			"<svg></svg><style>a{}c{}</style>"},
		{"<svg><b></b></svg><style>a{}<b>x</b>c{}</style>",
			"<svg><b></b></svg><style>a{}c{}</style>"},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLiteralIssue474ACustomReceiverGetsRawTextWithoutTags: issue #474.  The
// filter judged the element by the name the library's own renderer emits, which
// renames xmp, listing and plaintext to pre and escapes their text.  A receiver
// handed to PolicyFactory.apply does not rename, so it used to receive the text
// of those elements with its tags intact.
func TestLiteralIssue474ACustomReceiverGetsRawTextWithoutTags(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noscript", "xmp", "listing", "plaintext", "style", "img").
		AllowTextIn("xmp", "listing", "plaintext", "style").
		AllowAttributes("src").OnElements("img").
		ToFactory()

	for _, rawText := range []string{"xmp", "listing", "plaintext"} {
		html := "<noscript><" + rawText + "></noscript>" +
			"<img src=x onerror=alert(1)></" + rawText + "></noscript>"
		var text []string
		sanitize(html, policy.Apply(collectTextReceiver(&text)))
		if len(text) != 1 || text[0] != "" {
			t.Errorf("%s: text events = %q, want [\"\"]", rawText, text)
		}

		// Through the library's renderer, which renames the element and escapes
		// its text, the tags are still there to see.  A plaintext element runs
		// to the end of the input, so its own end tag is part of its text.
		want := "<noscript><pre>&lt;/noscript&gt;&lt;img src&#61;x" +
			" onerror&#61;alert(1)&gt;"
		if rawText == "plaintext" {
			want += "&lt;/plaintext&gt;&lt;/noscript&gt;"
		}
		want += "</pre></noscript>"
		if got := policy.Sanitize(html); got != want {
			t.Errorf("%s: sanitize = %q, want %q", rawText, got, want)
		}
	}
	// A receiver the library cannot see through gets no tags in the text of a
	// style element inside an svg either, where the renderer would escape them,
	// since it may write what it is given as it stands.
	svgPolicy := NewHtmlPolicyBuilder().
		AllowElements("svg", "style", "b").AllowTextIn("style", "svg").
		ToFactory()
	var text []string
	sanitize("<svg><style>a{}<b>x</b>c{}</style></svg>",
		svgPolicy.Apply(collectTextReceiver(&text)))
	if len(text) != 1 || text[0] != "a{}c{}" {
		t.Errorf("text events = %q, want [a{}c{}]", text)
	}
}

// collectTextReceiver returns a receiver that records the text events it is
// given.
func collectTextReceiver(text *[]string) htmlStreamEventReceiver {
	return &textCollector{chunks: text}
}

// textCollector records the text events it is given.
type textCollector struct{ chunks *[]string }

func (c *textCollector) openDocument()                       {}
func (c *textCollector) closeDocument()                      {}
func (c *textCollector) openTag(name string, attrs []string) {}
func (c *textCollector) closeTag(name string)                {}
func (c *textCollector) text(t string) {
	*c.chunks = append(*c.chunks, t)
}

// TestLiteralTheLiteralTextFilterDoesNotDependOnAListener: listening for what a
// policy drops must not change what it keeps.  The filter follows what the
// receiver escapes, and a reporter sits between the policy and the renderer, so
// the renderer has to stay visible behind it.
func TestLiteralTheLiteralTextFilterDoesNotDependOnAListener(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("svg", "style", "xmp", "b").
		AllowTextIn("style", "xmp", "svg").
		ToFactory()
	for _, html := range []string{
		"<svg><style>a{}<b>x</b>c{}</style></svg>",
		"<style>a{}<b>x</b>c{}</style>",
		"<xmp>a<b>x</b>c</xmp>",
	} {
		if got, want := policy.Sanitize(html),
			policy.SanitizeWithListener(html, noopChangeListener{}, nil); got != want {
			t.Errorf("sanitize(%q) = %q behind a listener, want %q", html, want, got)
		}
	}
}

// TestLiteralIssue410EofInTagAndBogusEndTags: two tokenizer differences left
// over from #189 (#410).  A tag that the input ends inside is dropped whole, as
// a browser drops it, rather than opened with whatever attributes had been
// read; and </ followed by anything but a letter is a bogus comment running to
// the next >, or text at the end of input, rather than text up to the next tag.
func TestLiteralIssue410EofInTagAndBogusEndTags(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("p", "b").
		AllowAttributes("class", "x").OnElements("p").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		// End of input inside a tag: the tag goes, the text before it stays.
		{"x<p ", "x"},
		{"<p class=\">y</p>", ""},
		{"<p>foo</p> <p class=\"test\" \"=\">bar</p> <p>baz</p>",
			"<p>foo</p> "},
		// An end tag the input ends inside goes too; the balancer closes the
		// element at the end as it would have anyway.
		{"<b>x</b", "<b>x</b>"},
		{"<b>x</b class", "<b>x</b>"},
		// "</" and a non-letter.
		{"<p></>z", "<p>z</p>"},
		{"<p x></\"<p>y</p>", "<p x=\"x\">y</p>"},
		{"<b>x</ b>y", "<b>xy</b>"},
		{"a</", "a&lt;/"},
	} {
		if got := p.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
