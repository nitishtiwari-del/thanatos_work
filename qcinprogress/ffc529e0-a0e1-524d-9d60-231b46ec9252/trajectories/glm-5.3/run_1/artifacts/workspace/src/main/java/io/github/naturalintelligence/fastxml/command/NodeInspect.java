// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// The format util.inspect writes for the values the deprecated fxparser command prints:
// objects and arrays in JavaScript property order, strings quoted the way inspect quotes
// them, numbers as JavaScript writes them, and the same line breaking and depth limits.

package io.github.naturalintelligence.fastxml.command;

import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.List;

/**
 * Formats values the way the runtime's inspect does with its default options: a break
 * length of 80, a compact value of 3, a depth of 2 and no colors.
 */
public final class NodeInspect {

  /** The length at which values are broken across lines. */
  private static final int BREAK_LENGTH = 80;

  /** The number of entries that are lined up on one line while compact. */
  private static final int COMPACT = 3;

  /** The depth at which nested objects are shown as [Object] and arrays as [Array]. */
  private static final int DEPTH = 2;

  /** The number of characters a string may have before it is cut off. */
  private static final int MAX_STRING_LENGTH = 10000;

  /** The escapes inspect writes for control characters, quotes and backslashes. */
  private static final String[] META = new String[160];

  static {
    for (int i = 0; i < 32; i++) {
      META[i] = i == 8 ? "\\b" : i == 9 ? "\\t" : i == 10 ? "\\n" : i == 12 ? "\\f"
          : i == 13 ? "\\r" : "\\x" + hex(i);
    }
    for (int i = 32; i < 160; i++) {
      META[i] = "";
    }
    META[39] = "\\'";
    META[92] = "\\\\";
    for (int i = 127; i < 160; i++) {
      META[i] = "\\x" + hex(i);
    }
  }

  private NodeInspect() {
  }

  /** Returns the hexadecimal form of a character code, as inspect writes it. */
  private static String hex(int code) {
    return code < 16 ? "0" + Integer.toHexString(code) : Integer.toHexString(code);
  }

  /** The context inspect keeps while formatting one value. */
  private static final class Context {
    int indentationLevel;
    int currentDepth;
  }

  /** Formats the value as inspect does with its default options. */
  /** Formats one value the way the runtime's inspect does.
   *
   * @param value the value to format
   * @return the formatted value
   */
  public static String inspect(JsValue value) {
    Context context = new Context();
    return formatValue(context, value, 0);
  }

  /** Formats one value at the given recursion depth, as the runtime's inspect does. */
  private static String formatValue(Context context, JsValue value, int recurseTimes) {
    if (value.isString()) {
      return formatString(context, value.asString());
    }
    if (value.isNumber()) {
      return JsNumbers.numberToString(value.asNumber());
    }
    if (value.isBoolean()) {
      return value.asBoolean() ? "true" : "false";
    }
    if (value.isUndefined()) {
      return "undefined";
    }
    if (value.isNull()) {
      return "null";
    }
    boolean isArray = value.isArray();
    if (recurseTimes > DEPTH) {
      return isArray ? "[Array]" : "[Object]";
    }
    List<String> keys = new ArrayList<>();
    if (isArray) {
      for (int i = 0; i < value.asArray().size(); i++) {
        keys.add(Integer.toString(i));
      }
    } else if (value.isObject()) {
      keys.addAll(value.asObject().keys());
    }
    if (keys.isEmpty()) {
      return isArray ? "[]" : "{}";
    }
    int nextRecurseTimes = recurseTimes + 1;
    context.currentDepth = nextRecurseTimes;
    List<String> output = new ArrayList<>(keys.size());
    for (String key : keys) {
      output.add(formatProperty(context, value, key, nextRecurseTimes));
    }
    return reduceToSingleString(context, output, "", isArray ? "[" : "{",
        isArray ? "]" : "}", nextRecurseTimes);
  }

  /** Formats one property of a value, with its name, its separator and its value. */
  private static String formatProperty(Context context, JsValue value, String key,
      int recurseTimes) {
    context.indentationLevel += 2;
    String rendered = formatValue(context, value.get(key), recurseTimes);
    context.indentationLevel -= 2;
    String name = isIdentifier(key) ? key : strEscape(key);
    if ("__proto__".equals(key)) {
      name = "['__proto__']";
    }
    return name + ": " + rendered;
  }

