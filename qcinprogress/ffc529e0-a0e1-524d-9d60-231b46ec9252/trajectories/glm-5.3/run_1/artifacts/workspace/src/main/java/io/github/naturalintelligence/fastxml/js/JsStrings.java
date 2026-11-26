// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.Locale;
import java.util.Set;

/**
 * The string behaviour of the JavaScript runtime the ported library relies on: string
 * conversion of values, case conversion, trimming and numeric index handling.
 *
 * <p>Java's root-locale case conversion implements the same Unicode mappings ECMAScript
 * specifies for String.prototype.toUpperCase and toLowerCase, including the multi
 * character mappings of SpecialCasing and the Final_Sigma condition of toLowerCase, so the
 * port can use it directly.</p>
 */
public final class JsStrings {

  /** The property names ordinary objects inherit from Object.prototype. */
  static final Set<String> OBJECT_PROTOTYPE_NAMES = Set.of(
      "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable", "toLocaleString",
      "toString", "valueOf", "__defineGetter__", "__defineSetter__",
      "__lookupGetter__", "__lookupSetter__", "__proto__", "constructor");

  private static final boolean[] TRIM_WHITESPACE = new boolean[0x10000];

  static {
    for (int c = 0; c < TRIM_WHITESPACE.length; c++) {
      TRIM_WHITESPACE[c] = isWhiteSpace(c);
    }
  }

  private JsStrings() {
  }

  /**
   * Returns true for the characters JavaScript treats as white space: its own set, the
   * line terminators, and the code points whose Unicode general category is Zs.
   */
  public static boolean isWhiteSpace(int codePoint) {
    switch (codePoint) {
      case 0x0009: case 0x000A: case 0x000B: case 0x000C: case 0x000D:
      case 0x0020: case 0x00A0: case 0x1680: case 0x202F: case 0x205F:
      case 0x3000: case 0xFEFF: case 0x2028: case 0x2029:
        return true;
      default:
        return codePoint >= 0x2000 && codePoint <= 0x200A;
    }
  }

  /** Returns true for JavaScript's line terminators. */
  public static boolean isLineTerminator(int codePoint) {
    return codePoint == 0x000A || codePoint == 0x000D || codePoint == 0x2028
        || codePoint == 0x2029;
  }

  /** Returns JavaScript's {@code String(value)} conversion of the value. */
  public static String toString(JsValue value) {
    if (value.isUndefined()) {
      return "undefined";
    }
    if (value.isNull()) {
      return "null";
    }
    if (value.isString()) {
      return value.asString();
    }
    if (value.isNumber()) {
      return JsNumbers.numberToString(value.asNumber());
    }
    if (value.isBoolean()) {
      return value.asBoolean() ? "true" : "false";
    }
    if (value instanceof JsMatcherView view) {
      return view.getPathString();
    }
    if (value instanceof JsRegExp regex) {
      return regex.toDisplayString();
    }
    if (value.isFunction()) {
      return value.asFunction().sourceText();
    }
    return value.toDisplayString();
  }

  /** Returns JavaScript's {@code String.prototype.trim()}. */
  public static String trim(String text) {
    int start = 0;
    int end = text.length();
    while (start < end && TRIM_WHITESPACE[text.charAt(start)]) {
      start++;
    }
    while (end > start && TRIM_WHITESPACE[text.charAt(end - 1)]) {
      end--;
    }
    return start == 0 && end == text.length() ? text : text.substring(start, end);
  }

  /** Returns JavaScript's {@code String.prototype.trimStart()}. */
  public static String trimStart(String text) {
    int start = 0;
    while (start < text.length() && TRIM_WHITESPACE[text.charAt(start)]) {
      start++;
    }
    return start == 0 ? text : text.substring(start);
  }

  /** Returns JavaScript's {@code String.prototype.toUpperCase()}. */
  public static String toUpperCase(String text) {
    return text.toUpperCase(Locale.ROOT);
  }

  /** Returns JavaScript's {@code String.prototype.toLowerCase()}. */
  public static String toLowerCase(String text) {
    return text.toLowerCase(Locale.ROOT);
  }

  /**
   * Returns the array index a property name denotes, or -1 when the name is not an index
   * in the range [0, limit).
   */
  public static int asArrayIndex(String name, int limit) {
    long index = parseIndex(name);
    return index >= 0 && index < limit ? (int) index : -1;
  }

  /** Returns the canonical array index the string denotes, or -1 when it is not one. */
  public static long parseIndex(String name) {
    if (name.isEmpty() || name.length() > 10) {
      return -1;
    }
    long value = 0;
    for (int i = 0; i < name.length(); i++) {
      char c = name.charAt(i);
      if (c < '0' || c > '9') {
        return -1;
      }
      value = value * 10 + (c - '0');
    }
    if (name.length() > 1 && name.charAt(0) == '0') {
      return -1;
    }
    return value;
  }
}
