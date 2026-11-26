// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regexp;

import com.jquense.yup.js.JsError;

import java.util.List;

/**
 * A regular expression value, with the runtime's flags, its own source text, and the lastIndex
 * that the g and y flags carry from one match to the next.
 */
public final class JsRegExp {
  private final String source;
  private final boolean global;
  private final boolean ignoreCase;
  private final boolean multiline;
  private final boolean dotAll;
  private final boolean sticky;
  private final boolean hasIndices;
  private final RegexParser.Parsed parsed;
  /** The lastIndex property, which the g and y flags advance. */
  private int lastIndex;

  /** The pattern's lastIndex. */
  public int lastIndex() {
    return lastIndex;
  }

  /** Sets the pattern's lastIndex. */
  public void lastIndex(int value) {
    lastIndex = value;
  }

  /** The flags the runtime accepts. */
  private static final String VALID_FLAGS = "dgimsuvy";

  /** The message the runtime reports for a pattern it cannot compile. */
  private static String invalid(String source, String flags, String message) {
    return "Invalid regular expression: /" + source + "/" + flags + ": " + message;
  }

  /**
   * Compiles a pattern with flags, in the runtime's own order: the pattern first, then the flags.
   */
  public JsRegExp(String source, String flags) {
    if (flags == null) flags = "";
    this.source = source;
    this.global = flags.indexOf('g') >= 0;
    this.ignoreCase = flags.indexOf('i') >= 0;
    this.multiline = flags.indexOf('m') >= 0;
    this.dotAll = flags.indexOf('s') >= 0;
    this.sticky = flags.indexOf('y') >= 0;
    this.hasIndices = flags.indexOf('d') >= 0;
    this.parsed = RegexParser.parse(source, flags);
    for (int i = 0; i < flags.length(); i++) {
      char flag = flags.charAt(i);
      if (VALID_FLAGS.indexOf(flag) < 0 || flags.indexOf(flag, i + 1) >= 0) {
        throw JsError.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
      }
    }
  }

  /** The pattern's source text. */
  public String source() {
    return source;
  }

  /** The flags, in the runtime's canonical order. */
  public String flags() {
    StringBuilder sb = new StringBuilder();
    if (hasIndices) sb.append('d');
    if (global) sb.append('g');
    if (ignoreCase) sb.append('i');
    if (multiline) sb.append('m');
    if (dotAll) sb.append('s');
    if (sticky) sb.append('y');
    return sb.toString();
  }

  /** RegExp.prototype.toString: the source between slashes, with its own slashes escaped. */
  @Override
  public String toString() {
    return "/" + source.replace("/", "\\/") + "/" + flags();
  }

  /** The names of the pattern's capture groups. */
  public List<String> groupNames() {
    return parsed.names();
  }

  /** RegExp.prototype.test, which honours lastIndex for the g and y flags. */
  public boolean test(String input) {
    return exec(input) >= 0;
  }

  /** String.prototype.search: the index of the first match, ignoring lastIndex but not the y flag. */
  public int search(String input) {
    return find(input, 0, sticky);
  }

  /**
   * RegExp.prototype.exec: the index the match starts at, or -1 for no match. With the g or y flag
   * the search starts at lastIndex and moves it past the match, resetting it on failure.
   */
  public int exec(String input) {
    boolean moves = global || sticky;
    int start = moves ? lastIndex : 0;
    if (start < 0) start = 0;
    int result = find(input, start, sticky);
    if (result < 0) {
      if (moves) lastIndex = 0;
      return -1;
    }
    if (moves) lastIndex = matchEnd;
    return result;
  }

  private int matchEnd;

  /** The index of the first match at or after start, or -1; sticky only matches at start itself. */
  private int find(String input, int start, boolean sticky) {
    RegexMatcher.Flags flags = new RegexMatcher.Flags(ignoreCase, multiline, dotAll);
    for (int position = start; position <= input.length(); position++) {
      int end = RegexMatcher.matchAt(parsed.root(), input, position, flags, parsed.groupCount());
      if (end >= 0) {
        matchEnd = end;
        return position;
      }
      if (sticky) return -1;
    }
    return -1;
  }
}
