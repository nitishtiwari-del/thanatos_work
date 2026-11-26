package org.formulajs.js;

import java.util.ArrayList;
import java.util.List;

/** ECMAScript string operations as V8 computes them. */
public final class Str {
  private Str() {}

  /** ECMAScript's whitespace and line terminators, trimmed by StringToNumber and trim. */
  public static boolean isJsWhitespace(char c) {
    if (c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\u000b' || c == '\u000c'
        || c == '\u00a0' || c == '\ufeff') {
      return true;
    }
    return (c >= '\u2000' && c <= '\u200a') || c == '\u2028' || c == '\u2029' || c == '\u1680'
        || c == '\u205f' || c == '\u3000';
  }

  /** Trims the ECMAScript whitespace (used by StringToNumber, parseInt, parseFloat). */
  public static String trimString(String s) {
    int start = 0;
    int end = s.length();
    while (start < end && isJsWhitespace(s.charAt(start))) {
      start++;
    }
    while (end > start && isJsWhitespace(s.charAt(end - 1))) {
      end--;
    }
    return s.substring(start, end);
  }

  /** String.prototype.trim (Unicode WhiteSpace plus LineTerminator, plus \\ufeff). */
  public static String trim(String s) {
    return trimString(s);
  }

  /** String.prototype.localeCompare, as Node.js compares with its default locale. */
  public static double localeCompare(String a, String b) {
    return COLLATOR.compare(a, b);
  }

  private static final java.text.Collator COLLATOR = makeCollator();

  private static java.text.Collator makeCollator() {
    java.text.Collator collator = java.text.Collator.getInstance(java.util.Locale.ROOT);
    collator.setStrength(java.text.Collator.TERTIARY);
    return collator;
  }

  /** String.prototype.charCodeAt, of the character at the index, or 0 when there is none. */
  public static char charCodeAt(String s, int i) {
    return i < 0 || i >= s.length() ? (char) 0 : s.charAt(i);
  }

  /** String.prototype.indexOf. */
  public static int indexOf(String s, String needle, double fromIndex) {
    int from = fromIndex < 0 || Double.isNaN(fromIndex) ? 0
        : (int) Js.min(Js.toIntegerOrInfinity(fromIndex), s.length());
    if (fromIndex == 0 && Double.compare(fromIndex, -0.0) == 0) {
      from = 0;
    }
    if (from > s.length()) {
      return -1;
    }
    if (needle.isEmpty()) {
      return from;
    }
    return s.indexOf(needle, from);
  }

  /** String.prototype.lastIndexOf. */
  public static int lastIndexOf(String s, String needle, double position) {
    if (Double.isNaN(position)) {
      return s.lastIndexOf(needle);
    }
    int pos = (int) Js.min(Js.toIntegerOrInfinity(position), s.length());
    if (pos < 0) {
      pos = 0;
    }
    if (needle.isEmpty()) {
      return pos;
    }
    // Search for the last occurrence that starts at or before pos.
    int idx = s.lastIndexOf(needle, pos);
    while (idx > 0 && idx + needle.length() > pos + 1) {
      idx = s.lastIndexOf(needle, idx - 1);
      if (idx < 0) {
        return -1;
      }
    }
    return idx < 0 ? -1 : idx;
  }

  /** String.prototype.slice. */
  public static String slice(String s, double start, double end) {
    int len = s.length();
    int from = relativeIndex(start, len);
    int to = Js.isNone(end) ? len : relativeIndex(end, len);
    if (from >= to) {
      return "";
    }
    return s.substring(from, to);
  }

  /** String.prototype.substring. */
  public static String substring(String s, double start, double end) {
    int len = s.length();
    int from = clampIndex(start, len);
    int to = Js.isNone(end) ? len : clampIndex(end, len);
    if (from > to) {
      int t = from;
      from = to;
      to = t;
    }
    return s.substring(from, to);
  }

  /** String.prototype.substr. */
  public static String substr(String s, double start, double length) {
    int len = s.length();
    int from = relativeIndex(start, len);
    if (from < 0) {
      from = Math.max(len + from, 0);
    }
    int count = Js.isNone(length) ? len - from : (int) Js.toIntegerOrInfinity(length);
    if (from >= len || count <= 0) {
      return "";
    }
    return s.substring(from, Math.min(from + count, len));
  }

  private static int relativeIndex(double d, int len) {
    if (Double.isNaN(d)) {
      return 0;
    }
    long i = (long) Js.toIntegerOrInfinity(d);
    if (i < 0) {
      i = Math.max(len + i, 0);
    }
    return (int) Math.min(i, len);
  }

