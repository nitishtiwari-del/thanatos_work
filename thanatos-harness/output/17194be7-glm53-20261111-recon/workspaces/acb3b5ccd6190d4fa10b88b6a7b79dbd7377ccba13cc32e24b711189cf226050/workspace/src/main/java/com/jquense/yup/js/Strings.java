// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * JavaScript string semantics over UTF-16 code units: case mapping, trimming, splitting and the conversions
 * between strings and numbers.
 */
public final class Strings {
  private Strings() {}

  /**
   * Case mappings absent from the JDK's Unicode tables because they were added in later Unicode versions, or
   * mapped differently there: every code point whose simple upper or lower mapping Node.js has and the JDK's
   * tables do not.
   */
  private static final int[][] EXTRA_UPPER = {
      {0x019b, 0xa7dc}, {0x0264, 0xa7cb}, {0x1c8a, 0x1c89},
      {0xa7cd, 0xa7cc}, {0xa7db, 0xa7da},
      {0x10d70, 0x10d50}, {0x10d71, 0x10d51}, {0x10d72, 0x10d52}, {0x10d73, 0x10d53},
      {0x10d74, 0x10d54}, {0x10d75, 0x10d55}, {0x10d76, 0x10d56}, {0x10d77, 0x10d57},
      {0x10d78, 0x10d58}, {0x10d79, 0x10d59}, {0x10d7a, 0x10d5a}, {0x10d7b, 0x10d5b},
      {0x10d7c, 0x10d5c}, {0x10d7d, 0x10d5d}, {0x10d7e, 0x10d5e}, {0x10d7f, 0x10d5f},
      {0x10d80, 0x10d60}, {0x10d81, 0x10d61}, {0x10d82, 0x10d62}, {0x10d83, 0x10d63},
      {0x10d84, 0x10d64}, {0x10d85, 0x10d65},
  };
  private static final int[][] EXTRA_LOWER = {
      {0xa7cb, 0x0264}, {0xa7cc, 0xa7cd}, {0xa7da, 0xa7db}, {0xa7dc, 0x019b}, {0x1c89, 0x1c8a},
      {0x10d50, 0x10d70}, {0x10d51, 0x10d71}, {0x10d52, 0x10d72}, {0x10d53, 0x10d73},
      {0x10d54, 0x10d74}, {0x10d55, 0x10d75}, {0x10d56, 0x10d76}, {0x10d57, 0x10d77},
      {0x10d58, 0x10d78}, {0x10d59, 0x10d79}, {0x10d5a, 0x10d7a}, {0x10d5b, 0x10d7b},
      {0x10d5c, 0x10d7c}, {0x10d5d, 0x10d7d}, {0x10d5e, 0x10d7e}, {0x10d5f, 0x10d7f},
      {0x10d60, 0x10d80}, {0x10d61, 0x10d81}, {0x10d62, 0x10d82}, {0x10d63, 0x10d83},
      {0x10d64, 0x10d84}, {0x10d65, 0x10d85},
  };

  /**
   * String.prototype.toUpperCase of any value: the runtime's TypeError when the value is not a string, which
   * the original's transforms surface when a schema's cast reaches them with an unchecked value.
   */
  public static Object toUpperCaseMember(Object value) {
    if (!(value instanceof String s)) {
      throw JsThrow.notAFunction("value.toUpperCase");
    }
    return toUpperCase(s);
  }

  /**
   * String.prototype.toLowerCase of any value: the runtime's TypeError when the value is not a string.
   */
  public static Object toLowerCaseMember(Object value) {
    if (!(value instanceof String s)) {
      throw JsThrow.notAFunction("value.toLowerCase");
    }
    return toLowerCase(s);
  }

  /** String.prototype.toUpperCase, one code point at a time. */
  public static String toUpperCase(String s) {
    if (s.isEmpty()) {
      return s;
    }
    StringBuilder out = null;
    int i = 0;
    int n = s.length();
    while (i < n) {
      int cp = s.codePointAt(i);
      int step = Character.charCount(cp);
      String mapped = mapCase(cp, true);
      if (mapped == null) {
        if (out != null) {
          out.append(s, i, i + step);
        }
      } else {
        if (out == null) {
          out = new StringBuilder(n + 8);
          out.append(s, 0, i);
        }
        out.append(mapped);
      }
      i += step;
    }
    return out == null ? s : out.toString();
  }

  /** String.prototype.toLowerCase, one code point at a time. */
  public static String toLowerCase(String s) {
    if (s.isEmpty()) {
      return s;
    }
    StringBuilder out = null;
    int i = 0;
    int n = s.length();
    while (i < n) {
      int cp = s.codePointAt(i);
      int step = Character.charCount(cp);
      String mapped = mapCase(cp, false);
      if (mapped == null) {
        if (out != null) {
          out.append(s, i, i + step);
        }
      } else {
        if (out == null) {
          out = new StringBuilder(n + 8);
          out.append(s, 0, i);
        }
        out.append(mapped);
      }
      i += step;
    }
    return out == null ? s : out.toString();
  }

  private static String mapCase(int cp, boolean upper) {
    int[][] table = upper ? EXTRA_UPPER : EXTRA_LOWER;
    for (int[] pair : table) {
      if (pair[0] == cp) {
        return new String(Character.toChars(pair[1]));
      }
    }
    String s = new String(Character.toChars(cp));
    String mapped = upper ? s.toUpperCase(Locale.ROOT) : s.toLowerCase(Locale.ROOT);
    return mapped.equals(s) ? null : mapped;
  }

