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
	"strings"
	"testing"
)

// sanitizeCssForTest sanitizes a style value as the original's test suite
// does: with the default schema and a URL rewriter that appends #sanitized to
// every URL the standard URL policy allows.  An empty result is what the
// original's null is.
func sanitizeCssForTest(schema *CssSchema, css string) string {
	policy := newStylingPolicy(schema.schema, cssUrlRewriterFunc(func(url string) (string, bool) {
		safe, ok := standardUrlAttributePolicyInstance.apply("img", "src", url)
		if !ok {
			return "", false
		}
		return safe + "#sanitized", true
	}))
	return policy.sanitizeCssProperties(css)
}

// assertSanitizedCss checks that css sanitizes to want, which is empty for a
// value the original rejects.
func assertSanitizedCss(t *testing.T, want, css string) {
	t.Helper()
	assertSanitizedCssWithSchema(t, CssDefaultSchema(), want, css)
}

func assertSanitizedCssWithSchema(t *testing.T, schema *CssSchema, want, css string) {
	t.Helper()
	if got := sanitizeCssForTest(schema, css); got != want {
		t.Errorf("sanitizeCss(%q) = %q, want %q", css, got, want)
	}
}

// layoutTestSchema is a schema that opts into the layout families the way
// callers would.
var layoutTestSchema = func() *CssSchema {
	schema, err := CssSchemaUnion(
		CssDefaultSchema(),
		mustCssSchemaWithProperties([]string{
			"display", "grid-template-columns", "grid-template-rows",
			"grid-auto-flow", "grid-column", "grid-row", "gap", "row-gap",
			"column-gap", "flex", "flex-direction", "flex-wrap", "flex-grow",
			"flex-basis", "order", "justify-content", "align-items",
			"align-self", "transform", "transform-origin",
			"repeat()", "minmax()", "fit-content()", "transform-function()",
			"calc()",
		}))
	if err != nil {
		panic(err)
	}
	return schema
}()

// mustCssSchemaWithProperties builds a schema or fails the process, for the
// package-level schemas the tests use.
func mustCssSchemaWithProperties(names []string) *CssSchema {
	schema, err := CssSchemaWithProperties(names)
	if err != nil {
		panic(err)
	}
	return schema
}

func TestStylingNothingToOutput(t *testing.T) {
	assertSanitizedCss(t, "", "")
	assertSanitizedCss(t, "", "/** no CSS here */")
	assertSanitizedCss(t, "", "/* props: disabled; font-weight: bold */")
	assertSanitizedCss(t, "", "position: fixed")
	assertSanitizedCss(t, "", "background: url('javascript:alert%281337%29')")
}

func TestStylingColors(t *testing.T) {
	assertSanitizedCss(t, "color:red", "color: red")
	assertSanitizedCss(t, "background-color:#f00", "background-color: #f00")
	assertSanitizedCss(t, "background:#f00", "background: #f00")
	assertSanitizedCss(t, "color:#f00", "color: #F00")
	assertSanitizedCss(t, "", "color: #F000")
	assertSanitizedCss(t, "color:#ff0000", "color: #ff0000")
	assertSanitizedCss(t, "color:rgb( 255 , 0 , 0 )", "color: rgb(255, 0, 0)")
	assertSanitizedCss(t, "background:rgb( 100% , 0 , 0 )", "background: rgb(100%, 0, 0)")
	assertSanitizedCss(t, "color:rgba( 100% , 0 , 0 , 100% )", "color: RGBA(100%, 0, 0, 100%)")
	assertSanitizedCss(t, "", "color: transparent")
	assertSanitizedCss(t, "", "color: bogus")
	assertSanitizedCss(t, "", "color: expression(alert(1337))")
	assertSanitizedCss(t, "", "color: 000")
	assertSanitizedCss(t, "", "background-color: 000")
	// Not colors.
	assertSanitizedCss(t, "background:url('pic.jpg#sanitized')", `background: "pic.jpg"`)
	assertSanitizedCss(t, "background:url('pic.jpg#sanitized')", "background: url(pic.jpg)")
	assertSanitizedCss(t, "", "color:#urlabc")
	assertSanitizedCss(t, "", "color:#urlabcd")
}

