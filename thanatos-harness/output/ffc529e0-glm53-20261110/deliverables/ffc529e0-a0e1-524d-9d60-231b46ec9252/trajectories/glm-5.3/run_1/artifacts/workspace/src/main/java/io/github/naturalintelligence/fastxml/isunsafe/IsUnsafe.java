// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from is-unsafe (github.com/NaturalIntelligence/is-unsafe), MIT licensed.

package io.github.naturalintelligence.fastxml.isunsafe;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.List;

/**
 * Tests whether a string is unsafe in a given context, matching the patterns of the
 * HTML and XML contexts of the is-unsafe library.
 */
public final class IsUnsafe {

  /** One rule of a context: its pattern, identifier and description. */
  private static final class Rule {
    final JsRegExp pattern;
    final String id;

    Rule(JsRegExp pattern, String id) {
      this.pattern = pattern;
      this.id = id;
    }
  }

  private static final List<Rule> HTML_PATTERNS = List.of(
      new Rule(JsRegExp.create("<script[\\s>/]", "i"), "html-script-open"),
      new Rule(JsRegExp.create("</script[\\s>]", "i"), "html-script-close"),
      new Rule(JsRegExp.create(
          "j[\\t\\n\\r ]*a[\\t\\n\\r ]*v[\\t\\n\\r ]*a[\\t\\n\\r ]*s[\\t\\n\\r ]*c[\\t\\n\\r ]*"
              + "r[\\t\\n\\r ]*i[\\t\\n\\r ]*p[\\t\\n\\r ]*t[\\t\\n\\r ]*:", "i"),
          "html-javascript-protocol"),
      new Rule(JsRegExp.create("vbscript[\\t\\n\\r ]*:", "i"), "html-vbscript-protocol"),
      new Rule(JsRegExp.create("data[\\t\\n\\r ]*:[\\t\\n\\r ]*text/html", "i"),
          "html-data-html"),
      new Rule(JsRegExp.create("data[\\t\\n\\r ]*:[\\t\\n\\r ]*application/xhtml", "i"),
          "html-data-xhtml"),
      new Rule(JsRegExp.create("data[\\t\\n\\r ]*:[\\t\\n\\r ]*image/svg\\+xml", "i"),
          "html-data-svg"),
      new Rule(JsRegExp.create("\\bon\\w{1,30}\\s*=", "i"), "html-inline-event-handler"),
      new Rule(JsRegExp.create("(?:&#x0*3[Cc];?|&#0*60;?|&lt;)\\s*script", "i"),
          "html-entity-obfuscated-script"),
      new Rule(JsRegExp.create(
          "(?:&#x0*6[Aa];?|&#0*106;?)\\s*(?:&#x0*61;?|a)[\\s\\S]{0,80}script\\s*:", "i"),
          "html-entity-obfuscated-javascript"),
      new Rule(JsRegExp.create("style[\\s\\S]{0,20}expression\\s*\\(", "i"),
          "html-style-expression"),
      new Rule(JsRegExp.create("<(?:object|embed)[\\s>/]", "i"), "html-object-embed"),
      new Rule(JsRegExp.create("<base[\\s>]", "i"), "html-base-tag"),
      new Rule(JsRegExp.create("<meta[\\s\\S]{0,40}http-equiv[\\s\\S]{0,20}refresh", "i"),
          "html-meta-refresh"),
      new Rule(JsRegExp.create("srcdoc\\s*=", "i"), "html-srcdoc"),
      new Rule(JsRegExp.create("<iframe[\\s>/]", "i"), "html-iframe"),
      new Rule(JsRegExp.create("<form[\\s>/]", "i"), "html-form"));

  private static final List<Rule> XML_PATTERNS = List.of(
      new Rule(JsRegExp.create("<!\\[CDATA\\[", "i"), "xml-cdata-injection"),
      new Rule(JsRegExp.create("\\]\\]>", ""), "xml-cdata-close"),
      new Rule(JsRegExp.create("<\\?(?:xml[\\- ]|php|asp)", "i"),
          "xml-processing-instruction"),
      new Rule(JsRegExp.create("<!DOCTYPE(?:[\\s[]|$)", "i"), "xml-doctype-injection"),
      new Rule(JsRegExp.create("\\bSYSTEM\\s+[\"']", "i"), "xml-entity-system"),
      new Rule(JsRegExp.create("\\bPUBLIC\\s+[\"']", "i"), "xml-entity-public"),
      new Rule(JsRegExp.create("<!ENTITY[\\s%]", "i"), "xml-entity-declaration"),
      new Rule(JsRegExp.create("(?:&\\w{1,20};){3,}", ""), "xml-billion-laughs"),
      new Rule(JsRegExp.create("\\bxmlns\\s*(?::\\w{1,40})?\\s*=", "i"),
          "xml-namespace-confusion"),
      new Rule(JsRegExp.create("<!--", ""), "xml-comment-injection"),
      new Rule(JsRegExp.create("-->", ""), "xml-comment-close"),
      new Rule(JsRegExp.create("\\?>", ""), "xml-pi-close"));

  private IsUnsafe() {
  }

  /** Returns true when the value is unsafe in any of the HTML and XML contexts. */
  public static boolean isUnsafe(String value) {
    if (value == null) {
      throw JsError.typeError("is-unsafe: first argument must be a string, got undefined");
    }
    return isUnsafeInList(value, HTML_PATTERNS) || isUnsafeInList(value, XML_PATTERNS);
  }

  /** Returns true when any rule of the list matches the value. */
  private static boolean isUnsafeInList(String value, List<Rule> patterns) {
    for (Rule rule : patterns) {
      if (rule.pattern.test(value)) {
        return true;
      }
    }
    return false;
  }

  /** Returns true when the given value is a string, as the library's assertString does. */
  public static boolean assertString(JsValue value) {
    return value != null && value.isString();
  }
}
