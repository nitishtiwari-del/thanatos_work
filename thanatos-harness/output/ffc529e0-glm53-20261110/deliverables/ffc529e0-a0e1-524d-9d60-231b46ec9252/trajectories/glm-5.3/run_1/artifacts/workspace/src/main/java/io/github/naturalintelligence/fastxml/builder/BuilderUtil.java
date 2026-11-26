// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from fast-xml-builder (github.com/NaturalIntelligence/fast-xml-builder), MIT licensed.

package io.github.naturalintelligence.fastxml.builder;

import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;

/** The string helpers of the builder: comment, CDATA and attribute value escaping. */
public final class BuilderUtil {

  private static final JsRegExp DOUBLE_DASH = JsRegExp.create("--", "g");
  private static final JsRegExp TRAILING_DASH = JsRegExp.create("-$", "g");
  private static final JsRegExp CDATA_CLOSE = JsRegExp.create("\\]\\]>", "g");
  private static final JsRegExp DOUBLE_QUOTE = JsRegExp.create("\"", "g");
  private static final JsRegExp SINGLE_QUOTE = JsRegExp.create("'", "g");

  private BuilderUtil() {
  }

  /** Escapes the comment value: no double dash anywhere and no trailing dash. */
  public static String safeComment(JsValue value) {
    String text = value.toDisplayString();
    text = DOUBLE_DASH.replace(text, "- -");
    text = DOUBLE_DASH.replace(text, "- -");
    return TRAILING_DASH.replace(text, "- ");
  }

  /** Escapes the CDATA value by splitting the closing sequence into two sections. */
  public static String safeCdata(JsValue value) {
    return CDATA_CLOSE.replace(value.toDisplayString(), "]]]]><![CDATA[>");
  }

  /** Escapes the quotes of an attribute value. */
  public static String escapeAttribute(JsValue value) {
    String text = DOUBLE_QUOTE.replace(value.toDisplayString(), "&quot;");
    return SINGLE_QUOTE.replace(text, "&apos;");
  }
}