  private static int clampIndex(double d, int len) {
    if (Double.isNaN(d)) {
      return 0;
    }
    long i = (long) Js.toIntegerOrInfinity(d);
    return (int) Math.min(Math.max(i, 0), len);
  }

  /** Array.prototype.indexOf / String.prototype.repeat helper. */
  public static String repeat(String s, double count) {
    long n = (long) Js.toIntegerOrInfinity(count);
    if (n < 0 || Double.isInfinite(count)) {
      throw new JsException("RangeError", "Invalid count value");
    }
    if (n == 0 || s.isEmpty()) {
      return "";
    }
    if ((long) s.length() * n > Integer.MAX_VALUE - 8) {
      throw new JsException("RangeError", "Invalid string length");
    }
    StringBuilder out = new StringBuilder((int) (s.length() * n));
    for (long i = 0; i < n; i++) {
      out.append(s);
    }
    return out.toString();
  }

  /** String.prototype.split with a plain string separator. */
  public static List<String> split(String s, String sep) {
    List<String> out = new ArrayList<>();
    if (sep.isEmpty()) {
      for (int i = 0; i < s.length(); i++) {
        out.add(String.valueOf(s.charAt(i)));
      }
      return out;
    }
    int start = 0;
    int idx;
    while ((idx = s.indexOf(sep, start)) >= 0) {
      out.add(s.substring(start, idx));
      start = idx + sep.length();
    }
    out.add(s.substring(start));
    return out;
  }

  /** String.prototype.replace (all occurrences, plain text). */
  public static String replaceAll(String s, String find, String replacement) {
    if (find.isEmpty()) {
      StringBuilder out = new StringBuilder();
      out.append(replacement);
      for (int i = 0; i < s.length(); i++) {
        out.append(s.charAt(i)).append(replacement);
      }
      return out.toString();
    }
    StringBuilder out = new StringBuilder();
    int start = 0;
    int idx;
    while ((idx = s.indexOf(find, start)) >= 0) {
      out.append(s, start, idx).append(replacement);
      start = idx + find.length();
    }
    out.append(s, start, s.length());
    return out.toString();
  }

  /** String.prototype.replace (the first occurrence, plain text). */
  public static String replaceFirst(String s, String find, String replacement) {
    int idx = s.indexOf(find);
    if (idx < 0) {
      return s;
    }
    return s.substring(0, idx) + replacement + s.substring(idx + find.length());
  }

  /**
   * String.prototype.toLowerCase as V8 computes it (the Unicode default case conversion, locale
   * independent): ASCII plus the special cases V8's ICU tables give.
   */
  public static String toLowerCase(String s) {
    if (isAscii(s)) {
      StringBuilder out = new StringBuilder(s.length());
      for (int i = 0; i < s.length(); i++) {
        char c = s.charAt(i);
        out.append(c >= 'A' && c <= 'Z' ? (char) (c + 32) : c);
      }
      return out.toString();
    }
    return s.toLowerCase(java.util.Locale.ROOT);
  }

  /** String.prototype.toUpperCase as V8 computes it. */
  public static String toUpperCase(String s) {
    if (isAscii(s)) {
      StringBuilder out = new StringBuilder(s.length());
      for (int i = 0; i < s.length(); i++) {
        char c = s.charAt(i);
        out.append(c >= 'a' && c <= 'z' ? (char) (c - 32) : c);
      }
      return out.toString();
    }
    return s.toUpperCase(java.util.Locale.ROOT);
  }

  private static boolean isAscii(String s) {
    for (int i = 0; i < s.length(); i++) {
      if (s.charAt(i) >= 0x80) {
        return false;
      }
    }
    return true;
  }

  /** fromCharCode. */
  public static String fromCharCode(int... codes) {
    StringBuilder out = new StringBuilder(codes.length);
    for (int code : codes) {
      out.append((char) code);
    }
    return out.toString();
  }

  /** fromCodePoint. */
  public static String fromCodePoint(List<Double> codes) {
    StringBuilder out = new StringBuilder();
    for (double code : codes) {
      if (Double.isNaN(code) || Double.isInfinite(code)) {
        throw new JsException("RangeError", "Invalid code point " + Num.toJsString(code));
      }
      long c = (long) code;
      if (c < 0 || c > 0x10ffff || (c >= 0xd800 && c <= 0xdfff)) {
        throw new JsException("RangeError", "Invalid code point " + Num.toJsString(code));
      }
      if (c < 0x10000) {
        out.append((char) c);
      } else {
        c -= 0x10000;
        out.append((char) (0xd800 + (c >> 10))).append((char) (0xdc00 + (c & 0x3ff)));
      }
    }
    return out.toString();
  }
}
