/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import org.yup.js.regex.Matcher;
import org.yup.js.regex.Node;
import org.yup.js.regex.Parser;

/** A JavaScript {@code RegExp}. */
public final class JSRegExp implements JSMembers, JS.Stringly {
  private static final String FLAG_ORDER = "dgimsuvy";

  private final String pattern;
  private final String source;
  private final String flags;
  private final Node root;
  private final int captureCount;
  private double lastIndex;

  private JSRegExp(String pattern, String flags, Parser.Parsed parsed) {
    this.pattern = pattern;
    this.flags = flags;
    this.source = escapeSource(pattern);
    this.root = parsed.root;
    this.captureCount = parsed.captureCount;
  }

  /** {@code new RegExp(pattern, flags)}. */
  public static JSRegExp of(String pattern, String flags) {
    String normalized = normalizeFlags(flags);
    try {
      return new JSRegExp(pattern, normalized, Parser.parse(pattern));
    } catch (Parser.PatternError error) {
      throw JSError.syntaxError("Invalid regular expression: /" + escapeSource(pattern) + "/"
          + normalized + ": " + error.getMessage());
    }
  }

  /** {@code new RegExp(other)}: the same pattern and flags, with {@code lastIndex} at zero. */
  public static JSRegExp of(JSRegExp other) {
    return new JSRegExp(other.pattern, other.flags, Parser.parse(other.pattern));
  }