  /** The first letter in upper case, as the object tags use them. */
  public static String upperFirst(String s) {
    if (s.isEmpty()) {
      return s;
    }
    return toUpperCase(s.substring(0, 1)) + s.substring(1);
  }

  /** True when the code unit is in the JavaScript String.prototype.trim set. */
  public static boolean isTrimWhitespace(int unit) {
    if (unit >= 0x2000 && unit <= 0x200a) {
      return true;
    }
    switch (unit) {
      case 0x09:
      case 0x0a:
      case 0x0b:
      case 0x0c:
      case 0x0d:
      case 0x20:
      case 0xa0:
      case 0x1680:
      case 0x2028:
      case 0x2029:
      case 0x202f:
      case 0x205f:
      case 0x3000:
      case 0xfeff:
        return true;
      default:
        return false;
    }
  }

  /** String.prototype.trim of any value: the runtime's TypeError when the value is not a string. */
  public static Object trimMember(Object value) {
    if (!(value instanceof String s)) {
      throw JsThrow.notAFunction("val.trim");
    }
    return trim(s);
  }

  /** String.prototype.trim. */
  public static String trim(String s) {
    int start = 0;
    int end = s.length();
    while (start < end && isTrimWhitespace(s.charAt(start))) {
      start++;
    }
    while (end > start && isTrimWhitespace(s.charAt(end - 1))) {
      end--;
    }
    return start == 0 && end == s.length() ? s : s.substring(start, end);
  }

  /** String.prototype.split with a string separator and no limit. */
  public static List<String> split(String s, String separator) {
    List<String> parts = new ArrayList<>();
    if (separator.isEmpty()) {
      for (int i = 0; i < s.length(); i++) {
        parts.add(String.valueOf(s.charAt(i)));
      }
      return parts;
    }
    int from = 0;
    int idx;
    while ((idx = s.indexOf(separator, from)) >= 0) {
      parts.add(s.substring(from, idx));
      from = idx + separator.length();
    }
    parts.add(s.substring(from));
    return parts;
  }

  /** String.prototype.includes. */
  public static boolean includes(String s, String needle) {
    return s.contains(needle);
  }

  /** String.prototype.startsWith / endsWith. */
  public static boolean startsWith(String s, String prefix) {
    return s.startsWith(prefix);
  }

  public static boolean endsWith(String s, String suffix) {
    return s.endsWith(suffix);
  }

  /** String.prototype.indexOf. */
  public static int indexOf(String s, String needle) {
    return s.indexOf(needle);
  }

  /** String.prototype.charAt over code units. */
  public static String charAt(String s, int index) {
    return index >= 0 && index < s.length() ? String.valueOf(s.charAt(index)) : "";
  }

  /** String.prototype.repeat. */
  public static String repeat(String s, double count) {
    int n = (int) Math.floor(count);
    if (n <= 0 || s.isEmpty()) {
      return "";
    }
    if (n == 1) {
      return s;
    }
    StringBuilder sb = new StringBuilder(s.length() * n);
    for (int i = 0; i < n; i++) {
      sb.append(s);
    }
    return sb.toString();
  }

  /**
   * String.prototype.padStart/padEnd, with the target length read from a JavaScript number.
   */
  public static String pad(String s, String padChar, double targetLength, boolean start) {
    int target = (int) targetLength;
    if (target <= s.length()) {
      return s;
    }
    if (padChar.isEmpty()) {
      return s;
    }
    int fill = target - s.length();
    StringBuilder sb = new StringBuilder(target);
    while (sb.length() < fill) {
      sb.append(padChar);
    }
    sb.setLength(fill);
    return start ? sb + s : s + sb;
  }

  /** ToString of a value for string contexts, with the cases the port needs. */
  public static String jsToString(Object value) {
    if (value == null) {
      return "null";
    }
    if (value == Undefined.VALUE) {
      return "undefined";
    }
    if (value instanceof String s) {
      return s;
    }
    if (value instanceof Double d) {
      return Num.toString(d);
    }
    if (value instanceof Boolean b) {
      return b ? "true" : "false";
    }
    if (value instanceof JsBigInt big) {
      return big.digits();
    }
    if (value instanceof JsSymbol sym) {
      return sym.toString();
    }
    if (value instanceof JsError err) {
      return err.errorToString();
    }
    if (value instanceof ErrorToString error) {
      return error.errorToString();
    }
    if (value instanceof JsToString custom) {
      return custom.jsToString();
    }
    if (value instanceof JsArray arr) {
      List<Object> present = new ArrayList<>();
      for (int i = 0; i < arr.length(); i++) {
        present.add(arr.slot(i) == JsArray.HOLE ? Undefined.VALUE : arr.slot(i));
      }
      return join(present, ",");
    }
    if (value instanceof JsDate date) {
      return date.toDateString();
    }
    if (value instanceof JsRegExp regexp) {
      return regexp.regExpToString();
    }
    if (value instanceof HasOwnKeys) {
      return "[object Object]";
    }
    return value.toString();
  }

  /** Array.prototype.join over the array's values with undefined/null as empty strings. */
  public static String join(List<Object> values, String separator) {
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < values.size(); i++) {
      if (i > 0) {
        sb.append(separator);
      }
      Object v = values.get(i);
      if (v == null || v == Undefined.VALUE || v == JsArray.HOLE) {
        continue;
      }
      sb.append(jsToString(v));
    }
    return sb.toString();
  }
}