func TestStylingFontWeight(t *testing.T) {
	assertSanitizedCss(t, "font-weight:bold", "font-weight: bold")
	assertSanitizedCss(t, "font:bold", "font: bold")
	assertSanitizedCss(t, "font:bolder", "font: Bolder")
	assertSanitizedCss(t, "font-weight:800", "font-weight: 800")
	assertSanitizedCss(t, "", "font-weight: expression(alert(1337))")
	assertSanitizedCss(t, "font:'evil'", "font: 3execute evil")
}

func TestStylingFontStyle(t *testing.T) {
	assertSanitizedCss(t, "font-style:italic", "font-style: Italic")
	assertSanitizedCss(t, "font:italic", "font: italic")
	assertSanitizedCss(t, "font:oblique", "font: Oblique")
	assertSanitizedCss(t, "", "font-style: expression(alert(1337))")
}

func TestStylingFontFace(t *testing.T) {
	// A font name is a name, not a keyword: it is emitted as the author wrote
	// it, even though the schema matches it case-insensitively.  See #289.
	assertSanitizedCss(t, "font:'Arial' , 'Helvetica'", "font: Arial, Helvetica")
	assertSanitizedCss(t,
		"font-family:'Arial' , 'Helvetica' , sans-serif",
		"Font-family: Arial, Helvetica, sans-serif")
	// A quoted "Monospace" is a font name, not the generic family keyword, so
	// it stays quoted; the bare keyword below does not.
	assertSanitizedCss(t,
		"font-family:'Monospace' , sans-serif",
		`Font-family: "Monospace", Sans-serif`)
	assertSanitizedCss(t,
		"font:'Arial Bold' , 'Helvetica' , monospace",
		`FONT: "Arial Bold", Helvetica, monospace`)
	assertSanitizedCss(t,
		"font-family:'Arial Bold' , 'Helvetica'",
		`font-family: "Arial Bold", Helvetica`)
	assertSanitizedCss(t,
		"font-family:'Arial Bold' , 'Helvetica'",
		"font-family: 'Arial Bold', Helvetica")
	assertSanitizedCss(t, "font-family:'evil'", "font-family: 3execute evil")
	// An empty name really is empty, so it drops and leaves the separators.
	assertSanitizedCss(t,
		"font-family:'Arial Bold' , , , 'Helvetica' , sans-serif",
		"font-family: 'Arial Bold',,\"\",Helvetica,sans-serif")
	assertSanitizedCss(t,
		"font:'ChalkboardSE-Light' , 'Helvetica' , monospace",
		`FONT: "ChalkboardSE-Light", Helvetica, monospace`)
}

// TestStylingFontFamilyIsIdempotent checks that sanitizing twice does not
// change the result.
func TestStylingFontFamilyIsIdempotent(t *testing.T) {
	once := "font-family:'WordVisi_MSFontService' , 'Algerian' ," +
		" 'Algerian_EmbeddedFont' , sans-serif"
	assertSanitizedCss(t, once,
		"font-family: WordVisi_MSFontService, Algerian,"+
			" Algerian_EmbeddedFont, sans-serif")
	// The output of the first pass survives a second unchanged.
	assertSanitizedCss(t, once, once)
	// Periods and non-ASCII names round-trip too.
	assertSanitizedCss(t, "font-family:'Foo.Bar_1'", "font-family: 'Foo.Bar_1'")
	assertSanitizedCss(t, "font-family:'\u4e2d\u6587\u5b57\u4f53'",
		"font-family: '\u4e2d\u6587\u5b57\u4f53'")
}

