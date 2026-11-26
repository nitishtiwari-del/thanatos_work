/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the is-unsafe package (https://www.npmjs.com/package/is-unsafe), a runtime
 * dependency of fast-xml-parser.
 */
package fxp.deps.isunsafe;

import fxp.js.JS;
import fxp.js.JSError;
import fxp.js.regexp.RegExpPattern;
import java.util.List;

/**
 * Detects strings that are unsafe in an HTML or XML context, as the is-unsafe package does.
 *
 * <p>The parser asks this of the value of every DOCTYPE entity before registering it: a value
 * that matches any of these patterns is blocked instead of expanded.</p>
 */
public final class IsUnsafe {

  /** The patterns of the HTML context, in the order the package lists them. */
  private static final List<RegExpPattern> HTML = List.of(
      RegExpPattern.compile("<script[\\s>/]", "i"),
      RegExpPattern.compile("<\\/script[\\s>]", "i"),
      RegExpPattern.compile("j[\\t\\n\\r ]*a[\\t\\n\\r ]*v[\\t\\n\\r ]*a[\\t\\n\\r ]*s[\\t\\n\\r ]"
          + "*c[\\t\\n\\r ]*r[\\t\\n\\r ]*i[\\t\\n\\r ]*p[\\t\\n\\r ]*t[\\t\\n\\r ]*:", "i"),
      RegExpPattern.compile("vbscript[\\t\\n\\r ]*:", "i"),
      RegExpPattern.compile("data[\\t\\n\\r ]*:[\\t\\n\\r ]*text\\/html", "i"),
      RegExpPattern.compile("data[\\t\\n\\r ]*:[\\t\\n\\r ]*application\\/xhtml", "i"),
      RegExpPattern.compile("data[\\t\\n\\r ]*:[\\t\\n\\r ]*image\\/svg\\+xml", "i"),
      RegExpPattern.compile("\\bon\\w{1,30}\\s*=", "i"),
      RegExpPattern.compile("(?:&#x0*3[Cc];?|&#0*60;?|&lt;)\\s*script", "i"),
      RegExpPattern.compile("(?:&#x0*6[Aa];?|&#0*106;?)\\s*(?:&#x0*61;?|a)[\\s\\S]{0,80}"
          + "script\\s*:", "i"),
      RegExpPattern.compile("style[\\s\\S]{0,20}expression\\s*\\(", "i"),
      RegExpPattern.compile("<(?:object|embed)[\\s>/]", "i"),
      RegExpPattern.compile("<base[\\s>]", "i"),
      RegExpPattern.compile("<meta[\\s\\S]{0,40}http-equiv[\\s\\S]{0,20}refresh", "i"),
      RegExpPattern.compile("srcdoc\\s*=", "i"),
      RegExpPattern.compile("<iframe[\\s>/]", "i"),
      RegExpPattern.compile("<form[\\s>/]", "i"));

  /** The patterns of the XML context, in the order the package lists them. */
  private static final List<RegExpPattern> XML = List.of(
      RegExpPattern.compile("<!\\[CDATA\\[", "i"),
      RegExpPattern.compile("\\]\\]>", ""),
      RegExpPattern.compile("<\\?(?:xml[\\- ]|php|asp)", "i"),
      RegExpPattern.compile("<!DOCTYPE(?:[\\s[]|$)", "i"),
      RegExpPattern.compile("\\bSYSTEM\\s+[\"']", "i"),
      RegExpPattern.compile("\\bPUBLIC\\s+[\"']", "i"),
      RegExpPattern.compile("<!ENTITY[\\s%]", "i"),
      RegExpPattern.compile("(?:&\\w{1,20};){3,}", ""),
      RegExpPattern.compile("\\bxmlns\\s*(?::\\w{1,40})?\\s*=", "i"),
      RegExpPattern.compile("<!--", ""),
      RegExpPattern.compile("-->", ""),
      RegExpPattern.compile("\\?>", ""));

  private IsUnsafe() {
  }

  /**
   * Tells whether a value is unsafe in the HTML or the XML context.
   *
   * @param value the value, which must be a string
   * @return true when any pattern of either context matches
   * @throws JSError a {@code TypeError} when the value is not a string
   */
  public static boolean inHtmlOrXml(Object value) {
    if (!(value instanceof String text)) {
      throw JSError.typeError("is-unsafe: first argument must be a string, got "
          + JS.typeOf(value));
    }
    return matches(text, HTML) || matches(text, XML);
  }

  private static boolean matches(String text, List<RegExpPattern> patterns) {
    for (RegExpPattern pattern : patterns) {
      if (pattern.test(text)) {
        return true;
      }
    }
    return false;
  }
}