  private static String normalizeFlags(String flags) {
    boolean[] seen = new boolean[FLAG_ORDER.length()];
    for (int i = 0; i < flags.length(); i++) {
      int index = FLAG_ORDER.indexOf(flags.charAt(i));
      if (index < 0 || seen[index]) {
        throw JSError.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
      }
      seen[index] = true;
    }
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < FLAG_ORDER.length(); i++) {
      if (seen[i]) out.append(FLAG_ORDER.charAt(i));
    }
    return out.toString();
  }

  /** {@code EscapeRegExpPattern}: what the {@code source} property shows. */
  private static String escapeSource(String pattern) {
    if (pattern.isEmpty()) return "(?:)";
    StringBuilder out = new StringBuilder();
    boolean inClass = false;
    for (int i = 0; i < pattern.length(); i++) {
      char c = pattern.charAt(i);
      if (c == '\\' && i + 1 < pattern.length()) {
        char next = pattern.charAt(i + 1);
        out.append('\\');
        if (isLineTerminator(next)) {
          out.append(lineTerminatorEscape(next));
        } else {
          out.append(next);
        }
        i++;
        continue;
      }
      if (isLineTerminator(c)) {
        out.append('\\').append(lineTerminatorEscape(c));
        continue;
      }
      if (c == '/' && !inClass) {
        out.append("\\/");
        continue;
      }
      if (c == '[') inClass = true;
      if (c == ']') inClass = false;
      out.append(c);
    }
    return out.toString();
  }

  private static boolean isLineTerminator(char c) {
    return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029;
  }

  private static String lineTerminatorEscape(char c) {
    switch (c) {
      case '\n':
        return "n";
      case '\r':
        return "r";
      case 0x2028:
        return "u2028";
      default:
        return "u2029";
    }
  }

  public String source() {
    return source;
  }

  public String flags() {
    return flags;
  }

  public boolean global() {
    return flags.indexOf('g') >= 0;
  }

  public boolean sticky() {
    return flags.indexOf('y') >= 0;
  }

  public boolean ignoreCase() {
    return flags.indexOf('i') >= 0;
  }

  /** One match: where it was found and what its groups captured. */
  public static final class Match {
    public final int start;
    public final int end;
    public final int[] captures;
    private final String input;

    Match(String input, int start, int end, int[] captures) {
      this.input = input;
      this.start = start;
      this.end = end;
      this.captures = captures;
    }

    public String text() {
      return input.substring(start, end);
    }

    public int groupCount() {
      return captures.length / 2 - 1;
    }

    /** The text a group captured, {@code undefined} when it did not take part. */
    public Object group(int index) {
      int from = captures[2 * index];
      int to = captures[2 * index + 1];
      if (from < 0 || to < 0) return JSUndefined.VALUE;
      return input.substring(from, to);
    }
  }

  /** Attempts the pattern at one index only. */
  private Match matchAt(String input, int index) {
    Matcher state = Matcher.create(input, captureCount, flags.indexOf('i') >= 0,
        flags.indexOf('m') >= 0, flags.indexOf('s') >= 0);
    int end = Matcher.run(root, state, index);
    if (end < 0) return null;
    int[] captures = state.capturesCopy();
    captures[0] = index;
    captures[1] = end;
    return new Match(input, index, end, captures);
  }

  /** Searches forward from an index. */
  public Match find(String input, int from) {
    if (from < 0) from = 0;
    for (int index = from; index <= input.length(); index++) {
      Match match = matchAt(input, index);
      if (match != null) return match;
      if (sticky()) return null;
    }
    return null;
  }

  /** {@code RegExp.prototype.exec}, with the {@code lastIndex} of a global or sticky pattern. */
  public Match exec(String input) {
    boolean positional = global() || sticky();
    int start = positional ? (int) Math.max(0, lastIndex) : 0;
    if (positional && (lastIndex < 0 || start > input.length())) {
      lastIndex = 0;
      return null;
    }
    Match match = find(input, start);
    if (match == null) {
      if (positional) lastIndex = 0;
      return null;
    }
    if (positional) lastIndex = match.end;
    return match;
  }

  /** {@code RegExp.prototype.test}. */
  public boolean test(Object value) {
    return exec(JS.toStr(value)) != null;
  }

  /** {@code String.prototype.search}: the index of the first match, -1 when there is none. */
  public int search(String input) {
    double saved = lastIndex;
    lastIndex = 0;
    Match match = find(input, 0);
    lastIndex = saved;
    return match == null ? -1 : match.start;
  }

  /** Every match of a global pattern, or the first one otherwise. */
  public java.util.List<Match> findAll(String input) {
    java.util.List<Match> matches = new java.util.ArrayList<>();
    int index = 0;
    while (index <= input.length()) {
      Match match = find(input, index);
      if (match == null) break;
      matches.add(match);
      index = match.end > match.start ? match.end : match.end + 1;
    }
    return matches;
  }

  /** {@code String.prototype.replace} with a function replacement. */
  public String replace(String input, JSFunction replacer) {
    StringBuilder out = new StringBuilder();
    int previous = 0;
    java.util.List<Match> matches =
        global() ? findAll(input) : singleMatch(input);
    for (Match match : matches) {
      out.append(input, previous, match.start);
      Object[] args = new Object[match.groupCount() + 3];
      args[0] = match.text();
      for (int i = 1; i <= match.groupCount(); i++) args[i] = match.group(i);
      args[match.groupCount() + 1] = (double) match.start;
      args[match.groupCount() + 2] = input;
      out.append(JS.toStr(replacer.call(JSUndefined.VALUE, args)));
      previous = match.end;
    }
    out.append(input, previous, input.length());
    if (global()) lastIndex = 0;
    return out.toString();
  }

  private java.util.List<Match> singleMatch(String input) {
    java.util.List<Match> matches = new java.util.ArrayList<>();
    Match match = find(input, 0);
    if (match != null) matches.add(match);
    return matches;
  }

  /** {@code String.prototype.match}: the strings of every match of a global pattern. */
  public JSArray matchGlobal(String input) {
    java.util.List<Match> matches = findAll(input);
    if (matches.isEmpty()) return null;
    JSArray out = new JSArray();
    for (Match match : matches) out.push(match.text());
    return out;
  }

  public String regExpToString() {
    return "/" + source + "/" + flags;
  }

  @Override
  public String jsToString() {
    return regExpToString();
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "source":
        return source;
      case "flags":
        return flags;
      case "lastIndex":
        return lastIndex;
      case "global":
        return global();
      case "ignoreCase":
        return ignoreCase();
      case "multiline":
        return flags.indexOf('m') >= 0;
      case "sticky":
        return sticky();
      case "dotAll":
        return flags.indexOf('s') >= 0;
      case "hasIndices":
        return flags.indexOf('d') >= 0;
      case "unicode":
        return false;
      default:
        return JSUndefined.VALUE;
    }
  }

  @Override
  public void setMember(String key, Object value) {
    if (key.equals("lastIndex")) lastIndex = JS.toNumber(value);
  }

  @Override
  public String toString() {
    return regExpToString();
  }
}
