/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * String operations with JavaScript's semantics.
 *
 * <p>A JavaScript string is a sequence of UTF-16 code units, which a Java string already is, so
 * only the methods whose behaviour differs from Java's need their own implementation: the
 * whitespace set of {@code trim}, the clamping rules of {@code substring} and {@code slice} and
 * the index arithmetic of {@code substr}.</p>
 */
public final class JSString {

  private JSString() {
  }

  /**
   * Tells whether a code unit is whitespace or a line terminator for {@code trim} and {@code \s}.
   *
   * @param c the code unit
   * @return true when JavaScript treats it as whitespace
   */
  public static boolean isWhitespace(char c) {
    switch (c) {
      case '\t':
      case '\n':
      case 0x0b:
      case '\f':
      case '\r':
      case ' ':
      case 0x00a0:
      case 0x1680:
      case 0x2028:
      case 0x2029:
      case 0x202f:
      case 0x205f:
      case 0x3000:
      case 0xfeff:
        return true;
      default:
        return c >= 0x2000 && c <= 0x200a;
    }
  }

  /**
   * Removes whitespace from both ends, as {@code String.prototype.trim} does.
   *
   * @param text the string
   * @return the trimmed string
   */
  public static String trim(String text) {
    int start = 0;
    int end = text.length();
    while (start < end && isWhitespace(text.charAt(start))) {
      start++;
    }
    while (end > start && isWhitespace(text.charAt(end - 1))) {
      end--;
    }
    return start == 0 && end == text.length() ? text : text.substring(start, end);
  }

  /**
   * Removes whitespace from the start, as {@code String.prototype.trimStart} does.
   *
   * @param text the string
   * @return the trimmed string
   */
  public static String trimStart(String text) {
    int start = 0;
    while (start < text.length() && isWhitespace(text.charAt(start))) {
      start++;
    }
    return start == 0 ? text : text.substring(start);
  }

  /**
   * Reads one code unit, as {@code string[index]} does.
   *
   * @param text the string
   * @param index the index
   * @return a one code unit string, or {@code null} when the index is out of range
   */
  public static String charAt(String text, int index) {
    return index >= 0 && index < text.length() ? text.substring(index, index + 1) : null;
  }

  /**
   * Reads one code unit's value, as {@code charCodeAt} does.
   *
   * @param text the string
   * @param index the index
   * @return the code unit, or -1 for the {@code NaN} of an index out of range
   */
  public static int charCodeAt(String text, int index) {
    return index >= 0 && index < text.length() ? text.charAt(index) : -1;
  }

  /**
   * Tells whether the code unit at an index is the given character.
   *
   * @param text the string
   * @param index the index
   * @param c the character to compare with
   * @return true when the index is in range and holds that character
   */
  public static boolean charIs(String text, int index, char c) {
    return index >= 0 && index < text.length() && text.charAt(index) == c;
  }

  /**
   * Extracts a range, as {@code String.prototype.substring} does.
   *
   * @param text the string
   * @param startIndex the first index, clamped into range
   * @param endIndex the index after the last, clamped into range
   * @return the substring, with the bounds swapped when they are reversed
   */
  public static String substring(String text, int startIndex, int endIndex) {
    int length = text.length();
    int start = Math.max(0, Math.min(length, startIndex));
    int end = Math.max(0, Math.min(length, endIndex));
    return start <= end ? text.substring(start, end) : text.substring(end, start);
  }

  /**
   * Extracts the rest of a string, as {@code String.prototype.substring} does.
   *
   * @param text the string
   * @param startIndex the first index, clamped into range
   * @return the substring
   */
  public static String substring(String text, int startIndex) {
    return substring(text, startIndex, text.length());
  }

  /**
   * Extracts a range, as {@code String.prototype.slice} does.
   *
   * @param text the string
   * @param startIndex the first index, negative counting from the end
   * @param endIndex the index after the last, negative counting from the end
   * @return the substring, empty when the range is reversed
   */
  public static String slice(String text, int startIndex, int endIndex) {
    int length = text.length();
    int start = startIndex < 0 ? Math.max(length + startIndex, 0) : Math.min(startIndex, length);
    int end = endIndex < 0 ? Math.max(length + endIndex, 0) : Math.min(endIndex, length);
    return start < end ? text.substring(start, end) : "";
  }

  /**
   * Extracts a range by length, as the legacy {@code String.prototype.substr} does.
   *
   * @param text the string
   * @param startIndex the first index, negative counting from the end
   * @param count how many code units to take
   * @return the substring
   */
  public static String substr(String text, int startIndex, int count) {
    int length = text.length();
    int start = startIndex < 0 ? Math.max(length + startIndex, 0) : Math.min(startIndex, length);
    int end = count <= 0 ? start : Math.min(start + count, length);
    return text.substring(start, end);
  }

  /**
   * Extracts the rest of a string, as the legacy {@code String.prototype.substr} does.
   *
   * @param text the string
   * @param startIndex the first index, negative counting from the end
   * @return the substring
   */
  public static String substr(String text, int startIndex) {
    return substr(text, startIndex, text.length());
  }

  /**
   * Lowercases a string, as {@code toLowerCase} does.
   *
   * @param text the string
   * @return the lowercased string
   */
  public static String toLowerCase(String text) {
    return text.toLowerCase(Locale.ROOT);
  }

  /**
   * Uppercases a string, as {@code toUpperCase} does.
   *
   * @param text the string
   * @return the uppercased string
   */
  public static String toUpperCase(String text) {
    return text.toUpperCase(Locale.ROOT);
  }

  /**
   * Splits a string on a separator, as {@code String.prototype.split} does.
   *
   * @param text the string
   * @param separator the separator, never empty
   * @return the parts
   */
  public static List<String> split(String text, String separator) {
    List<String> parts = new ArrayList<>();
    int from = 0;
    while (true) {
      int at = text.indexOf(separator, from);
      if (at < 0) {
        parts.add(text.substring(from));
        return parts;
      }
      parts.add(text.substring(from, at));
      from = at + separator.length();
    }
  }
}
