/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import fxp.js.JSError;

/**
 * A JavaScript {@code RegExp} object: a compiled pattern and its {@code lastIndex}.
 *
 * <p>The {@code g} and {@code y} flags make {@code lastIndex} visible: {@code exec} and
 * {@code test} start there and write back where the match ended, so repeated calls on the same
 * object walk through the input.</p>
 */
public final class JSRegExp {

  private final RegExpPattern pattern;
  private double lastIndex;

  private JSRegExp(RegExpPattern pattern) {
    this.pattern = pattern;
  }

  /**
   * Compiles a pattern into a {@code RegExp} object, as {@code new RegExp(source, flags)} does.
   *
   * @param source the pattern
   * @param flags the flags
   * @return the regular expression
   * @throws JSError a {@code SyntaxError} when the flags or the pattern are not valid
   */
  public static JSRegExp create(String source, String flags) {
    return new JSRegExp(RegExpPattern.compile(source, flags));
  }

  /**
   * The compiled pattern.
   *
   * @return the pattern
   */
  public RegExpPattern pattern() {
    return pattern;
  }

  /**
   * The {@code lastIndex} property.
   *
   * @return where the next match starts
   */
  public double lastIndex() {
    return lastIndex;
  }

  /**
   * Sets the {@code lastIndex} property.
   *
   * @param value where the next match should start
   */
  public void setLastIndex(double value) {
    this.lastIndex = value;
  }

  /**
   * Matches the expression against an input, as {@code RegExp.prototype.exec} does.
   *
   * @param input the string to match
   * @return the match, or null when the expression does not match
   */
  public MatchResult exec(String input) {
    boolean tracked = pattern.global() || pattern.sticky();
    int start = 0;
    if (tracked) {
      double index = lastIndex;
      start = Double.isNaN(index) || index < 0 ? 0
          : index > input.length() ? input.length() + 1 : (int) index;
    }
    if (start > input.length()) {
      if (tracked) {
        lastIndex = 0;
      }
      return null;
    }
    MatchResult match = pattern.sticky() ? pattern.matchAt(input, start)
        : pattern.firstMatch(input, start);
    if (match == null) {
      if (tracked) {
        lastIndex = 0;
      }
      return null;
    }
    if (tracked) {
      lastIndex = match.end();
    }
    return match;
  }

  /**
   * Tells whether the expression matches, as {@code RegExp.prototype.test} does.
   *
   * @param input the string to match
   * @return true when it matches
   */
  public boolean test(String input) {
    return exec(input) != null;
  }

  @Override
  public String toString() {
    String source = pattern.source();
    return "/" + (source.isEmpty() ? "(?:)" : source) + "/" + pattern.flags();
  }
}