// TestStylingGenericFontFamiliesAreNotQuoted checks that a generic family is
// a keyword and is not quoted, or the declaration stops meaning what it said.
func TestStylingGenericFontFamiliesAreNotQuoted(t *testing.T) {
	assertSanitizedCss(t,
		"font-family:sans-serif , system-ui , -apple-system",
		"font-family: sans-serif, system-ui, -apple-system")
	assertSanitizedCss(t,
		"font-family:ui-serif , ui-sans-serif , ui-monospace , ui-rounded",
		"font-family: ui-serif, ui-sans-serif, ui-monospace, ui-rounded")
	assertSanitizedCss(t,
		"font-family:math , emoji , fangsong , cursive , fantasy",
		"font-family: math, emoji, fangsong, cursive, fantasy")
	// A real font name is still quoted.
	assertSanitizedCss(t,
		"font-family:'BlinkMacSystemFont' , sans-serif",
		"font-family: BlinkMacSystemFont, sans-serif")
}

// TestStylingFontNamePathsAgree checks that both paths that emit a font name
// apply the same test.
func TestStylingFontNamePathsAgree(t *testing.T) {
	// U+202E RIGHT-TO-LEFT OVERRIDE reorders the text around it, so it has no
	// business in a font name.
	assertSanitizedCss(t, "", "font-family: a\u202eb")
	assertSanitizedCss(t, "", "font-family: 'a\u202eb'")
	// U+FEFF ZERO WIDTH NO-BREAK SPACE never reaches the output either, but by
	// a different route: quoted it is rejected here, and unquoted the lexer has
	// already split it into two identifiers.
	assertSanitizedCss(t, "font-family:'a b'", "font-family: a\ufeffb")
	assertSanitizedCss(t, "", "font-family: 'a\ufeffb'")
	// Ordinary names go through either way, and agree.
	assertSanitizedCss(t, "font-family:'Foo_Bar'", "font-family: Foo_Bar")
	assertSanitizedCss(t, "font-family:'Foo_Bar'", "font-family: 'Foo_Bar'")
}

// TestStylingNonAsciiFontNames pins which non-ASCII font names survive.
func TestStylingNonAsciiFontNames(t *testing.T) {
	// Letters and digits from the basic multilingual plane go through, quoted
	// or not.
	for _, name := range []string{
		"\u0422\u0430\u0439\u043c\u0441",                   // Cyrillic
		"\u0395\u03bb\u03bb\u03b7\u03bd\u03b9\u03ba\u03ac", // Greek, precomposed accent
		"\u4e2d\u6587\u5b57\u4f53",                         // Han
		"\ub9d1\uc740\uace0\ub515",                         // Hangul
		"\u30d2\u30e9\u30ae\u30ce",                         // Katakana
		"\u0646\u0633\u062e",                               // Arabic base letters
		"\u05d0\u05dc\u05e3",                               // Hebrew base letters
	} {
		assertSanitizedCss(t, "font-family:'"+name+"'", "font-family: "+name)
		assertSanitizedCss(t, "font-family:'"+name+"'", "font-family: '"+name+"'")
	}

	// A combining mark does not, on either path.  This is the lexer's doing, not
	// this policy's.
	for _, name := range []string{
		"\u0646\u064e\u0633", // Arabic with fatha
		"\u0926\u0947\u0935", // Devanagari with matra
		"\u05d0\u05b8\u05dc", // Hebrew with qamats
		"\u0e1a\u0e31\u0e0d", // Thai with vowel sign
	} {
		assertSanitizedCss(t, "", "font-family: "+name)
		assertSanitizedCss(t, "", "font-family: '"+name+"'")
	}

	// Nor does a supplementary code point: U+20000, a CJK extension B ideograph.
	assertSanitizedCss(t, "", "font-family: \U00020000")
	assertSanitizedCss(t, "", "font-family: '\U00020000'")
}

