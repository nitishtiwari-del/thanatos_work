// Copyright (c) 2013, Mike Samuel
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

import "strings"

// newLiterals lists the specific values a CSS property allows.
func newLiterals(literals ...string) []string { return literals }

// cssDefinitions maps lower-cased CSS property names to information about
// them.  Keys that end in "()" describe the arguments of a function instead
// of a property.
var cssDefinitions = buildCSSDefinitions()

// buildCSSDefinitions returns the definitions of every CSS property the
// library knows about.
func buildCSSDefinitions() map[string]*CSSProperty {
	builder := map[string]*CSSProperty{}
	cssMozBorderRadiusLiterals0 := newLiterals("/")
	cssMozOpacityLiterals0 := newLiterals("inherit")
	cssMozOutlineLiterals0 := newLiterals("aliceblue", "antiquewhite", "aqua", "aquamarine", "azure", "beige", "bisque", "black", "blanchedalmond", "blue", "blueviolet", "brown", "burlywood", "cadetblue", "chartreuse", "chocolate", "coral", "cornflowerblue", "cornsilk", "crimson", "cyan", "darkblue", "darkcyan", "darkgoldenrod", "darkgray", "darkgreen", "darkkhaki", "darkmagenta", "darkolivegreen", "darkorange", "darkorchid", "darkred", "darksalmon", "darkseagreen", "darkslateblue", "darkslategray", "darkturquoise", "darkviolet", "deeppink", "deepskyblue", "dimgray", "dodgerblue", "firebrick", "floralwhite", "forestgreen", "fuchsia", "gainsboro", "ghostwhite", "gold", "goldenrod", "gray", "green", "greenyellow", "honeydew", "hotpink", "indianred", "indigo", "ivory", "khaki", "lavender", "lavenderblush", "lawngreen", "lemonchiffon", "lightblue", "lightcoral", "lightcyan", "lightgoldenrodyellow", "lightgreen", "lightgrey", "lightpink", "lightsalmon", "lightseagreen", "lightskyblue", "lightslategray", "lightsteelblue", "lightyellow", "lime", "limegreen", "linen", "magenta", "maroon", "mediumaquamarine", "mediumblue", "mediumorchid", "mediumpurple", "mediumseagreen", "mediumslateblue", "mediumspringgreen", "mediumturquoise", "mediumvioletred", "midnightblue", "mintcream", "mistyrose", "moccasin", "navajowhite", "navy", "oldlace", "olive", "olivedrab", "orange", "orangered", "orchid", "palegoldenrod", "palegreen", "paleturquoise", "palevioletred", "papayawhip", "peachpuff", "peru", "pink", "plum", "powderblue", "purple", "red", "rosybrown", "royalblue", "saddlebrown", "salmon", "sandybrown", "seagreen", "seashell", "sienna", "silver", "skyblue", "slateblue", "slategray", "snow", "springgreen", "steelblue", "tan", "teal", "thistle", "tomato", "turquoise", "violet", "wheat", "white", "whitesmoke", "yellow", "yellowgreen")
	cssMozOutlineLiterals1 := newLiterals("dashed", "dotted", "double", "groove", "outset", "ridge", "solid")
	cssMozOutlineLiterals2 := newLiterals("thick", "thin")
	cssMozOutlineLiterals3 := newLiterals("hidden", "inherit", "inset", "invert", "medium", "none")
	cssMozOutlineFunctions := map[string]string{"rgb(": "rgb()", "rgba(": "rgba()", "hsl(": "hsl()", "hsla(": "hsla()"}
	cssMozOutlineColorLiterals0 := newLiterals("inherit", "invert")
	cssMozOutlineStyleLiterals0 := newLiterals("hidden", "inherit", "inset", "none")
	cssMozOutlineWidthLiterals0 := newLiterals("inherit", "medium")
	cssOTextOverflowLiterals0 := newLiterals("clip", "ellipsis")
	cssAzimuthLiterals0 := newLiterals("behind", "center-left", "center-right", "far-left", "far-right", "left-side", "leftwards", "right-side", "rightwards")
	cssAzimuthLiterals1 := newLiterals("left", "right")
	cssAzimuthLiterals2 := newLiterals("center", "inherit")
	cssBackgroundLiterals0 := newLiterals("border-box", "contain", "content-box", "cover", "padding-box")
	cssBackgroundLiterals1 := newLiterals("no-repeat", "repeat-x", "repeat-y", "round", "space")
	cssBackgroundLiterals2 := newLiterals("bottom", "top")
	cssBackgroundLiterals3 := newLiterals(",", "/", "auto", "center", "fixed", "inherit", "local", "none", "repeat", "scroll", "transparent")
	cssBackgroundFunctions := map[string]string{"image(": "image()", "linear-gradient(": "linear-gradient()", "radial-gradient(": "radial-gradient()", "repeating-linear-gradient(": "repeating-linear-gradient()", "repeating-radial-gradient(": "repeating-radial-gradient()", "conic-gradient(": "conic-gradient()", "repeating-conic-gradient(": "repeating-conic-gradient()", "rgb(": "rgb()", "rgba(": "rgba()", "hsl(": "hsl()", "hsla(": "hsla()"}
	cssBackgroundAttachmentLiterals0 := newLiterals(",", "fixed", "local", "scroll")
	cssBackgroundColorLiterals0 := newLiterals("inherit", "transparent")
	cssBackgroundImageLiterals0 := newLiterals(",", "none")
	cssBackgroundImageFunctions := map[string]string{"image(": "image()", "linear-gradient(": "linear-gradient()", "radial-gradient(": "radial-gradient()", "repeating-linear-gradient(": "repeating-linear-gradient()", "repeating-radial-gradient(": "repeating-radial-gradient()", "conic-gradient(": "conic-gradient()", "repeating-conic-gradient(": "repeating-conic-gradient()"}
	cssBackgroundPositionLiterals0 := newLiterals(",", "center")
	cssBackgroundRepeatLiterals0 := newLiterals(",", "repeat")
	cssBorderLiterals0 := newLiterals("hidden", "inherit", "inset", "medium", "none", "transparent")
	cssBorderCollapseLiterals0 := newLiterals("collapse", "inherit", "separate")
	cssBottomLiterals0 := newLiterals("auto", "inherit")
	cssBoxShadowLiterals0 := newLiterals(",", "inset", "none")
	cssCalcFunLiterals0 := newLiterals("+", "-", "*", "/", "(", ")")
	cssCalcFunctions := map[string]string{"calc(": "calc()"}
	cssClearLiterals0 := newLiterals("both", "inherit", "none")
	cssClipFunctions := map[string]string{"rect(": "rect()"}
	cssContentLiterals0 := newLiterals("none", "normal")
	cssCueLiterals0 := newLiterals("inherit", "none")
	cssCursorLiterals0 := newLiterals("all-scroll", "col-resize", "crosshair", "default", "e-resize", "hand", "help", "move", "n-resize", "ne-resize", "no-drop", "not-allowed", "nw-resize", "pointer", "progress", "row-resize", "s-resize", "se-resize", "sw-resize", "text", "vertical-text", "w-resize", "wait")
	cssCursorLiterals1 := newLiterals(",", "auto", "inherit")
	cssDirectionLiterals0 := newLiterals("ltr", "rtl")
	cssDisplayLiterals0 := newLiterals("-moz-inline-box", "-moz-inline-stack", "block", "inline", "inline-block", "inline-table", "list-item", "run-in", "table", "table-caption", "table-cell", "table-column", "table-column-group", "table-footer-group", "table-header-group", "table-row", "table-row-group", "flex", "inline-flex", "grid", "inline-grid", "flow-root")
	cssElevationLiterals0 := newLiterals("above", "below", "higher", "level", "lower")
	cssEmptyCellsLiterals0 := newLiterals("hide", "show")
	cssFontLiterals0 := newLiterals("100", "200", "300", "400", "500", "600", "700", "800", "900", "bold", "bolder", "lighter")
	cssFontLiterals1 := newLiterals("large", "larger", "small", "smaller", "x-large", "x-small", "xx-large", "xx-small", "xxx-large", "medium")
	cssFontLiterals2 := newLiterals("caption", "icon", "menu", "message-box", "small-caption", "status-bar")
	cssFontLiterals3 := newLiterals("cursive", "fantasy", "monospace", "sans-serif", "serif", "system-ui", "ui-serif", "ui-sans-serif", "ui-monospace", "ui-rounded", "math", "emoji", "fangsong", "-apple-system")
	cssFontLiterals4 := newLiterals("italic", "oblique")
	cssFontLiterals5 := newLiterals(",", "/", "inherit", "medium", "normal", "small-caps")
	cssFontFamilyLiterals0 := newLiterals(",", "inherit")
	cssFontStretchLiterals0 := newLiterals("condensed", "expanded", "extra-condensed", "extra-expanded", "narrower", "semi-condensed", "semi-expanded", "ultra-condensed", "ultra-expanded", "wider")
	cssFontStretchLiterals1 := newLiterals("normal")
	cssFontStyleLiterals0 := newLiterals("inherit", "normal")
	cssFontVariantLiterals0 := newLiterals("inherit", "normal", "small-caps")
	cssListStyleLiterals0 := newLiterals("armenian", "cjk-decimal", "decimal", "decimal-leading-zero", "disc", "disclosure-closed", "disclosure-open", "ethiopic-numeric", "georgian", "hebrew", "hiragana", "hiragana-iroha", "japanese-formal", "japanese-informal", "katakana", "katakana-iroha", "korean-hangul-formal", "korean-hanja-formal", "korean-hanja-informal", "lower-alpha", "lower-greek", "lower-latin", "lower-roman", "simp-chinese-formal", "simp-chinese-informal", "square", "trad-chinese-formal", "trad-chinese-informal", "upper-alpha", "upper-latin", "upper-roman")
	cssListStyleLiterals1 := newLiterals("inside", "outside")
	cssListStyleLiterals2 := newLiterals("circle", "inherit", "none")
	cssMaxHeightLiterals0 := newLiterals("auto", "inherit", "none")
	cssOverflowLiterals0 := newLiterals("auto", "hidden", "inherit", "scroll", "visible")
	cssOverflowWrapLiterals0 := newLiterals("normal", "break-word", "anywhere", "inherit")
	cssOverflowXLiterals0 := newLiterals("no-content", "no-display")
	cssOverflowXLiterals1 := newLiterals("auto", "hidden", "scroll", "visible")
	cssPageBreakAfterLiterals0 := newLiterals("always", "auto", "avoid", "inherit")
	cssPageBreakInsideLiterals0 := newLiterals("auto", "avoid", "inherit")
	cssPitchLiterals0 := newLiterals("high", "low", "x-high", "x-low")
	cssPlayDuringLiterals0 := newLiterals("auto", "inherit", "mix", "none", "repeat")
	cssPositionLiterals0 := newLiterals("absolute", "relative", "static")
	cssSpeakLiterals0 := newLiterals("inherit", "none", "normal", "spell-out")
	cssSpeakHeaderLiterals0 := newLiterals("always", "inherit", "once")
	cssSpeakNumeralLiterals0 := newLiterals("continuous", "digits")
	cssSpeakPunctuationLiterals0 := newLiterals("code", "inherit", "none")
	cssSpeechRateLiterals0 := newLiterals("fast", "faster", "slow", "slower", "x-fast", "x-slow")
	cssTableLayoutLiterals0 := newLiterals("auto", "fixed", "inherit")
	cssTextAlignLiterals0 := newLiterals("center", "end", "inherit", "justify", "justify-all", "match-parent", "start", "left", "right", "initial", "revert", "revert-layer", "unset")
	cssTextDecorationLiterals0 := newLiterals("blink", "line-through", "overline", "underline")
	cssTextDecorationStyleLiterals0 := newLiterals("dashed", "dotted", "double", "solid", "wavy")
	cssTextDecorationLineLiterals0 := newLiterals("blink", "grammar-error", "line-through", "none", "overline", "spelling-error", "underline")
	cssTextDecorationThicknessLiterals0 := newLiterals("auto", "from-font")
	cssTextTransformLiterals0 := newLiterals("capitalize", "lowercase", "uppercase")
	cssTextWrapLiterals0 := newLiterals("suppress", "unrestricted")
	cssUnicodeBidiLiterals0 := newLiterals("bidi-override", "embed")
	cssVerticalAlignLiterals0 := newLiterals("baseline", "middle", "sub", "super", "text-bottom", "text-top")
	cssVisibilityLiterals0 := newLiterals("collapse", "hidden", "inherit", "visible")
	cssVoiceFamilyLiterals0 := newLiterals("child", "female", "male")
	cssVolumeLiterals0 := newLiterals("loud", "silent", "soft", "x-loud", "x-soft")
	cssWhiteSpaceLiterals0 := newLiterals("-moz-pre-wrap", "-o-pre-wrap", "-pre-wrap", "nowrap", "pre", "pre-line", "pre-wrap")
	cssWordBreakLiterals0 := newLiterals("break-all", "break-word", "keep-all", "normal")
	cssWordWrapLiterals0 := newLiterals("anywhere", "break-word", "normal")
	cssRgbFunLiterals0 := newLiterals(",")
	cssLinearGradientFunLiterals0 := newLiterals(",", "to")
	cssRadialGradientFunLiterals0 := newLiterals("at", "closest-corner", "closest-side", "ellipse", "farthest-corner", "farthest-side")
	cssRadialGradientFunLiterals1 := newLiterals(",", "center", "circle")
	cssRectFunLiterals0 := newLiterals(",", "auto")
	cssMozBorderRadius := NewCSSProperty(5, cssMozBorderRadiusLiterals0, nil)
	builder["-moz-border-radius"] = cssMozBorderRadius
	cssMozBorderRadiusBottomleft := NewCSSProperty(5, nil, nil)
	builder["-moz-border-radius-bottomleft"] = cssMozBorderRadiusBottomleft
	cssMozOpacity := NewCSSProperty(1, cssMozOpacityLiterals0, nil)
	builder["-moz-opacity"] = cssMozOpacity
	cssMozOutline := NewCSSProperty(7, unionStringSets(cssMozOutlineLiterals0, cssMozOutlineLiterals1, cssMozOutlineLiterals2, cssMozOutlineLiterals3), cssMozOutlineFunctions)
	builder["-moz-outline"] = cssMozOutline
	cssMozOutlineColor := NewCSSProperty(2, unionStringSets(cssMozOutlineColorLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["-moz-outline-color"] = cssMozOutlineColor
	cssMozOutlineStyle := NewCSSProperty(0, unionStringSets(cssMozOutlineLiterals1, cssMozOutlineStyleLiterals0), nil)
	builder["-moz-outline-style"] = cssMozOutlineStyle
	cssMozOutlineWidth := NewCSSProperty(5, unionStringSets(cssMozOutlineLiterals2, cssMozOutlineWidthLiterals0), nil)
	builder["-moz-outline-width"] = cssMozOutlineWidth
	cssOTextOverflow := NewCSSProperty(0, cssOTextOverflowLiterals0, nil)
	builder["-o-text-overflow"] = cssOTextOverflow
	cssAzimuth := NewCSSProperty(5, unionStringSets(cssAzimuthLiterals0, cssAzimuthLiterals1, cssAzimuthLiterals2), nil)
	builder["azimuth"] = cssAzimuth
	cssBackground := NewCSSProperty(23, unionStringSets(cssAzimuthLiterals1, cssBackgroundLiterals0, cssBackgroundLiterals1, cssBackgroundLiterals2, cssBackgroundLiterals3, cssMozOutlineLiterals0), cssBackgroundFunctions)
	builder["background"] = cssBackground
	builder["background-attachment"] = NewCSSProperty(0, cssBackgroundAttachmentLiterals0, nil)
	cssBackgroundColor := NewCSSProperty(258, unionStringSets(cssBackgroundColorLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["background-color"] = cssBackgroundColor
	builder["background-image"] = NewCSSProperty(16, cssBackgroundImageLiterals0, cssBackgroundImageFunctions)
	cssBackgroundPosition := NewCSSProperty(5, unionStringSets(cssAzimuthLiterals1, cssBackgroundLiterals2, cssBackgroundPositionLiterals0), nil)
	builder["background-position"] = cssBackgroundPosition
	cssBackgroundRepeat := NewCSSProperty(0, unionStringSets(cssBackgroundLiterals1, cssBackgroundRepeatLiterals0), nil)
	builder["background-repeat"] = cssBackgroundRepeat
	cssBorder := NewCSSProperty(7, unionStringSets(cssBorderLiterals0, cssMozOutlineLiterals0, cssMozOutlineLiterals1, cssMozOutlineLiterals2), cssMozOutlineFunctions)
	builder["border"] = cssBorder
	cssBorderBottomColor := NewCSSProperty(2, unionStringSets(cssBackgroundColorLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["border-bottom-color"] = cssBorderBottomColor
	builder["border-collapse"] = NewCSSProperty(0, cssBorderCollapseLiterals0, nil)
	cssBorderSpacing := NewCSSProperty(5, cssMozOpacityLiterals0, nil)
	builder["border-spacing"] = cssBorderSpacing
	cssBottom := NewCSSProperty(5, cssBottomLiterals0, nil)
	builder["bottom"] = cssBottom
	cssBoxShadow := NewCSSProperty(7, unionStringSets(cssBoxShadowLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["box-shadow"] = cssBoxShadow
	cssCaptionSide := NewCSSProperty(0, unionStringSets(cssBackgroundLiterals2, cssMozOpacityLiterals0), nil)
	builder["caption-side"] = cssCaptionSide
	cssClear := NewCSSProperty(0, unionStringSets(cssAzimuthLiterals1, cssClearLiterals0), nil)
	builder["clear"] = cssClear
	builder["clip"] = NewCSSProperty(0, cssBottomLiterals0, cssClipFunctions)
	cssColor := NewCSSProperty(258, unionStringSets(cssMozOpacityLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["color"] = cssColor
	builder["content"] = NewCSSProperty(8, cssContentLiterals0, nil)
	cssCue := NewCSSProperty(16, cssCueLiterals0, nil)
	builder["cue"] = cssCue
	cssCursor := NewCSSProperty(272, unionStringSets(cssCursorLiterals0, cssCursorLiterals1), nil)
	builder["cursor"] = cssCursor
	cssDirection := NewCSSProperty(0, unionStringSets(cssDirectionLiterals0, cssMozOpacityLiterals0), nil)
	builder["direction"] = cssDirection
	cssDisplay := NewCSSProperty(0, unionStringSets(cssCueLiterals0, cssDisplayLiterals0), nil)
	builder["display"] = cssDisplay
	cssElevation := NewCSSProperty(5, unionStringSets(cssElevationLiterals0, cssMozOpacityLiterals0), nil)
	builder["elevation"] = cssElevation
	cssEmptyCells := NewCSSProperty(0, unionStringSets(cssEmptyCellsLiterals0, cssMozOpacityLiterals0), nil)
	builder["empty-cells"] = cssEmptyCells
	cssCssFloat := NewCSSProperty(0, unionStringSets(cssAzimuthLiterals1, cssCueLiterals0), nil)
	builder["float"] = cssCssFloat
	cssFont := NewCSSProperty(73, unionStringSets(cssFontLiterals0, cssFontLiterals1, cssFontLiterals2, cssFontLiterals3, cssFontLiterals4, cssFontLiterals5), nil)
	builder["font"] = cssFont
	cssFontFamily := NewCSSProperty(72, unionStringSets(cssFontFamilyLiterals0, cssFontLiterals3), nil)
	builder["font-family"] = cssFontFamily
	cssFontSize := NewCSSProperty(1, unionStringSets(cssFontLiterals1, cssMozOutlineWidthLiterals0), nil)
	builder["font-size"] = cssFontSize
	cssFontStretch := NewCSSProperty(0, unionStringSets(cssFontStretchLiterals0, cssFontStretchLiterals1), nil)
	builder["font-stretch"] = cssFontStretch
	cssFontStyle := NewCSSProperty(0, unionStringSets(cssFontLiterals4, cssFontStyleLiterals0), nil)
	builder["font-style"] = cssFontStyle
	builder["font-variant"] = NewCSSProperty(0, cssFontVariantLiterals0, nil)
	cssFontWeight := NewCSSProperty(0, unionStringSets(cssFontLiterals0, cssFontStyleLiterals0), nil)
	builder["font-weight"] = cssFontWeight
	cssHeight := NewCSSProperty(5, cssBottomLiterals0, cssCalcFunctions)
	builder["height"] = cssHeight
	cssOffset := NewCSSProperty(5, cssBottomLiterals0, nil)
	cssLetterSpacing := NewCSSProperty(5, cssFontStyleLiterals0, nil)
	builder["letter-spacing"] = cssLetterSpacing
	builder["line-height"] = NewCSSProperty(1, cssFontStyleLiterals0, nil)
	cssListStyle := NewCSSProperty(16, unionStringSets(cssListStyleLiterals0, cssListStyleLiterals1, cssListStyleLiterals2), cssBackgroundImageFunctions)
	builder["list-style"] = cssListStyle
	builder["list-style-image"] = NewCSSProperty(16, cssCueLiterals0, cssBackgroundImageFunctions)
	cssListStylePosition := NewCSSProperty(0, unionStringSets(cssListStyleLiterals1, cssMozOpacityLiterals0), nil)
	builder["list-style-position"] = cssListStylePosition
	cssListStyleType := NewCSSProperty(0, unionStringSets(cssListStyleLiterals0, cssListStyleLiterals2), nil)
	builder["list-style-type"] = cssListStyleType
	cssMargin := NewCSSProperty(1, cssBottomLiterals0, nil)
	builder["margin"] = cssMargin
	cssWidth := NewCSSProperty(1, cssBottomLiterals0, cssCalcFunctions)
	cssMaxHeight := NewCSSProperty(1, cssMaxHeightLiterals0, cssCalcFunctions)
	builder["max-height"] = cssMaxHeight
	cssOpacity := NewCSSProperty(1, cssMozOpacityLiterals0, nil)
	builder["opacity"] = cssOpacity
	builder["overflow"] = NewCSSProperty(0, cssOverflowLiterals0, nil)
	builder["overflow-wrap"] = NewCSSProperty(0, cssOverflowWrapLiterals0, nil)
	cssOverflowX := NewCSSProperty(0, unionStringSets(cssOverflowXLiterals0, cssOverflowXLiterals1), nil)
	builder["overflow-x"] = cssOverflowX
	cssPadding := NewCSSProperty(1, cssMozOpacityLiterals0, nil)
	builder["padding"] = cssPadding
	cssPageBreakAfter := NewCSSProperty(0, unionStringSets(cssAzimuthLiterals1, cssPageBreakAfterLiterals0), nil)
	builder["page-break-after"] = cssPageBreakAfter
	builder["page-break-inside"] = NewCSSProperty(0, cssPageBreakInsideLiterals0, nil)
	cssPitch := NewCSSProperty(5, unionStringSets(cssMozOutlineWidthLiterals0, cssPitchLiterals0), nil)
	builder["pitch"] = cssPitch
	builder["play-during"] = NewCSSProperty(16, cssPlayDuringLiterals0, nil)
	cssPosition := NewCSSProperty(0, unionStringSets(cssMozOpacityLiterals0, cssPositionLiterals0), nil)
	builder["position"] = cssPosition
	builder["quotes"] = NewCSSProperty(8, cssCueLiterals0, nil)
	builder["speak"] = NewCSSProperty(0, cssSpeakLiterals0, nil)
	builder["speak-header"] = NewCSSProperty(0, cssSpeakHeaderLiterals0, nil)
	cssSpeakNumeral := NewCSSProperty(0, unionStringSets(cssMozOpacityLiterals0, cssSpeakNumeralLiterals0), nil)
	builder["speak-numeral"] = cssSpeakNumeral
	builder["speak-punctuation"] = NewCSSProperty(0, cssSpeakPunctuationLiterals0, nil)
	cssSpeechRate := NewCSSProperty(5, unionStringSets(cssMozOutlineWidthLiterals0, cssSpeechRateLiterals0), nil)
	builder["speech-rate"] = cssSpeechRate
	builder["table-layout"] = NewCSSProperty(0, cssTableLayoutLiterals0, nil)
	cssTextAlign := NewCSSProperty(0, unionStringSets(cssAzimuthLiterals1, cssTextAlignLiterals0), nil)
	builder["text-align"] = cssTextAlign
	cssTextDecoration := NewCSSProperty(2, unionStringSets(cssCueLiterals0, cssTextDecorationLiterals0, cssTextDecorationStyleLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["text-decoration"] = cssTextDecoration
	cssTextTransform := NewCSSProperty(0, unionStringSets(cssCueLiterals0, cssTextTransformLiterals0), nil)
	builder["text-transform"] = cssTextTransform
	cssTextWrap := NewCSSProperty(0, unionStringSets(cssContentLiterals0, cssTextWrapLiterals0), nil)
	builder["text-wrap"] = cssTextWrap
	cssUnicodeBidi := NewCSSProperty(0, unionStringSets(cssFontStyleLiterals0, cssUnicodeBidiLiterals0), nil)
	builder["unicode-bidi"] = cssUnicodeBidi
	cssVerticalAlign := NewCSSProperty(5, unionStringSets(cssBackgroundLiterals2, cssMozOpacityLiterals0, cssVerticalAlignLiterals0), nil)
	builder["vertical-align"] = cssVerticalAlign
	builder["visibility"] = NewCSSProperty(0, cssVisibilityLiterals0, nil)
	cssVoiceFamily := NewCSSProperty(8, unionStringSets(cssFontFamilyLiterals0, cssVoiceFamilyLiterals0), nil)
	builder["voice-family"] = cssVoiceFamily
	cssVolume := NewCSSProperty(1, unionStringSets(cssMozOutlineWidthLiterals0, cssVolumeLiterals0), nil)
	builder["volume"] = cssVolume
	cssWhiteSpace := NewCSSProperty(0, unionStringSets(cssFontStyleLiterals0, cssWhiteSpaceLiterals0), nil)
	builder["white-space"] = cssWhiteSpace
	builder["word-break"] = NewCSSProperty(0, cssWordBreakLiterals0, nil)
	builder["word-wrap"] = NewCSSProperty(0, cssWordWrapLiterals0, nil)
	builder["zoom"] = NewCSSProperty(1, cssFontStretchLiterals1, nil)
	cssRgbFun := NewCSSProperty(1, cssRgbFunLiterals0, nil)
	builder["rgb()"] = cssRgbFun
	builder["rgba()"] = cssRgbFun
	builder["hsl()"] = cssRgbFun
	builder["hsla()"] = cssRgbFun
	builder["calc()"] = NewCSSProperty(5, cssCalcFunLiterals0, nil)
	cssImageFun := NewCSSProperty(18, unionStringSets(cssMozOutlineLiterals0, cssRgbFunLiterals0), cssMozOutlineFunctions)
	builder["image()"] = cssImageFun
	cssLinearGradientFun := NewCSSProperty(7, unionStringSets(cssAzimuthLiterals1, cssBackgroundLiterals2, cssLinearGradientFunLiterals0, cssMozOutlineLiterals0), cssMozOutlineFunctions)
	builder["linear-gradient()"] = cssLinearGradientFun
	cssRadialGradientFun := NewCSSProperty(7, unionStringSets(cssAzimuthLiterals1, cssBackgroundLiterals2, cssMozOutlineLiterals0, cssRadialGradientFunLiterals0, cssRadialGradientFunLiterals1), cssMozOutlineFunctions)
	builder["radial-gradient()"] = cssRadialGradientFun
	builder["rect()"] = NewCSSProperty(5, cssRectFunLiterals0, nil)
	builder["-moz-border-radius-bottomright"] = cssMozBorderRadiusBottomleft
	builder["-moz-border-radius-topleft"] = cssMozBorderRadiusBottomleft
	builder["-moz-border-radius-topright"] = cssMozBorderRadiusBottomleft
	builder["-moz-box-shadow"] = cssBoxShadow
	builder["-webkit-border-bottom-left-radius"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-bottom-right-radius"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-radius"] = cssMozBorderRadius
	builder["-webkit-border-radius-bottom-left"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-radius-bottom-right"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-radius-top-left"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-radius-top-right"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-top-left-radius"] = cssMozBorderRadiusBottomleft
	builder["-webkit-border-top-right-radius"] = cssMozBorderRadiusBottomleft
	builder["-webkit-box-shadow"] = cssBoxShadow
	builder["border-bottom"] = cssBorder
	builder["border-bottom-left-radius"] = cssMozBorderRadiusBottomleft
	builder["border-bottom-right-radius"] = cssMozBorderRadiusBottomleft
	builder["border-bottom-style"] = cssMozOutlineStyle
	builder["border-bottom-width"] = cssMozOutlineWidth
	builder["border-color"] = cssBorderBottomColor
	builder["border-left"] = cssBorder
	builder["border-left-color"] = cssBorderBottomColor
	builder["border-left-style"] = cssMozOutlineStyle
	builder["border-left-width"] = cssMozOutlineWidth
	builder["border-radius"] = cssMozBorderRadius
	builder["border-right"] = cssBorder
	builder["border-right-color"] = cssBorderBottomColor
	builder["border-right-style"] = cssMozOutlineStyle
	builder["border-right-width"] = cssMozOutlineWidth
	builder["border-style"] = cssMozOutlineStyle
	builder["border-top"] = cssBorder
	builder["border-top-color"] = cssBorderBottomColor
	builder["border-top-left-radius"] = cssMozBorderRadiusBottomleft
	builder["border-top-right-radius"] = cssMozBorderRadiusBottomleft
	builder["border-top-style"] = cssMozOutlineStyle
	builder["border-top-width"] = cssMozOutlineWidth
	builder["border-width"] = cssMozOutlineWidth
	builder["cue-after"] = cssCue
	builder["cue-before"] = cssCue
	builder["left"] = cssOffset
	builder["margin-bottom"] = cssMargin
	builder["margin-left"] = cssMargin
	builder["margin-right"] = cssMargin
	builder["margin-top"] = cssMargin
	builder["max-width"] = cssMaxHeight
	builder["min-height"] = cssWidth
	builder["min-width"] = cssWidth
	builder["outline"] = cssMozOutline
	builder["outline-color"] = cssMozOutlineColor
	builder["outline-style"] = cssMozOutlineStyle
	builder["outline-width"] = cssMozOutlineWidth
	builder["overflow-y"] = cssOverflowX
	builder["padding-bottom"] = cssPadding
	builder["padding-left"] = cssPadding
	builder["padding-right"] = cssPadding
	builder["padding-top"] = cssPadding
	builder["page-break-before"] = cssPageBreakAfter
	builder["pause"] = cssBorderSpacing
	builder["pause-after"] = cssBorderSpacing
	builder["pause-before"] = cssBorderSpacing
	builder["pitch-range"] = cssBorderSpacing
	builder["richness"] = cssBorderSpacing
	builder["right"] = cssOffset
	builder["stress"] = cssBorderSpacing
	builder["text-indent"] = cssBorderSpacing
	builder["text-overflow"] = cssOTextOverflow
	builder["text-shadow"] = cssBoxShadow
	builder["top"] = cssOffset
	builder["width"] = cssWidth
	builder["word-spacing"] = cssLetterSpacing
	builder["z-index"] = cssBottom
	builder["repeating-linear-gradient()"] = cssLinearGradientFun
	builder["repeating-radial-gradient()"] = cssRadialGradientFun
	builder["text-decoration-line"] = NewCSSProperty(0, cssTextDecorationLineLiterals0, nil)
	builder["text-decoration-style"] = NewCSSProperty(0, cssTextDecorationStyleLiterals0, nil)
	builder["text-decoration-color"] = cssColor
	builder["text-decoration-thickness"] = NewCSSProperty(1, cssTextDecorationThicknessLiterals0, nil)
	cssStrokeLiterals0 := unionStringSets(cssMozOutlineLiterals0, newLiterals("currentcolor", "none", "transparent"))
	builder["stroke"] = NewCSSProperty(2, cssStrokeLiterals0, cssMozOutlineFunctions)
	builder["stroke-width"] = NewCSSProperty(1, nil, nil)
	cssConicGradientFun := NewCSSProperty(7, unionStringSets(cssAzimuthLiterals1, cssBackgroundLiterals2, cssMozOutlineLiterals0, newLiterals(",", "at", "from")), cssMozOutlineFunctions)
	builder["conic-gradient()"] = cssConicGradientFun
	builder["repeating-conic-gradient()"] = cssConicGradientFun
	cssGridTrackLiterals0 := newLiterals(",", "/", "auto", "auto-fill", "auto-fit", "max-content", "min-content", "none", "span", "masonry", "subgrid")
	cssGridTrackFunctions := map[string]string{"repeat(": "repeat()", "minmax(": "minmax()", "fit-content(": "fit-content()", "calc(": "calc()"}
	cssMinmaxFun := NewCSSProperty(1, cssGridTrackLiterals0, nil)
	builder["minmax()"] = cssMinmaxFun
	builder["fit-content()"] = NewCSSProperty(1, newLiterals(","), nil)
	builder["repeat()"] = NewCSSProperty(1, cssGridTrackLiterals0, cssGridTrackFunctions)
	cssGridTemplate := NewCSSProperty(1, cssGridTrackLiterals0, cssGridTrackFunctions)
	for _, name := range []string{"grid", "grid-template", "grid-template-columns", "grid-template-rows", "grid-auto-columns", "grid-auto-rows"} {
		builder[name] = cssGridTemplate
	}
	builder["grid-template-areas"] = NewCSSProperty(8, newLiterals("none"), nil)
	builder["grid-auto-flow"] = NewCSSProperty(0, newLiterals("column", "dense", "row"), nil)
	cssGridLine := NewCSSProperty(5, newLiterals(",", "/", "auto", "span"), nil)
	for _, name := range []string{"grid-area", "grid-column", "grid-column-end", "grid-column-start", "grid-row", "grid-row-end", "grid-row-start"} {
		builder[name] = cssGridLine
	}
	cssGap := NewCSSProperty(1, newLiterals("normal"), nil)
	for _, name := range []string{"gap", "row-gap", "column-gap", "grid-gap", "grid-row-gap", "grid-column-gap"} {
		builder[name] = cssGap
	}
	cssFlexWrapLiterals0 := newLiterals("nowrap", "wrap", "wrap-reverse")
	cssFlexDirectionLiterals0 := newLiterals("column", "column-reverse", "row", "row-reverse")
	cssFlexBasisLiterals0 := newLiterals("auto", "content", "fit-content", "max-content", "min-content")
	builder["flex-direction"] = NewCSSProperty(0, cssFlexDirectionLiterals0, nil)
	builder["flex-wrap"] = NewCSSProperty(0, cssFlexWrapLiterals0, nil)
	cssFlexFlow := NewCSSProperty(0, unionStringSets(cssFlexDirectionLiterals0, cssFlexWrapLiterals0), nil)
	builder["flex-flow"] = cssFlexFlow
	builder["flex-grow"] = NewCSSProperty(1, nil, nil)
	builder["flex-shrink"] = NewCSSProperty(1, nil, nil)
	cssFlexBasis := NewCSSProperty(1, unionStringSets(cssFlexBasisLiterals0, newLiterals("none")), nil)
	builder["flex-basis"] = cssFlexBasis
	cssFlex := NewCSSProperty(1, unionStringSets(cssFlexBasisLiterals0, newLiterals("none", "initial")), nil)
	builder["flex"] = cssFlex
	builder["order"] = NewCSSProperty(5, nil, nil)
	cssAlignmentLiterals0 := newLiterals("baseline", "center", "end", "first", "flex-end", "flex-start", "last", "left", "normal", "right", "safe", "self-end", "self-start", "space-around", "space-between", "space-evenly", "start", "stretch", "unsafe")
	cssAlignment := NewCSSProperty(0, cssAlignmentLiterals0, nil)
	cssAlignmentOrAuto := NewCSSProperty(0, unionStringSets(cssAlignmentLiterals0, newLiterals("auto")), nil)
	for _, name := range []string{"align-content", "align-items", "justify-content", "justify-items", "place-content", "place-items"} {
		builder[name] = cssAlignment
	}
	for _, name := range []string{"align-self", "justify-self", "place-self"} {
		builder[name] = cssAlignmentOrAuto
	}
	cssTransformFun := NewCSSProperty(5, newLiterals(","), nil)
	builder["transform-function()"] = cssTransformFun
	var cssTransformFunctions map[string]string
	{
		cssFns := map[string]string{}
		for _, fn := range []string{"translate", "translatex", "translatey", "translatez", "translate3d", "rotate", "rotatex", "rotatey", "rotatez", "rotate3d", "scale", "scalex", "scaley", "scalez", "scale3d", "skew", "skewx", "skewy", "matrix", "matrix3d", "perspective"} {
			cssFns[fn+"("] = "transform-function()"
		}
		cssTransformFunctions = cssFns
	}
	builder["transform"] = NewCSSProperty(0, newLiterals("none"), cssTransformFunctions)
	builder["transform-origin"] = NewCSSProperty(5, newLiterals("bottom", "center", "left", "right", "top"), nil)

	// Fold the CSS-wide keywords into every property, rather than repeating
	// them in each literal set above.  Keys ending in "()" describe the
	// arguments of a function, not a property, and are left alone: "initial"
	// is a value for "color", not for the red channel of "rgb(...)".
	// Definitions are shared between properties -- "pause-after" and
	// "richness" are the same definition -- so widen each distinct one once
	// and keep the sharing.
	widened := map[*CSSProperty]*CSSProperty{}
	for name, narrow := range builder {
		if strings.HasSuffix(name, "()") {
			continue
		}
		wide, ok := widened[narrow]
		if !ok {
			literals := unionStringSets(narrow.Literals(), cssWideKeywords)
			wide = NewCSSProperty(narrow.bits, literals, narrow.fnKeys)
			widened[narrow] = wide
		}
		builder[name] = wide
	}
	return builder
}

// cssDefaultAllowlist names the properties on the default allowlist.
var cssDefaultAllowlist = []string{
	"-moz-border-radius",
	"-moz-border-radius-bottomleft",
	"-moz-border-radius-bottomright",
	"-moz-border-radius-topleft",
	"-moz-border-radius-topright",
	"-moz-box-shadow",
	"-moz-outline",
	"-moz-outline-color",
	"-moz-outline-style",
	"-moz-outline-width",
	"-o-text-overflow",
	"-webkit-border-bottom-left-radius",
	"-webkit-border-bottom-right-radius",
	"-webkit-border-radius",
	"-webkit-border-radius-bottom-left",
	"-webkit-border-radius-bottom-right",
	"-webkit-border-radius-top-left",
	"-webkit-border-radius-top-right",
	"-webkit-border-top-left-radius",
	"-webkit-border-top-right-radius",
	"-webkit-box-shadow",
	"azimuth",
	"background",
	"background-attachment",
	"background-color",
	"background-image",
	"background-position",
	"background-repeat",
	"border",
	"border-bottom",
	"border-bottom-color",
	"border-bottom-left-radius",
	"border-bottom-right-radius",
	"border-bottom-style",
	"border-bottom-width",
	"border-collapse",
	"border-color",
	"border-left",
	"border-left-color",
	"border-left-style",
	"border-left-width",
	"border-radius",
	"border-right",
	"border-right-color",
	"border-right-style",
	"border-right-width",
	"border-spacing",
	"border-style",
	"border-top",
	"border-top-color",
	"border-top-left-radius",
	"border-top-right-radius",
	"border-top-style",
	"border-top-width",
	"border-width",
	"box-shadow",
	"calc()",
	"caption-side",
	"color",
	"cue",
	"cue-after",
	"cue-before",
	"direction",
	"elevation",
	"empty-cells",
	"font",
	"font-family",
	"font-size",
	"font-stretch",
	"font-style",
	"font-variant",
	"font-weight",
	"height",
	"image()",
	"letter-spacing",
	"line-height",
	"linear-gradient()",
	"list-style",
	"list-style-image",
	"list-style-position",
	"list-style-type",
	"margin",
	"margin-bottom",
	"margin-left",
	"margin-right",
	"margin-top",
	"max-height",
	"max-width",
	"min-height",
	"min-width",
	"outline",
	"outline-color",
	"outline-style",
	"outline-width",
	"padding",
	"padding-bottom",
	"padding-left",
	"padding-right",
	"padding-top",
	"pause",
	"pause-after",
	"pause-before",
	"pitch",
	"pitch-range",
	"quotes",
	"radial-gradient()",
	"conic-gradient()",
	"repeating-conic-gradient()",
	"rect()",
	"repeating-linear-gradient()",
	"repeating-radial-gradient()",
	"rgb()",
	"rgba()",
	"hsl()",
	"hsla()",
	"richness",
	"speak",
	"speak-header",
	"speak-numeral",
	"speak-punctuation",
	"speech-rate",
	"stress",
	"stroke",
	"stroke-width",
	"table-layout",
	"text-align",
	"text-decoration",
	"text-decoration-color",
	"text-decoration-line",
	"text-decoration-style",
	"text-decoration-thickness",
	"text-indent",
	"text-overflow",
	"text-shadow",
	"text-transform",
	"text-wrap",
	"unicode-bidi",
	"vertical-align",
	"voice-family",
	"volume",
	"white-space",
	"width",
	"word-spacing",
	"word-wrap",
}
