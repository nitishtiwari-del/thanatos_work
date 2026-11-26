// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

// Code generated from the original's CSS schema definition tables.

package sanitize

// cssDefinitions maps lower-cased CSS property names to information about
// them.  See the original CssSchema.java for the comments that go with each
// definition.
var cssDefinitions = buildCssDefinitions()

func buildCssDefinitions() map[string]*CssProperty {
	builder := make(map[string]*CssProperty, 192)
	zeroFns := map[string]string{}
	mozBorderRadiusLiterals0 := cssSetOf(
		"/",
	)
	mozOpacityLiterals0 := cssSetOf(
		"inherit",
	)
	mozOutlineLiterals0 := cssSetOf(
		"aliceblue",
		"antiquewhite",
		"aqua",
		"aquamarine",
		"azure",
		"beige",
		"bisque",
		"black",
		"blanchedalmond",
		"blue",
		"blueviolet",
		"brown",
		"burlywood",
		"cadetblue",
		"chartreuse",
		"chocolate",
		"coral",
		"cornflowerblue",
		"cornsilk",
		"crimson",
		"cyan",
		"darkblue",
		"darkcyan",
		"darkgoldenrod",
		"darkgray",
		"darkgreen",
		"darkkhaki",
		"darkmagenta",
		"darkolivegreen",
		"darkorange",
		"darkorchid",
		"darkred",
		"darksalmon",
		"darkseagreen",
		"darkslateblue",
		"darkslategray",
		"darkturquoise",
		"darkviolet",
		"deeppink",
		"deepskyblue",
		"dimgray",
		"dodgerblue",
		"firebrick",
		"floralwhite",
		"forestgreen",
		"fuchsia",
		"gainsboro",
		"ghostwhite",
		"gold",
		"goldenrod",
		"gray",
		"green",
		"greenyellow",
		"honeydew",
		"hotpink",
		"indianred",
		"indigo",
		"ivory",
		"khaki",
		"lavender",
		"lavenderblush",
		"lawngreen",
		"lemonchiffon",
		"lightblue",
		"lightcoral",
		"lightcyan",
		"lightgoldenrodyellow",
		"lightgreen",
		"lightgrey",
		"lightpink",
		"lightsalmon",
		"lightseagreen",
		"lightskyblue",
		"lightslategray",
		"lightsteelblue",
		"lightyellow",
		"lime",
		"limegreen",
		"linen",
		"magenta",
		"maroon",
		"mediumaquamarine",
		"mediumblue",
		"mediumorchid",
		"mediumpurple",
		"mediumseagreen",
		"mediumslateblue",
		"mediumspringgreen",
		"mediumturquoise",
		"mediumvioletred",
		"midnightblue",
		"mintcream",
		"mistyrose",
		"moccasin",
		"navajowhite",
		"navy",
		"oldlace",
		"olive",
		"olivedrab",
		"orange",
		"orangered",
		"orchid",
		"palegoldenrod",
		"palegreen",
		"paleturquoise",
		"palevioletred",
		"papayawhip",
		"peachpuff",
		"peru",
		"pink",
		"plum",
		"powderblue",
		"purple",
		"red",
		"rosybrown",
		"royalblue",
		"saddlebrown",
		"salmon",
		"sandybrown",
		"seagreen",
		"seashell",
		"sienna",
		"silver",
		"skyblue",
		"slateblue",
		"slategray",
		"snow",
		"springgreen",
		"steelblue",
		"tan",
		"teal",
		"thistle",
		"tomato",
		"turquoise",
		"violet",
		"wheat",
		"white",
		"whitesmoke",
		"yellow",
		"yellowgreen",
	)
	mozOutlineLiterals1 := cssSetOf(
		"dashed",
		"dotted",
		"double",
		"groove",
		"outset",
		"ridge",
		"solid",
	)
	mozOutlineLiterals2 := cssSetOf(
		"thick",
		"thin",
	)
	mozOutlineLiterals3 := cssSetOf(
		"hidden",
		"inherit",
		"inset",
		"invert",
		"medium",
		"none",
	)
	mozOutlineFunctions := map[string]string{
		"rgb(":  "rgb()",
		"rgba(": "rgba()",
		"hsl(":  "hsl()",
		"hsla(": "hsla()",
	}
	mozOutlineColorLiterals0 := cssSetOf(
		"inherit",
		"invert",
	)
	mozOutlineStyleLiterals0 := cssSetOf(
		"hidden",
		"inherit",
		"inset",
		"none",
	)
	mozOutlineWidthLiterals0 := cssSetOf(
		"inherit",
		"medium",
	)
	oTextOverflowLiterals0 := cssSetOf(
		"clip",
		"ellipsis",
	)
	azimuthLiterals0 := cssSetOf(
		"behind",
		"center-left",
		"center-right",
		"far-left",
		"far-right",
		"left-side",
		"leftwards",
		"right-side",
		"rightwards",
	)
	azimuthLiterals1 := cssSetOf(
		"left",
		"right",
	)
	azimuthLiterals2 := cssSetOf(
		"center",
		"inherit",
	)
	backgroundLiterals0 := cssSetOf(
		"border-box",
		"contain",
		"content-box",
		"cover",
		"padding-box",
	)
	backgroundLiterals1 := cssSetOf(
		"no-repeat",
		"repeat-x",
		"repeat-y",
		"round",
		"space",
	)
	backgroundLiterals2 := cssSetOf(
		"bottom",
		"top",
	)
	backgroundLiterals3 := cssSetOf(
		",",
		"/",
		"auto",
		"center",
		"fixed",
		"inherit",
		"local",
		"none",
		"repeat",
		"scroll",
		"transparent",
	)
	backgroundFunctions := map[string]string{
		"image(":                     "image()",
		"linear-gradient(":           "linear-gradient()",
		"radial-gradient(":           "radial-gradient()",
		"repeating-linear-gradient(": "repeating-linear-gradient()",
		"repeating-radial-gradient(": "repeating-radial-gradient()",
		"conic-gradient(":            "conic-gradient()",
		"repeating-conic-gradient(":  "repeating-conic-gradient()",
		"rgb(":                       "rgb()",
		"rgba(":                      "rgba()",
		"hsl(":                       "hsl()",
		"hsla(":                      "hsla()",
	}
	backgroundAttachmentLiterals0 := cssSetOf(
		",",
		"fixed",
		"local",
		"scroll",
	)
	backgroundColorLiterals0 := cssSetOf(
		"inherit",
		"transparent",
	)
	backgroundImageLiterals0 := cssSetOf(
		",",
		"none",
	)
	backgroundImageFunctions := map[string]string{
		"image(":                     "image()",
		"linear-gradient(":           "linear-gradient()",
		"radial-gradient(":           "radial-gradient()",
		"repeating-linear-gradient(": "repeating-linear-gradient()",
		"repeating-radial-gradient(": "repeating-radial-gradient()",
		"conic-gradient(":            "conic-gradient()",
		"repeating-conic-gradient(":  "repeating-conic-gradient()",
	}
	backgroundPositionLiterals0 := cssSetOf(
		",",
		"center",
	)
	backgroundRepeatLiterals0 := cssSetOf(
		",",
		"repeat",
	)
	borderLiterals0 := cssSetOf(
		"hidden",
		"inherit",
		"inset",
		"medium",
		"none",
		"transparent",
	)
	borderCollapseLiterals0 := cssSetOf(
		"collapse",
		"inherit",
		"separate",
	)
	bottomLiterals0 := cssSetOf(
		"auto",
		"inherit",
	)
	boxShadowLiterals0 := cssSetOf(
		",",
		"inset",
		"none",
	)
	// Arithmetic inside calc().  Operands are limited to numbers, dimensions
	// and percentages, so nested functions such as var(), attr() and url()
	// are stripped.  A bare "-" lexes as an identifier rather than as
	// punctuation, but both paths consult this literal set.
	calc_FunLiterals0 := cssSetOf(
		"+",
		"-",
		"*",
		"/",
		"(",
		")",
	)
	calcFunctions := map[string]string{
		"calc(": "calc()",
	}
	clearLiterals0 := cssSetOf(
		"both",
		"inherit",
		"none",
	)
	clipFunctions := map[string]string{
		"rect(": "rect()",
	}
	contentLiterals0 := cssSetOf(
		"none",
		"normal",
	)
	cueLiterals0 := cssSetOf(
		"inherit",
		"none",
	)
	cursorLiterals0 := cssSetOf(
		"all-scroll",
		"col-resize",
		"crosshair",
		"default",
		"e-resize",
		"hand",
		"help",
		"move",
		"n-resize",
		"ne-resize",
		"no-drop",
		"not-allowed",
		"nw-resize",
		"pointer",
		"progress",
		"row-resize",
		"s-resize",
		"se-resize",
		"sw-resize",
		"text",
		"vertical-text",
		"w-resize",
		"wait",
	)
	cursorLiterals1 := cssSetOf(
		",",
		"auto",
		"inherit",
	)
	directionLiterals0 := cssSetOf(
		"ltr",
		"rtl",
	)
	displayLiterals0 := cssSetOf(
		"-moz-inline-box",
		"-moz-inline-stack",
		"block",
		"inline",
		"inline-block",
		"inline-table",
		"list-item",
		"run-in",
		"table",
		"table-caption",
		"table-cell",
		"table-column",
		"table-column-group",
		"table-footer-group",
		"table-header-group",
		"table-row",
		"table-row-group",
		"display",
		"flex",
		"inline-flex",
		"grid",
		"inline-grid",
		"flow-root",
	)
	elevationLiterals0 := cssSetOf(
		"above",
		"below",
		"higher",
		"level",
		"lower",
	)
	emptyCellsLiterals0 := cssSetOf(
		"hide",
		"show",
	)
	//Map<String, String> filterFunctions =
	//  j8().mapOfEntries(mapEntry("alpha(", "alpha()"));
	fontLiterals0 := cssSetOf(
		"100",
		"200",
		"300",
		"400",
		"500",
		"600",
		"700",
		"800",
		"900",
		"bold",
		"bolder",
		"lighter",
	)
	fontLiterals1 := cssSetOf(
		"large",
		"larger",
		"small",
		"smaller",
		"x-large",
		"x-small",
		"xx-large",
		"xx-small",
		"xxx-large",
		"medium",
	)
	fontLiterals2 := cssSetOf(
		"caption",
		"icon",
		"menu",
		"message-box",
		"small-caption",
		"status-bar",
	)
	fontLiterals3 := cssSetOf(
		"cursive",
		"fantasy",
		"monospace",
		"sans-serif",
		"serif",
		"system-ui",
		"ui-serif",
		"ui-sans-serif",
		"ui-monospace",
		"ui-rounded",
		"math",
		"emoji",
		"fangsong",
		"-apple-system",
	)
	fontLiterals4 := cssSetOf(
		"italic",
		"oblique",
	)
	fontLiterals5 := cssSetOf(
		",",
		"/",
		"inherit",
		"medium",
		"normal",
		"small-caps",
	)
	fontFamilyLiterals0 := cssSetOf(
		",",
		"inherit",
	)
	fontStretchLiterals0 := cssSetOf(
		"condensed",
		"expanded",
		"extra-condensed",
		"extra-expanded",
		"narrower",
		"semi-condensed",
		"semi-expanded",
		"ultra-condensed",
		"ultra-expanded",
		"wider",
	)
	fontStretchLiterals1 := cssSetOf(
		"normal",
	)
	fontStyleLiterals0 := cssSetOf(
		"inherit",
		"normal",
	)
	fontVariantLiterals0 := cssSetOf(
		"inherit",
		"normal",
		"small-caps",
	)
	listStyleLiterals0 := cssSetOf(
		"armenian",
		"cjk-decimal",
		"decimal",
		"decimal-leading-zero",
		"disc",
		"disclosure-closed",
		"disclosure-open",
		"ethiopic-numeric",
		"georgian",
		"hebrew",
		"hiragana",
		"hiragana-iroha",
		"japanese-formal",
		"japanese-informal",
		"katakana",
		"katakana-iroha",
		"korean-hangul-formal",
		"korean-hanja-formal",
		"korean-hanja-informal",
		"lower-alpha",
		"lower-greek",
		"lower-latin",
		"lower-roman",
		"simp-chinese-formal",
		"simp-chinese-informal",
		"square",
		"trad-chinese-formal",
		"trad-chinese-informal",
		"upper-alpha",
		"upper-latin",
		"upper-roman",
	)
	listStyleLiterals1 := cssSetOf(
		"inside",
		"outside",
	)
	listStyleLiterals2 := cssSetOf(
		"circle",
		"inherit",
		"none",
	)
	maxHeightLiterals0 := cssSetOf(
		"auto",
		"inherit",
		"none",
	)
	overflowLiterals0 := cssSetOf(
		"auto",
		"hidden",
		"inherit",
		"scroll",
		"visible",
	)
	overflowWrapLiterals0 := cssSetOf(
		"normal",
		"break-word",
		"anywhere",
		"inherit",
	)
	overflowXLiterals0 := cssSetOf(
		"no-content",
		"no-display",
	)
	overflowXLiterals1 := cssSetOf(
		"auto",
		"hidden",
		"scroll",
		"visible",
	)
	pageBreakAfterLiterals0 := cssSetOf(
		"always",
		"auto",
		"avoid",
		"inherit",
	)
	pageBreakInsideLiterals0 := cssSetOf(
		"auto",
		"avoid",
		"inherit",
	)
	pitchLiterals0 := cssSetOf(
		"high",
		"low",
		"x-high",
		"x-low",
	)
	playDuringLiterals0 := cssSetOf(
		"auto",
		"inherit",
		"mix",
		"none",
		"repeat",
	)
	positionLiterals0 := cssSetOf(
		"absolute",
		"relative",
		"static",
	)
	speakLiterals0 := cssSetOf(
		"inherit",
		"none",
		"normal",
		"spell-out",
	)
	speakHeaderLiterals0 := cssSetOf(
		"always",
		"inherit",
		"once",
	)
	speakNumeralLiterals0 := cssSetOf(
		"continuous",
		"digits",
	)
	speakPunctuationLiterals0 := cssSetOf(
		"code",
		"inherit",
		"none",
	)
	speechRateLiterals0 := cssSetOf(
		"fast",
		"faster",
		"slow",
		"slower",
		"x-fast",
		"x-slow",
	)
	tableLayoutLiterals0 := cssSetOf(
		"auto",
		"fixed",
		"inherit",
	)
	textAlignLiterals0 := cssSetOf(
		"center",
		"end",
		"inherit",
		"justify",
		"justify-all",
		"match-parent",
		"start",
		"left",
		"right",
		"initial",
		"revert",
		"revert-layer",
		"unset",
	)
	textDecorationLiterals0 := cssSetOf(
		"blink",
		"line-through",
		"overline",
		"underline",
	)
	textDecorationStyleLiterals0 := cssSetOf(
		"dashed",
		"dotted",
		"double",
		"solid",
		"wavy",
	)
	textDecorationLineLiterals0 := cssSetOf(
		"blink",
		"grammar-error",
		"line-through",
		"none",
		"overline",
		"spelling-error",
		"underline",
	)
	textDecorationThicknessLiterals0 := cssSetOf(
		"auto",
		"from-font",
	)
	textTransformLiterals0 := cssSetOf(
		"capitalize",
		"lowercase",
		"uppercase",
	)
	textWrapLiterals0 := cssSetOf(
		"suppress",
		"unrestricted",
	)
	unicodeBidiLiterals0 := cssSetOf(
		"bidi-override",
		"embed",
	)
	verticalAlignLiterals0 := cssSetOf(
		"baseline",
		"middle",
		"sub",
		"super",
		"text-bottom",
		"text-top",
	)
	visibilityLiterals0 := cssSetOf(
		"collapse",
		"hidden",
		"inherit",
		"visible",
	)
	voiceFamilyLiterals0 := cssSetOf(
		"child",
		"female",
		"male",
	)
	volumeLiterals0 := cssSetOf(
		"loud",
		"silent",
		"soft",
		"x-loud",
		"x-soft",
	)
	whiteSpaceLiterals0 := cssSetOf(
		"-moz-pre-wrap",
		"-o-pre-wrap",
		"-pre-wrap",
		"nowrap",
		"pre",
		"pre-line",
		"pre-wrap",
	)
	wordBreakLiterals0 := cssSetOf(
		"break-all",
		"break-word",
		"keep-all",
		"normal",
	)
	wordWrapLiterals0 := cssSetOf(
		"anywhere",
		"break-word",
		"normal",
	)
	rgb_FunLiterals0 := cssSetOf(
		",",
	)
	linearGradient_FunLiterals0 := cssSetOf(
		",",
		"to",
	)
	radialGradient_FunLiterals0 := cssSetOf(
		"at",
		"closest-corner",
		"closest-side",
		"ellipse",
		"farthest-corner",
		"farthest-side",
	)
	radialGradient_FunLiterals1 := cssSetOf(
		",",
		"center",
		"circle",
	)
	rect_FunLiterals0 := cssSetOf(
		",",
		"auto",
	)
	//Set<String> alpha_FunLiterals0 = j8().setOf("=", "opacity");
	mozBorderRadius := newCssProperty(5, mozBorderRadiusLiterals0, zeroFns)
	builder["-moz-border-radius"] = mozBorderRadius
	mozBorderRadiusBottomleft := newCssProperty(5, cssSetOf(), zeroFns)
	builder["-moz-border-radius-bottomleft"] = mozBorderRadiusBottomleft
	mozOpacity := newCssProperty(1, mozOpacityLiterals0, zeroFns)
	builder["-moz-opacity"] = mozOpacity
	mozOutline := newCssProperty(7, cssSetUnion(mozOutlineLiterals0, mozOutlineLiterals1, mozOutlineLiterals2, mozOutlineLiterals3), mozOutlineFunctions)
	builder["-moz-outline"] = mozOutline
	mozOutlineColor := newCssProperty(2, cssSetUnion(mozOutlineColorLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["-moz-outline-color"] = mozOutlineColor
	mozOutlineStyle := newCssProperty(0, cssSetUnion(mozOutlineLiterals1, mozOutlineStyleLiterals0), zeroFns)
	builder["-moz-outline-style"] = mozOutlineStyle
	mozOutlineWidth := newCssProperty(5, cssSetUnion(mozOutlineLiterals2, mozOutlineWidthLiterals0), zeroFns)
	builder["-moz-outline-width"] = mozOutlineWidth
	oTextOverflow := newCssProperty(0, oTextOverflowLiterals0, zeroFns)
	builder["-o-text-overflow"] = oTextOverflow
	azimuth := newCssProperty(5, cssSetUnion(azimuthLiterals0, azimuthLiterals1, azimuthLiterals2), zeroFns)
	builder["azimuth"] = azimuth
	background := newCssProperty(23, cssSetUnion(azimuthLiterals1, backgroundLiterals0, backgroundLiterals1, backgroundLiterals2, backgroundLiterals3, mozOutlineLiterals0), backgroundFunctions)
	builder["background"] = background
	builder["background-attachment"] = newCssProperty(0, backgroundAttachmentLiterals0, zeroFns)
	backgroundColor := newCssProperty(258, cssSetUnion(backgroundColorLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["background-color"] = backgroundColor
	builder["background-image"] = newCssProperty(16, backgroundImageLiterals0, backgroundImageFunctions)
	backgroundPosition := newCssProperty(5, cssSetUnion(azimuthLiterals1, backgroundLiterals2, backgroundPositionLiterals0), zeroFns)
	builder["background-position"] = backgroundPosition
	backgroundRepeat := newCssProperty(0, cssSetUnion(backgroundLiterals1, backgroundRepeatLiterals0), zeroFns)
	builder["background-repeat"] = backgroundRepeat
	border := newCssProperty(7, cssSetUnion(borderLiterals0, mozOutlineLiterals0, mozOutlineLiterals1, mozOutlineLiterals2), mozOutlineFunctions)
	builder["border"] = border
	borderBottomColor := newCssProperty(2, cssSetUnion(backgroundColorLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["border-bottom-color"] = borderBottomColor
	builder["border-collapse"] = newCssProperty(0, borderCollapseLiterals0, zeroFns)
	borderSpacing := newCssProperty(5, mozOpacityLiterals0, zeroFns)
	builder["border-spacing"] = borderSpacing
	bottom := newCssProperty(5, bottomLiterals0, zeroFns)
	builder["bottom"] = bottom
	boxShadow := newCssProperty(7, cssSetUnion(boxShadowLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["box-shadow"] = boxShadow
	captionSide := newCssProperty(0, cssSetUnion(backgroundLiterals2, mozOpacityLiterals0), zeroFns)
	builder["caption-side"] = captionSide
	clear := newCssProperty(0, cssSetUnion(azimuthLiterals1, clearLiterals0), zeroFns)
	builder["clear"] = clear
	builder["clip"] = newCssProperty(0, bottomLiterals0, clipFunctions)
	color := newCssProperty(258, cssSetUnion(mozOpacityLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["color"] = color
	builder["content"] = newCssProperty(8, contentLiterals0, zeroFns)
	cue := newCssProperty(16, cueLiterals0, zeroFns)
	builder["cue"] = cue
	cursor := newCssProperty(272, cssSetUnion(cursorLiterals0, cursorLiterals1), zeroFns)
	builder["cursor"] = cursor
	direction := newCssProperty(0, cssSetUnion(directionLiterals0, mozOpacityLiterals0), zeroFns)
	builder["direction"] = direction
	display := newCssProperty(0, cssSetUnion(cueLiterals0, displayLiterals0), zeroFns)
	builder["display"] = display
	elevation := newCssProperty(5, cssSetUnion(elevationLiterals0, mozOpacityLiterals0), zeroFns)
	builder["elevation"] = elevation
	emptyCells := newCssProperty(0, cssSetUnion(emptyCellsLiterals0, mozOpacityLiterals0), zeroFns)
	builder["empty-cells"] = emptyCells
	//builder.put("filter",
	//            new Property(0, j8().setOf(), filterFunctions));
	cssFloat := newCssProperty(0, cssSetUnion(azimuthLiterals1, cueLiterals0), zeroFns)
	builder["float"] = cssFloat
	font := newCssProperty(73, cssSetUnion(fontLiterals0, fontLiterals1, fontLiterals2, fontLiterals3, fontLiterals4, fontLiterals5), zeroFns)
	builder["font"] = font
	fontFamily := newCssProperty(72, cssSetUnion(fontFamilyLiterals0, fontLiterals3), zeroFns)
	builder["font-family"] = fontFamily
	fontSize := newCssProperty(1, cssSetUnion(fontLiterals1, mozOutlineWidthLiterals0), zeroFns)
	builder["font-size"] = fontSize
	fontStretch := newCssProperty(0, cssSetUnion(fontStretchLiterals0, fontStretchLiterals1), zeroFns)
	builder["font-stretch"] = fontStretch
	fontStyle := newCssProperty(0, cssSetUnion(fontLiterals4, fontStyleLiterals0), zeroFns)
	builder["font-style"] = fontStyle
	builder["font-variant"] = newCssProperty(0, fontVariantLiterals0, zeroFns)
	fontWeight := newCssProperty(0, cssSetUnion(fontLiterals0, fontStyleLiterals0), zeroFns)
	builder["font-weight"] = fontWeight
	height := newCssProperty(5, bottomLiterals0, calcFunctions)
	builder["height"] = height
	// top, left and right take the same values as height but are not on the
	// default white-list and do not admit calc().
	offset := newCssProperty(5, bottomLiterals0, zeroFns)
	letterSpacing := newCssProperty(5, fontStyleLiterals0, zeroFns)
	builder["letter-spacing"] = letterSpacing
	builder["line-height"] = newCssProperty(1, fontStyleLiterals0, zeroFns)
	listStyle := newCssProperty(16, cssSetUnion(listStyleLiterals0, listStyleLiterals1, listStyleLiterals2), backgroundImageFunctions)
	builder["list-style"] = listStyle
	builder["list-style-image"] = newCssProperty(16, cueLiterals0, backgroundImageFunctions)
	listStylePosition := newCssProperty(0, cssSetUnion(listStyleLiterals1, mozOpacityLiterals0), zeroFns)
	builder["list-style-position"] = listStylePosition
	listStyleType := newCssProperty(0, cssSetUnion(listStyleLiterals0, listStyleLiterals2), zeroFns)
	builder["list-style-type"] = listStyleType
	margin := newCssProperty(1, bottomLiterals0, zeroFns)
	builder["margin"] = margin
	// width, min-width and min-height take the same values as margin but
	// also admit calc().
	width := newCssProperty(1, bottomLiterals0, calcFunctions)
	maxHeight := newCssProperty(1, maxHeightLiterals0, calcFunctions)
	builder["max-height"] = maxHeight
	opacity := newCssProperty(1, mozOpacityLiterals0, zeroFns)
	builder["opacity"] = opacity
	builder["overflow"] = newCssProperty(0, overflowLiterals0, zeroFns)
	builder["overflow-wrap"] = newCssProperty(0, overflowWrapLiterals0, zeroFns)
	overflowX := newCssProperty(0, cssSetUnion(overflowXLiterals0, overflowXLiterals1), zeroFns)
	builder["overflow-x"] = overflowX
	padding := newCssProperty(1, mozOpacityLiterals0, zeroFns)
	builder["padding"] = padding
	pageBreakAfter := newCssProperty(0, cssSetUnion(azimuthLiterals1, pageBreakAfterLiterals0), zeroFns)
	builder["page-break-after"] = pageBreakAfter
	builder["page-break-inside"] = newCssProperty(0, pageBreakInsideLiterals0, zeroFns)
	pitch := newCssProperty(5, cssSetUnion(mozOutlineWidthLiterals0, pitchLiterals0), zeroFns)
	builder["pitch"] = pitch
	builder["play-during"] = newCssProperty(16, playDuringLiterals0, zeroFns)
	position := newCssProperty(0, cssSetUnion(mozOpacityLiterals0, positionLiterals0), zeroFns)
	builder["position"] = position
	builder["quotes"] = newCssProperty(8, cueLiterals0, zeroFns)
	builder["speak"] = newCssProperty(0, speakLiterals0, zeroFns)
	builder["speak-header"] = newCssProperty(0, speakHeaderLiterals0, zeroFns)
	speakNumeral := newCssProperty(0, cssSetUnion(mozOpacityLiterals0, speakNumeralLiterals0), zeroFns)
	builder["speak-numeral"] = speakNumeral
	builder["speak-punctuation"] = newCssProperty(0, speakPunctuationLiterals0, zeroFns)
	speechRate := newCssProperty(5, cssSetUnion(mozOutlineWidthLiterals0, speechRateLiterals0), zeroFns)
	builder["speech-rate"] = speechRate
	builder["table-layout"] = newCssProperty(0, tableLayoutLiterals0, zeroFns)
	textAlign := newCssProperty(0, cssSetUnion(azimuthLiterals1, textAlignLiterals0), zeroFns)
	builder["text-align"] = textAlign
	// The shorthand takes a line, a style and a colour in any order, so it
	// admits everything the three longhands below do.
	textDecoration := newCssProperty(2, cssSetUnion(cueLiterals0, textDecorationLiterals0, textDecorationStyleLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["text-decoration"] = textDecoration
	textTransform := newCssProperty(0, cssSetUnion(cueLiterals0, textTransformLiterals0), zeroFns)
	builder["text-transform"] = textTransform
	textWrap := newCssProperty(0, cssSetUnion(contentLiterals0, textWrapLiterals0), zeroFns)
	builder["text-wrap"] = textWrap
	unicodeBidi := newCssProperty(0, cssSetUnion(fontStyleLiterals0, unicodeBidiLiterals0), zeroFns)
	builder["unicode-bidi"] = unicodeBidi
	verticalAlign := newCssProperty(5, cssSetUnion(backgroundLiterals2, mozOpacityLiterals0, verticalAlignLiterals0), zeroFns)
	builder["vertical-align"] = verticalAlign
	builder["visibility"] = newCssProperty(0, visibilityLiterals0, zeroFns)
	voiceFamily := newCssProperty(8, cssSetUnion(fontFamilyLiterals0, voiceFamilyLiterals0), zeroFns)
	builder["voice-family"] = voiceFamily
	volume := newCssProperty(1, cssSetUnion(mozOutlineWidthLiterals0, volumeLiterals0), zeroFns)
	builder["volume"] = volume
	whiteSpace := newCssProperty(0, cssSetUnion(fontStyleLiterals0, whiteSpaceLiterals0), zeroFns)
	builder["white-space"] = whiteSpace
	builder["word-break"] = newCssProperty(0, wordBreakLiterals0, zeroFns)
	builder["word-wrap"] = newCssProperty(0, wordWrapLiterals0, zeroFns)
	builder["zoom"] = newCssProperty(1, fontStretchLiterals1, zeroFns)
	rgb_Fun := newCssProperty(1, rgb_FunLiterals0, zeroFns)
	builder["rgb()"] = rgb_Fun
	builder["rgba()"] = rgb_Fun
	builder["hsl()"] = rgb_Fun
	builder["hsla()"] = rgb_Fun
	builder["calc()"] = newCssProperty(5, calc_FunLiterals0, zeroFns)
	image_Fun := newCssProperty(18, cssSetUnion(mozOutlineLiterals0, rgb_FunLiterals0), mozOutlineFunctions)
	builder["image()"] = image_Fun
	linearGradient_Fun := newCssProperty(7, cssSetUnion(azimuthLiterals1, backgroundLiterals2, linearGradient_FunLiterals0, mozOutlineLiterals0), mozOutlineFunctions)
	builder["linear-gradient()"] = linearGradient_Fun
	radialGradient_Fun := newCssProperty(7, cssSetUnion(azimuthLiterals1, backgroundLiterals2, mozOutlineLiterals0, radialGradient_FunLiterals0, radialGradient_FunLiterals1), mozOutlineFunctions)
	builder["radial-gradient()"] = radialGradient_Fun
	builder["rect()"] = newCssProperty(5, rect_FunLiterals0, zeroFns)
	//builder.put("alpha()", new Property(1, alpha_FunLiterals0, zeroFns));
	builder["-moz-border-radius-bottomright"] = mozBorderRadiusBottomleft
	builder["-moz-border-radius-topleft"] = mozBorderRadiusBottomleft
	builder["-moz-border-radius-topright"] = mozBorderRadiusBottomleft
	builder["-moz-box-shadow"] = boxShadow
	builder["-webkit-border-bottom-left-radius"] = mozBorderRadiusBottomleft
	builder["-webkit-border-bottom-right-radius"] = mozBorderRadiusBottomleft
	builder["-webkit-border-radius"] = mozBorderRadius
	builder["-webkit-border-radius-bottom-left"] = mozBorderRadiusBottomleft
	builder["-webkit-border-radius-bottom-right"] = mozBorderRadiusBottomleft
	builder["-webkit-border-radius-top-left"] = mozBorderRadiusBottomleft
	builder["-webkit-border-radius-top-right"] = mozBorderRadiusBottomleft
	builder["-webkit-border-top-left-radius"] = mozBorderRadiusBottomleft
	builder["-webkit-border-top-right-radius"] = mozBorderRadiusBottomleft
	builder["-webkit-box-shadow"] = boxShadow
	builder["border-bottom"] = border
	builder["border-bottom-left-radius"] = mozBorderRadiusBottomleft
	builder["border-bottom-right-radius"] = mozBorderRadiusBottomleft
	builder["border-bottom-style"] = mozOutlineStyle
	builder["border-bottom-width"] = mozOutlineWidth
	builder["border-color"] = borderBottomColor
	builder["border-left"] = border
	builder["border-left-color"] = borderBottomColor
	builder["border-left-style"] = mozOutlineStyle
	builder["border-left-width"] = mozOutlineWidth
	builder["border-radius"] = mozBorderRadius
	builder["border-right"] = border
	builder["border-right-color"] = borderBottomColor
	builder["border-right-style"] = mozOutlineStyle
	builder["border-right-width"] = mozOutlineWidth
	builder["border-style"] = mozOutlineStyle
	builder["border-top"] = border
	builder["border-top-color"] = borderBottomColor
	builder["border-top-left-radius"] = mozBorderRadiusBottomleft
	builder["border-top-right-radius"] = mozBorderRadiusBottomleft
	builder["border-top-style"] = mozOutlineStyle
	builder["border-top-width"] = mozOutlineWidth
	builder["border-width"] = mozOutlineWidth
	builder["cue-after"] = cue
	builder["cue-before"] = cue
	builder["left"] = offset
	builder["margin-bottom"] = margin
	builder["margin-left"] = margin
	builder["margin-right"] = margin
	builder["margin-top"] = margin
	builder["max-width"] = maxHeight
	builder["min-height"] = width
	builder["min-width"] = width
	builder["outline"] = mozOutline
	builder["outline-color"] = mozOutlineColor
	builder["outline-style"] = mozOutlineStyle
	builder["outline-width"] = mozOutlineWidth
	builder["overflow-y"] = overflowX
	builder["padding-bottom"] = padding
	builder["padding-left"] = padding
	builder["padding-right"] = padding
	builder["padding-top"] = padding
	builder["page-break-before"] = pageBreakAfter
	builder["pause"] = borderSpacing
	builder["pause-after"] = borderSpacing
	builder["pause-before"] = borderSpacing
	builder["pitch-range"] = borderSpacing
	builder["richness"] = borderSpacing
	builder["right"] = offset
	builder["stress"] = borderSpacing
	builder["text-indent"] = borderSpacing
	builder["text-overflow"] = oTextOverflow
	builder["text-shadow"] = boxShadow
	builder["top"] = offset
	builder["width"] = width
	builder["word-spacing"] = letterSpacing
	builder["z-index"] = bottom
	builder["repeating-linear-gradient()"] = linearGradient_Fun
	builder["repeating-radial-gradient()"] = radialGradient_Fun
	// ---- Decorative additions (safe for DEFAULT) -------------------------
	// These only change how an element paints itself.  They cannot move it,
	// hide it, or change how it participates in layout, so they go in
	// DEFAULT_WHITELIST alongside the properties they complement.
	builder["text-decoration-line"] = newCssProperty(0, textDecorationLineLiterals0, zeroFns)
	builder["text-decoration-style"] = newCssProperty(0, textDecorationStyleLiterals0, zeroFns)
	// Same shape as "color": a hash value, a named colour, or rgb()/hsl().
	builder["text-decoration-color"] = color
	builder["text-decoration-thickness"] = newCssProperty(1, textDecorationThicknessLiterals0, zeroFns)
	// SVG paint.  BIT_URL is deliberately not set: "stroke: url(#gradient)"
	// would be a URL vector, and a paint server reference is not worth one.
	strokeLiterals0 := cssSetUnion(mozOutlineLiterals0, cssSetOf("currentcolor", "none", "transparent"))
	builder["stroke"] = newCssProperty(2, strokeLiterals0, mozOutlineFunctions)
	builder["stroke-width"] = newCssProperty(1, cssSetOf(), zeroFns)
	// conic-gradient is an <image> like its linear and radial siblings, so it
	// takes the same shape as radial-gradient().
	conicGradient_Fun := newCssProperty(7, cssSetUnion(azimuthLiterals1, backgroundLiterals2, mozOutlineLiterals0, cssSetOf(",", "at", "from")), mozOutlineFunctions)
	builder["conic-gradient()"] = conicGradient_Fun
	builder["repeating-conic-gradient()"] = conicGradient_Fun
	// ---- Layout and transforms (definitions only, NOT in DEFAULT) --------
	// DEFAULT deliberately withholds every property that changes how an
	// element takes part in page layout -- display, position, float, clear,
	// overflow, z-index, opacity, visibility and the offsets -- so that a
	// style attribute can restyle content but cannot reposition it, overlay
	// something else, or hide it.  The families below are the modern
	// equivalents and are withheld on the same grounds.
	//
	// They are defined here so that a policy that wants them can opt in:
	//
	//   CssSchema layout = CssSchema.withProperties(Arrays.asList(
	//       "display", "grid-template-columns", "gap", "repeat()", "minmax()"));
	//   CssSchema schema = CssSchema.union(CssSchema.DEFAULT, layout);
	//
	// Note the "repeat()" and "minmax()" entries: a function is reached
	// through a schema key, and a key the schema does not contain resolves to
	// DISALLOWED, so a property must be opted into together with the
	// functions its values use.
	gridTrackLiterals0 := cssSetOf(
		",",
		"/",
		"auto",
		"auto-fill",
		"auto-fit",
		"max-content",
		"min-content",
		"none",
		"span",
		"masonry",
		"subgrid",
	)
	gridTrackFunctions := map[string]string{
		"repeat(":      "repeat()",
		"minmax(":      "minmax()",
		"fit-content(": "fit-content()",
		"calc(":        "calc()",
	}
	minmax_Fun := newCssProperty(1, gridTrackLiterals0, zeroFns)
	builder["minmax()"] = minmax_Fun
	builder["fit-content()"] = newCssProperty(1, cssSetOf(","), zeroFns)
	// repeat() may nest minmax() and fit-content().
	builder["repeat()"] = newCssProperty(1, gridTrackLiterals0, gridTrackFunctions)
	gridTemplate := newCssProperty(1, gridTrackLiterals0, gridTrackFunctions)
	for _, name := range []string{
		"grid",
		"grid-template",
		"grid-template-columns",
		"grid-template-rows",
		"grid-auto-columns",
		"grid-auto-rows",
	} {
		builder[name] = gridTemplate
	}
	// Area names are quoted strings; they are never rendered as text.
	builder["grid-template-areas"] = newCssProperty(8, cssSetOf("none"), zeroFns)
	builder["grid-auto-flow"] = newCssProperty(0, cssSetOf("column", "dense", "row"), zeroFns)
	// Line-based placement: integers (which may be negative), "span", "auto"
	// and the "/" that separates start from end.
	gridLine := newCssProperty(5, cssSetOf(",", "/", "auto", "span"), zeroFns)
	for _, name := range []string{
		"grid-area",
		"grid-column",
		"grid-column-end",
		"grid-column-start",
		"grid-row",
		"grid-row-end",
		"grid-row-start",
	} {
		builder[name] = gridLine
	}
	gap := newCssProperty(1, cssSetOf("normal"), zeroFns)
	for _, name := range []string{
		"gap",
		"row-gap",
		"column-gap",
		"grid-gap",
		"grid-row-gap",
		"grid-column-gap",
	} {
		builder[name] = gap
	}
	flexWrapLiterals0 := cssSetOf(
		"nowrap",
		"wrap",
		"wrap-reverse",
	)
	flexDirectionLiterals0 := cssSetOf(
		"column",
		"column-reverse",
		"row",
		"row-reverse",
	)
	flexBasisLiterals0 := cssSetOf(
		"auto",
		"content",
		"fit-content",
		"max-content",
		"min-content",
	)
	builder["flex-direction"] = newCssProperty(0, flexDirectionLiterals0, zeroFns)
	builder["flex-wrap"] = newCssProperty(0, flexWrapLiterals0, zeroFns)
	flexFlow := newCssProperty(0, cssSetUnion(flexDirectionLiterals0, flexWrapLiterals0), zeroFns)
	builder["flex-flow"] = flexFlow
	builder["flex-grow"] = newCssProperty(1, cssSetOf(), zeroFns)
	builder["flex-shrink"] = newCssProperty(1, cssSetOf(), zeroFns)
	flexBasis := newCssProperty(1, cssSetUnion(flexBasisLiterals0, cssSetOf("none")), zeroFns)
	builder["flex-basis"] = flexBasis
	flex := newCssProperty(1, cssSetUnion(flexBasisLiterals0, cssSetOf("none", "initial")), zeroFns)
	builder["flex"] = flex
	// "order" is one of the few layout properties that takes a negative.
	builder["order"] = newCssProperty(5, cssSetOf(), zeroFns)
	alignmentLiterals0 := cssSetOf(
		"baseline",
		"center",
		"end",
		"first",
		"flex-end",
		"flex-start",
		"last",
		"left",
		"normal",
		"right",
		"safe",
		"self-end",
		"self-start",
		"space-around",
		"space-between",
		"space-evenly",
		"start",
		"stretch",
		"unsafe",
	)
	alignment := newCssProperty(0, alignmentLiterals0, zeroFns)
	alignmentOrAuto := newCssProperty(0, cssSetUnion(alignmentLiterals0, cssSetOf("auto")), zeroFns)
	for _, name := range []string{
		"align-content",
		"align-items",
		"justify-content",
		"justify-items",
		"place-content",
		"place-items",
	} {
		builder[name] = alignment
	}
	for _, name := range []string{
		"align-self",
		"justify-self",
		"place-self",
	} {
		builder[name] = alignmentOrAuto
	}
	// Transforms can move, scale and rotate an element, which is why they are
	// withheld from DEFAULT for the same reason "position" is.
	transform_Fun := newCssProperty(5, cssSetOf(","), zeroFns)
	builder["transform-function()"] = transform_Fun
	transformFunctions := map[string]string{}
	transformFunctions = map[string]string{}
	for _, fn := range []string{
		"translate",
		"translatex",
		"translatey",
		"translatez",
		"translate3d",
		"rotate",
		"rotatex",
		"rotatey",
		"rotatez",
		"rotate3d",
		"scale",
		"scalex",
		"scaley",
		"scalez",
		"scale3d",
		"skew",
		"skewx",
		"skewy",
		"matrix",
		"matrix3d",
		"perspective",
	} {
		transformFunctions[fn+"("] = "transform-function()"
	}
	builder["transform"] = newCssProperty(0, cssSetOf("none"), transformFunctions)
	builder["transform-origin"] = newCssProperty(5, cssSetOf("bottom", "center", "left", "right", "top"), zeroFns)

	// Fold the CSS-wide keywords into every property, rather than repeating
	// them in each literal set above.  Keys ending in "()" describe the
	// arguments of a function, not a property, and are left alone: "initial"
	// is a value for "color", not for the red channel of "rgb(...)".
	// Definitions are shared between properties -- "pause-after" and
	// "richness" are the same object -- so widen each distinct one once and
	// keep the sharing.
	widened := map[*CssProperty]*CssProperty{}
	for key, narrow := range builder {
		if hasSuffix(key, "()") {
			continue
		}
		wide, ok := widened[narrow]
		if !ok {
			wide = newCssProperty(
				narrow.bits, cssSetUnion(narrow.literals, cssWideKeywords), narrow.fnKeys)
			widened[narrow] = wide
		}
		builder[key] = wide
	}
	return builder
}