// TestStylingQuotedFontNamesCannotBreakOut checks that widening what a quoted
// name may contain does not let a name break out of the quotes it is emitted
// in.
func TestStylingQuotedFontNamesCannotBreakOut(t *testing.T) {
	assertSanitizedCss(t, "", `font-family: 'it\27s'`)
	assertSanitizedCss(t, "", `font-family: 'a\5c b'`)
	assertSanitizedCss(t, "", `font-family: 'a\22 b'`)
	assertSanitizedCss(t, "", "font-family: '</style>'")
	assertSanitizedCss(t, "", `font-family: 'a\a b'`)
}

func TestStylingFont(t *testing.T) {
	assertSanitizedCss(t, "font:'Arial' 12pt bold oblique", "font: Arial 12pt bold oblique")
	assertSanitizedCss(t,
		"font:'Times New Roman' 24px bolder",
		`font: "Times New Roman" 24px bolder`)
	assertSanitizedCss(t, "font:24px", "font: 24px")
	// Non-ascii characters discarded.
	assertSanitizedCss(t, "", "font: 24ex\\pression")
	// Harmless garbage.
	assertSanitizedCss(t, "font:24ex 'pression'", "font: 24ex\x00pression")
	assertSanitizedCss(t, "", "font: expression(arial)")
	assertSanitizedCss(t, "", "font: rgb(\"expression(alert(1337))//\")")
	assertSanitizedCss(t, "font-size:smaller", "font-size: smaller")
	assertSanitizedCss(t, "font:smaller", "font: smaller")
	assertSanitizedCss(t, "font:'ChalkboardSE-Light'", "font: 'ChalkboardSE-Light'")
	assertSanitizedCss(t, "", "font: '---")
}

func TestStylingBidiAndAlignmentAttributes(t *testing.T) {
	assertSanitizedCss(t,
		"text-align:left;unicode-bidi:embed;direction:ltr",
		"Text-align: left; Unicode-bidi: Embed; Direction: LTR;")
	assertSanitizedCss(t, "", "text-align:expression(left())")
	assertSanitizedCss(t, "", "text-align: bogus")
	assertSanitizedCss(t, "unicode-bidi:embed", "unicode-bidi:embed")
	assertSanitizedCss(t, "", "unicode-bidi:expression(embed)")
	assertSanitizedCss(t, "", "unicode-bidi:bogus")
	assertSanitizedCss(t, "", "direction:expression(ltr())")
}

func TestStylingTextDecoration(t *testing.T) {
	assertSanitizedCss(t, "text-decoration:underline", "Text-Decoration: Underline")
	assertSanitizedCss(t, "text-decoration:overline", "text-decoration: overline")
	assertSanitizedCss(t, "text-decoration:line-through", "text-decoration: line-through")
	assertSanitizedCss(t, "", "text-decoration: expression(document.location=42)")
}

func TestStylingBoxProperties(t *testing.T) {
	// http://www.w3.org/TR/CSS2/box.html
	assertSanitizedCss(t, "height:0", "height:0")
	assertSanitizedCss(t, "width:0", "width:0")
	assertSanitizedCss(t, "width:20px", "width:20px")
	assertSanitizedCss(t, "width:20", "width:20")
	assertSanitizedCss(t, "width:100%", "width:100%")
	assertSanitizedCss(t, "height:6in", "height:6in")
	assertSanitizedCss(t, "", "width:-20")
	assertSanitizedCss(t, "", "width:url('foo')")
	assertSanitizedCss(t, "", "height:6fixed")
	assertSanitizedCss(t, "margin:2 2 2 2", "margin:2 2 2 2")
	assertSanitizedCss(t, "margin:2 2 2", "margin:2 2 2")
	assertSanitizedCss(t, "padding:2 2", "padding:2 2")
	assertSanitizedCss(t, "margin:2", "margin:2")
	assertSanitizedCss(t, "margin:2px 4px 6px 8px", "margin:2px 4px 6px 8px")
	assertSanitizedCss(t, "padding:0 4px 6px", "padding:0 4px 6px")
	assertSanitizedCss(t, "margin:2px 4px 6px 4px", "margin:2px 4px 6px 4px")
	assertSanitizedCss(t, "margin:0 4px", "margin:0 4px")
	assertSanitizedCss(t, "margin:0 4px", "margin:0 4 px")
	assertSanitizedCss(t, "padding-left:4px", "padding-left:4px")
	assertSanitizedCss(t, "padding-left:0.4em;padding-top:2px;margin-bottom:3px",
		"padding-left:0.4em;padding-top:2px;margin-bottom:3px")
	assertSanitizedCss(t, "padding:0 1em 0.5in 1.5cm", "padding:00. 1EM +00.5 In 1.50cm")
	// Mixed.
	assertSanitizedCss(t, "margin:1em;margin-top:0.25em", "margin:1em; margin-top:.25em")
}

