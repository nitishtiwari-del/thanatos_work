/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.ArrayList;
import java.util.List;

/**
 * {@code util.format} and the part of {@code util.inspect} it needs.
 *
 * <p>The deprecated {@code fxparser} command prints its output with {@code console.log}, which
 * writes a string as it is and inspects anything else: the entries of an object go on one line
 * while they fit in the break length of 80 columns and on separate lines when they do not.</p>
 */
public final class JSInspect {

  private static final int BREAK_LENGTH = 80;
  private static final int MAX_DEPTH = 2;

  private JSInspect() {
  }

  /**
   * Formats one value, as {@code util.format} does with a single argument.
   *
   * @param value the value
   * @return a string as it is, any other value inspected
   */
  public static String format(Object value) {
    return value instanceof String text ? text : inspect(value, 0, 0);
  }

  /**
   * Inspects a value, as {@code util.inspect} does with the default options.
   *
   * @param value the value
   * @param depth how deep the value sits
   * @param indentation how far the enclosing object is indented
   * @return the inspected form
   */
  private static String inspect(Object value, int depth, int indentation) {
    if (value == null) {
      return "undefined";
    }
    if (value == JSNull.NULL) {
      return "null";
    }
    if (value instanceof Boolean flag) {
      return flag ? "true" : "false";
    }
    if (value instanceof Double number) {
      return number == 0 && Double.doubleToRawLongBits(number) != 0 ? "-0"
          : JSNumber.toString(number);
    }
    if (value instanceof String text) {
      return quote(text);
    }
    if (value instanceof JSFunction) {
      return "[Function (anonymous)]";
    }
    if (value instanceof JSArray array) {
      if (depth > MAX_DEPTH) {
        return "[Array]";
      }
      List<String> parts = new ArrayList<>(array.length());
      for (int i = 0; i < array.length(); i++) {
        parts.add(inspect(array.get(i), depth + 1, indentation + 2));
      }
      return join(parts, "[", "]", indentation);
    }
    if (value instanceof JSObject object) {
      if (depth > MAX_DEPTH) {
        return "[Object]";
      }
      List<String> parts = new ArrayList<>(object.size());
      for (String key : object.keys()) {
        parts.add(propertyName(key) + ": " + inspect(object.get(key), depth + 1, indentation + 2));
      }
      return join(parts, "{", "}", indentation);
    }
    return JS.toStr(value);
  }

  /**
   * Joins the entries of an object or array on one line while they fit.
   *
   * @param parts the formatted entries
   * @param open the opening brace
   * @param close the closing brace
   * @param indentation how far the enclosing object is indented
   * @return the joined form
   */
  private static String join(List<String> parts, String open, String close, int indentation) {
    if (parts.isEmpty()) {
      return open + close;
    }
    if (fitsOnOneLine(parts, indentation, open.length())) {
      String line = String.join(", ", parts);
      if (line.indexOf('\n') < 0) {
        return open + " " + line + " " + close;
      }
    }
    String indent = "\n" + " ".repeat(indentation);
    return open + indent + "  " + String.join("," + indent + "  ", parts) + indent + close;
  }

  private static boolean fitsOnOneLine(List<String> parts, int indentation, int braceLength) {
    int total = 2 * parts.size() + indentation + braceLength + 10;
    if (total + parts.size() > BREAK_LENGTH) {
      return false;
    }
    for (String part : parts) {
      total += part.length();
      if (total > BREAK_LENGTH) {
        return false;
      }
    }
    return true;
  }

  /**
   * Writes a property name, bare when it is an identifier and quoted when it is not.
   *
   * @param key the property name
   * @return the name as the inspected form shows it
   */
  private static String propertyName(String key) {
    boolean identifier = !key.isEmpty();
    for (int i = 0; i < key.length() && identifier; i++) {
      char c = key.charAt(i);
      boolean letter = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_';
      if (!letter && !(i > 0 && c >= '0' && c <= '9')) {
        identifier = false;
      }
    }
    return identifier ? key : quote(key);
  }

  /**
   * Quotes a string, as {@code util.inspect} does: single quotes unless the string holds one.
   *
   * @param text the string
   * @return the quoted text
   */
  private static String quote(String text) {
    char quote = '\'';
    if (text.indexOf('\'') >= 0) {
      if (text.indexOf('"') < 0) {
        quote = '"';
      } else if (text.indexOf('`') < 0 && !text.contains("${")) {
        quote = '`';
      }
    }
    StringBuilder result = new StringBuilder(text.length() + 2);
    result.append(quote);
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      if (c == quote || c == '\\') {
        result.append('\\').append(c);
      } else if (c < 0x20 || c == 0x7f) {
        result.append(escape(c));
      } else if (Character.isHighSurrogate(c)) {
        if (i + 1 < text.length() && Character.isLowSurrogate(text.charAt(i + 1))) {
          result.append(c).append(text.charAt(i + 1));
          i++;
        } else {
          result.append(codeUnitEscape(c));
        }
      } else if (Character.isLowSurrogate(c)) {
        result.append(codeUnitEscape(c));
      } else {
        result.append(c);
      }
    }
    result.append(quote);
    return result.toString();
  }

  private static String escape(char c) {
    switch (c) {
      case '\b':
        return "\\b";
      case '\t':
        return "\\t";
      case '\n':
        return "\\n";
      case '\f':
        return "\\f";
      case '\r':
        return "\\r";
      default:
        String hex = Integer.toHexString(c).toUpperCase(java.util.Locale.ROOT);
        return "\\x" + (hex.length() < 2 ? "0" + hex : hex);
    }
  }

  private static String codeUnitEscape(char c) {
    String hex = Integer.toHexString(c);
    return "\\u" + "0".repeat(4 - hex.length()) + hex;
  }
}
