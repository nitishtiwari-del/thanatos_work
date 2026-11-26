// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import com.jquense.yup.js.regexp.JsRegExp;

import java.util.ArrayList;
import java.util.List;

/** Strings: the operations the library and the runtime perform on them. */
public final class JsString {
  private JsString() {}

  /** true for the characters the runtime calls whitespace. */
  public static boolean isWhiteSpace(char c) {
    switch (c) {
      case '\t':
      case '\n':
      case '\u000b':
      case '\u000c':
      case '\r':
      case ' ':
      case '\u00a0':
      case '\u1680':
      case '\u2000':
      case '\u2001':
      case '\u2002':
      case '\u2003':
      case '\u2004':
      case '\u2005':
      case '\u2006':
      case '\u2007':
      case '\u2008':
      case '\u2009':
      case '\u200a':
      case '\u2028':
      case '\u2029':
      case '\u202f':
      case '\u205f':
      case '\u3000':
      case '\ufeff':
        return true;
      default:
        return false;
    }
  }

  /** String.prototype.trim. */
  public static String trim(String s) {
    int start = 0;
    int end = s.length();
    while (start < end && isWhiteSpace(s.charAt(start))) start++;
    while (end > start && isWhiteSpace(s.charAt(end - 1))) end--;
    return s.substring(start, end);
  }

  public static String trimStart(String s) {
    int start = 0;
    while (start < s.length() && isWhiteSpace(s.charAt(start))) start++;
    return s.substring(start);
  }

  public static String trimEnd(String s) {
    int end = s.length();
    while (end > 0 && isWhiteSpace(s.charAt(end - 1))) end--;
    return s.substring(0, end);
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Case mapping

  /**
   * String.prototype.toUpperCase, with Unicode's full (multi-character) mappings. Lone surrogates
   * are left alone, as the runtime leaves them.
   */
  public static String toUpperCase(String s) {
    if (s.isEmpty()) return s;
    StringBuilder sb = new StringBuilder(s.length() + 8);
    int i = 0;
    while (i < s.length()) {
      int cp = s.codePointAt(i);
      int[] mapped = CaseTables.UPPER_MULTI.get(cp);
      if (mapped != null) {
        for (int m : mapped) sb.appendCodePoint(m);
        i += Character.charCount(cp);
        continue;
      }
      // Case mappings never turn a single code point into a surrogate pair, so this stays flat.
      int upper = Character.toUpperCase(cp);
      if (Character.charCount(upper) == 1 || Character.charCount(cp) == 2) {
        sb.appendCodePoint(upper);
        i += Character.charCount(cp);
        continue;
      }
      // A mapping that would need a surrogate pair is not one the runtime uses.
      sb.appendCodePoint(upper);
      i += Character.charCount(cp);
    }
    return sb.toString();
  }

  /**
   * String.prototype.toLowerCase, with Unicode's full mappings and the final-sigma rule for Greek
   * capital sigma.
   */
  public static String toLowerCase(String s) {
    if (s.isEmpty()) return s;
    StringBuilder sb = new StringBuilder(s.length() + 8);
    int i = 0;
    int[] codePoints = s.codePoints().toArray();
    int index = 0;
    while (index < codePoints.length) {
      int cp = codePoints[index];
      if (cp == 0x03A3) {
        sb.appendCodePoint(finalSigma(codePoints, index) ? 0x03C2 : 0x03C3);
        index++;
        continue;
      }
      int[] mapped = CaseTables.LOWER_MULTI.get(cp);
      if (mapped != null) {
        for (int m : mapped) sb.appendCodePoint(m);
        index++;
        continue;
      }
      sb.appendCodePoint(Character.toLowerCase(cp));
      index++;
    }
    return sb.toString();
  }

  /**
   * Unicode's Final_Sigma: a capital sigma is final when a cased letter precedes it (with only
   * case-ignorable characters between them) and no cased letter follows it.
   */
  private static boolean finalSigma(int[] codePoints, int index) {
    int i = index - 1;
    while (i >= 0 && isCaseIgnorable(codePoints[i])) i--;
    if (i < 0 || !isCased(codePoints[i])) return false;
    int j = index + 1;
    while (j < codePoints.length && isCaseIgnorable(codePoints[j])) j++;
    return !(j < codePoints.length && isCased(codePoints[j]));
  }

  private static boolean isCaseIgnorable(int cp) {
    int type = Character.getType(cp);
    return type == Character.NON_SPACING_MARK
        || type == Character.ENCLOSING_MARK
        || type == Character.FORMAT
        || type == Character.MODIFIER_LETTER
        || type == Character.MODIFIER_SYMBOL
        || cp == 0x0027
        || cp == 0x002e
        || cp == 0x003a
        || cp == 0x005f
        || cp == 0x2018
        || cp == 0x2019
        || cp == 0x2024
        || cp == 0xfe52
        || cp == 0xff07
        || cp == 0xff0e;
  }

  private static boolean isCased(int cp) {
    return Character.isLowerCase(cp) || Character.isUpperCase(cp)
        || Character.getType(cp) == Character.TITLECASE_LETTER;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Conversions

  /** String(x): the value printed the way the runtime prints it. */
  public static String toStringJs(Object value) {
    if (value == null) return "undefined";
    if (value instanceof String s) return s;
    if (value instanceof Double d) return JsNumber.toString(d);
    if (value instanceof Boolean b) return b ? "true" : "false";
    if (value == JsNull.NULL) return "null";
    if (value instanceof JsSymbol s) return s.toString();
    if (value instanceof JsBigInt b) return b.toString();
    if (value instanceof JsDate d) return d.toStringJs();
    if (value instanceof JsRegExp r) return r.toString();
    if (value instanceof JsError e) return e.errorName() + ": " + e.getMessage();
    if (value instanceof ValidationErrorBase v) return validationErrorString(v);
    if (value instanceof JsFunction f) return f.toString();
    if (value instanceof JsArray a) return arrayString(a);
    if (value instanceof JsObject o) return objectString(o);
    return String.valueOf(value);
  }

  private static String arrayString(JsArray array) {
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < array.size(); i++) {
      if (i > 0) sb.append(',');
      Object element = array.get(i);
      if (element == null || element == JsNull.NULL) continue; // null and undefined join as ''
      sb.append(toStringJs(element));
    }
    return sb.toString();
  }

  private static String objectString(JsObject object) {
    return "[object Object]";
  }

  private static String validationErrorString(ValidationErrorBase error) {
    if (error instanceof JsError e) return e.errorName() + ": " + e.getMessage();
    return "[object Object]";
  }

  /** String.prototype.split with a string separator. */
  public static List<String> split(String s, String separator) {
    List<String> out = new ArrayList<>();
    if (separator.isEmpty()) {
      for (int i = 0; i < s.length(); i++) out.add(String.valueOf(s.charAt(i)));
      return out;
    }
    int start = 0;
    int index;
    while ((index = s.indexOf(separator, start)) >= 0) {
      out.add(s.substring(start, index));
      start = index + separator.length();
    }
    out.add(s.substring(start));
    return out;
  }

  /** Array.prototype.join. */
  public static String join(List<?> items, String separator) {
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < items.size(); i++) {
      if (i > 0) sb.append(separator);
      Object item = items.get(i);
      if (item == null || item == JsNull.NULL) continue;
      sb.append(toStringJs(item));
    }
    return sb.toString();
  }
}