func TestStylingCalc(t *testing.T) {
	// https://drafts.csswg.org/css-values-4/#calc-func
	// calc() is allowed in the six sizing properties (issue #361).
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100% - 20px)")
	assertSanitizedCss(t, "min-width:calc( 100% - 20px )", "min-width: calc(100% - 20px)")
	assertSanitizedCss(t, "max-width:calc( 100% - 20px )", "max-width: calc(100% - 20px)")
	assertSanitizedCss(t, "height:calc( 100% - 20px )", "height: calc(100% - 20px)")
	assertSanitizedCss(t, "min-height:calc( 100% - 20px )", "min-height: calc(100% - 20px)")
	assertSanitizedCss(t, "max-height:calc( 100% - 20px )", "max-height: calc(100% - 20px)")
	// All four operators, grouping, negative operands, and the function name is
	// case-insensitive.
	assertSanitizedCss(t, "width:calc( 2 * 1em + 10px )", "width: calc(2 * 1em + 10px)")
	assertSanitizedCss(t, "width:calc( ( 100% - 20px ) / 2 )", "width: calc((100% - 20px) / 2)")
	assertSanitizedCss(t, "width:calc( -1 * 20px + 100% )", "width: CALC(-1 * 20px + 100%)")
	assertSanitizedCss(t, "width:calc( 100% - 20px ) !important", "width: calc(100% - 20px) !important")
	assertSanitizedCss(t, "width:calc( 100% - 20px );color:red", "width: calc(100% - 20px); color: red")
	// Comments are dropped and unbalanced parentheses are repaired.
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100%/*a*/-/*b*/20px")
	assertSanitizedCss(t, "width:calc( 100% - 20px )", "width: calc(100% - 20px))")
	// Only quantities and arithmetic survive inside calc().  Anything else is
	// stripped, leaving an invalid expression that browsers ignore.
	assertSanitizedCss(t, "width:calc( )", "width: calc(expression(alert(1337)))")
	assertSanitizedCss(t, "width:calc( )", "width: calc(url('//evil.org/x'))")
	assertSanitizedCss(t, "width:calc( )", `width: calc("//evil.org/x")`)
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - var(--x))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - attr(data-x px))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - env(safe-area-inset-left))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - rgb(0, 0, 0))")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - #fff)")
	assertSanitizedCss(t, "width:calc( 100% - )", "width: calc(100% - auto)")
	// calc() is not allowed in properties outside the sizing set, ...
	assertSanitizedCss(t, "", "margin: calc(100% - 20px)")
	assertSanitizedCss(t, "", "padding-left: calc(100% - 20px)")
	assertSanitizedCss(t, "", "font-size: calc(1em + 2px)")
	assertSanitizedCss(t, "", "border-width: calc(1px + 1px)")
	assertSanitizedCss(t, "margin:20px", "margin: calc(100% - 20px) 20px")
	// ... and its operators are not allowed outside calc().
	assertSanitizedCss(t, "width:100% 20px", "width: 100% - 20px")
	assertSanitizedCss(t, "width:20px", "width: (20px)")
}

