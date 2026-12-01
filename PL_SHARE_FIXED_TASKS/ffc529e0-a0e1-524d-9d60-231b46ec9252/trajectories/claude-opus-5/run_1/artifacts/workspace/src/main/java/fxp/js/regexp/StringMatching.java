/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import java.util.ArrayList;
import java.util.List;

/**
 * The string methods that take a pattern: {@code replace}, {@code split}, {@code search} and
 * {@code match}, in their regular expression and their literal string forms.
 */
public final class StringMatching {

  private StringMatching() {
  }

  /**
   * Replaces matches of a {@code RegExp} object, as {@code String.prototype.replace} does,
   * reading and writing its {@code lastIndex} when it is global or sticky.
   *
   * @param input the string to search
   * @param regexp the regular expression
   * @param replacement the replacement, with {@code $} substitutions
   * @return the result
   */
  public static String replace(String input, JSRegExp regexp, String replacement) {
    List<MatchResult> matches = new ArrayList<>();
    if (regexp.pattern().global()) {
      regexp.setLastIndex(0);
      while (true) {
        MatchResult match = regexp.exec(input);
        if (match == null) {
          break;
        }
        matches.add(match);
        if (match.end() == match.index()) {
          regexp.setLastIndex(Math.min(match.end() + 1, input.length() + 1));
        }
      }
    } else {
      MatchResult match = regexp.exec(input);
      if (match != null) {
        matches.add(match);
      }
    }
    return apply(input, matches, replacement);
  }

  /**
   * Replaces matches of a {@code RegExp} object with what a function returns for each of them.
   *
   * @param input the string to search
   * @param regexp the regular expression
   * @param replacement the function, called with the match, its groups, its position and the
   *     whole input
   * @return the result
   */
  public static String replace(String input, JSRegExp regexp, fxp.js.JSFunction replacement) {
    List<MatchResult> matches = new ArrayList<>();
    if (regexp.pattern().global()) {
      regexp.setLastIndex(0);
      while (true) {
        MatchResult match = regexp.exec(input);
        if (match == null) {
          break;
        }
        matches.add(match);
        if (match.end() == match.index()) {
          regexp.setLastIndex(Math.min(match.end() + 1, input.length() + 1));
        }
      }
    } else {
      MatchResult match = regexp.exec(input);
      if (match != null) {
        matches.add(match);
      }
    }
    return applyFunction(input, matches, replacement);
  }

  /**
   * Replaces the first occurrence of a literal string with what a function returns for it.
   *
   * @param input the string to search
   * @param search the string to look for
   * @param replacement the function, called with the match, its position and the whole input
   * @return the result
   */
  public static String replaceLiteral(String input, String search,
      fxp.js.JSFunction replacement) {
    int at = input.indexOf(search);
    if (at < 0) {
      return input;
    }
    Object result = replacement.call(search, (double) at, input);
    return input.substring(0, at) + fxp.js.JS.toStr(result)
        + input.substring(at + search.length());
  }

  private static String applyFunction(String input, List<MatchResult> matches,
      fxp.js.JSFunction replacement) {
    if (matches.isEmpty()) {
      return input;
    }
    StringBuilder result = new StringBuilder();
    int copied = 0;
    for (MatchResult match : matches) {
      int start = Math.max(copied, Math.min(match.index(), input.length()));
      result.append(input, copied, start);
      Object[] args = new Object[match.groupCount() + 3];
      args[0] = match.matched();
      for (int i = 1; i <= match.groupCount(); i++) {
        args[i] = match.group(i);
      }
      args[match.groupCount() + 1] = (double) match.index();
      args[match.groupCount() + 2] = input;
      result.append(fxp.js.JS.toStr(replacement.call(args)));
      copied = Math.max(start, Math.min(match.end(), input.length()));
    }
    result.append(input, copied, input.length());
    return result.toString();
  }

  /**
   * Replaces every match of a pattern, as {@code replace} does with a global expression.
   *
   * @param input the string to search
   * @param pattern the pattern
   * @param replacement the replacement, with {@code $} substitutions
   * @return the result
   */
  public static String replaceAll(String input, RegExpPattern pattern, String replacement) {
    List<MatchResult> matches = new ArrayList<>();
    int at = 0;
    while (at <= input.length()) {
      MatchResult match = pattern.firstMatch(input, at);
      if (match == null) {
        break;
      }
      matches.add(match);
      at = match.end() == match.index() ? match.end() + 1 : match.end();
    }
    return apply(input, matches, replacement);
  }

  /**
   * Replaces the first match of a pattern, as {@code replace} does with a non-global expression.
   *
   * @param input the string to search
   * @param pattern the pattern
   * @param replacement the replacement, with {@code $} substitutions
   * @return the result
   */
  public static String replaceFirst(String input, RegExpPattern pattern, String replacement) {
    MatchResult match = pattern.firstMatch(input, 0);
    List<MatchResult> matches = new ArrayList<>();
    if (match != null) {
      matches.add(match);
    }
    return apply(input, matches, replacement);
  }

