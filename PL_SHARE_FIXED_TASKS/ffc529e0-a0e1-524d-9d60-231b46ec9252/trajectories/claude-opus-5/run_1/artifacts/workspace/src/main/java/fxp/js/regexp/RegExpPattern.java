/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import fxp.js.JSError;
import java.util.Map;

/**
 * A compiled regular expression pattern, without the {@code lastIndex} of a {@code RegExp}
 * object.
 *
 * <p>Being immutable, a pattern can be shared: the regular expressions the library itself uses
 * are compiled once, while a {@code RegExp} the request supplies gets its own {@link JSRegExp}
 * wrapper that holds the mutable {@code lastIndex}.</p>
 */
public final class RegExpPattern {

  private final String source;
  private final String flags;
  private final boolean global;
  private final boolean ignoreCase;
  private final boolean multiline;
  private final boolean sticky;
  private final RegExpNode root;
  private final int captureCount;
  private final Map<String, Integer> groupNames;
  private final RegExpNode.UnitFilter firstUnit;

  private RegExpPattern(String source, String flags, RegExpParser.Parsed parsed) {
    this.source = source;
    this.flags = flags;
    this.global = flags.indexOf('g') >= 0;
    this.ignoreCase = flags.indexOf('i') >= 0;
    this.multiline = flags.indexOf('m') >= 0;
    this.sticky = flags.indexOf('y') >= 0;
    this.root = parsed.root();
    this.captureCount = parsed.captureCount();
    this.groupNames = parsed.groupNames();
    this.firstUnit = parsed.root().firstUnit();
  }

  /**
   * Compiles a pattern, as {@code new RegExp(source, flags)} does.
   *
   * @param source the pattern
   * @param flags the flags
   * @return the compiled pattern
   * @throws JSError a {@code SyntaxError} when the flags or the pattern are not valid
   */
  public static RegExpPattern compile(String source, String flags) {
    checkFlags(flags);
    try {
      RegExpParser parser = new RegExpParser(source, flags.indexOf('s') >= 0);
      return new RegExpPattern(source, flags, parser.parse());
    } catch (RegExpParser.SyntaxException failure) {
      throw JSError.syntaxError("Invalid regular expression: /" + source + "/" + flags + ": "
          + failure.getMessage());
    }
  }

  private static void checkFlags(String flags) {
    String known = "dgimsuvy";
    for (int i = 0; i < flags.length(); i++) {
      char flag = flags.charAt(i);
      if (known.indexOf(flag) < 0 || flags.indexOf(flag) != i
          || (flag == 'u' && flags.indexOf('v') >= 0)) {
        throw JSError.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
      }
    }
  }

  /**
   * The pattern text, as the {@code source} property reports it.
   *
   * @return the pattern
   */
  public String source() {
    return source;
  }

  /**
   * The flags, as the {@code flags} property reports them.
   *
   * @return the flag letters
   */
  public String flags() {
    return flags;
  }

  /**
   * Whether the {@code g} flag is set.
   *
   * @return true when the pattern is global
   */
  public boolean global() {
    return global;
  }

  /**
   * Whether the {@code y} flag is set.
   *
   * @return true when the pattern is sticky
   */
  public boolean sticky() {
    return sticky;
  }

  /**
   * Matches at one position only.
   *
   * @param input the string to match
   * @param at the position to match at
   * @return the match, or null when the pattern does not match there
   */
  public MatchResult matchAt(String input, int at) {
    if (at < 0 || at > input.length()) {
      return null;
    }
    RegExpState state = new RegExpState(input, captureCount, ignoreCase, multiline);
    int end = root.match(state, at, 1, position -> position);
    if (end < 0) {
      return null;
    }
    state.captures[0] = at;
    state.captures[1] = end;
    String[] groups = new String[captureCount + 1];
    for (int i = 0; i <= captureCount; i++) {
      int groupStart = state.captures[2 * i];
      int groupEnd = state.captures[2 * i + 1];
      groups[i] = groupStart < 0 || groupEnd < 0 ? null : input.substring(groupStart, groupEnd);
    }
    return new MatchResult(at, end, groups, input, groupNames);
  }

  /**
   * Finds the first match at or after a position.
   *
   * @param input the string to match
   * @param from where to start looking
   * @return the match, or null when there is none
   */
  public MatchResult firstMatch(String input, int from) {
    RegExpState filterState = firstUnit == null ? null
        : new RegExpState(input, 0, ignoreCase, multiline);
    for (int at = Math.max(0, from); at <= input.length(); at++) {
      if (filterState != null && !firstUnit.test(filterState, at)) {
        continue;
      }
      MatchResult match = matchAt(input, at);
      if (match != null) {
        return match;
      }
    }
    return null;
  }

  /**
   * Tells whether the pattern matches anywhere in the input.
   *
   * @param input the string to match
   * @return true when it matches
   */
  public boolean test(String input) {
    return firstMatch(input, 0) != null;
  }
}