func TestStylingCalcRequiresOptIn(t *testing.T) {
	// As with rgb() and color, a custom schema has to list calc() next to the
	// sizing property for the function to be accepted.
	widthOnly := mustCssSchemaWithProperties([]string{"width"})
	assertSanitizedCssWithSchema(t, widthOnly, "width:20px", "width: 20px")
	assertSanitizedCssWithSchema(t, widthOnly, "", "width: calc(100% - 20px)")
	widthAndCalc := mustCssSchemaWithProperties([]string{"width", "calc()"})
	assertSanitizedCssWithSchema(t, widthAndCalc, "width:calc( 100% - 20px )", "width: calc(100% - 20px)")
}

func TestStylingUrls(t *testing.T) {
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", `background-image: "foo.gif"`)
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: 'foo.gif'")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image:url(foo.gif)")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image : url( foo.gif )")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", "background-image: url('foo.gif')")
	assertSanitizedCss(t, "background-image:url('foo.gif#sanitized')", `background-image: URL( "foo.gif" )`)
}

func TestStylingImportant(t *testing.T) {
	assertSanitizedCss(t, "color:blue !important", "color:blue !important")
	assertSanitizedCss(t, "color:red !important", "color:red ! IMPORTANT")
	assertSanitizedCss(t, "color:purple", "color:purple !foo(bar) important")
}

func TestStylingCdoCdc(t *testing.T) {
	// No <!-- or --> in output.
	assertSanitizedCss(t, "font-family:'a--' 'b'", `font-family: a--\>b`)
	assertSanitizedCss(t, "font-family:'a' '--b'", `font-family: a<\!--b`)
	assertSanitizedCss(t, "font-family:'a--' 'b'", "font-family: a-->b")
	assertSanitizedCss(t, "font-family:'a b'", "font-family: a<!--b")
}

// TestStylingTextDecorationLonghands covers issue #228.
func TestStylingTextDecorationLonghands(t *testing.T) {
	assertSanitizedCss(t, "text-decoration-line:line-through", "text-decoration-line: line-through")
	assertSanitizedCss(t, "text-decoration-style:wavy", "text-decoration-style: wavy")
	assertSanitizedCss(t, "text-decoration-color:red", "text-decoration-color: red")
	assertSanitizedCss(t, "text-decoration-thickness:2px", "text-decoration-thickness: 2px")
	assertSanitizedCss(t, "text-decoration:underline dotted red", "text-decoration: underline dotted red")
	assertSanitizedCss(t, "", "text-decoration-line: url(javascript:alert(1))")
}

// TestStylingStroke covers issue #265: SVG stroke paint, but never a
// paint-server URL.
func TestStylingStroke(t *testing.T) {
	assertSanitizedCss(t, "stroke-width:4;stroke:rgb( 138 , 232 , 242 )",
		"stroke-width: 4; stroke: rgb(138,232,242)")
	assertSanitizedCss(t, "stroke:none", "stroke: none")
	assertSanitizedCss(t, "", "stroke: url(#paintserver)")
	assertSanitizedCss(t, "", "stroke: url('javascript:alert%281337%29')")
}

// TestStylingConicGradient covers issue #380 item 6.
func TestStylingConicGradient(t *testing.T) {
	assertSanitizedCss(t, "background:conic-gradient( red , blue )", "background: conic-gradient(red, blue)")
	assertSanitizedCss(t,
		"background-image:repeating-conic-gradient( red , blue )",
		"background-image: repeating-conic-gradient(red, blue)")
}

// TestStylingLayoutRequiresOptIn checks that DEFAULT withholds layout control,
// so none of the modern layout families are reachable without opting in.
func TestStylingLayoutRequiresOptIn(t *testing.T) {
	assertSanitizedCss(t, "", "display: block")
	assertSanitizedCss(t, "", "display: none")
	assertSanitizedCss(t, "", "display: flex")
	assertSanitizedCss(t, "", "display: grid")
	assertSanitizedCss(t, "", "grid-template-columns: 1fr 280px")
	assertSanitizedCss(t, "", "gap: 10px")
	assertSanitizedCss(t, "", "flex: 1 1 auto")
	assertSanitizedCss(t, "", "order: -5")
	assertSanitizedCss(t, "", "justify-content: center")
	assertSanitizedCss(t, "", "transform: translate(-9999px, 0)")
}

