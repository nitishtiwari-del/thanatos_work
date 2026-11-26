/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the fast-xml-builder package
 * (https://www.npmjs.com/package/fast-xml-builder), a runtime dependency of fast-xml-parser.
 */
package fxp.deps.xmlbuilder;

import fxp.js.JS;
import fxp.js.JSFunction;
import fxp.js.JSObject;
import fxp.js.regexp.JSRegExp;
import fxp.js.regexp.RegExpPattern;
import fxp.js.regexp.StringMatching;

/**
 * The text helpers of the builder: making a comment, a CDATA section and an attribute value safe
 * to write.
 */
public final class BuilderUtil {

  private static final RegExpPattern DOUBLE_DASH = RegExpPattern.compile("--", "g");
  private static final RegExpPattern TRAILING_DASH = RegExpPattern.compile("-$", "");
  private static final RegExpPattern CDATA_END = RegExpPattern.compile("\\]\\]>", "g");
  private static final RegExpPattern DOUBLE_QUOTE = RegExpPattern.compile("\"", "g");
  private static final RegExpPattern SINGLE_QUOTE = RegExpPattern.compile("'", "g");

  private BuilderUtil() {
  }

  /**
   * Makes a value safe to write inside a comment.
   *
   * @param value the comment text
   * @return the text with the dash runs broken up
   */
  public static String safeComment(Object value) {
    String text = JS.toStr(value);
    text = StringMatching.replaceAll(text, DOUBLE_DASH, "- -");
    text = StringMatching.replaceAll(text, DOUBLE_DASH, "- -");
    return StringMatching.replaceFirst(text, TRAILING_DASH, "- ");
  }

  /**
   * Makes a value safe to write inside a CDATA section.
   *
   * @param value the section text
   * @return the text with its closing sequences split
   */
  public static String safeCdata(Object value) {
    return StringMatching.replaceAll(JS.toStr(value), CDATA_END, "]]]]><![CDATA[>");
  }

  /**
   * Escapes the quotes of an attribute value.
   *
   * @param value the value
   * @return the escaped value
   */
  public static String escapeAttribute(Object value) {
    String text = StringMatching.replaceAll(JS.toStr(value), DOUBLE_QUOTE, "&quot;");
    return StringMatching.replaceAll(text, SINGLE_QUOTE, "&apos;");
  }

  /**
   * The entity replacements the builder applies by default.
   *
   * @return a new array of {@code regex} and {@code val} pairs
   */
  public static fxp.js.JSArray defaultEntities() {
    fxp.js.JSArray entities = new fxp.js.JSArray();
    entities.push(entity("&", "&amp;"));
    entities.push(entity(">", "&gt;"));
    entities.push(entity("<", "&lt;"));
    entities.push(entity("'", "&apos;"));
    entities.push(entity("\"", "&quot;"));
    return entities;
  }

  private static JSObject entity(String source, String replacement) {
    JSObject entry = new JSObject();
    entry.put("regex", JSRegExp.create(source, "g"));
    entry.put("val", replacement);
    return entry;
  }

  /**
   * Replaces matches in a value, as {@code String.prototype.replace} does with any pair of
   * arguments.
   *
   * @param target the value the method is called on
   * @param expression the source text of the call, used in the error message
   * @param searchValue a regular expression or a value to look for literally
   * @param replacement the replacement text or function
   * @return the result
   */
  public static Object replace(Object target, String expression, Object searchValue,
      Object replacement) {
    if (!(target instanceof String text)) {
      throw JS.notAFunction(expression + ".replace");
    }
    if (searchValue instanceof JSRegExp regexp) {
      if (replacement instanceof JSFunction function) {
        return StringMatching.replace(text, regexp, function);
      }
      return StringMatching.replace(text, regexp, JS.toStr(replacement));
    }
    if (replacement instanceof JSFunction function) {
      return StringMatching.replaceLiteral(text, JS.toStr(searchValue), function);
    }
    return StringMatching.replaceLiteral(text, JS.toStr(searchValue), JS.toStr(replacement));
  }
}