  /** Returns true when the key is written without quotes, as inspect writes names. */
  private static boolean isIdentifier(String key) {
    if (key.isEmpty()) {
      return false;
    }
    char first = key.charAt(0);
    if (!(first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z' || first == '_')) {
      return false;
    }
    for (int i = 1; i < key.length(); i++) {
      char unit = key.charAt(i);
      if (!(unit >= 'a' && unit <= 'z' || unit >= 'A' && unit <= 'Z' || unit == '_'
          || unit >= '0' && unit <= '9')) {
        return false;
      }
    }
    return true;
  }

  /** Joins the entries of a value on one line, or on one line each when they do not fit. */
  private static String reduceToSingleString(Context context, List<String> output,
      String base, String open, String close, int recurseTimes) {
    int entries = output.size();
    boolean belowBreakLength = context.currentDepth - recurseTimes < COMPACT
        && isBelowBreakLength(context, output, entries + context.indentationLevel
            + open.length() + base.length() + 10, base);
    if (belowBreakLength) {
      String joined = String.join(", ", output);
      if (!joined.contains("\n")) {
        return open + " " + joined + " " + close;
      }
    }
    String indentation = "\n" + " ".repeat(context.indentationLevel);
    return open + indentation + "  " + String.join("," + indentation + "  ", output)
        + indentation + close;
  }

  /** Returns true when the entries lined up on one line stay below the break length. */
  private static boolean isBelowBreakLength(Context context, List<String> output,
      int start, String base) {
    int totalLength = output.size() + start;
    if (totalLength + output.size() > BREAK_LENGTH) {
      return false;
    }
    for (String entry : output) {
      totalLength += entry.length();
      if (totalLength > BREAK_LENGTH) {
        return false;
      }
    }
    return base.isEmpty() || !base.contains("\n");
  }

  /** Formats a string, cut off when it is too long, and split at its line breaks. */
  private static String formatString(Context context, String value) {
    String text = value;
    String trailer = "";
    if (text.length() > MAX_STRING_LENGTH) {
      int remaining = text.length() - MAX_STRING_LENGTH;
      text = text.substring(0, MAX_STRING_LENGTH);
      trailer = "... " + remaining + " more character" + (remaining > 1 ? "s" : "");
    }
    if (text.length() > 16 && text.length() > BREAK_LENGTH - context.indentationLevel - 4) {
      List<String> pieces = new ArrayList<>();
      int from = 0;
      while (from < text.length()) {
        int breakAt = text.indexOf('\n', from);
        int end = breakAt < 0 ? text.length() : breakAt + 1;
        pieces.add(text.substring(from, end));
        from = end;
      }
      if (!pieces.isEmpty() && pieces.get(pieces.size() - 1).endsWith("\n")) {
        pieces.add("");
      }
      StringBuilder result = new StringBuilder();
      for (int i = 0; i < pieces.size(); i++) {
        if (i > 0) {
          result.append(" +\n").append(" ".repeat(context.indentationLevel + 2));
        }
        result.append(strEscape(pieces.get(i)));
      }
      return result + trailer;
    }
    return strEscape(text) + trailer;
  }

  /** Quotes and escapes a string the way inspect does. */
  private static String strEscape(String text) {
    char quote = '\'';
    if (text.indexOf('\'') >= 0) {
      if (text.indexOf('"') < 0) {
        quote = '"';
      } else if (text.indexOf('`') < 0 && text.indexOf("${") < 0) {
        quote = '`';
      }
    }
    String result = escapeBody(text, quote);
    return quote + result + quote;
  }

  /** Escapes the characters the runtime escapes inside a string. */
  private static String escapeBody(String text, char quote) {
    if (text.length() < 5000 && !needsEscape(text, quote)) {
      return text;
    }
    StringBuilder result = new StringBuilder();
    for (int i = 0; i < text.length(); i++) {
      char unit = text.charAt(i);
      if (unit == quote || unit == '\\' || unit < 32 || unit > 126 && unit < 160) {
        result.append(unit < META.length && !META[unit].isEmpty() ? META[unit]
            : "\\u" + Integer.toHexString(unit));
      } else if (unit >= 0xd800 && unit <= 0xdfff) {
        if (unit <= 0xdbff && i + 1 < text.length()
            && text.charAt(i + 1) >= 0xdc00 && text.charAt(i + 1) <= 0xdfff) {
          result.append(unit);
          result.append(text.charAt(i + 1));
          i++;
        } else {
          result.append("\\u").append(Integer.toHexString(unit));
        }
      } else {
        result.append(unit);
      }
    }
    return result.toString();
  }

  /** Returns true when one of the characters inspect escapes appears in the text. */
  private static boolean needsEscape(String text, char quote) {
    for (int i = 0; i < text.length(); i++) {
      char unit = text.charAt(i);
      if (unit == quote || unit == '\\' || unit < 32 || unit >= 127 && unit < 160) {
        return true;
      }
      if (unit >= 0xd800 && unit <= 0xdbff) {
        if (i + 1 >= text.length() || text.charAt(i + 1) < 0xdc00
            || text.charAt(i + 1) > 0xdfff) {
          return true;
        }
      } else if (unit >= 0xdc00 && unit <= 0xdfff) {
        if (i == 0 || text.charAt(i - 1) < 0xd800 || text.charAt(i - 1) > 0xdbff) {
          return true;
        }
      }
    }
    return false;
  }
}