// TestStylingFlexAndGridWhenOptedIn covers issues #242 and #234.
func TestStylingFlexAndGridWhenOptedIn(t *testing.T) {
	assertSanitizedCssWithSchema(t, layoutTestSchema, "display:flex", "display: flex")
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"display:flex;flex-direction:column", "display: flex; flex-direction: column")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "flex:1 1 auto", "flex: 1 1 auto")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "order:-1", "order: -1")
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"justify-content:space-between", "justify-content: space-between")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "display:grid", "display: grid")
	// The exact value from issue #234.
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"display:grid;grid-template-columns:repeat( auto-fit , minmax( 160px , 1fr ) )",
		"display: grid; grid-template-columns: repeat( auto-fit, minmax(160px, 1fr) )")
	// The exact value from issue #380 item 1.
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"grid-template-columns:1fr 280px", "grid-template-columns: 1fr 280px")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "gap:10px 20px", "gap: 10px 20px")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "grid-column:1 / 3", "grid-column: 1 / 3")
}

// TestStylingTransformWhenOptedIn covers issue #71.
func TestStylingTransformWhenOptedIn(t *testing.T) {
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"transform:rotate( 30deg ) translate( 10px , 20px )",
		"transform: rotate(30deg) translate(10px, 20px)")
	assertSanitizedCssWithSchema(t, layoutTestSchema,
		"transform:matrix( 1 , 0 , 0 , 1 , 10 , 20 )",
		"transform: matrix(1, 0, 0, 1, 10, 20)")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "transform:none", "transform: none")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "transform-origin:top left", "transform-origin: top left")
	// A transform function is not a way to smuggle a URL or a script.  The
	// payload is dropped and an empty function shell is left behind, which is
	// how rgb(), linear-gradient() and calc() have always behaved.
	assertSanitizedCssWithSchema(t, layoutTestSchema, "transform:translate( )",
		"transform: translate(url(javascript:alert(1)))")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "", "transform: expression(alert(1))")
	assertSanitizedCssWithSchema(t, layoutTestSchema, "transform:translate( )",
		"transform: translate(expression(alert(1)))")
}

// TestStylingFixedPositioningStaysBlockedWhenOptedIn checks that position:fixed
// escapes a scrolling container, so opting into layout does not bring it along.
func TestStylingFixedPositioningStaysBlockedWhenOptedIn(t *testing.T) {
	withPosition := mustCssSchemaUnion(CssDefaultSchema(), mustCssSchemaWithProperties([]string{"position"}))
	assertSanitizedCssWithSchema(t, withPosition, "position:absolute", "position: absolute")
	assertSanitizedCssWithSchema(t, withPosition, "", "position: fixed")
	assertSanitizedCssWithSchema(t, withPosition, "", "position: sticky")
}

// mustCssSchemaUnion unions schemas or fails the process, for the package-level
// schemas the tests use.
func mustCssSchemaUnion(schemas ...*CssSchema) *CssSchema {
	schema, err := CssSchemaUnion(schemas...)
	if err != nil {
		panic(err)
	}
	return schema
}

// TestStylingLongCssUrlsAreKeptUpToTheLengthCap checks that the cap sits
// between two lengths, so one URL survives and the other takes its whole
// property with it.
func TestStylingLongCssUrlsAreKeptUpToTheLengthCap(t *testing.T) {
	under := "http://example.com/" + strings.Repeat("a", 1500)
	over := "http://example.com/" + strings.Repeat("a", 2100)

	assertSanitizedCss(t,
		"background-image:url('"+under+"#sanitized')",
		"background-image: url("+under+")")
	assertSanitizedCss(t, "", "background-image: url("+over+")")
}