  /**
   * Replaces the first occurrence of a literal string, as {@code String.prototype.replace} does
   * when its first argument is not a regular expression.
   *
   * @param input the string to search
   * @param search the string to look for
   * @param replacement the replacement, with {@code $} substitutions
   * @return the result
   */
  public static String replaceLiteral(String input, String search, String replacement) {
    int at = input.indexOf(search);
    if (at < 0) {
      return input;
    }
    return input.substring(0, at)
        + substitute(replacement, input, at, search, null)
        + input.substring(at + search.length());
  }

  private static String apply(String input, List<MatchResult> matches, String replacement) {
    if (matches.isEmpty()) {
      return input;
    }
    StringBuilder result = new StringBuilder();
    int copied = 0;
    for (MatchResult match : matches) {
      int start = Math.max(copied, Math.min(match.index(), input.length()));
      result.append(input, copied, start);
      result.append(substitute(replacement, input, match.index(), match.matched(), match));
      copied = Math.max(start, Math.min(match.end(), input.length()));
    }
    result.append(input, copied, input.length());
    return result.toString();
  }

  /**
   * Expands the {@code $} substitutions of a replacement string.
   *
   * @param replacement the replacement text
   * @param input the string being searched
   * @param position where the match starts
   * @param matched the matched text
   * @param match the match, or null for a literal string search
   * @return the expanded replacement
   */
  private static String substitute(String replacement, String input, int position, String matched,
      MatchResult match) {
    if (replacement.indexOf('$') < 0) {
      return replacement;
    }
    StringBuilder result = new StringBuilder(replacement.length());
    int i = 0;
    while (i < replacement.length()) {
      char c = replacement.charAt(i);
      if (c != '$' || i + 1 >= replacement.length()) {
        result.append(c);
        i++;
        continue;
      }
      char next = replacement.charAt(i + 1);
      if (next == '$') {
        result.append('$');
        i += 2;
        continue;
      }
      if (next == '&') {
        result.append(matched);
        i += 2;
        continue;
      }
      if (next == '`') {
        result.append(input, 0, Math.min(position, input.length()));
        i += 2;
        continue;
      }
      if (next == '\'') {
        result.append(input, Math.min(position + matched.length(), input.length()),
            input.length());
        i += 2;
        continue;
      }
      if (next == '<' && match != null && !match.groupNames().isEmpty()) {
        int close = replacement.indexOf('>', i + 2);
        if (close >= 0) {
          Integer number = match.groupNames().get(replacement.substring(i + 2, close));
          if (number != null) {
            String group = match.group(number);
            if (group != null) {
              result.append(group);
            }
          }
          i = close + 1;
          continue;
        }
      }
      int count = match == null ? 0 : match.groupCount();
      int number = -1;
      int digits = 0;
      if (next >= '0' && next <= '9') {
        int two = i + 2 < replacement.length() && replacement.charAt(i + 2) >= '0'
            && replacement.charAt(i + 2) <= '9'
            ? (next - '0') * 10 + (replacement.charAt(i + 2) - '0') : -1;
        if (two >= 1 && two <= count) {
          number = two;
          digits = 2;
        } else if (next - '0' >= 1 && next - '0' <= count) {
          number = next - '0';
          digits = 1;
        }
      }
      if (number < 0) {
        result.append(c);
        i++;
        continue;
      }
      String group = match.group(number);
      if (group != null) {
        result.append(group);
      }
      i += 1 + digits;
    }
    return result.toString();
  }

  /**
   * The index of the first match, as {@code String.prototype.search} does.
   *
   * @param input the string to search
   * @param pattern the pattern
   * @return the index, or -1 when there is no match
   */
  public static int search(String input, RegExpPattern pattern) {
    MatchResult match = pattern.firstMatch(input, 0);
    return match == null ? -1 : match.index();
  }

  /**
   * Splits a string on a pattern, as {@code String.prototype.split} does.
   *
   * @param input the string to split
   * @param pattern the separator
   * @return the parts, with the capturing groups of each separator in between
   */
  public static List<String> split(String input, RegExpPattern pattern) {
    List<String> parts = new ArrayList<>();
    if (input.isEmpty()) {
      if (pattern.matchAt(input, 0) == null) {
        parts.add(input);
      }
      return parts;
    }
    int last = 0;
    int at = 0;
    while (at < input.length()) {
      MatchResult match = pattern.matchAt(input, at);
      if (match == null || match.end() == last) {
        at++;
        continue;
      }
      parts.add(input.substring(last, at));
      for (int i = 1; i <= match.groupCount(); i++) {
        parts.add(match.group(i));
      }
      last = match.end();
      at = last;
    }
    parts.add(input.substring(last));
    return parts;
  }
}