// TestStylingNestingAtTheLimitIsKept checks that one function at the limit
// still parses as it always has.
func TestStylingNestingAtTheLimitIsKept(t *testing.T) {
	depth := cssMaxFunctionDepth
	// As before: the schema lets no colour function nest, so the inner ones go
	// and the outer one stays.
	assertSanitizedCss(t, "color:rgb( )",
		"color: "+strings.Repeat("rgb(", depth)+"1"+strings.Repeat(")", depth))
	// Bare brackets are punctuation, not recursion, and do not count.
	assertSanitizedCss(t,
		"width:calc("+strings.Repeat(" (", 2*depth)+" 1px"+strings.Repeat(" )", 2*depth+1),
		"width: calc("+strings.Repeat("(", 2*depth)+"1px"+strings.Repeat(")", 2*depth+1))
}

// TestStylingNestingBeyondTheLimitDropsTheDeclaration checks that one level
// past the limit drops the declaration whole, and only that declaration.
func TestStylingNestingBeyondTheLimitDropsTheDeclaration(t *testing.T) {
	depth := cssMaxFunctionDepth + 1
	assertSanitizedCss(t, "",
		"color: "+strings.Repeat("rgb(", depth)+"1"+strings.Repeat(")", depth))
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+strings.Repeat("rgb(", depth)+"1"+
			strings.Repeat(")", depth)+"; background: blue")
	// A semicolon inside a function ends only that function's arguments, so the
	// declaration runs on to the one after the closes, and nothing inside the
	// dropped value comes back as a declaration of its own.
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+strings.Repeat("rgb(", depth)+"; color: blue"+
			strings.Repeat(")", depth)+"; background: blue")
	// A semicolon inside a bare bracket ends the declaration, as it always has,
	// so what follows is parsed on its own and is not too deep.
	assertSanitizedCss(t,
		"color:red;background:rgb( )",
		"width: (; color: red; background: "+strings.Repeat("rgb(", depth-1)+
			"1"+strings.Repeat(")", depth-1))
}

// TestStylingUnboundedNestingDoesNotOverflowTheStack checks that a value that
// nests functions without bound is dropped, in linear time.
func TestStylingUnboundedNestingDoesNotOverflowTheStack(t *testing.T) {
	const depth = 200000
	opens := strings.Repeat("rgb(", depth)
	assertSanitizedCss(t, "", "color: "+opens+"1"+strings.Repeat(")", depth))
	assertSanitizedCss(t, "", "color: "+opens+"1")
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+opens+"1"+strings.Repeat(")", depth)+
			"; background: blue")
	// Bare brackets are punctuation, and the semicolon inside them ends the
	// declaration, as it always has.
	assertSanitizedCss(t,
		"color:red;background:blue",
		"color: red; width: "+strings.Repeat("(", depth)+"; background: blue")
}

// TestStylingHostileBracketShapesAreLinear covers the shapes that made the CSS
// path quadratic.
func TestStylingHostileBracketShapesAreLinear(t *testing.T) {
	rescan := strings.Repeat("a:(;a:)", 200000)
	assertSanitizedCss(t, "color:red", "color: red;"+rescan)
	orphans := "color: " + strings.Repeat("(", 400000) + strings.Repeat("]", 400000)
	assertSanitizedCss(t, "color:red", "color: red;"+orphans)
	// Opens deep, then sets and clears the depth scan's top mark over and over.
	churn := "color: red; width: " + strings.Repeat("(", 500000) +
		strings.Repeat("rgb()()", 500000)
	assertSanitizedCss(t, "color:red", churn)
}

// TestStylingLongUrls checks that a long URL does not blow out the stack or
// consume quadratic amounts of processor.
func TestStylingLongUrls(t *testing.T) {
	longUrl := "background-image:url(data:image/gif;base64," +
		strings.Repeat("R0lGODlh", 200) + ");"
	assertSanitizedCss(t, "", longUrl)
}
